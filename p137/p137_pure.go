package p137

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p131"
	"unsafe"
)

func Fn143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, k, l, n, o, p, d, q, c, r, h, s, i, j, e int32
	f = -1
	if l2 != 0 {
		goto c
	}
	g = 1
d:
	if g == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(l1+l2) {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	o = Fn135(m, l0+4116)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = o
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	if l2 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	c = Fn9574(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if l2 != 0 {
		goto h
	}
i:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+h))) = uint8(s)
	i = c
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	e = 0
a:
	m.StepsLeft = b
	return e
c:
	g = l1
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = n
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	i = q
	j = 6
	goto j
h:
	base.MemoryCopy(m, h, l1, l2)
	goto i
}
func Fn279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, p, d, q, r, h, s, f, t, u int32
	var v, e, g, w, x, y int32
	var z, A int64
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn9651(m, j, 8389961, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn172(m, n-80)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p - 80
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if q == 1 {
		goto d
	}
	h = 278
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e = u
	g = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if w != 0 {
		goto g
	}
c:
	e = e + (t<<1&8 ^ 24)
	g = g - 1
	goto f
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, int32(75552032), d+8, int32(48))
	r = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	z = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, _consts[2])) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, _consts[3])) = A
	h = 279
	goto e
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn176(m, x, e, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, l, n, e, f, g, h, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn170(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	l = Fn8400(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	e = l2 + l3
	f = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != e {
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn448(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8401(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn173(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8401(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	Fn169(m, A, 8831230, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = -1
	goto d
c:
	g = c + 12
	m.StepsLeft = a - 1
	h = Fn8407(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn8408(m, h, c+8, e, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn176(m, d, h, 278)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = s
	goto b
}
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, l, n, e, f, g, h, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn232(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	l = Fn8400(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	e = l2 + l3
	f = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != e {
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn466(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8401(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn237(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8401(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	Fn169(m, A, 8831230, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = -1
	goto d
c:
	g = c + 12
	m.StepsLeft = a - 1
	h = Fn8407(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn8408(m, h, c+8, e, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn249(m, d, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = s
	goto b
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, n, o, p, q, r, e, f, g, h, s, t int32
	var u, v, w, x, y, z, A, B, C, D, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	k = Fn181(m, 8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn214(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	o = Fn8400(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	m.StepsLeft = a - 1
	q = Fn471(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	e = l2 + l3
	f = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != f {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8401(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn230(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8401(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	Fn169(m, C, 8831230, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = -1
	goto d
c:
	g = c + 12
	m.StepsLeft = a - 1
	h = Fn8407(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn8408(m, h, c+8, e, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn260(m, d, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = w
	goto b
}
func Fn497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, k, c, B, d, f, u, e, C, g, v, l, w, n, o, h int32
	var D, x, p, E, q, y, r, s, i, F, z, t, G, A int32
	j = 0
	if j < l1 {
		goto b
	}
	k = j
c:
	c = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != k {
		goto e
	}
	d = k
f:
	if l1 == d {
		goto a
	}
	f = d + 1
	if f < l1 {
		goto g
	}
	u = f
h:
	e = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e < l1 {
		goto j
	}
	g = u
k:
	if base.B2i32(l1 == g)|base.B2i32(g == f) != 0 {
		goto a
	}
	v = g + (d ^ -1)
	l = 0
	if l < v {
		goto l
	}
	w = l
m:
	n = l0 + d + 1
	o = w
	h = l
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto o
	}
	A = h & 65535
p:
	m.StepsLeft = a
	return A & 16383
b:
	k = l1
	goto c
q:
	q = 0
	if q < l1 {
		goto r
	}
	y = q
s:
	r = l0
	s = y
	i = q
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s != 0 {
		goto u
	}
	A = i & 65535
	goto p
a:
	goto q
v:
	c = c + 1
	goto d
e:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	if B != 123 {
		goto v
	}
	d = c
	goto f
g:
	u = l1
	goto h
w:
	e = e + 1
	goto i
j:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0+e))))
	if C != 125 {
		goto w
	}
	g = e
	goto k
l:
	w = v
	goto m
o:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	x = 8
	p = 1
	E = int32(*(*uint16)(unsafe.Add(b, uint32((D^int32(uint32(h&65280)>>(uint(x)%32)))<<(uint(p)%32))+uint32(_consts[5]))))
	n = n + p
	o = o - p
	h = E ^ h<<(uint(x)%32)
	goto n
r:
	y = l1
	goto s
u:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	z = 8
	t = 1
	G = int32(*(*uint16)(unsafe.Add(b, uint32((F^int32(uint32(i&65280)>>(uint(z)%32)))<<(uint(t)%32))+uint32(_consts[5]))))
	r = r + t
	s = s - t
	i = G ^ i<<(uint(z)%32)
	goto t
}
func Fn515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, l, e, n, f, o, p, q, r, s int32
	var g, t int64
	_ = r
	h = m.G0
	c = h - 16
	m.G0 = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn516(m, l2, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+128)))
	if k != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	r = Fn11485(m, q, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l != 10 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn12036(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	t = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	goto f
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, i, f, j, g, h, k, l, n, o, p, q, r int32
	var d int64
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[7])))
	if i != 58 {
		goto c
	}
	d = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[8])))
	if 0 <= d {
		goto d
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn9113(m, h, 2, 8762135, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	if l != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn9113(m, f, 2, 8762182, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + base.I32_wrap_i64(d)
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint64(d) <= uint64(base.I64_extend_i32_u(g^2147483647)) {
		goto h
	}
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n)+128)))
	if o != 1 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9676(m, l2+81952, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	m.StepsLeft = b
	return
}
func Fn578(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, c, d, n, f, o, g, p, h, q, i, r int32
	j = m.G0
	e = j - 16
	m.G0 = e
	m.StepsLeft = a - 1
	k = Fn579(m, l1, e+12, e+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	d = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn576(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	g = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto c
	}
	if f&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9526(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	i = q - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = i
	if i != 0 {
		goto a
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9526(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn26300(m, c)
	b = m.M
	a = m.StepsLeft
	goto c
e:
	m.StepsLeft = a - 1
	Fn26300(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn1060(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, f, t, d, u, v, g, h, w, e, i, x, j, k, l int32
	var n, o, p, q, y, z, r, A, B int32
	c = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 2 {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn9631(m, d, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto b
	}
	j = d
	k = g
	l = 4
e:
	n = j
	o = l
	p = k
	q = 9
f:
	m.StepsLeft = a - 1
	Fn9614(m, q, p, 0, o, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
g:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(z-8)))
	if r == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	Fn1061(m, l0, l1, r, e+16, A, i, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = 2
	m.StepsLeft = a - 1
	Fn9613(m, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = c
		o = c
		p = c
		q = 1
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	i = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 7 {
		goto g
	}
	j = i
	k = 2
	l = 6
	goto e
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	e = v
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn1334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, g, j, d, k, l, e, f, n, c, o, p, q, r, s, t int32
	var u, h, v, w, x, y, z, A, B, C int32
	_ = y
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = l - 83312
	m.StepsLeft = a - 1
	f = Fn1327(m, e, l0+48)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn1405(m, 0, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(f)
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(p)+128)))
	m.StepsLeft = a - 1
	Fn1424(m, c)
	b = m.M
	a = m.StepsLeft
	r = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn1424(m, c)
	b = m.M
	a = m.StepsLeft
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if q == 1 {
		goto d
	}
	h = l4
e:
	m.StepsLeft = a - 1
	v = Fn488(m, e, f, r, s+(t-u), h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn1335(m, l0, l1, e, f, l5)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn595(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9613(m, g, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn9614(m, 1, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	h = 43
	goto e
f:
	x = *(*int32)(unsafe.Add(b, _consts[9]))
	m.StepsLeft = a - 1
	y = Fn10158(m, x, 8733397, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn595(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, u, c, v, w, i, j, x, k, l, g, n, e, o, y, p int32
	var z, f, q, A, r, s, B, d, t int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn708(m, h, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
		g = i
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(j)))
	if x != 2 {
		g = i
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn497(m, c+16, w)
	b = m.M
	a = m.StepsLeft
	l = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if l == 65535 {
		goto f
	}
	g = base.B2i32(k == l)
c:
	n = g
g:
	if n == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn1408(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		d = f
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	r = A - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	if r != 0 {
		d = f
		goto a
	}
	if q&128 != 0 {
		t = f
		goto d
	}
	s = f
i:
	m.StepsLeft = a - 1
	Fn9526(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = s
a:
	m.StepsLeft = a
	return d
e:
	m.StepsLeft = a - 1
	Fn1408(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return 1
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn26300(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return t
f:
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(k)
	n = 1
	goto g
h:
	e = 0
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o&64 != 0 {
		d = e
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	p = y - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	if p != 0 {
		d = e
		goto a
	}
	if o&128 == 0 {
		s = e
		goto i
	}
	t = e
	goto d
}
func Fn1492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var D, c, E, g, h, i, j, U, V, F, G, k, H, I, J, l int32
	var n, o, p, W, X, K, L, q, Y, r, s, d, N, t, u, v int32
	var w, Z, aa, O, P, x, Q, ab, R, y, z, A, B, ac, ad, S int32
	var T, C, e, f int32
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if D != 2 {
		r = D
		goto c
	}
	c = l1 + 16
	E = 8844369
	if c == E {
		goto h
	}
	g = c
	h = E
	i = 2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	j = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[10]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[10]))))
	if F == G {
		g = g + j
		h = h + j
		i = i - j
		goto i
	}
	k = F - G
d:
	if k == 0 {
		goto k
	}
	H = 2
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if I != H {
		r = I
		goto c
	}
	J = 8843621
	if c == J {
		goto l
	}
	l = c
	n = J
	o = 2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto n
	}
	p = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[10]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[10]))))
	if K == L {
		l = l + p
		n = n + p
		o = o - p
		goto m
	}
	q = K - L
e:
	if q == 0 {
		e = H
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = Y
c:
	s = 0
	if r != 4 {
		f = s
		goto b
	}
	d = l1 + 16
	N = 8854594
	if d == N {
		goto o
	}
	t = d
	u = N
	v = 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto q
	}
	w = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[10]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[10]))))
	if O == P {
		t = t + w
		u = u + w
		v = v - w
		goto p
	}
	x = O - P
f:
	if x == 0 {
		goto r
	}
	Q = 4
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ab != Q {
		f = s
		goto b
	}
	R = 8854589
	if d == R {
		goto s
	}
	y = d
	z = R
	A = 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto u
	}
	B = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[10]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[10]))))
	if S == T {
		y = y + B
		z = z + B
		A = A - B
		goto t
	}
	C = S - T
g:
	if C != 0 {
		f = s
		goto b
	}
	e = Q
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
	e = 1
	goto a
l:
	q = 0
	goto e
n:
	q = 0
	goto e
o:
	x = 0
	goto f
q:
	x = 0
	goto f
r:
	e = 3
	goto a
s:
	C = 0
	goto g
u:
	C = 0
	goto g
}
func Fn1592(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, k, f, l, g, n, o, p int32
	var q, r, d, h int64
	var s, t float64
	i = m.G0
	c = i - 32
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch j - 4 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 8788467, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	h = -1
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
a:
	if 0 <= d {
		h = d
		goto g
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < k {
		goto b
	}
	f = 16
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = 0
	m.StepsLeft = b - 1
	n = Fn11849(m, e+f, l, c+28, c+f, 1, g, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I64_trunc_sat_f64_s(s)
	goto a
d:
	q = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
	d = q
	goto a
h:
	r = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	d = r
	goto a
i:
	t = *(*float64)(unsafe.Add(a, uint32(c)+16))
	d = base.I64_trunc_sat_f64_s(t)
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn1645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, r, d, s, t, j, k, l, e, n, f, c, g, u, v, o int32
	var p, q, w, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == s {
		h = 0
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	j = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	l = k
	e = j
c:
	n = 1
	f = l
	c = e
	g = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g&1 == 0 {
		h = n
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == u {
		h = n
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	o = 1
	p = c + o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	q = f + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(w) | int64(v<<(uint(f)%32)))
	f = q
	c = p
	g = g + o
	goto d
a:
	m.StepsLeft = b
	return h
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = i
	e = r
	goto c
}
func Fn1651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, o, f, c, d, i, p, q, j, k, l, g, n, r, h int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == e {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l0 + f&255<<2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) <= 8 {
		goto d
	}
	if uint32(b) < 9 {
		h = e
		goto a
	}
	i = 2
	p = *(*int32)(unsafe.Add(a, uint32(d<<(uint(i)%32))+uint32(_consts[11])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	j = c + int32(uint32(p&f)>>6)&67108860 + q<<(uint(i)%32)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(b-8) < uint32(k) {
		h = e
		goto a
	}
	l = j
	g = k + 8
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(f) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b - g
	n = l
f:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	h = 1
a:
	return h
b:
	return 0
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		n = l0
		goto f
	}
	goto b
d:
	if uint32(b) < uint32(d) {
		goto b
	}
	l = c
	g = d
	goto e
}
func Fn1686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, d, e, j, f, c, k, g, l, n int32
	var o, p, q, r int64
	if l0 == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = l2 + int32(uint32(h)>>3)
		o = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
		*(*int64)(unsafe.Add(a, uint32(i))) = o
		n = h + 1
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = b + 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		e = 3
		j = l2 + int32(uint32(b)>>(uint(e)%32))
		p = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
		f = 7
		*(*int64)(unsafe.Add(a, uint32(j))) = p | int64(1)<<(uint(base.I64_extend_i32_u(b&f))%64)
		c = b + 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		k = l2 + int32(uint32(d)>>(uint(e)%32))
		q = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
		g = base.I32_clz(l0) ^ 31
		*(*int64)(unsafe.Add(a, uint32(k))) = q | base.I64_extend_i32_u(g)<<(uint(base.I64_extend_i32_u(d&f))%64)
		l = l2 + int32(uint32(c)>>(uint(e)%32))
		r = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
		*(*int64)(unsafe.Add(a, uint32(l))) = r | base.I64_extend_i32_u(int32(int64(int32(-1)<<(uint(g)%32))+int64(l0)))<<(uint(base.I64_extend_i32_u(c&f))%64)
		n = c + g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return
}
func Fn1712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if d != 0 {
		b = c
		goto b
	}
	switch l1 {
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
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	default:
		b = c
	}
b:
	return b
a:
	b = 1
	goto b
l:
	if 1073741824 < uint32(l2) {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.B2i32(l2 != 0)
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	goto a
g:
	if 1 < uint32(l2) {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	goto a
}
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, C, j, c, k, d, l, D, X, Y, n, E, F, G, o int32
	var p, Z, aa, ab, H, I, q, e, r, f, s, J, ac, ad, t, K int32
	var L, N, u, v, ae, af, ag, ah, ai, aj, g, ak, al, O, am, P int32
	var an, w, ao, Q, R, x, S, T, ap, h, y, U, V, aq, W, ar int32
	var as, z, at, i int32
	if l1 == 0 {
		i = -1
		goto a
	}
	A = l1 + 16
	B = 8672790
	C = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if C != 0 {
		goto i
	}
	G = B
j:
	o = G
	p = 0
d:
	m.StepsLeft = a - 1
	Z = Fn26168(m, p)
	b = m.M
	a = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	ab = Fn26168(m, aa)
	b = m.M
	a = m.StepsLeft
	if Z-ab == 0 {
		g = 0
		goto e
	}
	H = 8605789
	I = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if I != 0 {
		goto k
	}
	N = H
l:
	u = N
	v = 0
f:
	m.StepsLeft = a - 1
	ae = Fn26168(m, v)
	b = m.M
	a = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	m.StepsLeft = a - 1
	ag = Fn26168(m, af)
	b = m.M
	a = m.StepsLeft
	if ae-ag == 0 {
		g = 1
		goto e
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	ai = Fn11623(m, l1, ah)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	g = base.B2i32(ai != 0)
e:
	if l5 != 16 {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	al = *(*int32)(unsafe.Add(b, _consts[14]))
	if al != 0 {
		goto m
	}
	O = 0
n:
	am = *(*int32)(unsafe.Add(b, _consts[15]))
	if am != 0 {
		goto o
	}
	P = 0
p:
	if (ak|O|P)&8 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn9113(m, 8629089, 2, 8444111, 0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return i
i:
	j = l1 + 17
	c = B
	k = 3
	d = C
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	D = 0
	if base.B2i32(l == D)|base.B2i32(k == D) != 0 {
		o = c
		p = d
		goto d
	}
	if d != l {
		goto r
	}
s:
	n = 1
	E = c + n
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if F != 0 {
		j = j + n
		c = E
		k = k - n
		d = F
		goto q
	}
	G = E
	goto j
r:
	m.StepsLeft = a - 1
	X = Fn26168(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Y = Fn26168(m, l)
	b = m.M
	a = m.StepsLeft
	if X != Y {
		o = c
		p = d
		goto d
	}
	goto s
k:
	q = l1 + 17
	e = H
	r = 2
	f = I
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	J = 0
	if base.B2i32(s == J)|base.B2i32(r == J) != 0 {
		u = e
		v = f
		goto f
	}
	if f != s {
		goto u
	}
v:
	t = 1
	K = e + t
	L = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if L != 0 {
		q = q + t
		e = K
		r = r - t
		f = L
		goto t
	}
	N = K
	goto l
u:
	m.StepsLeft = a - 1
	ac = Fn26168(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ad = Fn26168(m, s)
	b = m.M
	a = m.StepsLeft
	if ac != ad {
		u = e
		v = f
		goto f
	}
	goto v
b:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = g
	w = 0
	ao = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*int32)(unsafe.Add(b, _consts[17])) = ao
	if g^1|base.B2i32(l5 != 16) != 0 {
		i = w
		goto a
	}
	Q = 17
	R = 0
	m.StepsLeft = a - 1
	x = Fn9173(m)
	b = m.M
	a = m.StepsLeft
	if x == R {
		z = R
		goto c
	}
	S = 0
	if S < x {
		goto w
	}
	T = S
x:
	ap = *(*int32)(unsafe.Add(b, _consts[18]))
	h = T
	y = ap
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 0
	V = base.B2i32(h != U)
	if h == U {
		z = V
		goto c
	}
	aq = *(*int32)(unsafe.Add(b, uint32(y)))
	W = *(*int32)(unsafe.Add(b, uint32(aq)))
	ar = *(*int32)(unsafe.Add(b, uint32(W)+12))
	if Q == ar {
		goto z
	}
h:
	h = h - 1
	y = y + 4
	goto y
m:
	O = 16
	goto n
o:
	P = 32
	goto p
A:
	if z != 0 {
		i = w
		goto a
	}
	m.StepsLeft = a - 1
	Fn1771(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	i = w
	goto a
c:
	goto A
w:
	T = x
	goto x
z:
	m.StepsLeft = a - 1
	as = Fn26273(m, W+16, 8554655, Q)
	b = m.M
	a = m.StepsLeft
	if as == 0 {
		z = V
		goto c
	}
	goto h
	goto h
}
func Fn1789(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, r, h, e, i, j, k, s, l, n, o, p, t, u int32
	var c, v, w, x, y, q, z, A, B int32
	_ = w
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto c
	}
	if f == 0 {
		c = d
		goto b
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if i == 6 {
		goto d
	}
	j = 1
	if i == j {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn9631(m, e, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto b
	}
	l = 9
	n = e
	o = j
	p = 5
e:
	m.StepsLeft = a - 1
	Fn9614(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
g:
	m.StepsLeft = a
	return
b:
	v = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	w = Fn9660(m, l1, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = y + -64
	base.MemoryFill(m, q, int32(0), int32(64))
	m.StepsLeft = a - 1
	z = Fn1777(m, q, c, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn12036(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
d:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	c = u
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9613(m, 0, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		h = 0
		l = g
		n = h
		o = d
		p = h
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn1804(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, e, f, g, q, h, i, j, r, k, s int32
	var t, u int32
	var v, w int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1802(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11818(m, c, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0-24))))
	if p != 1 {
		goto b
	}
	d = 20
	e = *(*int32)(unsafe.Add(a, uint32(l0-d)))
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c-24))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c-d))) = e
	switch e - f {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	i = 16
	w = *(*int64)(unsafe.Add(a, uint32(l0-i)))
	*(*int64)(unsafe.Add(a, uint32(c-i))) = w
	j = 4
	r = *(*int32)(unsafe.Add(a, uint32(l0-j)))
	*(*int32)(unsafe.Add(a, uint32(c-j))) = r
	k = 8
	s = *(*int32)(unsafe.Add(a, uint32(l0-k)))
	m.StepsLeft = b - 1
	t = Fn9583(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-k))) = t
	goto b
c:
	h = 16
	v = *(*int64)(unsafe.Add(a, uint32(l0-h)))
	*(*int64)(unsafe.Add(a, uint32(c-h))) = v
	m.StepsLeft = b
	return c
e:
	g = 16
	q = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(c-g))) = q
	m.StepsLeft = b
	return c
}
func Fn1866(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, d, e, f, g, h, k, l, n, o, p, q int32
	i = m.G0
	c = i - 48
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	p = *(*int32)(unsafe.Add(b, _consts[20]))
	m.StepsLeft = a - 1
	Fn12111(m, p, 8536722, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	d = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	f = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if f == 0 {
		goto e
	}
	if e == 2 {
		d = f
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, _consts[20]))
	if e != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	m.StepsLeft = a - 1
	Fn12111(m, h, 8536828, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = g
	m.StepsLeft = a - 1
	Fn12111(m, h, 8536951, c+32)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn1911(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, o, p, q, r, s, d int32
	var t int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if i == 8 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = c - 1
	k = Fn9652(m, h, f, 8631435, b)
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
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	f = l0 + e
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn1912(m, n, o, p, q)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1914(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, o, p, q, r, s, d int32
	var t int32
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if i == 8 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = c - 1
	k = Fn9652(m, h, f, 8627669, b)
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
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	f = l0 + e
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn1915(m, n, o, p, q)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1983(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, d, l, n, o, p, c, h, q, r, s, f, i, t, j int32
	var u, v, w, k, x int32
	_ = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = *(*int32)(unsafe.Add(a, uint32(g-24)))
	d = l0 + 72
	m.StepsLeft = b - 1
	Fn12036(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g-28)))
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	c = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(c == p)|base.B2i32(c == o) == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	q = Fn9660(m, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = s - 8
	m.StepsLeft = b - 1
	i = Fn2073(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	base.MemoryCopy(m, i, e, int32(224))
	j = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if j != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if k != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		c = h
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	u = Fn9583(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = u
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = k
	goto h
}
func Fn2038(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, c, h, i, l, j, f, g, n, o, p int32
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
	f = c - 1
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	g = Fn9582(m, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	q = Fn26268(m, g, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9526(m, g)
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
	h = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(9 < uint32((h-48)&255))|base.B2i32(uint32(l1) <= uint32(c-1)) != 0 {
		goto e
	}
	i = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	l = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	c = c + 1
	h = l
	goto j
d:
	j = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	d = j
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, g, d, f)
	goto i
}
func Fn2096(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, k, l, N, n, e, o, p, O, P, Q, q, r, s, R int32
	var f, t, S, g, u, v, T, U, V, h, w, x, W, X, Y, y int32
	var c, i, z, A, B, C, Z, aa, j, D, E, F, G, H, I, J int64
	var K int64
	L = m.G0
	d = L - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch N - 1 {
	case 0, 1:
		n = 3600
		i = base.I64_extend_i32_s(k*n) + (c + base.I64_extend_i32_s(l))
		e = 0
		m.StepsLeft = b - 1
		Fn2094(m, i, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
		z = 86400
		A = base.I64_rem_s(i, z)
		B = A>>63&z + A
		o = base.I32_wrap_i64(B)
		p = 60
		O = base.I32_rem_u_s(o, p)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(O)
		P = base.I32_div_u_s(o, n)
		C = base.I64_extend_i32_u(P)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
		Q = base.I32_div_s(base.I32_wrap_i64(C*4294963696+B), p)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Q)
	case 2:
		q = 0
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		s = d + 12
		R = m.G0
		f = R - 16
		m.G0 = f
		if r == q {
		} else {
			m.StepsLeft = b - 1
			t = Fn2061(m, r, c, f+8)
			a = m.M
			b = m.StepsLeft
			if t == 0 {
			} else {
				if s != 0 {
					S = *(*int32)(unsafe.Add(a, uint32(t)))
					*(*int32)(unsafe.Add(a, uint32(s))) = S
				} else {
				}
			}
		}
		m.G0 = f + 16
		Z = *(*int64)(unsafe.Add(a, uint32(l0)+176))
		aa = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
		j = Z + aa
		g = 0
		m.StepsLeft = b - 1
		Fn2094(m, j, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
		D = 86400
		E = base.I64_rem_s(j, D)
		F = E>>63&D + E
		u = base.I32_wrap_i64(F)
		v = 60
		T = base.I32_rem_u_s(u, v)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(T)
		U = base.I32_div_u_s(u, int32(3600))
		G = base.I64_extend_i32_u(U)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
		V = base.I32_div_s(base.I32_wrap_i64(G*4294963696+F), v)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(V)
	default:
		h = 0
		m.StepsLeft = b - 1
		Fn2094(m, c, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
		H = 86400
		I = base.I64_rem_s(c, H)
		J = I>>63&H + I
		w = base.I32_wrap_i64(J)
		x = 60
		W = base.I32_rem_u_s(w, x)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(W)
		X = base.I32_div_u_s(w, int32(3600))
		K = base.I64_extend_i32_u(X)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
		Y = base.I32_div_s(base.I32_wrap_i64(K*4294963696+J), x)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Y)
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn2097(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, j, k, d, l, n, A, B, C, o, c, D, e, p, q int32
	var E, F, G, H, I, J, K, L, f int32
	var g, r, s, t, u, N, h, v, w, x, y int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch z - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		f = 0
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = f
	m.StepsLeft = b
	return
b:
	f = 1
	goto e
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	c = Fn2062(m, l1, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	N = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	h = l1 + N
	e = 0
	m.StepsLeft = b - 1
	Fn2094(m, h, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	v = 86400
	w = base.I64_rem_s(h, v)
	x = w>>63&v + w
	p = base.I32_wrap_i64(x)
	q = 60
	E = base.I32_rem_u_s(p, q)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(E)
	F = base.I32_div_u_s(p, int32(3600))
	y = base.I64_extend_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	G = base.I32_div_s(base.I32_wrap_i64(y*4294963696+x), q)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(G)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2079(m, l0, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2081(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 3600
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = base.I64_extend_i32_s(i*j) + (l1 + base.I64_extend_i32_s(k))
	d = 0
	m.StepsLeft = b - 1
	Fn2094(m, g, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	r = 86400
	s = base.I64_rem_s(g, r)
	t = s>>63&r + s
	l = base.I32_wrap_i64(t)
	n = 60
	A = base.I32_rem_u_s(l, n)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(A)
	B = base.I32_div_u_s(l, j)
	u = base.I64_extend_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	C = base.I32_div_s(base.I32_wrap_i64(u*4294963696+t), n)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn2182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, g, l, n, o, e, p, f, c, d, q, h, r int32
	_ = n
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if g == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+716))
	if e == 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
	f = 9018962
f:
	m.StepsLeft = b - 1
	c = Fn26286(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(r)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	n = Fn10158(m, l, 8767988, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = p
	goto f
g:
	base.MemoryCopy(m, h, f, c)
	goto h
}
func Fn2449(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, f, g, l, n, h, o, c, d, p, i, q, r int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e-68)))
	if f == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e-72))))
	if n == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9612(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	g = 0
	m.StepsLeft = a - 1
	Fn12111(m, g, 8787561, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	h = Fn13995(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn26286(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9574(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(q)
	m.StepsLeft = a
	return
e:
	base.MemoryCopy(m, i, h, c)
	goto f
}
func Fn2472(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, d, f, r, s, g, t, e, h, i, u, v, w int32
	var x, j, y, k, z, A, l, B, n, C, D, E int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = d - 12
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto d
	}
e:
	g = 0
	m.StepsLeft = b - 1
	Fn12111(m, g, 8787561, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	e = d - 16
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn13975(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if s != 0 {
		goto f
	}
	goto e
g:
	i = 0
	m.StepsLeft = b - 1
	Fn12111(m, i, 8787401, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y
j:
	m.StepsLeft = b - 1
	z = Fn14163(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B
l:
	m.StepsLeft = b - 1
	C = Fn13995(m, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn2441(m, x, z, 8529051, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	k = 0
	goto j
k:
	n = 0
	goto l
}
func Fn2520(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, p, q, e, r, f, g, s, h, i, d, t int32
	var u, v, w, x, j int32
	_ = w
	k = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(k)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 23
	m.StepsLeft = b - 1
	o = Fn9651(m, n, 8824723, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto b
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if q != 0 {
		goto d
	}
	e = 8
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = *(*int32)(unsafe.Add(a, _consts[24]))
	if f == 0 {
		goto f
	}
	h = f
g:
	i = 0
	m.StepsLeft = b - 1
	d = Fn2563(m, i, r, 8825886, e, i, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	j = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto c
d:
	e = 9
	goto e
f:
	m.StepsLeft = b - 1
	g = Fn9471(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = g
	h = g
	goto g
h:
	m.StepsLeft = b - 1
	u = Fn9452(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn9428(m, d, 3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	j = 4
	goto i
}
func Fn2682(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, c, p, f, q, g, h, i, d, r, j, k, l, s int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 1 {
		goto b
	}
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto c
	}
	l = 0
	m.StepsLeft = a - 1
	Fn2674(m, f, l1, 1744, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn9613(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn9614(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = r - 9
	k = 0
	if base.B2i32(23 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&8388639 == k) == k {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
g:
	d = d + 1
	goto e
}
func Fn2710(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, g, q, r, s, t, h, u, v, d int32
	var e, i, w, f, x, y int32
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	m.StepsLeft = a - 1
	l = Fn9651(m, k, 8470472, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	g = 0
	m.StepsLeft = a - 1
	q = Fn26352(m, p, g, g)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+28))
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	h = Fn12421(m, 0, s, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	d = o - 16
	e = 0
	if d == e {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		f = e
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	f = w
c:
	if f != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn2152(m, d, h, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2686(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn2686(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn2156(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2711(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, o, c, p, h, q, i, r, s, j, k, d, e, t, l int32
	var n int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	c = o
a:
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if q != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn2977(m, c, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s&64 != 0 {
		goto e
	}
	j = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn2686(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return -1
	}
c:
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn26286(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(n)
	m.StepsLeft = b
	return n
e:
	j = 6
	goto f
g:
	base.MemoryCopy(m, l, k, d)
	goto h
}
func Fn2819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, d, n, e, o, f, p, q, g, r, h, s int32
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 20
	m.StepsLeft = a - 1
	k = Fn9651(m, j, 8627635, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if d == 0 {
		goto c
	}
	if d < 0 {
		goto d
	}
	f = l0 + 16
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	g = Fn2817(m, f, l2, p, d, q, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != -1 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a - 1
	Fn2820(m, f, l1, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9626(m, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	m.StepsLeft = a - 1
	Fn9113(m, e, 2, 8656679, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	h = g
	goto f
}
func Fn2893(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, e, f, o, p, q, g, r, s, h, t int32
	var u, v, w, i int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	l = Fn9651(m, k, 8534221, c+16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	h = Fn2888(m, e, g, r, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	v = Fn2894(m, g, h, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	i = 2
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8860104, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	i = 3
	goto f
}
func Fn2933(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, z, d, j, k, A, B, f, l, C, D, g int32
	var n, E, F, o, p, q, G, e, h, i, H, I, J, K, r, s int32
	var t, u, L, N, O, P, Q int32
	v = m.G0
	c = v - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 36
	m.StepsLeft = b - 1
	y = Fn9651(m, w, 8881216, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 11 {
		goto f
	}
	f = j
g:
	if f == 10 {
		goto h
	}
	g = f
i:
	if g == 9 {
		goto j
	}
	o = g
k:
	p = -1
	if o != 8 {
		h = p
		goto d
	}
	q = 8
	m.StepsLeft = b - 1
	G = Fn11893(m, d+16, q, 8761262, q)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		h = p
		goto d
	}
	e = 4
c:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = e
	h = 0
d:
	if h != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn2935(m, l0, l1, O, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	k = 11
	m.StepsLeft = b - 1
	A = Fn11893(m, d+16, k, 8606658, k)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		e = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = B
	goto g
h:
	l = 10
	m.StepsLeft = b - 1
	C = Fn11893(m, d+16, l, 8606647, l)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		e = 2
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = D
	goto i
j:
	n = 9
	m.StepsLeft = b - 1
	E = Fn11893(m, d+16, n, 8761588, n)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		e = 3
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = F
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if H == 0 {
		goto m
	}
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(i-r)))
	if s != 0 {
		goto n
	}
e:
	u = 10868552
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	m.StepsLeft = b - 1
	Fn2686(m, r, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8860104, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		u = t
		goto o
	}
	goto e
	goto e
}
func Fn2998(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, n, c, o, i, j, g, d, e, p, k, l int32
	f = 0
	if l0 == f {
		c = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	c = n
b:
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(18 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&262150 == 0) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn26286(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(l)
	m.StepsLeft = b
	return l
c:
	m.StepsLeft = b - 1
	Fn2686(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, k, g, d)
	goto f
}
func Fn3185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, h, d, j, c, k, l, n, o, p, q, r, s, i, t int32
	var g, u, v, w, x, y, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	d = Fn3173(m, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	c = 10868552
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto f
	}
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	c = h
	goto e
f:
	m.StepsLeft = b - 1
	i = Fn9552(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	g = 0
	m.StepsLeft = b - 1
	Fn11436(m, i, g, g, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11505(m, v, w, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3263(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, g, p, q, r, s, h, t, u, v, d int32
	var e, i, w, f, x, y int32
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	m.StepsLeft = a - 1
	l = Fn9651(m, k, 8470472, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+28))
	g = 0
	m.StepsLeft = a - 1
	p = Fn26352(m, o, g, g)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+28))
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	h = Fn12426(m, 0, r, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = v - 16
	e = 0
	if d == e {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		f = e
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	f = w
c:
	if f != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn2152(m, d, h, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2686(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn2686(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn2156(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, e, n, o, p, q, r, g, h, s, f, t, u, i, v int32
	var j, w, x, y, k, z, d int32
	l = m.G0
	c = l - 32
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn3274(m, l1, c+31)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+31)))
	if o == 1 {
		goto c
	}
	g = l0 - 72
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3276(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	if e < k {
		d = k
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0-48)))
	d = base.B2i32(uint32(e) < uint32(z))
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	m.StepsLeft = a - 1
	Fn12112(m, q, l1, 3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	goto b
d:
	h = c + 8
	m.StepsLeft = a - 1
	Fn3275(m, g, h, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn11883(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if u == 0 {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	v = *(*int32)(unsafe.Add(b, uint32(i)))
	j = v - 1
	*(*int32)(unsafe.Add(b, uint32(i))) = j
	if j != 0 {
		d = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn12035(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn3315(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, k, d, l, c, n, i, o, p, e, f, q, r, s, j int32
	var t, u, v, w, x, y int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	k = *(*int32)(unsafe.Add(b, uint32(g)+20))
	d = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != h+k*24 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11497(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn9526(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if l == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	i = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+20))
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = p
	f = o << 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11497(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9526(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = d + 24
	goto c
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if q == 13 {
		goto g
	}
h:
	j = 16
	e = e + j
	f = f - j
	goto e
g:
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn9526(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
}
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, d, h, e, i, j int32
	var f, a int64
	g = m.G0
	d = g - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if h&8 != 0 {
		a = l2
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+6)))
	switch e - 1 {
	case 0:
		goto b
	case 1, 6, 9:
		goto c
	case 2, 4, 12, 16, 17, 18, 19, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 60:
		a = l2
		goto a
	case 3, 5, 7, 8, 10, 11, 13, 14, 15, 20, 21, 22, 32, 33, 34, 54, 55, 56, 57, 58, 59:
		goto d
	default:
	}
	f = 4294967295
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+40)))
	if i&64 == 0 {
		a = f
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn3477(m, 9084578, d)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	a = f
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return a
d:
	a = base.I64_extend32_s(l2)
	goto a
c:
	a = base.I64_extend16_s(l2)
	goto a
b:
	a = base.I64_extend8_s(l2)
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3476(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, n, h, c, o, d, i, j, p, k, f, q, r, s, g, l int32
	var t, u int32
	e = 0
	n = m.G0
	h = 16
	c = n - h
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	o = m.G0
	d = o - h
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l1
	i = -1
	m.StepsLeft = a - 1
	j = Fn26255(m, e, e, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j < 0 {
		g = i
		goto b
	}
	k = j + 1
	m.StepsLeft = a - 1
	f = Fn26299(m, k)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c+12))) = f
	if f == 0 {
		g = i
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	r = Fn26255(m, f, k, l0, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
b:
	m.G0 = d + 16
	if g < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn9113(m, 0, 2, 8534201, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn26300(m, u)
	b = m.M
	a = m.StepsLeft
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var j, e, k, r, l, s, g, n, a, c, h, i, t, o, p, q int32
	var f int32
	j = -1
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) <= uint32(e) {
		f = j
	} else {
		k = l0 + e
		r = int32(*(*int8)(unsafe.Add(b, uint32(k))))
		l = e + 1
		*(*int32)(unsafe.Add(b, uint32(l1))) = l
		s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
		g = s & 127
		if uint32(l2) <= uint32(l+g) {
			f = j
		} else {
			if 0 <= r {
				f = g
			} else {
				n = 0
				a = e + 2
				c = n
				h = n
				for {
					d--
					if d < 0 {
						d = base.StepsOut(m, d)
					}
					if uint32(h&255) < uint32(g) {
						*(*int32)(unsafe.Add(b, uint32(l1))) = a
						i = 1
						t = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a-i))))
						a = a + i
						c = t | c<<8
						h = h + i
						continue
					}
					break
					break
				}
				o = -1
				if uint32(l2) < uint32(a+c-1) {
					p = o
				} else {
					p = c
				}
				if uint32(0-a) < uint32(c) {
					q = o
				} else {
					q = p
				}
				f = q
			}
		}
	}
	m.StepsLeft = d
	return f
}
func Fn3526(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, e, s, c, t int32
	var f int32
	_, _ = j, p
	switch l0 {
	case 0:
		goto c
	case 1:
		c = 75563312
		goto a
	case 2:
		goto d
	default:
	case 4:
		goto e
	case 5:
		goto f
	}
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8451296, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if t == 7 {
		goto g
	}
	f = 0
h:
	m.StepsLeft = a
	return f
c:
	c = 75563296
	goto a
e:
	l = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if l == 1 {
		goto i
	}
j:
	r = int32(*(*uint8)(unsafe.Add(b, _consts[27])))
	if r != 0 {
		goto k
	}
	e = 75655816
l:
	c = e
	goto a
f:
	d = 75563360
	g = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if g != 1 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[28]))
	i = *(*int32)(unsafe.Add(b, uint32(h)+292))
	m.StepsLeft = a - 1
	j = Fn9962(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = d
	goto a
d:
	c = 75563328
	goto a
b:
	m.StepsLeft = a
	return 0
i:
	n = *(*int32)(unsafe.Add(b, _consts[28]))
	o = *(*int32)(unsafe.Add(b, uint32(n)+296))
	m.StepsLeft = a - 1
	p = Fn9962(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto j
k:
	e = 75563344
	goto l
g:
	f = c
	goto h
}
func Fn3717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, c, i, d, g, f, l, n, o, p, q, r, s, t, j int32
	var u, v, w, e int32
	h = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	if h < l2 {
		goto d
	}
	i = h
e:
	d = l0 + 3088
	g = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	f = 1
	m.StepsLeft = a - 1
	l = Fn3811(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn3811(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3811(m, c+12, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		e = f
		goto a
	}
	if l3 != 0 {
		goto h
	}
c:
	j = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d-3072))) = u
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(d-2048))) = v
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(d-1024))) = w
	d = d + 4
	g = g - j
	goto f
d:
	i = l2
	goto e
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	goto i
g:
	e = 0
	goto a
b:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	s = Fn3811(m, c, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		e = f
		goto a
	}
	goto c
	goto c
}
func Fn3865(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, n, c, d, h, o, p, q, r, s, i, e, f, j, t, u int32
	var v, w, k, x, l, y, z int32
	g = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[29])))
	if s != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	if k != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[31])))
	if l != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn9526(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	c = g
	d = g
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o <= c {
		goto k
	}
	p = *(*int32)(unsafe.Add(b, uint32(d+h)))
	m.StepsLeft = a - 1
	Fn9526(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = c + 1
	d = d + 4
	goto j
k:
	m.StepsLeft = a - 1
	Fn9526(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	i = 0
	e = i
	f = i
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[29])))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t <= e {
		goto m
	}
	u = *(*int32)(unsafe.Add(b, uint32(f+j)))
	m.StepsLeft = a - 1
	Fn9526(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = e + 1
	f = f + 4
	goto l
m:
	m.StepsLeft = a - 1
	Fn9526(m, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn9526(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn9526(m, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, r, h, j, d, k, l, e, f, n, o, g, p int32
	_ = r
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	q = *(*int32)(unsafe.Add(b, uint32(l5)))
	c = q + 1
	r = base.B2i32(c == 4)
	if c == 4 {
		h = base.B2i32(i == 0)
	} else {
		h = i
	}
	if h == 0 {
	} else {
		j = base.I32_div_s(l6, int32(-2))
		if l7 != 0 {
			d = l2 + j
			k = l6 + d
			if d < k {
				l = k
			} else {
				l = d
			}
			e = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if l == e {
					break
				}
				m.StepsLeft = a - 1
				Fn3877(m, l0, l1, e, l3)
				b = m.M
				a = m.StepsLeft
				e = e + 1
				continue
				break
			}
		} else {
			f = l1 + j
			n = l6 + f
			if f < n {
				o = n
			} else {
				o = f
			}
			g = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if o == g {
					break
				}
				m.StepsLeft = a - 1
				Fn3877(m, l0, g, l2, l3)
				b = m.M
				a = m.StepsLeft
				g = g + 1
				continue
				break
			}
		}
	}
	if c == 4 {
		p = 0
	} else {
		p = c
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = p
	*(*int32)(unsafe.Add(b, uint32(l4))) = h
	m.StepsLeft = a
	return
}
func Fn3979(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, t, i, u, j, d, v, w, k, x, l, n, y, o, f int32
	var z, A, B, C, p, e, D, g, h, q, E, r, F, G, H, I int32
	var J int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 1 {
		goto f
	}
	d = l0 + 48
	m.StepsLeft = a - 1
	v = Fn3953(m, d, c+12, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	k = 1
	x = *(*int32)(unsafe.Add(b, _consts[32]))
	if x != 0 {
		g = d
		h = k
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if l == 10 {
		goto h
	}
	o = d
	f = l
i:
	switch f {
	case 0:
		p = 8631108
		goto e
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = a - 1
	C = Fn9609(m, f)
	b = m.M
	a = m.StepsLeft
	e = C
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn9620(m, 1, 8609137, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = d
	h = k
d:
	q = 0
	m.StepsLeft = a - 1
	Fn9614(m, 1, h, q, q, g)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	F = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if F < 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn3942(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn21654(m, I, r)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
f:
	i = 1
	m.StepsLeft = a - 1
	Fn9613(m, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		j = 0
		g = j
		h = j
		goto d
	}
a:
	m.StepsLeft = a
	return
h:
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	o = n + 8
	f = y
	goto i
e:
	e = p
	goto b
k:
	p = 8679740
	goto e
j:
	e = 8694138
	goto b
l:
	z = *(*int32)(unsafe.Add(b, uint32(o)))
	A = *(*int32)(unsafe.Add(b, uint32(z)+16))
	B = *(*int32)(unsafe.Add(b, uint32(A)+4))
	e = B + 16
	goto b
m:
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8995930, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3983(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, j, x, k, d, y, z, l, A, n, o, B, p, f int32
	var C, D, E, F, q, e, G, g, h, r, H, s, i, I, J, K int32
	var t, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto e
	}
	d = l0 + 48
	m.StepsLeft = b - 1
	y = Fn3953(m, d, c+12, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto f
	}
	l = 1
	A = *(*int32)(unsafe.Add(a, _consts[32]))
	if A != 0 {
		g = d
		h = l
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 10 {
		goto g
	}
	p = d
	f = n
h:
	switch f {
	case 0:
		q = 8631108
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
	F = Fn9609(m, f)
	a = m.M
	b = m.StepsLeft
	e = F
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = d
	h = l
c:
	r = 0
	m.StepsLeft = b - 1
	Fn9614(m, 1, h, r, r, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if i <= 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	J = Fn21701(m, I, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = J
n:
	if t != 0 {
		goto o
	}
	u = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto l
e:
	j = 1
	m.StepsLeft = b - 1
	Fn9613(m, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		k = 0
		g = k
		h = k
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	f = B
	goto h
d:
	e = q
	goto b
j:
	q = 8679740
	goto d
i:
	e = 8694138
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = E + 16
	goto b
m:
	t = int32(uint32(i^-1) >> 31)
	goto n
o:
	u = 3
	goto p
}
func Fn3995(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, h, i, j, k, d, l, n, o, e, p, q, r int32
	f = m.G0
	a = f - 48
	m.G0 = a
	g = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+39)) = uint8(g)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(b, _consts[33]))
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = i
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = a + 39
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 44
	m.StepsLeft = c - 1
	j = Fn9651(m, h, 8824727, a+16)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if d < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+44))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	e = o - 16
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+39)))
	if p == 1 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn21615(m, e, d)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a))) = 139586437119
	m.StepsLeft = c - 1
	Fn9621(m, 2, 8818592, a)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = c - 1
	Fn21652(m, e, d)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3998(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, d, au, x, av, y, e, aw, ax, z, ay, A, B, az, C, p int32
	var aA, aB, aC, aD, D, h, aE, q, r, E, aF, F, i, s, G, t int32
	var f, H, I, J, g, j, K, k, c, u, L, N, O, l, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, n, v, w, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, o, aq, ar, as int32
	at = m.G0
	d = at - 16
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != 1 {
		goto f
	}
	e = l0 + 48
	m.StepsLeft = b - 1
	aw = Fn3953(m, e, d+12, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto g
	}
	z = 1
	ay = *(*int32)(unsafe.Add(a, _consts[32]))
	if ay != 0 {
		q = e
		r = z
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A == 10 {
		goto h
	}
	C = e
	p = A
i:
	switch p {
	case 0:
		D = 8631108
		goto d
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	aD = Fn9609(m, p)
	a = m.M
	b = m.StepsLeft
	h = aD
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	q = e
	r = z
c:
	E = 0
	m.StepsLeft = b - 1
	Fn9614(m, 1, r, E, E, q)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if i <= 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = 0
	t = i >> 2
	if t != 0 {
		goto o
	}
	n = s
	v = G
p:
	w = i & 3
	if w != 0 {
		goto q
	}
	ar = v
r:
	as = ar
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto m
f:
	x = 1
	m.StepsLeft = b - 1
	Fn9613(m, x, x)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		y = 0
		q = y
		r = y
		goto c
	}
a:
	m.StepsLeft = b
	return
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	p = az
	goto i
d:
	h = D
	goto b
k:
	D = 8679740
	goto d
j:
	h = 8694138
	goto b
l:
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	h = aC + 16
	goto b
n:
	as = i >> 31
	goto s
o:
	f = s
	H = G
	I = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 1
	j = 1431655765
	K = J - int32(uint32(J)>>(uint(g)%32))&j
	k = 2
	c = 858993459
	u = 4
	L = *(*int32)(unsafe.Add(a, uint32(f+u)))
	N = L - int32(uint32(L)>>(uint(g)%32))&j
	O = int32(uint32(K)>>(uint(k)%32))&c + K&c + N&c + int32(uint32(N)>>(uint(k)%32))&c
	l = 252645135
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(f+P)))
	R = Q - int32(uint32(Q)>>(uint(g)%32))&j
	S = *(*int32)(unsafe.Add(a, uint32(f+12)))
	T = S - int32(uint32(S)>>(uint(g)%32))&j
	U = int32(uint32(R)>>(uint(k)%32))&c + R&c + T&c + int32(uint32(T)>>(uint(k)%32))&c
	V = int32(uint32(O)>>(uint(u)%32))&l + O&l + U&l + int32(uint32(U)>>(uint(u)%32))&l
	W = int32(uint32(V)>>(uint(P)%32)) + V
	X = 16
	Y = H + (int32(uint32(W)>>(uint(X)%32))+W)&255
	Z = I - g
	if Z != 0 {
		f = f + X
		H = Y
		I = Z
		goto t
	}
	n = s + t<<4
	v = Y
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = 1
	ac = aa - int32(uint32(aa)>>(uint(ab)%32))&1431655765
	ad = 858993459
	ae = int32(uint32(ac)>>2)&ad + ac&ad
	af = (int32(uint32(ae)>>4) + ae) & 252645135
	if w == ab {
		o = af
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = ag - int32(uint32(ag)>>1)&1431655765
	ai = 2
	aj = 858993459
	ak = int32(uint32(ah)>>(uint(ai)%32))&aj + ah&aj
	al = af + (int32(uint32(ak)>>4)+ak)&252645135
	if w == ai {
		o = al
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = am - int32(uint32(am)>>1)&1431655765
	ao = 858993459
	ap = int32(uint32(an)>>2)&ao + an&ao
	o = (int32(uint32(ap)>>4)+ap)&252645135 + al
e:
	aq = o + int32(uint32(o)>>8)
	ar = (int32(uint32(aq)>>16)+aq)&255 + v
	goto r
}
func Fn4007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 40
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn4008(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn4008(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	a := m.M
	var bi, bX, bY, b8, bj, aF, bZ, b9, b, aG, W, p, b0, X, ca, bk int32
	var bl, bm, bn, bo, i, Y, aH, Z, k, aa, aI, ab, ac, bp, bq, br int32
	var bs, ad, ae, af, ag, bt, bu, bv, bw, ah, ai, aj, ak, bx, by, bz int32
	var al, q, r, d, s, aJ, t, l, u, aK, v, w, x, y, z, A int32
	var B, C, D, E, am, bA, bB, b1, e, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, bC, b2, an, cb, c, aZ, ao, F, b3 int32
	var ap, cc, bD, bE, bF, bG, bH, j, aq, a0, ar, n, as, a1, at, au int32
	var bI, bJ, bK, bL, av, aw, ax, ay, bM, bN, bO, bP, az, aA, aB, aC int32
	var bQ, bR, bS, aD, G, H, f, I, a2, J, o, K, a3, L, N, O int32
	var P, Q, R, S, T, U, V, aE, bT, bU, b4, g, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bV, b5, bW, b6, b7 int32
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = 3
	bY = bi + l2<<(uint(bX)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bY
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8 + base.B2i32(uint32(bY) < uint32(bi)) + int32(uint32(l2)>>29)
	bj = int32(uint32(bi)>>(uint(bX)%32)) & 63
	aF = 64 - bj
	if uint32(l2) < uint32(aF) {
		bW = 0
		b6 = bj
	} else {
		bZ = l0 + 24
		if aF != 0 {
			base.MemoryCopy(m, bj+bZ, l1, aF)
		} else {
		}
		b9 = m.G0
		b = b9 + -64
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
		X = 0
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if X != 64 {
				ca = *(*int32)(unsafe.Add(a, uint32(bZ+X)))
				*(*int32)(unsafe.Add(a, uint32(X+b))) = ca
				X = X + 4
				continue
			}
			break
			break
		}
		bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
		bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bn = *(*int32)(unsafe.Add(a, uint32(b)))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
		i = 3
		Y = base.I32_rotl(bn+((W^aG)&p^aG+b0), i)
		aH = 7
		Z = base.I32_rotl(aG+bl+(Y&(p^W)^W), aH)
		k = 11
		aa = base.I32_rotl(W+bm+(Z&(Y^p)^p), k)
		aI = 19
		ab = base.I32_rotl(p+bk+(aa&(Y^Z)^Y), aI)
		ac = base.I32_rotl(bo+Y+(ab&(Z^aa)^Z), i)
		bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
		bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
		br = *(*int32)(unsafe.Add(a, uint32(b)+24))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
		ad = base.I32_rotl(Z+bs+(ac&(ab^aa)^aa), aH)
		ae = base.I32_rotl(aa+br+(ad&(ab^ac)^ab), k)
		af = base.I32_rotl(ab+bq+(ae&(ad^ac)^ac), aI)
		ag = base.I32_rotl(ac+bp+(af&(ae^ad)^ad), i)
		bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
		bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
		bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
		ah = base.I32_rotl(ad+bw+(ag&(ae^af)^ae), aH)
		ai = base.I32_rotl(ae+bv+(ah&(af^ag)^af), k)
		aj = base.I32_rotl(af+bu+(ai&(ah^ag)^ag), aI)
		ak = base.I32_rotl(ag+bt+(aj&(ah^ai)^ah), i)
		bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
		by = *(*int32)(unsafe.Add(a, uint32(b)+56))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
		al = base.I32_rotl(ah+bz+(ak&(ai^aj)^ai), aH)
		q = base.I32_rotl(ai+by+(al&(aj^ak)^aj), k)
		r = base.I32_rotl(aj+bx+(q&(ak^al)^ak), aI)
		d = 1518500249
		s = base.I32_rotl(bn+ak+(r&(q|al)|q&al)+d, i)
		aJ = 5
		t = base.I32_rotl(al+bo+(s&(q|r)|q&r)+d, aJ)
		l = 9
		u = base.I32_rotl(q+bp+(t&(s|r)|s&r)+d, l)
		aK = 13
		v = base.I32_rotl(r+bt+(u&(t|s)|t&s)+d, aK)
		w = base.I32_rotl(bl+s+(v&(t|u)|t&u)+d, i)
		x = base.I32_rotl(t+bs+(w&(v|u)|v&u)+d, aJ)
		y = base.I32_rotl(u+bw+(x&(v|w)|v&w)+d, l)
		z = base.I32_rotl(v+bz+(y&(x|w)|x&w)+d, aK)
		A = base.I32_rotl(bm+w+(z&(x|y)|x&y)+d, i)
		B = base.I32_rotl(x+br+(A&(z|y)|z&y)+d, aJ)
		C = base.I32_rotl(y+bv+(B&(z|A)|z&A)+d, l)
		D = base.I32_rotl(z+by+(C&(B|A)|B&A)+d, aK)
		E = base.I32_rotl(bk+A+(D&(B|C)|B&C)+d, i)
		am = base.I32_rotl(B+bq+(E&(D|C)|D&C)+d, aJ)
		bA = base.I32_rotl(C+bu+(am&(D|E)|D&E)+d, l)
		bB = base.I32_rotl(D+bx+(bA&(am|E)|am&E)+d, aK)
		b1 = bB ^ bA
		e = 1859775393
		aL = base.I32_rotl(bn+E+(b1^am)+e, i)
		aM = base.I32_rotl(am+bp+(aL^b1)+e, l)
		aN = base.I32_rotl(bA+bo+(aM^(aL^bB))+e, k)
		aO = 15
		aP = base.I32_rotl(bB+bt+(aM^aL^aN)+e, aO)
		aQ = base.I32_rotl(bm+aL+(aN^aM^aP)+e, i)
		aR = base.I32_rotl(aM+bv+(aN^aP^aQ)+e, l)
		aS = base.I32_rotl(aN+br+(aR^(aP^aQ))+e, k)
		aT = base.I32_rotl(aP+by+(aR^aQ^aS)+e, aO)
		aU = base.I32_rotl(bl+aQ+(aS^aR^aT)+e, i)
		aV = base.I32_rotl(aR+bw+(aS^aT^aU)+e, l)
		aW = base.I32_rotl(aS+bs+(aV^(aT^aU))+e, k)
		aX = base.I32_rotl(aT+bz+(aV^aU^aW)+e, aO)
		aY = base.I32_rotl(bk+aU+(aW^aV^aX)+e, i)
		*(*int32)(unsafe.Add(a, uint32(l0))) = b0 + aY
		bC = base.I32_rotl(aV+bu+(aW^aX^aY)+e, l)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC + aG
		b2 = base.I32_rotl(aW+bq+(aX^aY^bC)+e, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + b2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(aX+bx+(bC^aY^b2)+e, aO) + p
		an = aF
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if uint32(l2) <= uint32(an+63) {
				break
			}
			cb = m.G0
			c = cb + -64
			aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
			ap = 0
			for {
				h--
				if h < 0 {
					h = base.StepsOut(m, h)
				}
				if ap != 64 {
					cc = *(*int32)(unsafe.Add(a, uint32(l1+an+ap)))
					*(*int32)(unsafe.Add(a, uint32(ap+c))) = cc
					ap = ap + 4
					continue
				}
				break
				break
			}
			bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
			bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
			bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
			bG = *(*int32)(unsafe.Add(a, uint32(c)))
			bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
			j = 3
			aq = base.I32_rotl(bG+((ao^aZ)&F^aZ+b3), j)
			a0 = 7
			ar = base.I32_rotl(aZ+bE+(aq&(F^ao)^ao), a0)
			n = 11
			as = base.I32_rotl(ao+bF+(ar&(aq^F)^F), n)
			a1 = 19
			at = base.I32_rotl(F+bD+(as&(aq^ar)^aq), a1)
			au = base.I32_rotl(bH+aq+(at&(ar^as)^ar), j)
			bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
			bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
			bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
			bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
			av = base.I32_rotl(ar+bL+(au&(at^as)^as), a0)
			aw = base.I32_rotl(as+bK+(av&(at^au)^at), n)
			ax = base.I32_rotl(at+bJ+(aw&(av^au)^au), a1)
			ay = base.I32_rotl(au+bI+(ax&(aw^av)^av), j)
			bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
			bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
			bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
			bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
			az = base.I32_rotl(av+bP+(ay&(aw^ax)^aw), a0)
			aA = base.I32_rotl(aw+bO+(az&(ax^ay)^ax), n)
			aB = base.I32_rotl(ax+bN+(aA&(az^ay)^ay), a1)
			aC = base.I32_rotl(ay+bM+(aB&(az^aA)^az), j)
			bQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
			bR = *(*int32)(unsafe.Add(a, uint32(c)+56))
			bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
			aD = base.I32_rotl(az+bS+(aC&(aA^aB)^aA), a0)
			G = base.I32_rotl(aA+bR+(aD&(aB^aC)^aB), n)
			H = base.I32_rotl(aB+bQ+(G&(aC^aD)^aC), a1)
			f = 1518500249
			I = base.I32_rotl(bG+aC+(H&(G|aD)|G&aD)+f, j)
			a2 = 5
			J = base.I32_rotl(aD+bH+(I&(G|H)|G&H)+f, a2)
			o = 9
			K = base.I32_rotl(G+bI+(J&(I|H)|I&H)+f, o)
			a3 = 13
			L = base.I32_rotl(H+bM+(K&(J|I)|J&I)+f, a3)
			N = base.I32_rotl(bE+I+(L&(J|K)|J&K)+f, j)
			O = base.I32_rotl(J+bL+(N&(L|K)|L&K)+f, a2)
			P = base.I32_rotl(K+bP+(O&(L|N)|L&N)+f, o)
			Q = base.I32_rotl(L+bS+(P&(O|N)|O&N)+f, a3)
			R = base.I32_rotl(bF+N+(Q&(O|P)|O&P)+f, j)
			S = base.I32_rotl(O+bK+(R&(Q|P)|Q&P)+f, a2)
			T = base.I32_rotl(P+bO+(S&(Q|R)|Q&R)+f, o)
			U = base.I32_rotl(Q+bR+(T&(S|R)|S&R)+f, a3)
			V = base.I32_rotl(bD+R+(U&(S|T)|S&T)+f, j)
			aE = base.I32_rotl(S+bJ+(V&(U|T)|U&T)+f, a2)
			bT = base.I32_rotl(T+bN+(aE&(U|V)|U&V)+f, o)
			bU = base.I32_rotl(U+bQ+(bT&(aE|V)|aE&V)+f, a3)
			b4 = bU ^ bT
			g = 1859775393
			a4 = base.I32_rotl(bG+V+(b4^aE)+g, j)
			a5 = base.I32_rotl(aE+bI+(a4^b4)+g, o)
			a6 = base.I32_rotl(bT+bH+(a5^(a4^bU))+g, n)
			a7 = 15
			a8 = base.I32_rotl(bU+bM+(a5^a4^a6)+g, a7)
			a9 = base.I32_rotl(bF+a4+(a6^a5^a8)+g, j)
			ba = base.I32_rotl(a5+bO+(a6^a8^a9)+g, o)
			bb = base.I32_rotl(a6+bK+(ba^(a8^a9))+g, n)
			bc = base.I32_rotl(a8+bR+(ba^a9^bb)+g, a7)
			bd = base.I32_rotl(bE+a9+(bb^ba^bc)+g, j)
			be = base.I32_rotl(ba+bP+(bb^bc^bd)+g, o)
			bf = base.I32_rotl(bb+bL+(be^(bc^bd))+g, n)
			bg = base.I32_rotl(bc+bS+(be^bd^bf)+g, a7)
			bh = base.I32_rotl(bD+bd+(bf^be^bg)+g, j)
			*(*int32)(unsafe.Add(a, uint32(l0))) = b3 + bh
			bV = base.I32_rotl(be+bN+(bf^bg^bh)+g, o)
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bV + aZ
			b5 = base.I32_rotl(bf+bJ+(bg^bh^bV)+g, n)
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao + b5
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(bg+bQ+(bV^bh^b5)+g, a7) + F
			an = an - -64
			continue
			break
		}
		bW = an
		b6 = 0
	}
	b7 = l2 - bW
	if b7 != 0 {
		base.MemoryCopy(m, l0+b6+24, l1+bW, b7)
	} else {
	}
	m.StepsLeft = h
	return
}
func Fn4049(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 24
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn4050(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn4050(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+24, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 28
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn4055(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn4055(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 40
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn4059(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn4059(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 48
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn4063(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn4063(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+48, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4123(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, o, f, g, h, p int32
	var i, j, k, l, n int64
	if l1 != 0 {
		goto b
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn11433(m, l1, 8801983, 4)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d == 10 {
		goto c
	}
	f = c
	g = d
d:
	if g == 4 {
		goto e
	}
	h = 0
	m.StepsLeft = b - 1
	Fn9113(m, h, 8192, 8996381, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	f = e + 8
	g = o
	goto d
e:
	i = int64(*(*int32)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto a
f:
	m.StepsLeft = b
	return
}
func Fn4144(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, u, d, f, k, l, n, N, v, w, o, x, y, g, e int32
	var z, A, p, B, C, h, D, E, O, q, F, P, r, s, i, j int32
	var G, H, t int32
	var Q, I, J, R, S, T, K int64
	L = m.G0
	c = L + -64
	m.G0 = c
	u = 64
	base.MemoryCopy(m, l0, l1, u)
	d = *(*int32)(unsafe.Add(b, uint32(l1)+512))
	if uint32(u) <= uint32(d) {
		f = *(*int32)(unsafe.Add(b, uint32(l1)+520))
		*(*int32)(unsafe.Add(b, uint32(c))) = f
		k = *(*int32)(unsafe.Add(b, uint32(l1)+536))
		l = l1 + 256
		n = int32(uint32(d-1) >> 6)
		N = *(*int32)(unsafe.Add(b, uint32(l1)+540))
		v = l2 + f<<3
		w = k - f
		if uint32(n) < uint32(w) {
			C = l
			h = n
			D = v
			E = f
		} else {
			o = l
			x = n
			y = v
			g = w
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				m.StepsLeft = a - 1
				Fn4155(m, l0, o, y, g)
				b = m.M
				a = m.StepsLeft
				e = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if e != 64 {
						z = l0 + e
						Q = *(*int64)(unsafe.Add(b, uint32(l2+N+e)))
						I = *(*int64)(unsafe.Add(b, uint32(z)))
						*(*int64)(unsafe.Add(b, uint32(z))) = (Q ^ int64(uint64(I)>>47) ^ I) * 2654435761
						e = e + 8
						continue
					}
					break
					break
				}
				A = o + g<<6
				p = x - g
				if uint32(k) <= uint32(p) {
					o = A
					x = p
					y = l2
					g = k
					continue
				}
				break
				break
			}
			B = 0
			*(*int32)(unsafe.Add(b, uint32(c))) = B
			C = A
			h = p
			D = l2
			E = B
		}
		if h != 0 {
			m.StepsLeft = a - 1
			Fn4155(m, l0, C, D, h)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(c))) = h + E
		} else {
		}
		O = *(*int32)(unsafe.Add(b, uint32(l1)+512))
		F = l + O + -64
	} else {
		q = 64 - d
		if q != 0 {
			base.MemoryCopy(m, c, l1+d+448, q)
		} else {
		}
		if d != 0 {
			base.MemoryCopy(m, q+c, l1+256, d)
		} else {
		}
		F = c
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+540))
	r = F
	s = l2 + P - 7
	i = l0
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if j != 8 {
			G = 1
			H = l0 + (j^G)<<3
			J = *(*int64)(unsafe.Add(b, uint32(r)))
			R = *(*int64)(unsafe.Add(b, uint32(H)))
			*(*int64)(unsafe.Add(b, uint32(H))) = J + R
			S = *(*int64)(unsafe.Add(b, uint32(i)))
			T = *(*int64)(unsafe.Add(b, uint32(s)))
			K = J ^ T
			*(*int64)(unsafe.Add(b, uint32(i))) = S + K&4294967295*int64(uint64(K)>>32)
			t = 8
			r = r + t
			s = s + t
			i = i + t
			j = j + G
			continue
		}
		break
		break
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return
}
func Fn4217(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, f, d, e, p, g, q, r, s int32
	var t int32
	_ = s
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	l = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	o = *(*int32)(unsafe.Add(a, uint32(k-16)))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	d = Fn26286(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if d != 0 {
		goto c
	}
d:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn11476(m, r, 8575067, 4, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, g, f, d)
	goto d
}
func Fn4256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, i, c, j, k, g, l, e, n, o, r, s, t, u, v int32
	var w, x, y, z, h, A, B, C, p, D, f int32
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c != 0 {
		goto g
	}
	if l5 != 0 {
		goto h
	}
c:
	p = 2
	if l4 == 0 {
		f = p
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	f = p
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	e = g
d:
	if e == 0 {
		goto j
	}
	o = e
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	s = *(*int32)(unsafe.Add(a, _consts[34]))
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	w = Fn4257(m, i, l0, l3, t, u, d+12, v&1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9339(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = 0
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	e = k
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto l
	}
	o = n
	goto k
e:
	m.StepsLeft = b - 1
	Fn9339(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return 0
h:
	h = 0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	B = Fn4257(m, i, l0, l3, h, h, d+12, A&1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		f = h
		goto a
	}
	goto c
	goto c
}
func Fn4305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, e, q, d, r, s, f, t, g, c, h, i, u, j, v int32
	var w, x, k, l, n int32
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if o != 6 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn4302(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l0 != d {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12036(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	t = m.G0
	g = 16
	c = t - g
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	j = Fn4262(m, i+g, int32(uint32(u)>>(uint(h)%32)), c+12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	k = l1
	l = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
	m.G0 = c + 16
	n = k
f:
	m.StepsLeft = a
	return n
b:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
	if p == 0 {
		n = l0
		goto f
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = q + 1
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return d
d:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4300(m, w, 8954696)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = f
	l = h
	goto e
}
func Fn4388(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, f, o, p, q, g, r, e, h, s int32
	var t, u, v, w int32
	d = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn4266(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 31
	if l == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	o = Fn9652(m, k, f, 8827933, c)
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
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4266(m, g-32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g-24)))
	if e == 0 {
		goto e
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+31)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+52))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, e, t)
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
	f = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12111(m, h, 8549356, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4396(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, j, k, l, n, f, o, p, q, d, r, s, g, t int32
	var h int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4266(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	o = Fn9652(m, k, f, 8882378, c)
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
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4266(m, d-32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if s == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if h == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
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
	g = 0
	m.StepsLeft = b - 1
	Fn12111(m, g, 8549356, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, y, z, A, t, c, B, C, D, g, u, h, i, j, d, v int32
	var k, l, E, F, n, w, o, p, q, e, x, r, s, G, H, I int32
	var J int32
	f = l0 + 4
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	if y <= 0 {
		goto d
	}
	c = -1
e:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[36])) = B
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 < C {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[37])))
	if base.B2i32(g == 0)|base.B2i32(g != u) != 0 {
		k = g
		l = u
		goto b
	}
	h = l4 + 1
	i = 8565126
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if d == 0 {
		k = d
		l = j
		goto b
	}
	v = 1
	if d == j {
		h = h + v
		i = i + v
		goto g
	}
	k = d
	l = j
b:
	if k-l == 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	w = int32(*(*uint8)(unsafe.Add(b, _consts[38])))
	if base.B2i32(n == 0)|base.B2i32(n != w) != 0 {
		r = n
		s = w
		goto c
	}
	o = l4 + 1
	p = 8410655
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if e == 0 {
		r = e
		s = q
		goto c
	}
	x = 1
	if e == q {
		o = o + x
		p = p + x
		goto i
	}
	r = e
	s = q
c:
	if r-s == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	I = Fn26286(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9663(m, l1, l4, I, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	if 24 <= uint32(l3) {
		goto k
	}
	m.StepsLeft = a - 1
	z = Fn23454(m, l2, l3, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = z
l:
	c = t
	goto e
k:
	*(*int32)(unsafe.Add(b, uint32(f))) = 1
	t = -1
	goto l
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4274(m, l0, 8565428)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	E = Fn26286(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9663(m, l1, l4, E, c-1900)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	G = Fn26286(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9663(m, l1, l4, G, c-1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn4485(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, j, k, l, n, f, o, p, q, g, r, d, h, s int32
	var t, u, v, w int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4266(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	o = Fn9652(m, k, f, 8882378, c)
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
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4266(m, g-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+32))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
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
	Fn12111(m, h, 8709757, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4488(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, j, k, l, n, f, o, p, q, g, r, d, h, s int32
	var t, u, v, w int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4266(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	o = Fn9652(m, k, f, 8882378, c)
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
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4266(m, g-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+52))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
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
	Fn12111(m, h, 8709757, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4536(m *base.Module, l0 int32, l1 int32) {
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
	Fn4266(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 31
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn9652(m, k, e, 8827933, c)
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
	Fn4266(m, f-16)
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
	Fn12111(m, h, 8565796, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4595(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, g, r, s, h int32
	var t, u, v, w int32
	d = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	m.StepsLeft = b - 1
	Fn4266(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn9652(m, k, e, 8519890, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	g = f - 32
	m.StepsLeft = b - 1
	Fn4266(m, g)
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
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn4596(m, g, u, v, l1)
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
	e = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12111(m, h, 8549496, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4648(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, d, g, r, e, h, s, t, u, v, w, i int32
	var x, j, f, y, z, A, B, k, l, C, D int32
	_ = C
	n = m.G0
	c = n + -64
	m.G0 = c
	m.StepsLeft = a - 1
	Fn4266(m, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = d - 40
	m.StepsLeft = a - 1
	Fn4266(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d-32)))
	if e == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+96))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn23015(m, c, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = d - 36
	m.StepsLeft = a - 1
	f = Fn4390(m, i, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if B&64 != 0 {
		goto f
	}
	k = 262
g:
	l = k
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
	m.StepsLeft = a - 1
	C = Fn23021(m, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9612(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	h = 0
	m.StepsLeft = a - 1
	Fn12111(m, h, 8539494, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn4273(m, g, z, 8662954)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 2
	goto h
f:
	k = 6
	goto g
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, r, i, s, j, t, u, c, v, d, k, e, w, f int32
	var x, y, l, z, n, o, p, A int32
	_, _ = t, x
	if l1&128 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = q << 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto c
	}
	j = g
d:
	m.StepsLeft = b - 1
	t = Fn11965(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
e:
	c = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= c {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = k + 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(w) {
		n = d
		o = e
		p = k
		goto h
	}
	f = e
i:
	m.StepsLeft = b - 1
	x = Fn11965(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = l
	o = f
	p = z
h:
	*(*int32)(unsafe.Add(a, uint32(n+p)+16)) = 538976288
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	c = c + 1
	goto f
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = r + g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(s) {
		goto e
	}
	j = i
	goto d
b:
	m.StepsLeft = b
	return
g:
	f = 4
	goto i
}
func Fn4858(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, g, n, f, o, p, d, e, q, h, r, i int32
	var j, k int64
	l = m.G0
	c = l - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) <= 11 {
		goto c
	}
	f = 8542829
d:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+16))) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	o = Fn12088(m, 0, 8420810, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	i = o
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[42])))
	f = n
	goto d
a:
	m.StepsLeft = b - 1
	d = Fn26286(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto f
	}
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(r)
	i = e
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, h, f, d)
	goto g
}
func Fn5245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, k, l, d, e, r, c, g, h, n, o, p, q, s, i, j int32
	var t, u, f int32
	a = l3
	if uint32(a) <= 127 {
		goto d
	}
	if 194727 < uint32(a) {
		c = 65535
		goto a
	}
	if uint32(a) <= 65517 {
		goto e
	}
	if uint32(a) < 131210 {
		c = 65535
		goto a
	}
	if uint32(a) < 172369 {
		goto f
	}
	if uint32(a) < 194708 {
		c = 65535
		goto a
	}
	if a == 194727 {
		c = 65535
		goto a
	}
	d = 58263424
	e = -389416
b:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(e+(d+a<<1)))))
	c = r
a:
	g = c & 65535
	if g == 65535 {
		f = 255
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) < uint32(h+2) {
		f = 254
		goto c
	}
	n = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = h + n
	o = 65535
	p = 157
	q = base.I32_div_u_s(g&o, p)
	s = q - 127
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(s)
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i + n
	j = g - q*p
	if uint32(j&o) <= 62 {
		goto g
	}
	u = j + 98
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(u)
h:
	f = 2
c:
	return base.I32_extend8_s(f)
d:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + l
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(a)
	f = l
	goto c
e:
	if uint32(a-167) < 939 {
		goto i
	}
	if uint32(a) < 8211 {
		c = 65535
		goto a
	}
	if uint32(a) < 40882 {
		goto j
	}
	if uint32(a) <= 64011 {
		c = 65535
		goto a
	}
	d = 58178080
	e = -128024
	goto b
i:
	d = 58110848
	e = -334
	goto b
j:
	d = 58112736
	e = -16422
	goto b
f:
	d = 58181104
	e = -262420
	goto b
g:
	t = j | 64
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(t)
	goto h
}
func Fn5324(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, o, p, b, g, h, i, q, r, s, t, j, u, v, w int32
	var x, y, k, z, l, n, d int32
	_ = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if f != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	i = h + g
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, b, h, i)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if uint32(r) < uint32(i) {
		goto e
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if j != 0 {
		d = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryFill(m, u, int32(0), int32(48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, b, w, x)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k|l != 0 {
		d = l
		goto b
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	d = n
b:
	m.StepsLeft = c
	return d
c:
	m.StepsLeft = c - 1
	o = m.T0[f].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto d
	}
a:
	m.StepsLeft = c
	return 0
}
func Fn5325(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, g, l, d, n, o, p, h, q, e, r, s, t, u, v int32
	var w, i, x, j, f int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	i = Fn4887(m, w)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i != 0 {
		goto i
	}
	j = 2
j:
	f = j
b:
	m.StepsLeft = c
	return f
c:
	m.StepsLeft = c - 1
	g = Fn5059(m)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	m.StepsLeft = c - 1
	d = Fn5060(m, g, 256)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		f = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o | 1
	goto d
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	h = Fn5059(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	m.StepsLeft = c - 1
	e = Fn5060(m, h, 256)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if e != 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s | 2
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v | 4
	goto h
i:
	j = 0
	goto j
}
func Fn5568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, h, q, r, s, t, i, j, d, e, u, k, l, f int32
	var n, v, w, x, y, g int32
	o = m.G0
	c = o - 528
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	h = p & 7
	if h != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 4 < uint32(s-21) {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if t&2 == 0 {
		goto a
	}
	i = l0 + 16
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = i
	e = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(i+j) {
		goto e
	}
	g = e
b:
	m.G0 = c + 528
	m.StepsLeft = a
	return g
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = base.I32_div_u_s(q, h)
	g = r
	goto b
a:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 16
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	l = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	f = l
	n = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		g = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+12, c+8, c+16, 128, c+4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = w + f
	n = y
	goto f
e:
	u = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	d = d + 1
	e = e - base.B2i32(u < -64)
	goto d
g:
	m.StepsLeft = a
	return 0
}
func Fn5617(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, s, g, t, c, u, v, h, i, w, j, k, l, n, x int32
	var o, p, y, z, A, q, d, r, B int32
	e = 0
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto d
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9631(m, c, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto c
	}
	j = c
	k = 9
	l = h
	n = 4
f:
	m.StepsLeft = a - 1
	Fn9614(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	p = Fn5565(m, o, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn11437(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = z
	q = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if q == 0 {
		goto b
	}
	d = q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	if r == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9681(m, l1, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = d + 4
	goto g
d:
	g = 1
	m.StepsLeft = a - 1
	Fn9613(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	o = v
	goto c
}
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var Q, R, r, s, t, u, v, S, T, w, x, y, U, g, d, b int32
	var z, V, A, B, C, W, D, E, k, F, X, i, l, n, Y, G int32
	var H, Z, h, e, c, I, aa, J, K, L, ab, N, O, o, P, ac int32
	var j, p, q, ad int32
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch Q - 1 {
	case 0:
		goto k
	case 1:
		goto e
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(R) < 2 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r + 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	u = 8
	v = (t<<(uint(u)%32) | int32(uint32(t)>>(uint(u)%32))) & 65535
	if v == 65534 {
		goto l
	}
	if v != 65279 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S - 2
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
k:
	x = l2 + l3<<2 - 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = y + U&-2
	d = y
	b = l2
a:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(x) <= uint32(b))|base.B2i32(uint32(g) <= uint32(d)) == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != g {
		i = d
		l = k
		n = b
		goto g
	}
	F = 0
	if base.B2i32(k&1 == F)|base.B2i32(uint32(x) <= uint32(b)) == F {
		goto n
	}
	i = g
	l = k
	n = b
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y - i + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = f
	return (n - l2) >> 2
e:
	G = l2 + l3<<2 - 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = H + Z&-2
	e = H
	c = l2
b:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(G) <= uint32(c))|base.B2i32(uint32(h) <= uint32(e)) == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != h {
		j = e
		p = o
		q = c
		goto h
	}
	P = 0
	if base.B2i32(o&1 == P)|base.B2i32(uint32(G) <= uint32(c)) == P {
		goto p
	}
	j = h
	p = o
	q = c
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad - j + p
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = f
	return (q - l2) >> 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = T - w
	*(*int32)(unsafe.Add(a, uint32(l4))) = w
	goto e
i:
	d = z
	b = b + 4
	goto a
m:
	z = d + 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = V | A<<8
	switch A&252 - 216 {
	case 0:
		goto q
	default:
	case 4:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = C
	b = b + 8
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = B<<10&1047552 | E&1023 + 65536
	d = C
	b = b + 4
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto i
q:
	if uint32(g) <= uint32(z) {
		goto c
	}
	C = d + 4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	E = W | D<<8
	switch D&252 - 216 {
	case 0:
		goto c
	default:
		goto r
	case 4:
		goto s
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = g + 1
	l = X
	n = b + 4
	goto g
j:
	e = I
	c = c + 4
	goto b
o:
	I = e + 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	K = aa | J<<8
	switch J&252 - 216 {
	case 0:
		goto t
	default:
	case 4:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	e = L
	c = c + 8
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = K<<10&1047552 | O&1023 + 65536
	e = L
	c = c + 4
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto j
t:
	if uint32(h) <= uint32(I) {
		goto d
	}
	L = e + 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	O = ab | N<<8
	switch N&252 - 216 {
	case 0:
		goto d
	default:
		goto u
	case 4:
		goto v
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = h + 1
	p = ac
	q = c + 4
	goto h
}
func Fn5885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var J, K, t, u, v, w, x, L, N, y, z, A, O, B, i, e int32
	var c, j, P, Q, C, k, D, R, g, l, n, S, E, F, T, G int32
	var o, f, d, p, U, H, q, I, V, h, r, s, W int32
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch J - 1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(K) < 2 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = t + 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	w = 8
	x = (v<<(uint(w)%32) | int32(uint32(v)>>(uint(w)%32))) & 65535
	if x == 65534 {
		goto f
	}
	if x != 65279 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L - 2
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
e:
	z = l2 + l3<<2
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = O & -2
	i = A + B
	e = A
	c = l2
	j = B
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(z) <= uint32(c))|base.B2i32(uint32(i) <= uint32(e)) == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		g = e
		l = c
		n = k
		goto c
	}
	D = 0
	if base.B2i32(k&1 == D)|base.B2i32(uint32(z) <= uint32(c)) == D {
		goto i
	}
	g = i
	l = c
	n = k
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S - g + n
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = b
	return (l - l2) >> 2
a:
	E = l2 + l3<<2
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = T & -2
	o = F + G
	f = F
	d = l2
	p = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(E) <= uint32(d))|base.B2i32(uint32(o) <= uint32(f)) == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		h = f
		r = d
		s = q
		goto d
	}
	I = 0
	if base.B2i32(q&1 == I)|base.B2i32(uint32(E) <= uint32(d)) == I {
		goto l
	}
	h = o
	r = d
	s = q
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W - h + s
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return (r - l2) >> 2
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = N - y
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	goto a
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(c))) = P | Q<<8
	C = 2
	e = e + C
	c = c + 4
	j = j - C
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = i + 1
	l = c + 4
	n = R
	goto c
k:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	H = 2
	f = f + H
	d = d + 4
	p = p - H
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o + 1
	r = d + 4
	s = V
	goto d
}
func Fn5958(m *base.Module, l0 int32) {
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
	k = Fn5941(m, b)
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
	Fn11814(m, l0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5960(m, b, 0)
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
func Fn6067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, l, h, n, o, p, i, q, c, d, r, j, k, e, s int32
	var t, u int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g)+144)))
	h = l
c:
	if h <= l1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	i = Fn14089(m, p, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn26286(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto e
	}
f:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(k)
	e = l1 * 12
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e+s))) = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(t+e)+4)) = -1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(u+e)+8)) = k
	m.StepsLeft = b
	return 1
b:
	h = 0
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn6037(m, n, l0, 8823910, 280)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, j, i, c)
	goto f
}
func Fn6453(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, e, o, p, f, q, r, g, s, t, h int32
	var i, u int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if d == 0 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 1 {
		goto e
	}
f:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	g = Fn6452(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto g
	}
	h = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[32]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	m.StepsLeft = b - 1
	Fn12111(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	if o == p {
		goto a
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(i)>>32)) & -3
	goto f
g:
	h = 6
	goto h
}
func Fn6458(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, e, f, o, p, g, q, r, s, h, i, t int32
	var d, u int32
	var v int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(n-16)))
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	r = Fn11437(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	i = h + 4
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	d = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+t<<3) <= uint32(d) {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = v
	m.StepsLeft = a - 1
	Fn6456(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = d + 8
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9612(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	f = *(*int32)(unsafe.Add(b, _consts[32]))
	if f != 0 {
		goto g
	}
c:
	g = 0
	m.StepsLeft = a - 1
	Fn12111(m, g, 8466016, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
g:
	o = *(*int32)(unsafe.Add(b, uint32(f)+16))
	p = *(*int32)(unsafe.Add(b, _consts[44]))
	if o == p {
		goto a
	}
	goto c
	goto c
}
func Fn6488(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, f, d, g, l, n, h, o, e, p, q, r, s int32
	var t, u, v, w int32
	_ = t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn6416(m, v, e, 0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[32]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn12111(m, h, 8466016, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	if l == n {
		goto a
	}
	goto g
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f-12)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	t = Fn10179(m, s, 0, 8700443, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6674(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, h, o, p, q, i, f, d, g, r, e, s int32
	var t int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch n {
	case 0, 3:
		goto a
	default:
	}
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	if c != p {
		goto d
	}
	i = l0
e:
	f = i
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if d == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		f = d
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 1 {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
a:
	h = 0
	m.StepsLeft = b - 1
	Fn12111(m, h, 8780800, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+180))
	i = q
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6698(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, d, o, e, f, p, q, g, r, s, t int32
	var u, v, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn9651(m, j, 8870549, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[46]))
	if n != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, _consts[47]))
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 75572340, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn12111(m, d, 8676256, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = a - 1
	Fn12111(m, f, 8554855, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = a - 1
	Fn9113(m, g, 2, 8615026, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	h = 2
	goto g
}
func Fn6701(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, d, o, e, f, p, q, g, r, s, t int32
	var u, v, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn9651(m, j, 8870549, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[46]))
	if n != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, _consts[47]))
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(e)+32))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 75572340, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn12111(m, d, 8676256, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = a - 1
	Fn12111(m, f, 8554855, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = a - 1
	Fn9113(m, g, 2, 8598042, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
f:
	h = 2
	goto g
}
func Fn6842(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, o, p, g, q, d, h, i, e, r, j, k, s int32
	var t, u, v int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	o = Fn9651(m, n, 8827980, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(g-44)))
	if q == 3 {
		goto b
	}
	d = g - 72
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto d
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn12111(m, e, 8769709, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = e
e:
	m.StepsLeft = b - 1
	k = Fn6824(m, d, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	Fn6832(m, d, k, l1, 2, 0, t, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		j = i
		goto e
	}
	goto c
	goto c
}
func Fn6844(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, o, p, g, d, h, i, e, q, j, k, r, s int32
	var t, u, v int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	o = Fn9651(m, n, 8827980, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = g - 72
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto d
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn12111(m, e, 8769709, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = e
e:
	m.StepsLeft = b - 1
	k = Fn6824(m, d, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g-44)))
	if s == 3 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	Fn6832(m, d, k, l1, 3, 0, t, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		j = i
		goto e
	}
	goto c
	goto c
}
func Fn6928(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, r, d, s, h, i, j, t, f, k int32
	var u, e, v int32
	var w int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	o = Fn9651(m, n, 8389961, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn6924(m, g, q, r, g, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h&65280 == 0 {
		e = d
		goto c
	}
	if h&255 == 10 {
		goto d
	}
	f = d
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	e = f
c:
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if t == 0 {
		e = j
		goto c
	}
	f = j
	goto e
}
func Fn6943(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, b, k, e, l, n, f, g, o, p, h, i, q, r int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	m.StepsLeft = c - 1
	l = Fn9651(m, e, 8921518, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto c
	}
	h = g
d:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn6944(m, l0+16, f-56, q, i, base.B2i32(h == 1))
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(f-4))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = p
	goto d
}
func Fn7022(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, e, j, g, k, l, d, n, o, p, q, f, r, s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c - 4168
	j = *(*int32)(unsafe.Add(a, uint32(c-4144)))
	g = j & 240
	if g != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn7020(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn7023(m, f, e, f, f, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
d:
	if g != 32 {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn7020(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, d, e, i, q, j, r, s, t, f, g, u, k, l int32
	var v, w, x, y, z, n, A, B, C, c, D, E int32
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	m.StepsLeft = b - 1
	o = Fn7088(m, l0, h, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == d {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = 9
	if q&j != j {
		f = d
		goto b
	}
	switch i - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		f = d
	}
b:
	g = f
c:
	if g != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	v = Fn9584(m, k+16, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if x != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	n = Fn7776(m, z, l1, l2, l3, l, v)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	c = n
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	if l4 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return -1
f:
	g = 1
	goto c
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if s != 13 {
		f = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	f = base.B2i32(t == 10)
	goto b
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	g = base.B2i32(r == 10)
	goto c
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if u&4 != 0 {
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn12036(m, l0+56)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	B = Fn7777(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto n
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	goto p
}
func Fn7091(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, k, l, n, e, o, f, p, g, q, r, s int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-4060))))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d-4059))))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(o)
	f = *(*int32)(unsafe.Add(a, uint32(d-4056)))
	if f != -1 {
		goto c
	}
	g = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(g)
	m.StepsLeft = b - 1
	Fn9681(m, l1, c+14)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9681(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9681(m, l1, c+10)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(p)
	g = f
	goto d
}
func Fn7100(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, e, f, o, g, p, d, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn9651(m, k, 8638041, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j-4128)))
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g <= 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn9435(m, e, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&64 != 0 {
		goto f
	}
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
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
	Fn12111(m, f, 8769945, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8996542, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	h = 6
	goto g
}
func Fn7117(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, g, c, d, k, h, l, n, o, f, p, q, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j&3840 == 256 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn7020(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p&64 != 0 {
		i = 6
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
e:
	i = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
c:
	m.StepsLeft = b
	return
b:
	g = e - -64
	m.StepsLeft = b - 1
	c = Fn26286(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(l)
	goto e
a:
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, h, g, c)
	goto g
}
func Fn7157(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, g, h, d, p, q, r, s, t, c, i, u, v, j int32
	var w, x, k, f, y, l, z, A int32
	n = m.G0
	e = n - 16
	m.G0 = e
	m.StepsLeft = a - 1
	Fn11814(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = l0 - 24
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto d
	}
e:
	k = l0 - 20
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)+20))
	l = y - 1
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = l
	if l != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	Fn9526(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 0 < p {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	c = t
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn9526(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = a - 1
	Fn7124(m, d, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12036(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	d = s
	goto f
h:
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn12036(m, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = v - 1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = j
	if j != 0 {
		c = i
		goto c
	}
	m.StepsLeft = a - 1
	Fn9526(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = i
	goto c
}
func Fn7185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, e, n, o, p, q, r, c, s, d, f, t int32
	var g, u, v, w int32
	_ = p
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn7179(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	if l != 0 {
		goto b
	}
	e = j
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(n) <= uint32(e) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = r + e<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
b:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = i
	goto d
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	p = Fn10158(m, o, 8729431, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g == f {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11380(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn12035(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn7224(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn7206(m, f, 0)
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
	Fn9612(m)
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
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	t = Fn10158(m, s, 8572058, 0)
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
func Fn7269(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, g, h, q, r, i, s, t, c, u, j, k, l, v int32
	var e, n, w, d, x int32
	var y int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-88)))
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f-84)))
	i = *(*int32)(unsafe.Add(a, uint32(g+r*40)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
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
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	h = 0
	m.StepsLeft = b - 1
	Fn12111(m, h, 8793081, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&65280 == 0 {
		d = c
		goto b
	}
	if j&255 == 10 {
		goto g
	}
	e = c
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
	d = e
b:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if v == 0 {
		d = l
		goto b
	}
	e = l
	goto h
}
func Fn7379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, g, p, B, C, q, D, E, r, F, h, G, H, s, t int32
	var I, J, i, j, K, u, k, v, d, e, L, w, N, O, x, l int32
	var y, n, o, z, P, Q, R, S, T, U, f int32
	_ = I
	A = m.G0
	c = A - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(g-88)))
	if p == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g-84)))
	m.StepsLeft = b - 1
	r = Fn11793(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if r != 0 {
		f = r
		goto a
	}
	h = p + E*40
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	s = H + 44
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto g
	}
	i = t
h:
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j+(K|i)<<2)))
	if u == -1 {
		goto c
	}
	k = u + j
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == l1 {
		n = k
		goto d
	}
	d = k
	e = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(L != i) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != N {
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn26273(m, e+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = d
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == -1 {
		goto c
	}
	l = x + j
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if y != l1 {
		d = l
		e = y
		goto i
	}
	n = l
d:
	o = n
j:
	if o == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	f = T
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	q = 0
	m.StepsLeft = b - 1
	Fn12111(m, q, 8399492, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = q
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	I = Fn11996(m, l1)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = J
	goto h
c:
	o = 0
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = R
	goto a
}
func Fn7454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, h, p, c, e, q, r, i, s, d, f, j, t, u int32
	var v, w, x, k, y, z, A, l, B int32
	g = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn11869(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = h
	e = h
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn11869(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = i
	f = i
g:
	j = 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	v = Fn8323(m, e+j, t, f+j, u, l2)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return v
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = g
	e = o
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = g
	f = r
	goto g
}
func Fn7666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, o, F, p, f, G, H, q, r, I, s, t, u, v, J int32
	var c, w, x, K, L, g, h, N, y, i, z, d, e, O, A, P int32
	var Q, B, j, C, k, l, D, R, S, T, U, V, W, X int32
	_, _ = K, W
	n = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != n {
		goto g
	}
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto h
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn9631(m, f, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if r != 0 {
		c = r
		goto c
	}
	s = f
	t = 9
	u = q
	v = 4
i:
	m.StepsLeft = b - 1
	Fn9614(m, t, u, 0, v, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto j
	}
	g = x
k:
	h = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h+(N|g)<<2)))
	if y == -1 {
		goto d
	}
	i = y + h
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if z == c {
		k = i
		goto e
	}
	d = i
	e = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(O != g) != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A != P {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn26273(m, e+16, c+16, A)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		k = d
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == -1 {
		goto d
	}
	j = B + h
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if C != c {
		d = j
		e = C
		goto l
	}
	k = j
e:
	l = k
m:
	if l == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(D)+36)))
	if R&1 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	if S != 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	o = 1
	m.StepsLeft = b - 1
	Fn9613(m, o, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		p = 0
		s = p
		t = n
		u = 0
		v = p
		goto i
	}
b:
	m.StepsLeft = b
	return
h:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	c = H
	goto c
j:
	m.StepsLeft = b - 1
	K = Fn11996(m, c)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = L
	goto k
d:
	l = 0
	goto m
n:
	m.StepsLeft = b - 1
	T = Fn11605(m, D, 16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	W = Fn11493(m, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7679(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, H, u, I, d, J, v, w, K, x, e, y, L, N, i int32
	var j, k, l, O, c, n, z, P, Q, o, p, R, A, q, B, f int32
	var g, S, C, T, U, D, r, E, s, F, G int32
	_ = P
	h = 0
	t = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != t {
		goto g
	}
	d = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		e = x
		goto b
	}
	c = 0
i:
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	if n == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto k
	}
	o = z
l:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = *(*int32)(unsafe.Add(a, uint32(p+(R|o)<<2)))
	if A == -1 {
		goto c
	}
	q = A + p
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B == c {
		s = q
		goto d
	}
	f = q
	g = B
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(S != o) != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != T {
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn26273(m, g+16, c+16, C)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		s = f
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D == -1 {
		goto c
	}
	r = D + p
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if E != c {
		f = r
		g = E
		goto m
	}
	s = r
d:
	F = s
n:
	if F != 0 {
		goto o
	}
	G = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9614(m, i, k, 0, l, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	u = 1
	m.StepsLeft = b - 1
	Fn9613(m, u, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		i = t
		j = h
		k = h
		l = h
		goto a
	}
f:
	m.StepsLeft = b
	return
b:
	y = 16
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	N = Fn26286(m, e+y)
	a = m.M
	b = m.StepsLeft
	if L == N {
		c = e
		goto i
	}
	i = 9
	j = d
	k = 1
	l = y
	goto a
h:
	v = 1
	m.StepsLeft = b - 1
	w = Fn9631(m, d, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if w != 0 {
		e = w
		goto b
	}
	i = 9
	j = d
	k = v
	l = 16
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	P = Fn11996(m, c)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = Q
	goto l
c:
	F = 0
	goto n
o:
	G = 3
	goto p
}
func Fn7748(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, B, C, q, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[32]))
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
	Fn9614(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn9405(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn9436(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a - 1
	Fn9408(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn9613(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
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
	u = *(*int32)(unsafe.Add(b, _consts[55]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[56]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9620(m, 1, 8748734, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 3
	goto l
}
func Fn7929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, o, p, q, r, i, s, j, g, t, e, k, h, u, f, l int32
	var n, v, w, c int32
	b = 0
	m.StepsLeft = a - 1
	o = Fn9447(m, l0, b, b)
	d = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn9440(m, l0)
	d = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = b
		goto a
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn9440(m, l0)
	d = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i < 0 {
		c = b
		goto a
	}
	if i&128 != 0 {
		goto c
	}
	j = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn9440(m, l0)
	d = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g < 0 {
		c = b
		goto a
	}
	e = g&127 | j<<7
	if 2048 < uint32(e) {
		c = b
		goto a
	}
	if g&128 != 0 {
		j = e
		goto d
	}
	k = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	h = Fn9440(m, l0)
	d = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if h < 0 {
		c = b
		goto a
	}
	f = h&127 | k<<7
	if 2048 < uint32(f) {
		c = b
		goto a
	}
	if h&128 != 0 {
		k = f
		goto e
	}
	l = 0
	if base.B2i32(e == l)|base.B2i32(f == l) != 0 {
		c = b
		goto a
	}
	n = 15
	if l2 != 0 {
		c = n
		goto a
	}
	v = *(*int32)(unsafe.Add(d, uint32(l1)))
	*(*int32)(unsafe.Add(d, uint32(v))) = e
	w = *(*int32)(unsafe.Add(d, uint32(l1)))
	*(*int32)(unsafe.Add(d, uint32(w)+4)) = f
	c = n
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 28
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn8153(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn8153(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8209(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, f, v, c, w, x, g, h, y, i, d, z, A, j, k int32
	var B, l, n, o, p, q, r, C, s, t, D, E int32
	e = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto c
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn9631(m, c, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		l = c
		n = g
		goto e
	}
	i = h
f:
	d = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 6 {
		goto g
	}
	j = 2
	m.StepsLeft = a - 1
	k = Fn9631(m, d, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		s = k
		goto b
	}
	l = d
	n = j
e:
	o = 4
	p = l
	q = n
	r = 9
h:
	m.StepsLeft = a - 1
	Fn9614(m, r, q, 0, o, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	t = 16
	D = *(*int32)(unsafe.Add(b, _consts[57]))
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	E = Fn26279(m, i+t, s+t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	m.StepsLeft = a
	return
c:
	f = 2
	m.StepsLeft = a - 1
	Fn9613(m, f, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		o = 0
		p = e
		q = e
		r = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	i = x
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	s = A
	goto b
i:
	*(*int32)(unsafe.Add(b, _consts[57])) = 75681764
	goto j
}
func Fn8434(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, t, d, u, v, h, i, w, e, x, j, y, k, l int32
	var n, o, p, q, r, z, A, s, B int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9631(m, d, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	k = d
	l = h
	n = 4
f:
	o = 9
	p = k
	q = n
	r = l
g:
	m.StepsLeft = a - 1
	Fn9614(m, o, r, 0, q, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn8433(m, l1, e+16, x, s, 8675000)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	A = *(*int32)(unsafe.Add(b, uint32(j)))
	s = A
	goto c
d:
	g = 1
	m.StepsLeft = a - 1
	Fn9613(m, g, 2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		o = g
		p = c
		q = c
		r = c
		goto g
	}
a:
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f == 1 {
		s = 0
		goto c
	}
	j = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if y == 7 {
		goto h
	}
	k = j
	l = 2
	n = 6
	goto f
e:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	e = v
	goto b
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, e, r, h, f, i, c, d, s, j, t, g, k int32
	var l, u int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p-4)))
	m.StepsLeft = b - 1
	e = Fn8572(m, q, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	k = -1
f:
	if k == -1 {
		goto g
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9612(m)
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
e:
	h = 1
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		g = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		g = h
		goto c
	}
	c = i - f
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	k = 0
	goto f
h:
	base.MemoryCopy(m, j, f, c)
	goto i
g:
	l = 0
	m.StepsLeft = b - 1
	Fn12111(m, l, 8772764, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, g, u, h, v, d, i, j, k, w, l, n, o, p int32
	var x, q, e, y, r, s, z int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto e
	}
	d = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if i == 6 {
		goto f
	}
	j = 1
	if i == j {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn9631(m, d, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	l = 9
	n = d
	o = j
	p = 5
g:
	m.StepsLeft = a - 1
	Fn9614(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	m.StepsLeft = a - 1
	Fn8570(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	s = 1
	goto d
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&64 != 0 {
		goto i
	}
	r = 262
j:
	s = r
	goto d
f:
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q == 0 {
		goto b
	}
	e = q
	goto c
e:
	h = 1
	m.StepsLeft = a - 1
	Fn9613(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = g
		n = f
		o = f
		p = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
i:
	r = 6
	goto j
}
func Fn8644(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	if l0 == 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = 1
	if uint32(g-c) <= uint32(c) {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q != 0 {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		goto o
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4911(m, l0+76, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	A = Fn4908(m, z, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
d:
	m.StepsLeft = b
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4911(m, l0, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4911(m, l0+16, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4911(m, l0+32, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4911(m, l0+40, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4911(m, l0+52, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4911(m, l0+68, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8659(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, f, k, h, l, n, g, c, o, d, e, p, q, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if base.B2i32(j != 7)|base.B2i32(f != 1) == 0 {
		goto d
	}
	if f == 0 {
		goto a
	}
	g = f
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g - 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = c + o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(c) {
		i = d
		goto f
	}
	e = d - 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p != 47 {
		d = e
		goto e
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i - c
a:
	m.StepsLeft = b
	return
c:
	g = 1
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(k) < 3 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 25 < uint32((l&223-65)&255) {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if n != 58 {
		g = 1
		goto b
	}
	goto a
	goto a
}
func Fn8666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, l, n, o, p, q, a, f, r, d, e, g, h, s, t, i int32
	var j, u, v int32
	_ = u
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 2 <= uint32(k-1) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	q = m.G0
	a = q - 4112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = 24
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = a + 4096
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = a
	m.StepsLeft = c - 1
	f = Fn8627(m, l0, o, p, 6166, a)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	i = f
e:
	j = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	if a != j {
		goto f
	}
b:
	m.G0 = a + 4112
	m.StepsLeft = c
	return i
c:
	m.StepsLeft = c - 1
	l = Fn8667(m, l1, l2)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = c
		return l
	}
a:
	m.StepsLeft = c
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	e = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	if uint32(e) < uint32(d) {
		goto g
	}
	h = d
h:
	m.StepsLeft = c - 1
	s = Fn8698(m, e, h-e, l2)
	b = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
	goto e
g:
	g = d - 1
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = g
	h = g
	goto h
f:
	m.StepsLeft = c - 1
	u = Fn5527(m, j)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8684(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, k, l, n, e, o, p, f, q, r, g, s, t, u, v int32
	var w, x, h, y, z, i, A, B, C, D, j int32
	_ = C
	d = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	c = Fn4906(m, d, 88)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
c:
	j = 0
e:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = d
	m.StepsLeft = a - 1
	l = Fn8660(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = 32
	m.StepsLeft = a - 1
	o = Fn8657(m, l0+e, c+e, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	f = 40
	m.StepsLeft = a - 1
	q = Fn8657(m, l0+f, c+f, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = 12
	m.StepsLeft = a - 1
	s = Fn8653(m, l0+g, c+g, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+48)))
	*(*uint16)(unsafe.Add(b, uint32(c)+48)) = uint16(u)
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+50)))
	*(*uint8)(unsafe.Add(b, uint32(c)+50)) = uint8(v)
	m.StepsLeft = a - 1
	w = Fn8658(m, l0, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	h = 68
	m.StepsLeft = a - 1
	y = Fn8657(m, l0+h, c+h, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	i = 76
	m.StepsLeft = a - 1
	A = Fn8657(m, l0+i, c+i, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		j = c
		goto e
	}
b:
	m.StepsLeft = a - 1
	C = Fn8644(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, h, i, j, c, d, s, t, e, k, u, v, l, n, w int32
	var x, y, o, p, z, A, f, B, q int32
	g = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 6 {
		goto c
	}
	c = 9104394
	d = g
d:
	m.StepsLeft = a - 1
	Fn8635(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	e = t - 32
	m.G0 = e
	k = l0 + 68
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn4911(m, k, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = l
	if d != 0 {
		goto e
	}
	n = l
f:
	if n == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = base.B2i32(y == 63)
	m.StepsLeft = a - 1
	p = Fn8643(m, l0, 0, c+o, d-o, 20, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 75654472 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn8636(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = p
b:
	m.G0 = e + 32
	if f != 0 {
		goto h
	}
	q = 0
i:
	m.StepsLeft = a
	return q
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i != 0 {
		goto j
	}
	j = 9104394
k:
	c = j
	d = i
	goto d
j:
	j = h + 16
	goto k
a:
	m.StepsLeft = a
	return 0
e:
	n = c
	goto f
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn4911(m, k, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn8685(m, l2, 8660968)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn8688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, h, i, j, c, d, s, t, e, k, u, v, l, n, w int32
	var x, y, o, p, z, A, f, B, q int32
	g = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 6 {
		goto c
	}
	c = 9104394
	d = g
d:
	m.StepsLeft = a - 1
	Fn8635(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	e = t - 32
	m.G0 = e
	k = l0 + 76
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn4911(m, k, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = l
	if d != 0 {
		goto e
	}
	n = l
f:
	if n == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = base.B2i32(y == 35)
	m.StepsLeft = a - 1
	p = Fn8643(m, l0, 0, c+o, d-o, 21, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 75654472 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn8636(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = p
b:
	m.G0 = e + 32
	if f != 0 {
		goto h
	}
	q = 0
i:
	m.StepsLeft = a
	return q
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i != 0 {
		goto j
	}
	j = 9104394
k:
	c = j
	d = i
	goto d
j:
	j = h + 16
	goto k
a:
	m.StepsLeft = a
	return 0
e:
	n = c
	goto f
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn4911(m, k, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn8685(m, l2, 8448327)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn8700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, f, d, k, g, l, n, o, p, e, q, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 1 {
		goto c
	}
	m.StepsLeft = c - 1
	d = Fn9577(m, b, 1, 24)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if b != 0 {
		goto e
	}
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(l)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		goto g
	}
	h = 262
h:
	i = h
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	m.StepsLeft = c
	return 0
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[63])))
	e = p
	goto a
j:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	e = n
	goto a
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j != 0 {
		goto j
	}
	i = 1
	goto i
d:
	m.StepsLeft = c
	return 0
e:
	base.MemoryCopy(m, g, f, b)
	goto f
g:
	h = 6
	goto h
}
func Fn8726(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0 {
	case 0:
		g = 48
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	default:
	}
	if l1 == 1 {
		goto p
	}
	f = 102
q:
	g = f
a:
	return g
o:
	if l1 == 1 {
		goto r
	}
	e = 101
s:
	return e
n:
	if l1 == 1 {
		goto t
	}
	d = 100
u:
	return d
m:
	if l1 == 1 {
		goto v
	}
	c = 99
w:
	return c
l:
	if l1 == 1 {
		goto x
	}
	b = 98
y:
	return b
k:
	if l1 == 1 {
		goto z
	}
	a = 97
A:
	return a
j:
	return 57
i:
	return 56
h:
	return 55
g:
	return 54
f:
	return 53
e:
	return 52
d:
	return 51
c:
	return 50
b:
	return 49
z:
	a = 65
	goto A
x:
	b = 66
	goto y
v:
	c = 67
	goto w
t:
	d = 68
	goto u
r:
	e = 69
	goto s
p:
	f = 70
	goto q
}
func Fn8763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, o, i, j, c, p, q, r, s, k, l, t, e, n int32
	var u, v, d int32
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f != 63 {
		goto d
	}
	i = l1 + 1
	j = 0
	m.StepsLeft = a - 1
	c = Fn8776(m, l0, i, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		d = j
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+56)) = i
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(r)+60)) = c
	if uint32(l2) <= uint32(c) {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if s != 35 {
		goto e
	}
	k = c + 1
	m.StepsLeft = a - 1
	l = Fn8776(m, l0, k, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l == 0 {
		d = j
		goto b
	}
	e = l
	n = k
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(u)+64)) = n
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(v)+68)) = e
	d = e
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return l2
d:
	if f != 35 {
		d = l1
		goto b
	}
	g = l1 + 1
	m.StepsLeft = a - 1
	h = Fn8776(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		e = h
		n = g
		goto f
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
}
func Fn8848(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, g, n, f, d, e, o, h, p int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn9651(m, j, 8638041, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) <= 101 {
		goto c
	}
	f = 8579897
d:
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn26286(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(p)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[64])))
	f = n
	goto d
e:
	base.MemoryCopy(m, h, f, d)
	goto f
}
func Fn8927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, c, h, f, i, j, k, d, l int32
	e = 0
	g = m.G0
	c = g - 336
	m.G0 = c
	h = 75655276
	base.MemoryCopy(m, h, int32(24074648), int32(104))
	*(*int32)(unsafe.Add(a, _consts[65])) = 6327
	*(*int32)(unsafe.Add(a, _consts[66])) = 8
	*(*int32)(unsafe.Add(a, _consts[67])) = e
	f = c + 4
	base.MemoryFill(m, f, e, int32(332))
	i = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, 8550896, 9, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 23976000
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	d = Fn9707(m, f, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[69])) = d
		*(*int32)(unsafe.Add(a, uint32(d)+252)) = 6328
		*(*int32)(unsafe.Add(a, uint32(d)+240)) = 75655276
		m.G0 = c + 336
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn8930(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, o, e, p, q, r, s, d, f, t, g, h, i int32
	var j int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if n == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = c - 1
	p = Fn9652(m, l, e, 8827933, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if d == 0 {
		goto e
	}
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	i = base.B2i32(d == g) | base.B2i32(uint32(h) < uint32(g))
	if i != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
f:
	if i != 0 {
		goto g
	}
	j = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	e = l0 + 16
	goto d
a:
	m.StepsLeft = c
	return
e:
	f = 0
	m.StepsLeft = c - 1
	Fn12111(m, f, 8465396, f)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	j = 2
	goto h
}
func Fn8984(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, c, l, f, n, o, p, q, d, r, g, s, t int32
	var u int32
	var h int64
	i = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if i != 1 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto c
	}
	e = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11380(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn9650(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11380(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn11808(m, c)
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
	Fn11808(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8985(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, c, l, f, n, o, p, q, d, r, g, s, t int32
	var u int32
	var h int64
	i = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if i != 1 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto c
	}
	e = l0 + 36
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11380(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn9650(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11380(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn11808(m, c)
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
	Fn11808(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9041(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, d, e, n, f, o, p, q, g int32
	var r int64
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	j = Fn9651(m, i, 8627696, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn12115(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	r = Fn13509(m, e, f+16, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = base.I32_wrap_i64(r)
	if 0 <= g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto a
}
func Fn9115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, h, c, f, d, l, e, n, i, o, p, q, r, j int32
	_ = q
	g = 0
	k = m.G0
	h = 16
	c = k - h
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	m.StepsLeft = b - 1
	d = Fn9468(m, f+h, 8825886, l1|65536, c+12, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 6500
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6501
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6502
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	p = o | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(p)
	m.StepsLeft = b - 1
	q = Fn9437(m, d, i, e, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = g
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
b:
	j = -1
	goto c
}
func Fn9135(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, F, c, f, G, H, Y, Z, k, I, aa, ab, l, J, ac, ad int32
	var K, L, ae, af, N, ag, O, P, d, Q, e, n, R, o, p, q int32
	var g, S, r, s, t, T, u, v, w, h, U, x, y, z, V, A int32
	var B, C, i, W, D, E, j, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq int32
	_, _, _, _, _ = ah, aj, al, an, ap
	if l1 == 1 {
		goto h
	}
i:
	F = 20
j:
	c = *(*int32)(unsafe.Add(b, uint32(F+l0)))
	f = 1
	if c == 0 {
		d = f
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if G == 2 {
		goto k
	}
	k = G
l:
	if k == 3 {
		goto m
	}
	l = k
n:
	if l == 4 {
		goto o
	}
	K = l
p:
	if K != 6 {
		goto c
	}
	L = 6
	m.StepsLeft = a - 1
	ae = Fn11893(m, c+16, L, 8535469, L)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if af != 6 {
		goto c
	}
	N = 6
	m.StepsLeft = a - 1
	ag = Fn11893(m, c+16, N, 8426306, N)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		d = f
		goto a
	}
c:
	m.StepsLeft = a - 1
	O = Fn26260(m, c+16)
	b = m.M
	a = m.StepsLeft
	if 2 < uint32(O&255) {
		goto r
	}
	P = O
s:
	d = P
a:
	Q = 1
	e = *(*int32)(unsafe.Add(b, _consts[71]))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	R = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	if base.B2i32(n == 0)|base.B2i32(n != R) != 0 {
		r = n
		s = R
		goto d
	}
	o = e + 1
	p = 8644679
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if g == 0 {
		r = g
		s = q
		goto d
	}
	S = 1
	if g == q {
		o = o + S
		p = p + S
		goto t
	}
	r = g
	s = q
d:
	if r-s == 0 {
		j = Q
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	T = int32(*(*uint8)(unsafe.Add(b, _consts[73])))
	if base.B2i32(t == 0)|base.B2i32(t != T) != 0 {
		x = t
		y = T
		goto f
	}
	u = e + 1
	v = 8645415
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if h == 0 {
		x = h
		y = w
		goto f
	}
	U = 1
	if h == w {
		u = u + U
		v = v + U
		goto u
	}
	x = h
	y = w
f:
	if x-y == 0 {
		j = Q
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	V = int32(*(*uint8)(unsafe.Add(b, _consts[74])))
	if base.B2i32(z == 0)|base.B2i32(z != V) != 0 {
		D = z
		E = V
		goto g
	}
	A = e + 1
	B = 8669721
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if i == 0 {
		D = i
		E = C
		goto g
	}
	W = 1
	if i == C {
		A = A + W
		B = B + W
		goto v
	}
	D = i
	E = C
g:
	j = base.B2i32(D-E == 0)
e:
	switch d&255 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	m.StepsLeft = a - 1
	ap = Fn9168(m, 8672902, 3)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = a
	return
h:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if X != 0 {
		F = 24
		goto j
	}
	goto i
k:
	H = 2
	m.StepsLeft = a - 1
	Y = Fn11893(m, c+16, H, 8605789, H)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		d = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = Z
	goto l
m:
	I = 3
	m.StepsLeft = a - 1
	aa = Fn11893(m, c+16, I, 8505090, I)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		d = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = ab
	goto n
o:
	J = 4
	m.StepsLeft = a - 1
	ac = Fn11893(m, c+16, J, 8679740, J)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		d = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+12))
	K = ad
	goto p
q:
	d = 2
	goto a
r:
	P = 1
	goto s
w:
	if j != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	an = Fn9168(m, 8618061, 2)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.StepsLeft = a
	return
x:
	if j != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aj = Fn9168(m, 8618061, 2)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	m.StepsLeft = a
	return
z:
	m.StepsLeft = a - 1
	ah = Fn9168(m, 8871887, 6)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
y:
	m.StepsLeft = a - 1
	al = Fn9168(m, 8847262, 6)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, g, z, h, A, q, B, c, d, j, C, D, e, r, s, f int32
	var k, i, t, u, E, v, w, l, x, n, o, F, p int32
	y = m.G0
	g = y - 16
	m.G0 = g
	if l1 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn11623(m, l1, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 99 < h {
		c = h
		goto b
	}
	q = -1
	if h == q {
		c = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn12105(m, 2, 8991241, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = q
c:
	m.G0 = g + 16
	m.StepsLeft = a
	return p
b:
	d = *(*int32)(unsafe.Add(b, _consts[75]))
	j = -1
	if base.B2i32(c != j)&base.B2i32(c <= 99) != 0 {
		o = j
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+140))
	D = *(*int32)(unsafe.Add(b, uint32(d)+148))
	if uint32(D) < uint32(C) {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+156)) = c
	e = *(*int32)(unsafe.Add(b, uint32(d)+148))
	if c != -1 {
		f = c
		goto e
	}
	if uint32(e) < 1073741825 {
		f = 200
		goto e
	}
	r = 1073741824
	if r < e {
		goto h
	}
	s = e + r
i:
	n = s
f:
	*(*int32)(unsafe.Add(b, uint32(d)+152)) = n
	o = 0
d:
	if base.B2i32(l5 == 8)|base.B2i32(o != -1) != 0 {
		p = 0
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = c
	m.StepsLeft = a - 1
	Fn12105(m, 2, 8815933, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = -1
	goto c
g:
	c = -1
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	k = base.I32_div_u_s(e, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(f)*base.I64_extend_i32_u(k))>>32)) != 0 {
		n = 2147483647
		goto f
	}
	i = 100
	t = base.I32_div_u_s(f, i)
	u = e - k*i
	E = base.I32_div_u_s((f-t*i)*u&65535, i)
	v = t*u + E
	w = v + f*k
	if uint32(w) < uint32(v) {
		goto j
	}
	l = w
k:
	if 2147483647 <= uint32(l) {
		goto l
	}
	x = l
m:
	n = x
	goto f
h:
	s = 2147483647
	goto i
j:
	l = -1
	goto k
l:
	x = 2147483647
	goto m
}
func Fn9165(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, j, k, f, g, A, B, l, n, o, p int32
	var c, h, C, d, D, E, F, G, q, i, H, r, s, t, e, I int32
	var J, K, L, N, O, P int32
	_ = O
	u = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if w != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	if base.B2i32(z != 0) == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[80]))
	if j != 0 {
		goto i
	}
	k = 75658296
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto l
	}
m:
	k = f + 32
	goto j
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	K = Fn9290(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto n
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if base.B2i32(K != -1)&(N^1) != 0 {
		goto b
	}
	O = 75656000
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = P | 2
	goto b
d:
	e = *(*int32)(unsafe.Add(a, _consts[77]))
	if e == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[82])) = t
	goto d
h:
	x = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[77])) = x
	y = *(*int32)(unsafe.Add(a, _consts[84]))
	t = y
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[77])) = n
	o = *(*int32)(unsafe.Add(a, _consts[85]))
	if o == -1 {
		goto o
	}
	r = o
p:
	s = r
q:
	t = s
	goto e
i:
	l = j
r:
	n = l
	goto f
s:
	B = *(*int32)(unsafe.Add(a, uint32(g)+104))
	l = B
	goto r
k:
	n = 0
	goto f
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 1 {
		goto s
	}
	goto m
o:
	p = 75658296
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto v
	}
w:
	p = c + 32
	goto t
x:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	if E == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if F != 149 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if G != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[86]))
	if q != 0 {
		i = q
		goto g
	}
c:
	i = d
g:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = H
	goto p
u:
	s = 0
	goto q
v:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto x
	}
	goto w
y:
	D = *(*int32)(unsafe.Add(a, uint32(h)+68))
	i = D
	goto g
n:
	m.StepsLeft = b
	return
}
func Fn9208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	m.StepsLeft = a - 1
	d = Fn11437(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 == 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn9667(m, l1, 8717076, 4, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn9663(m, l1, 8706877, 4, i&15)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn9663(m, l1, 8504706, 5, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn9663(m, l1, 8633889, 5, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn9663(m, l1, 8674063, 10, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn9663(m, l1, 8674020, 11, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn9663(m, l1, 8785957, 11, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return l1
	}
a:
	m.StepsLeft = a
	return 0
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = g + 1
	goto c
}
func Fn9329(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, o, c, d, e, g, q, f, r, p, s, h, i int32
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	l = k - 97
	if base.B2i32(22 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&4325377 == j) != 0 {
		goto b
	}
	n = k
c:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	o = 0
	c = o
	d = o
	e = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 3 {
		goto e
	}
f:
	if d != 0 {
		goto g
	}
	f = 1
h:
	if e != 0 {
		goto i
	}
	p = f
j:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(p+l1))) = uint8(s)
	m.StepsLeft = b
	return
b:
	n = 119
	goto c
a:
	c = c + 1
	d = h
	e = i
	goto d
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+(l0+67)))))
	if g != 43 {
		goto k
	}
	h = d
	i = 1
	goto a
l:
	if g != 0 {
		h = d
		i = e
		goto a
	}
	goto f
k:
	if g != 98 {
		goto l
	}
	h = 1
	i = e
	goto a
g:
	q = 98
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(q)
	f = 2
	goto h
i:
	r = 43
	*(*uint8)(unsafe.Add(a, uint32(f+l1))) = uint8(r)
	p = f + 1
	goto j
}
func Fn9337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, d, j, k, q, r, s, t, u, v, w, x, c int32
	var y, l, z, A, B, C, D, f, n, E, o, F int32
	var p, G, H int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	d = e
b:
	if d == 0 {
		goto e
	}
	k = d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 1 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b
	return l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	d = h
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto g
	}
	k = j
	goto f
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if t == 1 {
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
i:
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	l = base.I32_wrap_i64(p)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if z == 1 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn9574(m, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto l
	}
m:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	m.StepsLeft = b - 1
	Fn9339(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
h:
	m.StepsLeft = b - 1
	u = Fn9524(m, 28)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto i
	}
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	A = Fn9524(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, f, E, n)
	goto m
}
func Fn9442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var bF, aP, bG, bH, c, d, C, D, bI, aQ, E, an, F, bJ, aR, G int32
	var ao, H, bK, ap, I, aq, J, bL, aS, aT, e, f, w, bM, K, ar int32
	var bN, aU, aV, aW, aX, as, aY, at, n, o, L, aZ, bO, a0, a1, x int32
	var y, bP, a2, N, au, O, bQ, a3, P, av, Q, bR, aw, R, ax, S int32
	var bS, a4, a5, g, h, z, bT, T, ay, bU, a6, a7, a8, a9, az, ba int32
	var aA, p, q, U, bb, bV, bc, bd, r, be, V, bW, bf, W, aB, X int32
	var bX, bg, Y, aC, Z, bY, aD, aa, aE, ab, bZ, bh, bi, i, j, A int32
	var b0, ac, aF, b1, bj, bk, bl, bm, aG, bn, aH, s, t, ad, bo, b2 int32
	var bp, bq, br, ae, b3, bs, af, aI, ag, b4, bt, ah, aJ, ai, b5, aK int32
	var aj, aL, ak, b6, bu, bv, k, l, B, b7, al, aM, b8, bw, bx, by int32
	var bz, aN, bA, aO, u, v, am, bB, b9, bC, bD, bE int32
	if l1 == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = bH
	d = l1 + 16
n:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if C&4 != 0 {
		goto o
	}
	if C&8 != 0 {
		goto p
	}
	ae = 0
	if base.B2i32(d&3 == ae)|base.B2i32(c == ae) == ae {
		goto q
	}
	k = d
	l = c
	B = base.B2i32(c != ae)
e:
	if B == 0 {
		goto i
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(10 == b7)|base.B2i32(uint32(l) < 4) == 0 {
		goto r
	}
	bA = k
	aO = l
s:
	if aO == 0 {
		goto i
	}
	u = bA
	v = aO
a:
	am = u
	bB = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if 10 == b9 {
		goto u
	}
	bC = 1
	bD = bB - bC
	if bD != 0 {
		am = am + bC
		bB = bD
		goto t
	}
i:
	bE = 0
v:
	m.StepsLeft = a
	return bE
m:
	bF = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	c = bF - aP
	d = bG + aP
	goto n
o:
	D = 0
	if base.B2i32(d&3 == D)|base.B2i32(c == D) == D {
		goto w
	}
	e = d
	f = c
	w = base.B2i32(c != D)
f:
	if w == 0 {
		goto j
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(13 == bM)|base.B2i32(uint32(f) < 4) == 0 {
		goto x
	}
	aY = e
	at = f
y:
	if at == 0 {
		goto j
	}
	n = aY
	o = at
b:
	L = n
	aZ = o
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if 13 == bO {
		goto A
	}
	a0 = 1
	a1 = aZ - a0
	if a1 != 0 {
		L = L + a0
		aZ = a1
		goto z
	}
j:
	x = 0
B:
	y = 0
	if base.B2i32(d&3 == y)|base.B2i32(c == y) == y {
		goto C
	}
	g = d
	h = c
	z = base.B2i32(c != y)
g:
	if z == 0 {
		goto k
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(10 == bT)|base.B2i32(uint32(h) < 4) == 0 {
		goto D
	}
	ba = g
	aA = h
E:
	if aA == 0 {
		goto k
	}
	p = ba
	q = aA
c:
	U = p
	bb = q
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if 10 == bV {
		goto G
	}
	bc = 1
	bd = bb - bc
	if bd != 0 {
		U = U + bc
		bb = bd
		goto F
	}
k:
	r = 0
H:
	if base.B2i32(x == y)|base.B2i32(r == x+1) == 0 {
		goto I
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
J:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = C & -5
	m.StepsLeft = a
	return r
w:
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bI == 13 {
		goto K
	}
	aQ = 1
	E = c - aQ
	an = 0
	F = d + aQ
	if base.B2i32(F&3 == an)|base.B2i32(E == an) != 0 {
		e = F
		f = E
		w = base.B2i32(E != an)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bJ == 13 {
		n = F
		o = E
		goto b
	}
	aR = 2
	G = c - aR
	ao = 0
	H = d + aR
	if base.B2i32(H&3 == ao)|base.B2i32(G == ao) != 0 {
		e = H
		f = G
		w = base.B2i32(G != ao)
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bK == 13 {
		n = H
		o = G
		goto b
	}
	ap = 3
	I = c - ap
	aq = 0
	J = d + ap
	if base.B2i32(J&ap == aq)|base.B2i32(I == aq) != 0 {
		e = J
		f = I
		w = base.B2i32(I != aq)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bL == 13 {
		n = J
		o = I
		goto b
	}
	aS = 4
	aT = c - aS
	e = d + aS
	f = aT
	w = base.B2i32(aT != 0)
	goto f
K:
	n = d
	o = c
	goto b
x:
	K = e
	ar = f
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = *(*int32)(unsafe.Add(b, uint32(K)))
	aU = bN ^ 218959117
	aV = -2139062144
	if (16843008-aU|aU)&aV != aV {
		n = K
		o = ar
		goto b
	}
	aW = 4
	aX = K + aW
	as = ar - aW
	if 3 < uint32(as) {
		K = aX
		ar = as
		goto L
	}
	aY = aX
	at = as
	goto y
A:
	x = L
	goto B
C:
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bP == 10 {
		goto M
	}
	a2 = 1
	N = c - a2
	au = 0
	O = d + a2
	if base.B2i32(O&3 == au)|base.B2i32(N == au) != 0 {
		g = O
		h = N
		z = base.B2i32(N != au)
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bQ == 10 {
		p = O
		q = N
		goto c
	}
	a3 = 2
	P = c - a3
	av = 0
	Q = d + a3
	if base.B2i32(Q&3 == av)|base.B2i32(P == av) != 0 {
		g = Q
		h = P
		z = base.B2i32(P != av)
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bR == 10 {
		p = Q
		q = P
		goto c
	}
	aw = 3
	R = c - aw
	ax = 0
	S = d + aw
	if base.B2i32(S&aw == ax)|base.B2i32(R == ax) != 0 {
		g = S
		h = R
		z = base.B2i32(R != ax)
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bS == 10 {
		p = S
		q = R
		goto c
	}
	a4 = 4
	a5 = c - a4
	g = d + a4
	h = a5
	z = base.B2i32(a5 != 0)
	goto g
M:
	p = d
	q = c
	goto c
D:
	T = g
	ay = h
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = *(*int32)(unsafe.Add(b, uint32(T)))
	a6 = bU ^ 168430090
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		p = T
		q = ay
		goto c
	}
	a8 = 4
	a9 = T + a8
	az = ay - a8
	if 3 < uint32(az) {
		T = a9
		ay = az
		goto N
	}
	ba = a9
	aA = az
	goto E
G:
	r = U
	goto H
I:
	if uint32(r) < uint32(x) {
		goto O
	}
	be = 0
P:
	if be != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = C&-13 | 8
	m.StepsLeft = a
	return x
O:
	be = r
	goto P
p:
	V = 0
	if base.B2i32(d&3 == V)|base.B2i32(c == V) == V {
		goto Q
	}
	i = d
	j = c
	A = base.B2i32(c != V)
h:
	if A == 0 {
		goto l
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(13 == b0)|base.B2i32(uint32(j) < 4) == 0 {
		goto R
	}
	bn = i
	aH = j
S:
	if aH == 0 {
		goto l
	}
	s = bn
	t = aH
d:
	ad = s
	bo = t
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if 13 == b2 {
		goto U
	}
	bp = 1
	bq = bo - bp
	if bq != 0 {
		ad = ad + bp
		bo = bq
		goto T
	}
l:
	br = 0
V:
	m.StepsLeft = a
	return br
Q:
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bW == 13 {
		goto W
	}
	bf = 1
	W = c - bf
	aB = 0
	X = d + bf
	if base.B2i32(X&3 == aB)|base.B2i32(W == aB) != 0 {
		i = X
		j = W
		A = base.B2i32(W != aB)
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if bX == 13 {
		s = X
		t = W
		goto d
	}
	bg = 2
	Y = c - bg
	aC = 0
	Z = d + bg
	if base.B2i32(Z&3 == aC)|base.B2i32(Y == aC) != 0 {
		i = Z
		j = Y
		A = base.B2i32(Y != aC)
		goto h
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bY == 13 {
		s = Z
		t = Y
		goto d
	}
	aD = 3
	aa = c - aD
	aE = 0
	ab = d + aD
	if base.B2i32(ab&aD == aE)|base.B2i32(aa == aE) != 0 {
		i = ab
		j = aa
		A = base.B2i32(aa != aE)
		goto h
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if bZ == 13 {
		s = ab
		t = aa
		goto d
	}
	bh = 4
	bi = c - bh
	i = d + bh
	j = bi
	A = base.B2i32(bi != 0)
	goto h
W:
	s = d
	t = c
	goto d
R:
	ac = i
	aF = j
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(ac)))
	bj = b1 ^ 218959117
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		s = ac
		t = aF
		goto d
	}
	bl = 4
	bm = ac + bl
	aG = aF - bl
	if 3 < uint32(aG) {
		ac = bm
		aF = aG
		goto X
	}
	bn = bm
	aH = aG
	goto S
U:
	br = ad
	goto V
q:
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if b3 == 10 {
		goto Y
	}
	bs = 1
	af = c - bs
	aI = 0
	ag = d + bs
	if base.B2i32(ag&3 == aI)|base.B2i32(af == aI) != 0 {
		k = ag
		l = af
		B = base.B2i32(af != aI)
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if b4 == 10 {
		u = ag
		v = af
		goto a
	}
	bt = 2
	ah = c - bt
	aJ = 0
	ai = d + bt
	if base.B2i32(ai&3 == aJ)|base.B2i32(ah == aJ) != 0 {
		k = ai
		l = ah
		B = base.B2i32(ah != aJ)
		goto e
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if b5 == 10 {
		u = ai
		v = ah
		goto a
	}
	aK = 3
	aj = c - aK
	aL = 0
	ak = d + aK
	if base.B2i32(ak&aK == aL)|base.B2i32(aj == aL) != 0 {
		k = ak
		l = aj
		B = base.B2i32(aj != aL)
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if b6 == 10 {
		u = ak
		v = aj
		goto a
	}
	bu = 4
	bv = c - bu
	k = d + bu
	l = bv
	B = base.B2i32(bv != 0)
	goto e
Y:
	u = d
	v = c
	goto a
r:
	al = k
	aM = l
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(al)))
	bw = b8 ^ 168430090
	bx = -2139062144
	if (16843008-bw|bw)&bx != bx {
		u = al
		v = aM
		goto a
	}
	by = 4
	bz = al + by
	aN = aM - by
	if 3 < uint32(aN) {
		al = bz
		aM = aN
		goto Z
	}
	bA = bz
	aO = aN
	goto s
u:
	bE = am
	goto v
}
func Fn9450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, f, l, e, g, c, h, n, o, p, q, r, s, t, i int32
	var j, u int32
	_ = l
	k = m.G0
	d = k - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	l = base.B2i32(l5 == 1)
	if l5 == 1 {
		goto b
	}
	e = 4096
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = f | e
	if l5 == 1 {
		goto d
	}
	g = 36
e:
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto g
	}
	i = 0
h:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = (f^j)&e ^ j
	m.G0 = d + 16
	m.StepsLeft = a
	return i
b:
	e = 2048
	goto c
d:
	g = 32
	goto e
a:
	u = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = u
	goto f
g:
	h = *(*int32)(unsafe.Add(b, uint32(c+g)))
	if base.B2i32(h != 2)&base.B2i32(l2&base.B2i32(h == 1) == 0) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	if p != -1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	m.StepsLeft = a - 1
	Fn9113(m, 0, 2, 8793938, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		i = -1
		goto h
	}
i:
	m.StepsLeft = a
	return 0
}
func Fn9533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, k, l, f, g, A, B, n, o, p, q, d, h, C int32
	var e, D, E, F, G, r, i, H, s, t, I, J, K, j, u, L int32
	var N, v, w, O, P, Q, x, R int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	if z != 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	K = *(*int32)(unsafe.Add(a, _consts[84]))
	j = J
	u = K
h:
	if j != 0 {
		v = j
		w = u
		goto i
	}
g:
	L = *(*int32)(unsafe.Add(a, _consts[28]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+44))
	v = N
	w = 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	Fn26240(m, P, 9084993, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[88]))
	if x != 0 {
		goto j
	}
c:
	m.StepsLeft = b - 1
	Fn26074(m, 137)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	if k != 0 {
		goto k
	}
	l = 75658296
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto n
	}
o:
	l = f + 32
	goto l
d:
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	if p == -1 {
		goto p
	}
	s = p
q:
	t = s
r:
	j = o
	u = t
	goto h
k:
	n = k
s:
	o = n
	goto d
t:
	B = *(*int32)(unsafe.Add(a, uint32(g)+104))
	n = B
	goto s
m:
	o = 0
	goto d
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 1 {
		goto t
	}
	goto o
p:
	q = 75658296
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		goto v
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto w
	}
x:
	q = d + 32
	goto u
y:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	if E == 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if F != 149 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[86]))
	if r != 0 {
		i = r
		goto e
	}
a:
	i = e
e:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	s = H
	goto q
v:
	t = 0
	goto r
w:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto y
	}
	goto x
z:
	D = *(*int32)(unsafe.Add(a, uint32(h)+68))
	i = D
	goto e
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9611(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, c, y, z, d, e, A, B, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch g - 1 {
	case 0:
		goto a
	case 1, 2:
		goto b
	case 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	default:
		f = 0
	}
i:
	m.StepsLeft = b
	return f
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	c = Fn11509(m, 75662772, x)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = z
k:
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	if d != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+192))
	f = B
	goto i
g:
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b
	return v
f:
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+184))
	m.StepsLeft = b
	return t
e:
	q = *(*int32)(unsafe.Add(a, _consts[28]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+120))
	m.StepsLeft = b
	return r
d:
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+180))
	m.StepsLeft = b
	return p
c:
	l = *(*int32)(unsafe.Add(a, _consts[28]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+176))
	m.StepsLeft = b
	return n
b:
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+172))
	m.StepsLeft = b
	return k
a:
	h = *(*int32)(unsafe.Add(a, _consts[28]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+168))
	m.StepsLeft = b
	return i
j:
	d = 0
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(e)+188))
	m.StepsLeft = b
	return A
}
func Fn9619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, f, o, p, g, q, r, h, i, s, j, e, t, u int32
	var v, w, k, d, x, y int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	if n != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l1&-2 == 16 {
		goto f
	}
	if base.B2i32(f != 6)|base.B2i32(3 < uint32(l1-30)) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p + g
	q = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	m.StepsLeft = b - 1
	Fn9620(m, l0, 8613780, c+g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h == 10 {
		goto g
	}
	j = l2
	e = h
h:
	switch e {
	case 0:
		k = 8631108
		goto e
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn9609(m, e)
	a = m.M
	b = m.StepsLeft
	d = w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	x = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.StepsLeft = b - 1
	Fn9620(m, l0, 8610572, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	goto a
f:
	if f != 6 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9621(m, l0, 8506893, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = s
	goto h
e:
	d = k
	goto b
j:
	k = 8679740
	goto e
i:
	d = 8694138
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = v + 16
	goto b
}
func Fn9843(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, C, j, D, e, E, F, k, l, G, f, g, H, I, n, o int32
	var J, p, q, r, s, t, u, K, h, v, w, c, x, d, L, y int32
	var z, A, B int32
	i = 0
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != 2 {
		goto c
	}
	e = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn9631(m, e, k)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		p = e
		q = k
		goto e
	}
	f = l
f:
	g = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if H == 6 {
		goto g
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn9631(m, g, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto b
	}
	p = g
	q = n
e:
	r = 4
	s = p
	t = q
	u = 9
h:
	m.StepsLeft = a - 1
	Fn9614(m, u, t, 0, r, s)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	v = 16
	w = f + v
	c = *(*int32)(unsafe.Add(b, uint32(f)+12))
	x = h + v
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if w == x {
		goto i
	}
	L = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto j
	}
	y = d
k:
	m.StepsLeft = a - 1
	z = Fn26273(m, w, x, y)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		goto l
	}
	A = base.B2i32(uint32(d) < uint32(c)) - L
m:
	B = A
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = B
	m.StepsLeft = a
	return
c:
	j = 2
	m.StepsLeft = a - 1
	Fn9613(m, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		r = 0
		s = i
		t = i
		u = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	f = F
	goto f
g:
	I = *(*int32)(unsafe.Add(b, uint32(g)))
	h = I
	goto b
i:
	B = 0
	goto n
j:
	y = c
	goto k
l:
	A = z
	goto m
}
func Fn9845(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, G, p, H, e, I, J, q, r, K, f, g, L, N, s, t int32
	var O, u, v, w, x, y, z, P, h, A, B, c, C, d, Q, D int32
	var i, j, k, l, R, S, E, F, n int32
	o = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != 2 {
		goto d
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	q = 1
	m.StepsLeft = a - 1
	r = Fn9631(m, e, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 0 {
		u = e
		v = q
		goto f
	}
	f = r
g:
	g = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if L == 6 {
		goto h
	}
	s = 2
	m.StepsLeft = a - 1
	t = Fn9631(m, g, s)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t != 0 {
		h = t
		goto b
	}
	u = g
	v = s
f:
	w = 4
	x = u
	y = v
	z = 9
i:
	m.StepsLeft = a - 1
	Fn9614(m, z, y, 0, w, x)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	A = 16
	B = f + A
	c = *(*int32)(unsafe.Add(b, uint32(f)+12))
	C = h + A
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if B == C {
		goto j
	}
	Q = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto k
	}
	D = d
l:
	i = B
	j = C
	k = D
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto n
	}
	l = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[10]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[10]))))
	if E == F {
		i = i + l
		j = j + l
		k = k - l
		goto m
	}
	n = E - F
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
d:
	p = 2
	m.StepsLeft = a - 1
	Fn9613(m, p, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		w = 0
		x = o
		y = o
		z = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	J = *(*int32)(unsafe.Add(b, uint32(e)))
	f = J
	goto g
h:
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	h = N
	goto b
j:
	n = 0
	goto c
k:
	D = c
	goto l
n:
	n = base.B2i32(uint32(d) < uint32(c)) - Q
	goto c
}
func Fn9861(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, g, p, h, i, q, j, k, l, n, r, d, e, s, t int32
	var u, v, w, f, x, y int32
	c = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != c {
		goto c
	}
	i = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 8 {
		goto d
	}
	j = 18
	k = i
	l = 9
	n = 1
e:
	m.StepsLeft = a - 1
	Fn9614(m, l, n, 0, j, k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	e = Fn11751(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+24))
	if u != 0 {
		f = c
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if v != 24074648 {
		f = c
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	f = int32(uint32(w&32) >> 5)
b:
	m.StepsLeft = a - 1
	x = Fn11528(m, e, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9613(m, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		h = 0
		j = h
		k = 0
		l = c
		n = h
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 24013224
	m.StepsLeft = a
	return
}
func Fn9866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, l, f, n, o, p, h, q, i, r, s, e, g, t int32
	var j, u int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l == 6 {
		e = l2
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if f&65280 != 0 {
		goto c
	}
	h = f
d:
	if h&255 == 6 {
		goto e
	}
	m.StepsLeft = c - 1
	i = Fn9644(m, b, 2)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i != 0 {
		e = b
		g = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn9619(m, 2, 4, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = b
f:
	m.StepsLeft = c - 1
	Fn12036(m, j)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c - 1
	Fn9865(m, l0, l1, g)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != b {
		goto g
	}
	j = e
	goto f
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	h = p
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b
	g = q
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn9877(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, f, z, A, B, k, l, n, g, h, C, D int32
	var o, p, q, r, d, i, E, e, F, G, H, I, s, j, J, t int32
	var u, K, L, N int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1024
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	x = Fn9651(m, w, 8627692, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.I32_popcnt(f) != 1 {
		goto g
	}
	switch base.I32_ctz(f) - 8 {
	case 0:
		goto h
	case 1, 2, 6:
		k = f
		goto d
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8919406, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[80]))
	if l != 0 {
		goto i
	}
	n = 75658296
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto l
	}
m:
	n = g + 32
	goto j
h:
	m.StepsLeft = b - 1
	Fn12105(m, 8192, 8807896, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[32]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B
	goto d
e:
	q = *(*int32)(unsafe.Add(a, _consts[85]))
	if q == -1 {
		goto n
	}
	t = q
o:
	u = t
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn12100(m, k, p, u, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	o = l
q:
	p = o
	goto e
r:
	D = *(*int32)(unsafe.Add(a, uint32(h)+104))
	o = D
	goto q
k:
	p = 0
	goto e
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto r
	}
	goto m
n:
	r = 75658296
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != 0 {
		goto u
	}
v:
	r = d + 32
	goto s
w:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, _consts[32]))
	if G == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if H != 149 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	if s != 0 {
		j = s
		goto f
	}
c:
	j = e
f:
	J = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = J
	goto o
t:
	u = 0
	goto p
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E != 1 {
		goto w
	}
	goto v
x:
	F = *(*int32)(unsafe.Add(a, uint32(i)+68))
	j = F
	goto f
}
func Fn9890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, g, s, t, f, d, e, u, h int32
	var v, w, x, i, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn9651(m, l, 8566433, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	g = Fn11509(m, 75662772, r)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	f = t
e:
	if f != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[28]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+44))
	i = x
	j = 6
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto c
d:
	f = 0
	goto e
f:
	m.StepsLeft = b - 1
	d = Fn26286(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto h
	}
i:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(v)
	i = e
	j = 262
	goto g
h:
	base.MemoryCopy(m, h, f, d)
	goto i
}
func Fn9893(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, l, n, o, p, q, r, d, e, s, t int32
	var u, v, f int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(g)
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	j = Fn9651(m, i, 8824742, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn11437(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if o == 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[90]))
	r = *(*int32)(unsafe.Add(b, _consts[91]))
	d = r
	e = q * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if s != 0 {
		goto f
	}
c:
	f = 24
	d = d + f
	e = e - f
	goto e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn11734(m, 75661708, 6713, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+20))
	m.StepsLeft = a - 1
	Fn9681(m, l1, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9919(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, n, d, f, o, g, p, c, q, h, r, s int32
	var t int32
	m.StepsLeft = a - 1
	Fn11814(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+48)))
	switch j - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	h = q - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11380(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	g = o - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn9526(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	e = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+54)))
	if k&128 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn11833(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn11838(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto i
g:
	m.StepsLeft = a - 1
	Fn26300(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	Fn11808(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn9922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, f, p, q, r, d, s, g, t, h, i, j, u int32
	var v, e, w, x, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if k != 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = h
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	j = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if u != 2 {
		c = j
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if v&128 != 0 {
		c = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e&1 == 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	x = *(*int32)(unsafe.Add(a, uint32(w+e)))
	c = x
a:
	m.StepsLeft = b
	return c
b:
	l = 75659200
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[93])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	f = *(*int32)(unsafe.Add(a, _consts[93]))
	p = *(*int32)(unsafe.Add(a, _consts[94]))
	if f == p {
		goto d
	}
	d = f
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	s = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = s + 16
	g = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, _consts[93]))
	i = (t - g) >> 4
	goto c
d:
	m.StepsLeft = b - 1
	Fn11393(m, l)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[93]))
		d = r
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn9992(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, c, y, j, k, l, g, n, z, A, B, d, h, o, C int32
	var p, D, E, F, f, q, r, G, s, H, t, e, I, u, J, v int32
	var K, L, N, O, w, P, Q int32
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if i != 64 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn9987(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, _consts[28]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+260))
	g = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if j == g {
		goto e
	}
	d = j
	h = k
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)+264))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C == d {
		goto g
	}
	f = d
	q = h
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)+84))
	G = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if G != f {
		goto i
	}
	s = 16
	m.StepsLeft = b - 1
	H = Fn11893(m, c+s, f, r+s, f)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto j
	}
	t = 3
k:
	e = t
b:
	if e == 3 {
		goto l
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if I == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	v = J - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn12035(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = e << 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(O)
	if N&64 != 0 {
		goto m
	}
	w = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn12107(m, 64, 8478616, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn12107(m, 64, 8600309, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if i == 71 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn12107(m, 64, 8600408, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
e:
	n = 16
	m.StepsLeft = b - 1
	z = Fn11893(m, c+n, g, l+n, g)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, _consts[28]))
		B = *(*int32)(unsafe.Add(a, uint32(c)+12))
		d = B
		h = A
		goto f
	}
	e = 1
	goto b
g:
	p = 16
	m.StepsLeft = b - 1
	D = Fn11893(m, c+p, d, o+p, d)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, _consts[28]))
		F = *(*int32)(unsafe.Add(a, uint32(c)+12))
		f = F
		q = E
		goto h
	}
	e = 2
	goto b
i:
	e = 0
	goto b
j:
	t = 0
	goto k
m:
	w = 6
	goto n
}
func Fn10220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, i, j, w, L, k, N, x, l, n, y, O, g, P, z int32
	var Q, R, S, c, o, T, U, p, V, W, X, q, r, Y, A, B int32
	var C, s, D, Z, aa, ab, d, t, E, ac, F, ad, ae, af, h, G int32
	var H, ag, I, ah, J, e, K, ai, aj, f int32
	u = l1 & 15
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch u - 1 {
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
	m.StepsLeft = a - 1
	K = Fn10213(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if K != 0 {
		f = K
		goto b
	}
	m.StepsLeft = a - 1
	Fn10222(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
b:
	m.StepsLeft = a
	return f
m:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(b, _consts[28]))
	C = *(*int32)(unsafe.Add(b, uint32(B)+260))
	s = *(*int32)(unsafe.Add(b, uint32(C)+12))
	if A == s {
		goto o
	}
	d = A
	t = B
p:
	E = *(*int32)(unsafe.Add(b, uint32(t)+264))
	ac = *(*int32)(unsafe.Add(b, uint32(E)+12))
	if ac == d {
		goto q
	}
	h = d
	G = t
r:
	H = *(*int32)(unsafe.Add(b, uint32(G)+84))
	ag = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if ag != h {
		goto s
	}
	I = 16
	m.StepsLeft = a - 1
	ah = Fn11893(m, l0+I, h, H+I, h)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto t
	}
	J = 3
u:
	e = J
c:
	if e != 0 {
		u = e
		goto i
	}
	goto n
l:
	S = *(*int32)(unsafe.Add(b, _consts[79]))
	c = S
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if T == 8 {
		goto w
	}
	if o != 0 {
		q = o
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		goto x
	}
y:
	X = *(*int32)(unsafe.Add(b, uint32(c)+32))
	c = X
	goto v
k:
	x = 75658296
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(x)))
	if l == 0 {
		goto A
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if n != 0 {
		goto B
	}
C:
	x = l + 32
	goto z
j:
	v = 75658296
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(v)))
	if i == 0 {
		goto E
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if j != 0 {
		goto F
	}
G:
	v = i + 32
	goto D
H:
	if k != 0 {
		f = k
		goto b
	}
	m.StepsLeft = a - 1
	Fn10221(m, l1, 8677063, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	goto H
E:
	k = 0
	goto f
F:
	w = *(*int32)(unsafe.Add(b, uint32(j)+12))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if w|base.B2i32(L != 1) != 0 {
		k = w
		goto f
	}
	goto G
a:
	m.StepsLeft = a
	return 0
I:
	if g == 0 {
		goto J
	}
	z = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if z != 0 {
		f = z
		goto b
	}
	m.StepsLeft = a - 1
	Fn10221(m, l1, 8445197, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a
	return R
g:
	goto I
A:
	g = 0
	goto g
B:
	y = *(*int32)(unsafe.Add(b, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y|base.B2i32(O != 1) != 0 {
		g = y
		goto g
	}
	goto C
J:
	m.StepsLeft = a - 1
	Fn10221(m, l1, 8676863, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	if r != 0 {
		f = r
		goto b
	}
	m.StepsLeft = a - 1
	Fn10221(m, l1, 8677215, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	r = 0
	goto h
K:
	r = q
	goto h
d:
	goto K
w:
	U = *(*int32)(unsafe.Add(b, uint32(o)+16))
	q = U
	goto d
x:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V != 1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if W != 0 {
		q = 0
		goto d
	}
	goto y
o:
	D = 16
	m.StepsLeft = a - 1
	Z = Fn11893(m, l0+D, s, C+D, s)
	b = m.M
	a = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(b, _consts[28]))
		ab = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		d = ab
		t = aa
		goto p
	}
	e = 1
	goto c
q:
	F = 16
	m.StepsLeft = a - 1
	ad = Fn11893(m, l0+F, d, E+F, d)
	b = m.M
	a = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(b, _consts[28]))
		af = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		h = af
		G = ae
		goto r
	}
	e = 2
	goto c
s:
	e = 0
	goto c
t:
	J = 0
	goto u
}
func Fn10262(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, o, b, p, q, f, r, d, g, h, s, i, j, t, k, l int32
	var n, u int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		d = e
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if uint32(p) < uint32(l1) {
			d = e
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			f = 20
			r = *(*int32)(unsafe.Add(a, uint32(q+l1*f-f)))
			d = r + 16
		}
	}
	g = 9104394
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(h)+4))
		i = 8949236
		j = s + 16
	} else {
		i = g
		j = g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		k = 9029323
	} else {
		k = 9104394
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	if d != 0 {
		l = d
	} else {
		l = 9104394
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	if d != 0 {
		n = 9040339
	} else {
		n = 9104394
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	m.StepsLeft = c - 1
	Fn12105(m, 2, 8612510, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn10285(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, d, i, g, j, k, h, c, q, l, f, n, o, r int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = (p + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(i-g) {
		goto a
	}
	j = e + 16
	k = i - d
	if uint32(k) < uint32(j) {
		goto b
	}
	h = k
c:
	m.StepsLeft = b - 1
	c = Fn9574(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = l + e
	f = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + e
	f = g
	goto e
b:
	h = j
	goto c
d:
	m.StepsLeft = b
	return
f:
	base.MemoryFill(m, f, int32(0), n)
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(r+o))) = f
	m.StepsLeft = b
	return
}
func Fn10635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, e, o, p, q, g, c, r, h, f, s, i, t int32
	var j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = p + q
	m.StepsLeft = b - 1
	c = Fn9574(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h = c + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		base.MemoryCopy(m, h, e+16, f)
	} else {
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = s + 1
	if i != 0 {
		base.MemoryCopy(m, h+f, d+16, i)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l&o&512 | 22
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + t
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 262
	m.StepsLeft = b
	return l1 + 28
}
func Fn10742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, e, p, c, g, h, q, r, s, t, u, i, v int32
	var w, f, x, j, y, k, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn11865(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = e
	g = e
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn12035(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	g = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn10860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn10762(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn10784(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn9570(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn10764(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn10786(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn9570(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn10765(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn10788(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn9570(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn10772(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn10793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn9570(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn10773(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn10794(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn9570(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn10774(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn10795(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn9570(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, p, q, d, r, g, s, h, t, i, u, v, w int32
	var e, x, j, y, k, l, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 8 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn10182(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto a
	}
	l = e
f:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn12035(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
c:
	f = 0
	m.StepsLeft = b - 1
	Fn12111(m, f, 8481065, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		l = d
		goto f
	}
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	goto e
}
func Fn10929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, n, o, p, q, r, s, e int32
	var t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch (d<<7 | int32(uint32(d)>>1)) & 255 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn12111(m, e, 8662683, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
d:
	m.StepsLeft = b - 1
	Fn10266(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[32]))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	c = p + 8
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	l = Fn10220(m, j, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o))) = l
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = i
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn11104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, c, n, f, o, g, p, q, r, s, d, t, h int32
	var u, i, v, w, x, y, z int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn12111(m, e, 8540328, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if k&6 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12035(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r&6 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12035(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x&6 != 0 {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
a:
	m.StepsLeft = b
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
	goto e
}
func Fn11187(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, q, r, d, s, h, t, e, f, u, g, i, v, j int32
	var w, x, y, k, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if o == 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + t
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		k = e
		goto a
	}
	g = f
	i = e
d:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	l = i
	n = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	m.StepsLeft = b
	return l1 + 28
a:
	l = k
	n = 6
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 0
	m.StepsLeft = b - 1
	Fn12111(m, j, 8485497, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 == 0 {
		g = d
		i = c
		goto d
	}
	k = c
	goto a
f:
	m.StepsLeft = b
	return 0
}
func Fn11190(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, h, o, p, e, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, i, H, I, j, c, J, d, K, L int32
	var N, k, l, n, O int32
	var P int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10273(m, g, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = 75657976
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q - 1 {
	case 0:
		goto e
	case 1, 2:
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
	case 8:
		goto l
	default:
		j = 0
	}
m:
	c = j
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto n
	}
	k = 6
	l = c
o:
	n = l0 + J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
d:
	if h != 10 {
		e = f
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	e = o + 8
	goto c
b:
	m.StepsLeft = b
	return 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	G = Fn11726(m, F)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	if G != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+192))
	j = I
	goto m
k:
	D = *(*int32)(unsafe.Add(a, _consts[28]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c = E
	goto a
j:
	B = *(*int32)(unsafe.Add(a, _consts[28]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+184))
	c = C
	goto a
i:
	z = *(*int32)(unsafe.Add(a, _consts[28]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+120))
	c = A
	goto a
h:
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+180))
	c = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+176))
	c = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[28]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+172))
	c = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+168))
	c = s
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(i)+188))
	c = H
	goto a
n:
	m.StepsLeft = b - 1
	d = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(L)
	P = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	N = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	k = 262
	l = d
	goto o
}
func Fn11233(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, l, n, g, h, o, p, q, r, i, j, s, d, t, e, u int32
	var v, b, k, w int32
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l + n
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == f {
		goto a
	}
	j = h
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, _consts[100]))
	e = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(t-e) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = e + d
	b = e
	k = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	m.StepsLeft = c
	return l1 + 28
a:
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p+r*24)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	u = Fn10228(m, d)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		b = u
		k = 262144
		goto d
	}
	m.StepsLeft = c
	return 0
}
func Fn11428(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, j, v, d, k, l, n, g, w, x, y, e, z, h int32
	var o, p, q, A, i, r, B, f, C, s int32
	var D int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn11410(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if u == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto e
	}
	g = j
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if w != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn11404(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if z == 0 {
		goto g
	}
	h = e + 72
	o = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if o&65280 == 0 {
		f = h
		goto c
	}
	if o&255 == 10 {
		goto h
	}
	i = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	f = i
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	s = C
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	e = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto f
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto m
g:
	s = 1
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if A == 0 {
		f = q
		goto c
	}
	i = q
	goto i
}
func Fn11436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, e, f, h, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 24013224
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8589934584
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if l3 != 0 {
		goto b
	}
	e = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if uint32(l1) < 9 {
		d = 8
		goto a
	}
	if 33554433 <= uint32(l1) {
		goto d
	}
	d = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	e = 151
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	f = 0
	m.StepsLeft = b - 1
	Fn9521(m, f, 9007110, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = f
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn11482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 1
	m.StepsLeft = a - 1
	e = Fn11468(m, l0, l1, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn11604(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, g, c, h, n, i, o, d, p, q, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn26300(m, f)
	a = m.M
	b = m.StepsLeft
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	i = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	if h&128 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if d == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	j = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn26300(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	m.StepsLeft = b
	return
}
func Fn11638(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, g, n, o, p, c, h, q, r, e, f, s, i int32
	var t int32
	var u int64
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(j)+244))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn10209(m, l, g, n, l1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h - 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	m.StepsLeft = b - 1
	Fn9570(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn11643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, c, h, i, j, e, p, q, k, r, s, t, u, v, l int32
	var w, f, x, y, n, z, A, g int32
	_ = z
	d = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	h = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	e = Fn11634(m, i, j, d, 8675285, 9, c+16, d, d, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		f = h
		goto c
	case 1:
		g = h
		goto b
	default:
		l = h
	case 6:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn12036(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = l
c:
	if f != -1 {
		g = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	if x != 0 {
		g = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	n = 0
	m.StepsLeft = b - 1
	z = Fn10179(m, n, n, 8891346, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	s = Fn9584(m, k+16, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = s
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		v = *(*int32)(unsafe.Add(a, uint32(u)+12))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v
		l = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn11720(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, h, i, d, j, k, l, n, o, e, p, g, q, r int32
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f <= h {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, _consts[75]))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c&-2097152)))
	if d == n {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9523(m, 8777421)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn11714(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+212))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn9523(m, 9013470)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o - 24
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c == e {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p ^ (c + 20 ^ (base.I32_rotr(e, int32(24))&g | base.I32_rotr(e&g, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	goto b
}
func Fn11897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, c, f, p, q, g, r, d, h, i, s, t, u int32
	var v, j, w, x, y, k, z int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn11869(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = e
	f = e
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn11869(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = g
	h = g
g:
	i = 16
	s = *(*int32)(unsafe.Add(a, _consts[57]))
	if s == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	t = Fn26279(m, f+i, h+i)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return t
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 0
	f = n
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	h = q
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[57])) = 75681764
	goto i
}
func Fn11941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, f, k, c, d, l, g, h, n, o, p, q, r, s, t int32
	var e int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 2 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if o&4 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	q = Fn9750(m, l0, p+l2*20)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		e = 0
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	Fn9623(m, s, l1, l2+1, 8579905)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = -1
c:
	m.StepsLeft = b
	return e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	f = j + l2*28
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if k != 64 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	h = 0
	if g&65280 == h {
		e = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
}
func Fn11964(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, j, k, l, h, e, f, n, i, o, p, q int32
	g = *(*int32)(unsafe.Add(b, _consts[103]))
	c = g
	d = g<<2 - 4
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < c {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[103]))
	e = h
	f = h<<2 - 4
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < e {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[103])) = 0
	q = *(*int32)(unsafe.Add(b, _consts[104]))
	*(*int32)(unsafe.Add(b, _consts[105])) = q
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, _consts[104]))
	k = *(*int32)(unsafe.Add(b, uint32(j+d)))
	m.StepsLeft = a - 1
	Fn615(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = c - 1
		d = d - 4
		goto a
	}
e:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, _consts[104]))
	i = *(*int32)(unsafe.Add(b, uint32(n+f)))
	o = int32(*(*uint8)(unsafe.Add(b, _consts[106])))
	if o == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn9526(m, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
g:
	e = e - 1
	f = f - 4
	goto c
f:
	m.StepsLeft = a - 1
	Fn26300(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn12054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, c, d, f, o, p, g, q, r, s, e, t, u int32
	var h, i, v int32
	var w int64
	j = 75659200
	k = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[93])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	n = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	c = n
	d = l * 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		i = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = i
		v = *(*int32)(unsafe.Add(a, _consts[93]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = (v - i) >> 4
		m.StepsLeft = b
		return 0
	}
	f = c + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	q = *(*int32)(unsafe.Add(a, _consts[94]))
	if g == q {
		goto c
	}
	e = g
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	u = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = u + 16
a:
	h = 24
	c = c + h
	d = d - h
	goto b
c:
	m.StepsLeft = b - 1
	Fn11393(m, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[93]))
		e = s
		goto d
	}
	m.StepsLeft = b
	return 0
}
func Fn12083(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, f, j, k, l, e, n, o, p, q, r, s, t int32
	var g int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[87]))
	d = l0
	f = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(d+4)))
	l = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	e = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, k, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	o = Fn11468(m, 75668760, e, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
b:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if s&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	g = t - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn26300(m, e)
	b = m.M
	a = m.StepsLeft
c:
	d = d + 16
	f = f - 1
	goto d
a:
	m.StepsLeft = a
	return
e:
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	m.StepsLeft = a - 1
	Fn26240(m, i, 9101469, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, e, o, i, j, c, p, q, f, r, g, s, t, u, v int32
	var k, w, x, y, z, A, l, h int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		h = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = Fn12214(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		h = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 0 {
		goto f
	}
c:
	h = e
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+16)))
	f = c + 4
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	u = *(*int32)(unsafe.Add(b, uint32(c+8)))
	v = *(*int32)(unsafe.Add(b, uint32(c+12)))
	k = 0
	m.StepsLeft = a - 1
	w = Fn12219(m, e, t, u, v, g, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32, int32))(m, g, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn12216(m, e, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	l = c + 20
	if uint32(l) < uint32(j+i*20) {
		c = l
		goto g
	}
	goto c
	goto c
}
func Fn12264(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, c, k, l, n, o, p, q, g, r, s, t, h, u, d int32
	var v, w, x, y, i, z, A, f int32
	_ = o
	j = m.G0
	e = j - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if k&64 != 0 {
		g = c
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if 249 < l-n {
		g = c
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn12327(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	g = q
c:
	r = *(*int32)(unsafe.Add(b, uint32(g)+16))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if s != 38 {
		f = 0
		goto b
	}
	m.StepsLeft = a - 1
	Fn12330(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn12248(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	x = *(*int32)(unsafe.Add(b, uint32(w)+16))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if y != 59 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12330(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = h
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(e))) = 9081361
	d = 0
	m.StepsLeft = a - 1
	Fn12322(m, l0, 1, 68, 3, d, d, d, d, 8534201, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = d
	goto b
e:
	i = 0
	m.StepsLeft = a - 1
	Fn12325(m, l0, 23, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = i
	goto b
}
func Fn12433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, f, j, k, l, n, o, p, g int32
	var d int64
	h = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = c - 1
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = c
	return g
a:
	m.StepsLeft = c
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24100944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	if l1 == e {
		goto b
	}
	m.StepsLeft = c - 1
	f = Fn12618(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn12408(m, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
b:
	l = *(*int32)(unsafe.Add(a, _consts[108]))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[109]))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	g = b
	goto e
}
func Fn12434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, b, l, f, g, n, o, p, h, i, q, r, j int32
	var d int64
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = c - 1
	b = m.T0[k].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	j = e
d:
	m.StepsLeft = c
	return j
a:
	m.StepsLeft = c
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	if l1 == f {
		goto b
	}
	m.StepsLeft = c - 1
	g = Fn12618(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g != 0 {
		goto b
	}
	h = e
	i = 58503768
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = h
	goto d
b:
	o = *(*int32)(unsafe.Add(a, _consts[108]))
	if o == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	if p == 0 {
		goto g
	}
	h = b
	i = 75669064
	goto e
f:
	m.StepsLeft = c
	return b
g:
	m.StepsLeft = c
	return b
}
func Fn12561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, e, p, A, B, t, C, f, g, q, u, h, D, n, E int32
	var F, v, G, H, I, J, i, w, j, r, x, k, K, o, L, N int32
	var y, O, P, Q, R, l, z, S, d int32
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	if l0 == 0 {
		goto e
	}
	e = l0
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if p == 0 {
		goto g
	}
h:
	if l1 == 0 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B == 13 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if t != 0 {
		goto i
	}
	f = 0
j:
	if p == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if g == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 0
	D = m.G0
	n = D - 16
	m.G0 = n
	if base.B2i32(g == h)|base.B2i32(q == h) != 0 {
		i = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E == 0 {
		i = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = 0
	m.StepsLeft = b - 1
	G = Fn12220(m, F, q, f, u, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	H = Fn12221(m, g, q, f, u, G, n+12)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if I == v {
		i = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(H)+16))
	i = J
b:
	m.G0 = n + 16
	if i != 0 {
		z = i
		goto k
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if w == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if j == 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 0
	K = m.G0
	o = K - 16
	m.G0 = o
	if base.B2i32(j == k)|base.B2i32(r == k) != 0 {
		l = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L == 0 {
		l = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	y = 0
	m.StepsLeft = b - 1
	O = Fn12220(m, N, r, f, x, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn12221(m, j, r, f, x, O, o+12)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Q == y {
		l = k
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(P)+16))
	l = R
c:
	m.G0 = o + 16
	if l == 0 {
		d = c
		goto a
	}
	z = l
k:
	S = *(*int32)(unsafe.Add(a, uint32(z)+40))
	d = base.B2i32(uint32(S-3) < 2)
a:
	m.StepsLeft = b
	return d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if s == 0 {
		d = c
		goto a
	}
	e = s
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if A == 0 {
		d = c
		goto a
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = C
	goto j
}
func Fn12591(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, k, f, l, n, o, p, q, g, h, r, s int32
	var d int64
	_ = p
	i = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b
	return h
b:
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	e = Fn12132(m, 4000)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	if l0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	h = c
	goto d
e:
	m.StepsLeft = b - 1
	f = Fn12132(m, 4000)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	if f == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn12180(m, c, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12135(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12592(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, s, c, t, d, f, g, h, i, j, u, k, l int32
	var v, n, w, o, x, y, z int32
	_ = q
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = 1
	g = 2
	if base.B2i32(uint32(d-f) < uint32(g))|base.B2i32(uint32(d-115) < uint32(g)) != 0 {
		h = f
		goto f
	}
	h = base.B2i32(uint32(d-1500) < 100)
f:
	if h != 0 {
		goto b
	}
	if c < 0 {
		goto g
	}
	i = c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = u
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto o
	}
p:
	y = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return k
c:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b - 1
	q = Fn12593(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
g:
	i = 1500
	goto h
i:
	k = 0 - j
	goto j
k:
	m.StepsLeft = b - 1
	Fn12135(m, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn12181(m, n)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn12135(m, o)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto p
}
func Fn12610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, d, g, p, q, h, e, r, i, s, t, j, u, v, k int32
	var l, n, w, x, y, c int32
	f = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 < f {
		c = f
		goto a
	}
	g = -1
	if l0 == 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != 0 {
		c = g
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	x = Fn12145(m, w, l2, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		c = l1
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 2
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
		goto e
	}
	i = h
f:
	m.StepsLeft = a - 1
	s = Fn12145(m, i, l2, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	j = -1
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	m.StepsLeft = a - 1
	u = Fn12179(m, l0, d+12, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		c = j
		goto a
	}
	k = 2147483647
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(k) <= uint32(l) {
		goto g
	}
	n = l
h:
	c = n
	goto a
e:
	m.StepsLeft = a - 1
	e = Fn12132(m, 50)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = e
	if e == 0 {
		goto c
	}
	i = e
	goto f
b:
	m.StepsLeft = a
	return 0
g:
	n = k
	goto h
}
func Fn12635(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var i, j, b, c, k, l, g, t, n, o, u, p, v, d, h, q int32
	var r, s, e int32
	i = 0
	if l0 == i {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if j == 0 {
		goto d
	}
	b = l0
	c = j
	k = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = b + 1
	if 0 <= base.I32_extend8_s(c) {
		d = l
		goto b
	}
	g = -1
	t = int32(*(*int8)(unsafe.Add(f, uint32(l))))
	if -65 < t {
		e = g
		goto a
	}
	n = b + 2
	o = 224
	if c&o != o {
		d = n
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(f, uint32(n))))
	if -65 < u {
		e = g
		goto a
	}
	p = 240
	if c&p == p {
		goto f
	}
	d = b + 3
b:
	h = k + 1
	q = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if q != 0 {
		b = d
		c = q
		k = h
		goto e
	}
	r = 0
	if r < h {
		goto g
	}
	s = r
h:
	e = s
a:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a
	return 0
f:
	if c&248 != 240 {
		e = g
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(f, uint32(b)+3)))
	if -65 < v {
		e = g
		goto a
	}
	d = b + 4
	goto b
g:
	s = h
	goto h
}
func Fn12646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, d, k, f, l, n, o, p, q, r, s, t, u, v int32
	var w, x, g, h, y, z, A, i int32
	_, _, _, _, _ = n, r, u, w, z
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn12614(m, f, 8947539)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	z = Fn12614(m, g, 9051826)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	i = 1
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
c:
	e = l0
	goto d
e:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn12641(m, l1, d, 115, d, 9066969, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		i = d
		goto i
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	n = Fn12614(m, f, 8948500)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	r = Fn12614(m, p, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	u = Fn12614(m, t, 8947884)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn12615(m, g, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12833(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, f, o, c, g, p, h, q, d, i, r, s, t, j int32
	var u, v, k, w, x, y, z, A, B int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	l = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn12415(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if h != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn12415(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	q = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if 0 < q {
		goto l
	}
	k = h
m:
	w = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto k
l:
	d = 0
	i = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+36))
	s = *(*int32)(unsafe.Add(b, uint32(r+d)))
	m.StepsLeft = a - 1
	Fn12834(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = i + 1
	u = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if j < u {
		d = d + 4
		i = j
		goto n
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+36))
	k = v
	goto m
}
func Fn12886(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, p, c, i, q, j, k, r, s, l, t, u, n int32
	var v, e, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 < f {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	if l1 <= 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	g = f
	d = l1*24 + 20
	h = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = p + d
	i = c - 16
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q&1 != 0 {
		goto f
	}
	e = g
g:
	o = h + 1
	if o < e {
		g = e
		d = d + 24
		h = o
		goto e
	}
	goto b
f:
	j = c - 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto j
	}
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = v
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto i
	}
l:
	m.StepsLeft = b
	return
j:
	t = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto l
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto d
}
func Fn12928(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, l, n, o, p, d, g, q, r, s, t, h, u, i, e int32
	var j, v, w, k, x, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k != 0 {
		goto k
	}
b:
	y = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
l:
	l = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto m
	}
a:
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
n:
	q = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto o
g:
	m.StepsLeft = a - 1
	Fn12216(m, h, 8166)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
i:
	e = i
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	v = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto p
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn12153(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, y, H, i, c, s, z, o, I, J, d, t, n, u, A, K int32
	var j, e, v, B, p, L, N, f, w, C, D, E, O, P, Q, g int32
	var k, F, q, R, S, T, h, l, G, x int32
	r = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r < y {
		goto f
	}
g:
	x = 0
c:
	m.StepsLeft = b
	return x
f:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = y
	c = H
	s = r
	z = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+s)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if I != 2000 {
		h = i
		l = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if J != 16 {
		h = i
		l = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d == 0 {
		h = i
		l = c
		goto a
	}
	if l0 == d {
		x = o
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if t&4|base.B2i32(t&16 == 0) != 0 {
		h = i
		l = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if n == 0 {
		h = i
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t | 4
	u = 0
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if u < A {
		goto i
	}
d:
	q = 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R ^ 4
	if q != 0 {
		x = q
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = S
	l = T
a:
	G = z + 1
	if G < h {
		i = h
		c = l
		s = s + 4
		z = G
		goto h
	}
	goto g
i:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	j = A
	e = K
	v = u
	B = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+v)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != 2000 {
		g = j
		k = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if N != 16 {
		g = j
		k = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f == 0 {
		g = j
		k = e
		goto b
	}
	if l0 == f {
		q = p
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if w&4|base.B2i32(w&16 == 0) != 0 {
		g = j
		k = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if C == 0 {
		g = j
		k = e
		goto b
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w | D
	m.StepsLeft = b - 1
	E = Fn12985(m, l0, C)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = O ^ D
	if E != 0 {
		q = E
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	g = P
	k = Q
b:
	F = B + 1
	if F < g {
		j = g
		e = k
		v = v + 4
		B = F
		goto j
	}
	goto d
	goto d
}
func Fn13068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, d, j, k, c, l, n, o, e, p, q, f int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch h - 1 {
	case 0:
		goto e
	default:
	case 3:
		e = l1
		goto a
	}
f:
	if l1 == l2 {
		f = g
		goto b
	}
	d = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l3) < 2 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	if j&2 == 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	p = Fn13062(m, l0, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	f = p
	goto b
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	if i != 45 {
		e = l1
		goto a
	}
	goto f
h:
	e = c
	goto a
d:
	if l3&1 == 0 {
		goto i
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	if k&4 != 0 {
		m.StepsLeft = a
		return 1
	}
i:
	c = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if c == l2 {
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	switch l - 1 {
	case 0:
		goto j
	default:
	case 4:
		d = c
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if o == 45 {
		d = c
		goto c
	}
	goto h
j:
	n = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if n != 45 {
		e = c
		goto a
	}
	m.StepsLeft = a
	return 1
g:
	m.StepsLeft = a
	return 0
}
func Fn13109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, G, H, d, x, i, y, j, k, l, e, z, n, o, I int32
	var p, A, q, B, C, D, r, E, s, t, u, f, F, v, w, g int32
	h = m.G0
	c = h + -64
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	G = Fn26251(m, h+-48, 43, 8994572, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = d + 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	y = int32(*(*uint8)(unsafe.Add(b, _consts[111])))
	if base.B2i32(i == 0)|base.B2i32(i != y) != 0 {
		n = i
		o = y
		goto b
	}
	j = d + 2
	k = 8995368
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if e == 0 {
		n = e
		o = l
		goto b
	}
	z = 1
	if e == l {
		j = j + z
		k = k + z
		goto f
	}
	n = e
	o = l
b:
	if n-o != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+17))
	if I != 3157552 {
		goto c
	}
	g = 0
a:
	m.G0 = c - -64
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
c:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if p != A {
		goto g
	}
	if p == 45 {
		goto h
	}
	q = 1
i:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	C = G - 3
	if B != C {
		goto j
	}
	D = h + -48 | 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if base.B2i32(r == 0)|base.B2i32(r != E) != 0 {
		v = r
		w = E
		goto d
	}
	s = d + 2
	t = D + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if f == 0 {
		v = f
		w = u
		goto d
	}
	F = 1
	if f == u {
		s = s + F
		t = t + F
		goto k
	}
	v = f
	w = u
d:
	g = (v - w) * q
	goto a
g:
	g = A - p
	goto a
h:
	q = -1
	goto i
j:
	g = (B - C) * q
	goto a
}
func Fn13111(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var h, c, b, p, i, j, q, g, k, d, r, l, n, o, e, s int32
	var t int32
	h = 0
	if l0 == h {
		goto b
	}
	c = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = l0 + c
	p = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	i = p - 9
	if int32(1)<<(uint(i)%32)&8388627 != 0 {
		goto d
	}
	j = 0
e:
	if j != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn26286(m, b)
	f = m.M
	a = m.StepsLeft
	g = q + b
	k = g - 1
	if uint32(k) <= uint32(b) {
		e = g
		goto a
	}
	d = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	l = r - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto h
	}
	e = d + 1
a:
	if c|base.B2i32(e != g) == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	s = Fn12618(m, b, e-l0-c)
	f = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto j
	}
	m.StepsLeft = a
	return s
b:
	m.StepsLeft = a
	return 0
d:
	j = base.B2i32(uint32(i) <= 23)
	goto e
f:
	c = c + 1
	goto c
h:
	o = d - 1
	if uint32(b) < uint32(o) {
		d = o
		goto g
	}
	e = b + 1
	goto a
i:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
}
func Fn13217(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, j, e, f, k, r, g, s, t, h, u, o, l, n, p, v int32
	var q, i, w, x, y, z, b int32
	d = 0
	if base.B2i32(l0 == d)|l1 != 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 20 < uint32(f) {
		b = d
		goto a
	}
	if int32(1)<<(uint(f)%32)&1823226 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u == 32 {
		b = d
		goto a
	}
	o = 8452951
	if h == o {
		goto f
	}
	if h == 0 {
		goto g
	}
	l = h
	n = o
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p != v {
		goto i
	}
	q = 1
	if p != 0 {
		l = l + q
		n = n + q
		goto h
	}
	i = 1
b:
	if i != 0 {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = c
	return y
a:
	m.StepsLeft = c
	return b
j:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = z
	goto a
c:
	if f == 2 {
		goto j
	}
	if f != 18 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto k
	}
l:
	m.StepsLeft = c
	return 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if r != 18 {
		b = k
		goto a
	}
	goto l
d:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c
	return s
e:
	m.StepsLeft = c
	return g
f:
	i = 1
	goto b
g:
	i = 0
	goto b
i:
	i = 0
	goto b
}
func Fn13363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, h, i, q, j, r, s, d, t, u, v, k, w int32
	var x, y, z, l, f, A, n, B, e int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	d = 0
	m.StepsLeft = b - 1
	t = Fn13341(m, l0, d, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		e = d
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	k = v << 24
	if k < 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	l = x | y<<16 | z<<8 | k
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto f
	}
g:
	n = 3
	B = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if B != 0 {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = l
	e = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	g = c + 12
	m.StepsLeft = b - 1
	Fn13334(m, l0, g, 4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if q&32 != 0 {
		goto h
	}
	j = base.B2i32(h&2048 == 0)
i:
	if j == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	s = Fn13882(m, r, g, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = s
j:
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	j = base.B2i32(h&i != i)
	goto i
e:
	m.StepsLeft = b - 1
	Fn13322(m, l0, 8767860)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = d
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A | 1
	goto g
}
func Fn13415(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, e, f, g, j, h, k, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((d-13)&255) < 244 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if uint32((e-32)&255) < 225 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if 23 < uint32(f) {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if uint32(g) < 61 {
		goto b
	}
a:
	m.StepsLeft = c - 1
	Fn13314(m, l0, 8639418)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(h)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(k)
	l = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(l)
	m.StepsLeft = c - 1
	Fn13406(m, l0, 1950960965, b+9, 7)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
c:
	m.StepsLeft = c
	return
}
func Fn13445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, f, J, g, u, K, v, w, i, e, L, j, b, x, N, O int32
	var y, k, z, P, Q, R, A, S, T, B, l, U, V, C, W, X int32
	var n, Y, d, D, o, E, Z, aa, h int32
	var p, F, q, ab, r, G, ac, s, t, ad, ae, H int64
	I = l0
	f = 0
	J = m.G0
	g = J - 16
	m.G0 = g
	m.StepsLeft = c - 1
	u = Fn13589(m, l1, g+12, 64, f)
	a = m.M
	c = m.StepsLeft
	if u == f {
		h = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	v = K + 5
	if 65536 <= uint32(v) {
		goto j
	}
	w = 0
	p = base.I64_extend_i32_u(v)
	if 4294967295 < uint64(p) {
		j = w
		goto b
	}
	m.StepsLeft = c - 1
	i = Fn26299(m, base.I32_wrap_i64(p))
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		j = w
		goto b
	}
	m.StepsLeft = c - 1
	e = Fn26299(m, 24)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn26300(m, i)
	a = m.M
	c = m.StepsLeft
	b = 0
l:
	if b == 0 {
		goto m
	}
	x = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if N != x {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = F + 1
	if q == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(q) <= uint64(ab) {
		goto n
	}
c:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(O)
d:
	k = 0
	m.StepsLeft = c - 1
	z = Fn13882(m, k, k, k)
	a = m.M
	c = m.StepsLeft
	if l1 != 0 {
		goto o
	}
	A = z
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if S != 1 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(r) {
		goto e
	}
	G = r + 4
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(G) <= uint64(ac) {
		goto q
	}
e:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U != 1 {
		goto g
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = s + base.I64_extend_i32_u(l)
	if uint64(t) < uint64(s) {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(t) <= uint64(ad) {
		goto r
	}
g:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(V)
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W == 0 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X == 1 {
		goto t
	}
	H = 0
u:
	n = base.I32_wrap_i64(H) & 65535
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	d = Fn26299(m, 12)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto v
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if n != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
x:
	o = d
i:
	E = o
y:
	if b != 0 {
		goto z
	}
A:
	h = E
a:
	m.G0 = g + 16
	m.StepsLeft = c
	return h
j:
	if l2 != 0 {
		goto B
	}
C:
	h = f
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto C
b:
	b = j
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(int32(1))
	j = e
	goto b
m:
	if l2 != 0 {
		goto D
	}
E:
	h = f
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto E
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(F)))) = uint8(x)
	goto d
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	m.StepsLeft = c - 1
	R = Fn13882(m, z, P, Q)
	a = m.M
	c = m.StepsLeft
	A = R
	goto p
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(B+base.I32_wrap_i64(r)))) = A
	goto f
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	if l != 0 {
		goto F
	}
G:
	goto h
F:
	base.MemoryCopy(m, C+base.I32_wrap_i64(s), u, l)
	goto G
s:
	if l2 != 0 {
		goto H
	}
I:
	E = f
	goto y
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20
	goto I
t:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = ae
	goto u
v:
	o = 0
	goto i
w:
	m.StepsLeft = c - 1
	D = Fn13508(m, Y, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	if D != 0 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn26300(m, d)
	a = m.M
	c = m.StepsLeft
	o = 0
	goto i
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Z == 1 {
		goto J
	}
K:
	m.StepsLeft = c - 1
	Fn26300(m, b)
	a = m.M
	c = m.StepsLeft
	goto A
J:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn26300(m, aa)
	a = m.M
	c = m.StepsLeft
	goto K
}
func Fn13446(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, f, d, h int32
	var e, g int64
	m.StepsLeft = c - 1
	a = Fn26299(m, 112)
	b = m.M
	c = m.StepsLeft
	if a != 0 {
		if l0 != 0 {
			base.MemoryCopy(m, a, l0, int32(112))
		} else {
			e = 0
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
			*(*int64)(unsafe.Add(b, uint32(a)+20)) = e
			*(*int32)(unsafe.Add(b, uint32(a)+16)) = -1
			f = 0
			*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(f)
			*(*int32)(unsafe.Add(b, uint32(a)+8)) = 656191
			*(*int64)(unsafe.Add(b, uint32(a))) = 281474976710656
			*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
			*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
			*(*int64)(unsafe.Add(b, uint32(a+52))) = e
			d = 0
			*(*int32)(unsafe.Add(b, uint32(a)+96)) = d
			*(*uint16)(unsafe.Add(b, uint32(a)+92)) = uint16(d)
			*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
			g = 0
			*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
			*(*int32)(unsafe.Add(b, uint32(a)+72)) = -2118778880
			*(*uint16)(unsafe.Add(b, uint32(a)+68)) = uint16(d)
			*(*int64)(unsafe.Add(b, uint32(a)+60)) = g
		}
		h = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+5)) = uint8(h)
		*(*int32)(unsafe.Add(b, uint32(a))) = 0
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn13453(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, f, h, p, b, i, q, j, k, l, r, n, s, t, u int32
	var v, w, x, g int32
	var o, y int64
	d = m.G0
	e = d + -64
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = l0
	f = d + -56
	o = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	if 18310926899920143615 <= uint64(o-67908586878892801) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[112])) = 61
	b = 0
d:
	if b == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j <= 79 {
		goto f
	}
	l = j
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 5
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = r<<(uint(n)%32) + s<<11 + int32(uint32(t)>>1)
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = v + (l<<9 + w<<(uint(n)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(x)
	g = 0
a:
	m.G0 = e - -64
	m.StepsLeft = c
	return g
b:
	h = 0
	m.StepsLeft = c - 1
	Fn26145(m, d+-24, d+-20, h, d+-16)
	a = m.M
	c = m.StepsLeft
	y = int64(*(*int32)(unsafe.Add(a, uint32(f)+36)))
	m.StepsLeft = c - 1
	p = Fn26144(m, o+y, f)
	a = m.M
	c = m.StepsLeft
	if h <= p {
		b = f
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2162688
	i = -1
	if l2 == 0 {
		g = i
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	if l2 != 0 {
		goto h
	}
i:
	g = i
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto i
f:
	k = 80
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = k
	goto g
}
func Fn13455(m *base.Module, l0 int32) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, b, x, g, h, j, k, e, c, l, n, o, p, y, q, r int32
	var z, A, B int32
	var C, f, D, s, t, u, E, F, G, H, I, J, K, i, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if x == 1 {
		C = *(*int64)(unsafe.Add(a, uint32(l0)+104))
		v = C
	} else {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = g & 31
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(h) >> 11)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(uint32(g)>>9) + 80
		j = 5
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(h)>>(uint(j)%32)) & 63
		k = 1
		*(*int32)(unsafe.Add(a, uint32(b))) = h << (uint(k) % 32) & 62
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(g)>>(uint(j)%32))&15 - k
		e = m.G0
		c = e + -64
		m.G0 = c
		m.StepsLeft = d - 1
		D = Fn26149(m, b)
		a = m.M
		d = m.StepsLeft
		l = e + -16
		n = e + -12
		o = e + -52
		p = e + -8
		m.StepsLeft = d - 1
		Fn26145(m, l, n, o, p)
		a = m.M
		d = m.StepsLeft
		y = *(*int32)(unsafe.Add(a, uint32(c)+12))
		q = *(*int32)(unsafe.Add(a, uint32(c)+52))
		r = *(*int32)(unsafe.Add(a, uint32(b)+32))
		z = *(*int32)(unsafe.Add(a, uint32(c)+48))
		if r != z {
			s = base.I64_extend_i32_s(y - q)
		} else {
			s = f
		}
		if 0 <= r {
			t = s
		} else {
			t = 0
		}
		u = D - (t + base.I64_extend_i32_s(q))
		m.StepsLeft = d - 1
		Fn26145(m, l, n, o, p)
		a = m.M
		d = m.StepsLeft
		E = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
		m.StepsLeft = d - 1
		A = Fn26144(m, u+E, e+-48)
		a = m.M
		d = m.StepsLeft
		if 0 <= A {
			F = *(*int64)(unsafe.Add(a, uint32(c)+56))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
			G = *(*int64)(unsafe.Add(a, uint32(c)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
			H = *(*int64)(unsafe.Add(a, uint32(c)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
			I = *(*int64)(unsafe.Add(a, uint32(c)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
			J = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
			K = *(*int64)(unsafe.Add(a, uint32(c)+16))
			*(*int64)(unsafe.Add(a, uint32(b))) = K
			i = u
		} else {
			*(*int32)(unsafe.Add(a, _consts[112])) = 61
			i = -1
		}
		m.G0 = c - -64
		B = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(B)
		*(*int64)(unsafe.Add(a, uint32(l0)+104)) = i
		v = i
	}
	m.G0 = b + 48
	m.StepsLeft = d
	return v
}
func Fn13476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, f, h, i, p, q, d, r, H, j, c, e, I, J, s int32
	var K, L, t, u, N, v, O, P, w, x, Q, R, k, y, S, T int32
	var U, V, W, z, g, X, Y, A int32
	var B, C, Z, l, D, aa, n, E, ab, F int64
	o = 0
	G = m.G0
	f = G - 16
	m.G0 = f
	h = f + 12
	B = 4
	if h == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	q = Fn26299(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		j = o
		goto b
	}
	d = q
	r = h
i:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(base.B2i32(h == 0))
	j = d
b:
	c = j
j:
	if c == 0 {
		goto k
	}
	if l1 != 0 {
		goto l
	}
m:
	g = 0
a:
	if c != 0 {
		goto n
	}
o:
	A = g
p:
	m.G0 = f + 16
	m.StepsLeft = b
	return A
h:
	m.StepsLeft = b - 1
	i = Fn26299(m, base.I32_wrap_i64(B))
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		j = o
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn26299(m, 24)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		d = p
		r = i
		goto i
	}
	m.StepsLeft = b - 1
	Fn26300(m, i)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto j
k:
	A = -1
	goto p
l:
	e = l1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 0
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(Z) < uint64(C) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(J)
s:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K != 1 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(l) {
		goto c
	}
	D = l + 2
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(D) <= uint64(aa) {
		goto t
	}
c:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(L)
d:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O != 1 {
		goto e
	}
	n = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(n) {
		goto e
	}
	E = n + 2
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(E) <= uint64(ab) {
		goto u
	}
e:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R == 0 {
		goto v
	}
	y = -1
	m.StepsLeft = b - 1
	S = Fn13507(m, l0, f+12, 4)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	if S < 0 {
		g = y
		goto a
	}
	F = int64(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if base.B2i32(F == 0) == 0 {
		goto w
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		e = z
		goto q
	}
	goto m
r:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(I)
	goto s
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	u = t + base.I32_wrap_i64(l)
	N = int32(uint32(s) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(s)
	goto d
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	x = w + base.I32_wrap_i64(n)
	Q = int32(uint32(v) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(v)
	goto f
v:
	k = l0 + 8
	if k != 0 {
		goto y
	}
z:
	g = -1
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 20
	goto z
g:
	m.StepsLeft = b
	return 0
w:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	V = Fn13507(m, l0, U, F)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	if V < 0 {
		g = y
		goto a
	}
	goto x
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X == 1 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto o
A:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn26300(m, Y)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn13505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, h, i, d, p, j, q, r, k, s, l int32
	var e, f, g, t, n int64
	if l2|l3 != 0 {
		goto f
	}
	l = 0
g:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	c = Fn26299(m, l2+l3)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto h
	}
	e = base.I64_extend_i32_u(l2)
	if l0 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn13569(m, l1, c, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto j
	}
	if n < 0 {
		goto k
	}
	if uint64(n) < uint64(e) {
		goto l
	}
	if l3 == 0 {
		goto b
	}
m:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+c))) = uint8(s)
b:
	l = c
	goto g
h:
	if l4 != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto o
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o != 1 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	g = e + f
	if uint64(g) < uint64(f) {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(g) <= uint64(t) {
		goto p
	}
c:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	d = h
d:
	if d == 0 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
s:
	if l3 != 0 {
		goto m
	}
	goto b
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
		d = i + base.I32_wrap_i64(f)
		goto d
	}
	d = 0
	goto d
q:
	if l4 != 0 {
		goto t
	}
u:
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto u
r:
	base.MemoryCopy(m, c, d, l2)
	goto s
j:
	m.StepsLeft = b
	return 0
k:
	if l1 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	j = Fn13542(m, l1)
	a = m.M
	b = m.StepsLeft
	if l4 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = r
w:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k
e:
	goto a
v:
	if l4 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	k = 0
	goto w
l:
	if l4 != 0 {
		goto x
	}
y:
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	goto y
}
func Fn13522(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, f, o, p, c, l int64
	var d, q, g, r, h, s, i, t, u, j, n, v, w int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(k == 0) == 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn26300(m, v)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn26300(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26300(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	d = 0
	e = k
	f = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = q + d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if r != 1 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if uint64(o) <= uint64(f) {
		j = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(t+d)))
	if i == u {
		c = e
		goto a
	}
	j = i
b:
	m.StepsLeft = b - 1
	Fn26300(m, j)
	a = m.M
	b = m.StepsLeft
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c = p
a:
	l = f + 1
	if uint64(l) < uint64(c) {
		d = d + 24
		e = c
		f = l
		goto i
	}
	goto f
j:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	j = s
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	goto h
}
func Fn13716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var e, a, b, g, c, d int32
	if base.B2i32(127 < uint32(l2))&base.B2i32(95 < uint32(l2-160)) == 0 {
		goto c
	}
	if uint32(l2-336) < 72 {
		goto d
	}
	if l2&-32 == 704 {
		goto e
	}
	if uint32(l2-8208) < 48 {
		goto f
	}
	if l2 == 8364 {
		d = 128
		goto a
	}
	if l2 == 8482 {
		goto g
	}
	e = 0
h:
	c = e
i:
	if c&255 != 0 {
		d = c
		goto a
	}
	return -1
a:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(d)
	return 1
c:
	d = l2
	goto a
b:
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l2+b+a))))
	c = g
	goto i
d:
	a = -336
	b = 24176080
	goto b
e:
	a = -704
	b = 24191584
	goto b
f:
	a = -8208
	b = 24193152
	goto b
g:
	e = -103
	goto h
}
func Fn13718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var e, b, c, g, d, a int32
	if uint32(l2) <= 127 {
		a = l2
		goto a
	}
	if l2&-32 == 160 {
		goto d
	}
	if l2 == 402 {
		goto e
	}
	if uint32(l2-896) < 80 {
		goto f
	}
	if uint32(l2-8208) < 48 {
		goto g
	}
	if l2 == 8482 {
		goto h
	}
	e = 0
i:
	if l2 != 8364 {
		d = e
		goto c
	}
	a = 128
a:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(a)
	return 1
c:
	if d&255 != 0 {
		a = d
		goto a
	}
	return -1
b:
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l2+c+b))))
	d = g
	goto c
d:
	b = -160
	c = 24176416
	goto b
e:
	a = 131
	goto a
f:
	b = -896
	c = 24176448
	goto b
g:
	b = -8208
	c = 24176528
	goto b
h:
	e = -103
	goto i
}
func Fn13794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, e, f, a, g, h, i, d int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	e = 255
	if base.B2i32(uint32((c-33)&e) < 8)|base.B2i32(uint32((c-48)&e) <= 68) == 0 {
		goto b
	}
	if uint32(l3) < 2 {
		d = -2
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if 93 < uint32((f-33)&255) {
		goto c
	}
	a = c*94 + f
	if uint32(a) <= 4544 {
		goto d
	}
	if 10942 < uint32(a) {
		goto e
	}
	g = -9090
	h = 24197040
f:
	i = int32(*(*uint16)(unsafe.Add(b, uint32(h+a<<1+g))))
	if i == 65533 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	d = 2
a:
	return d
b:
	return -1
c:
	return -1
d:
	if !(3825 <= uint32(a)) {
		g = -6270
		h = 24195648
		goto f
	}
	return -1
e:
	return -1
}
func Fn13842(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, e, f, d, g, h, i, k, j, a int32
	b = -1
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if base.B2i32(66 <= uint32((e-33)&255))&base.B2i32(e&252 != 100) != 0 {
		a = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+1)))
	if 93 < uint32((f-33)&255) {
		a = b
		goto a
	}
	d = e*94 + f
	if uint32(d) <= 9432 {
		goto b
	}
	if 9724 < uint32(d) {
		a = b
		goto a
	}
	g = 24649072
	h = -18866
c:
	i = int32(*(*uint16)(unsafe.Add(c, uint32(h+(g+d<<1)))))
	k = *(*int32)(unsafe.Add(c, uint32(int32(uint32(i)>>6)&1020)+uint32(_consts[113])))
	j = i&255 | k
	if j == 65533 {
		a = b
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = j
	a = 2
a:
	return a
b:
	if 9283 <= uint32(d) {
		a = b
		goto a
	}
	g = 24636224
	h = -6270
	goto c
}
func Fn13843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, d, g, h, i, j, l, k, a int32
	c = -1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 77 < uint32((e-33)&255) {
		a = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if 93 < uint32((f-33)&255) {
		a = c
		goto a
	}
	d = e*94 + f
	if uint32(d) < 6049 {
		goto b
	}
	if 10432 < uint32(d) {
		a = c
		goto a
	}
	g = -12098
	h = 24656352
	i = 24665120
c:
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h+d<<1+g))))
	l = *(*int32)(unsafe.Add(b, uint32(i+int32(uint32(j)>>6)&1020)))
	k = j&255 | l
	if k == 65533 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	a = 2
a:
	return a
b:
	g = -6270
	h = 24649664
	i = 24655504
	goto c
}
func Fn13857(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, f, g, d, h, i, c, j, k, a int32
	b = -1
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l1))))
	g = 255
	if base.B2i32(39 <= uint32((f+95)&g))&base.B2i32(48 < uint32((f+55)&g)) != 0 {
		a = b
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l1)+1)))
	h = 255
	if base.B2i32(63 <= uint32((d+-64)&h))&base.B2i32(93 < uint32((d+95)&h)) != 0 {
		a = b
		goto a
	}
	if 160 < uint32(d) {
		goto b
	}
	i = -64
c:
	c = f*157 + d + i - 25277
	if uint32(c) <= 6279 {
		goto d
	}
	if 13931 < uint32(c) {
		a = b
		goto a
	}
	j = c<<1 + 24726816
e:
	k = int32(*(*uint16)(unsafe.Add(e, uint32(j))))
	if k == 65533 {
		a = b
		goto a
	}
	*(*int32)(unsafe.Add(e, uint32(l0))) = k
	a = 2
a:
	return a
b:
	i = -98
	goto c
d:
	if 6120 < uint32(c) {
		a = b
		goto a
	}
	j = c<<1 + 24727120
	goto e
}
func Fn13899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bF, bG, g, bH, t, bI, h, i, bJ, u, v, V, W, X, w int32
	var Y, Z, aa, ab, ac, x, d, bK, ad, bL, ae, bM, af, bN, ag, bO int32
	var ah, bP, ai, bQ, aj, bR, ak, bS, al, bT, am, bU, an, bV, ao, bW int32
	var ap, bX, aq, bY, ar, bZ, y, as, at, au, p, q, av, z, j, aw int32
	var ax, ay, az, c, aA, aB, aC, b0, aD, b1, aE, b2, aF, b3, aG, b4 int32
	var aH, b5, aI, b6, aJ, b7, aK, b8, aL, b9, aM, ca, aN, cb, aO, cc int32
	var aP, cd, aQ, ce, aR, aS, cf, r, A, aT, aU, s, B, n, C, D int32
	var aV, aW, aX, E, aY, aZ, a0, F, a1, a2, cg, G, a3, a4, a5, a6 int32
	var H, I, a7, k, a8, a9, ch, ba, ci, bb, cj, bc, ck, J, bd, be int32
	var bf, o, K, bg, cl, bh, bi, L, bj, bk, bl, N, bm, bn, cm, O int32
	var bo, bp, bq, br, P, Q, bs, l, bt, bu, cn, bv, co, bw, cp, bx int32
	var cq, R, by, bz, bA, S, T, bB, cr, cs, bC, bD, bE, U, ct, cu int32
	var cv, e int32
	f = -2
	if l0 == 0 {
		e = f
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bF == 0 {
		e = f
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bG == 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		e = f
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(l1 == 0)|base.B2i32(bH != l0) != 0 {
		e = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(t-16212) < 4294967264 {
		e = f
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bI != 0 {
		goto g
	}
	if t != 16190 {
		goto h
	}
i:
	h = 1
	i = 0
	if l2 == h {
		goto j
	}
	if l1 != 0 {
		goto k
	}
	bE = 1
l:
	U = bE
c:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if U != ct {
		e = -3
		goto a
	}
h:
	m.StepsLeft = b - 1
	cu = Fn13897(m, l0, l1+l2, l2)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto m
	}
	if cu != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 1
	e = 0
a:
	m.StepsLeft = b
	return e
g:
	if t == 16190 {
		goto i
	}
	e = f
	goto a
j:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = h + bJ
	if 65520 < uint32(u) {
		goto o
	}
	v = u
p:
	V = v + i
	W = V << 16
	if 65520 < uint32(V) {
		goto q
	}
	X = W
r:
	U = X | v
	goto c
o:
	v = u - 65521
	goto p
q:
	X = W + 983040
	goto r
k:
	if 16 <= uint32(l2) {
		goto s
	}
	if l2 == 0 {
		o = h
		K = i
		goto d
	}
	aW = l2 & 3
	if aW == 0 {
		goto t
	}
	aX = l2
	E = l1
	aY = h
	aZ = i
	a0 = aW
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	a1 = E + F
	a2 = aX - F
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = aY + cg
	a3 = G + aZ
	a4 = a0 - F
	if a4 != 0 {
		aX = a2
		E = a1
		aY = G
		aZ = a3
		a0 = a4
		goto u
	}
	a5 = a2
	a6 = a1
	H = G
	I = a3
v:
	if uint32(l2) < 4 {
		o = H
		K = I
		goto d
	}
	a7 = a5
	k = a6
	a8 = H
	a9 = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ba = a8 + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	bb = ba + ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	bc = bb + cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	J = bc + ck
	bd = J + (bc + (bb + (ba + a9)))
	be = 4
	bf = a7 - be
	if bf != 0 {
		a7 = bf
		k = k + be
		a8 = J
		a9 = bd
		goto w
	}
	o = J
	K = bd
d:
	bg = 65521
	cl = base.I32_rem_u_s(K, bg)
	if 65520 < uint32(o) {
		goto x
	}
	bh = o
y:
	U = cl<<16 | bh
	goto c
e:
	bE = bD<<16 | bC
	goto l
b:
	bB = 65521
	cr = base.I32_rem_u_s(T, bB)
	cs = base.I32_rem_u_s(S, bB)
	bC = cs
	bD = cr
	goto e
f:
	if uint32(n) < 4 {
		S = P
		T = Q
		goto b
	}
	bs = bq
	l = br
	bt = P
	bu = Q
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bv = bt + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	bw = bv + co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	bx = bw + cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	R = bx + cq
	by = R + (bx + (bw + (bv + bu)))
	bz = 4
	bA = bs - bz
	if bA != 0 {
		bs = bA
		l = l + bz
		bt = R
		bu = by
		goto z
	}
	S = R
	T = by
	goto b
A:
	bi = n
	L = B
	bj = C
	bk = D
	bl = aV
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	bm = L + N
	bn = bi - N
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	O = bj + cm
	bo = O + bk
	bp = bl - N
	if bp != 0 {
		bi = bn
		L = bm
		bj = O
		bk = bo
		bl = bp
		goto B
	}
	bq = bn
	br = bm
	P = O
	Q = bo
	goto f
s:
	if 5552 <= uint32(l2) {
		goto C
	}
	aw = l1
	ax = l2
	ay = h
	az = i
D:
	c = aw
	aA = ax
	aB = ay
	aC = az
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aD = aB + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aE = aD + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aF = aE + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aG = aF + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aH = aG + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aI = aH + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aJ = aI + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aK = aJ + b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aL = aK + b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aM = aL + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aN = aM + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aO = aN + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aP = aO + cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aQ = aP + cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aR = aQ + ce
	aS = 15
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c+aS))))
	r = aR + cf
	A = aD + aC + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + aO + aP + aQ + aR + r
	aT = 16
	aU = c + aT
	s = aA - aT
	if uint32(aS) < uint32(s) {
		c = aU
		aA = s
		aB = r
		aC = A
		goto E
	}
	if s == 0 {
		S = r
		T = A
		goto b
	}
	B = aU
	n = s
	C = r
	D = A
F:
	aV = n & 3
	if aV != 0 {
		goto A
	}
	bq = n
	br = B
	P = C
	Q = D
	goto f
C:
	w = l1
	Y = l2
	Z = h
	aa = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = Z
	ac = aa
	x = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = w + x
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = ab + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = ad + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = ae + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ag = af + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ah = ag + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ai = ah + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aj = ai + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ak = aj + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	al = ak + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	am = al + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	an = am + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	ao = an + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	ap = ao + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	aq = ap + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	ar = aq + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	y = ar + bZ
	as = ad + ac + ae + af + ag + ah + ai + aj + ak + al + am + an + ao + ap + aq + ar + y
	at = x + 16
	if at != 5552 {
		ab = y
		ac = as
		x = at
		goto H
	}
	au = 65521
	p = base.I32_rem_u_s(as, au)
	q = base.I32_rem_u_s(y, au)
	av = 5552
	z = w + av
	j = Y - av
	if 5551 < uint32(j) {
		w = z
		Y = j
		Z = q
		aa = p
		goto G
	}
	if j == 0 {
		bC = q
		bD = p
		goto e
	}
	if uint32(j) < 16 {
		B = z
		n = j
		C = q
		D = p
		goto F
	}
	aw = z
	ax = j
	ay = q
	az = p
	goto D
t:
	a5 = l2
	a6 = l1
	H = h
	I = i
	goto v
x:
	bh = o - bg
	goto y
m:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16210
	m.StepsLeft = b
	return -4
}
func Fn13957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, t, u, v, w, x, o, y, d, f, p, q, g, h, i int32
	var e, r, j, k, z, l, A, s, B int32
	n = 0
	if base.B2i32(l0 == n)|base.B2i32(l1 == n) != 0 {
		goto a
	}
	c = l0 + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-2))))
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c-3))))
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c-4))))
	if v != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c-5))))
	if w == 0 {
		goto e
	}
b:
	c = c - 1
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	x = Fn26286(m, c-1)
	b = m.M
	a = m.StepsLeft
	o = c + x&1073741823
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if y == 0 {
		goto a
	}
	d = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(f == 0)|base.B2i32(f != p) != 0 {
		j = f
		k = p
		goto c
	}
	q = 1
	g = d + q
	h = l1 + q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	r = 1
	if e == i {
		g = g + r
		h = h + r
		goto g
	}
	j = e
	k = i
c:
	m.StepsLeft = a - 1
	z = Fn26286(m, d)
	b = m.M
	a = m.StepsLeft
	l = d + z&1073741823 + 1
	if j-k == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	A = Fn26286(m, l)
	b = m.M
	a = m.StepsLeft
	s = l + A&1073741823
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s)+1)))
	if B != 0 {
		d = s + 1
		goto f
	}
	goto a
h:
	m.StepsLeft = a
	return l
}
func Fn13994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, p, g, h, q, c, i, j, r, s, t, u, d, k, l int32
	var n, v, w, x, o int32
	e = 24999776
	if l0 == 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f == 0 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(p) <= uint32(l1) {
		goto b
	}
	c = f + l1*40
a:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	j = 514
	if i&j != j {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if r != 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = s
d:
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 25
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	m.StepsLeft = b - 1
	Fn13992(m, g, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = e
		goto a
	}
e:
	m.StepsLeft = b
	return 0
c:
	if i&1 != 0 {
		d = 0
		goto d
	}
	m.StepsLeft = b - 1
	t = Fn13938(m, c, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	d = t
	goto d
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto i
	}
f:
	m.StepsLeft = b - 1
	w = Fn13983(m, k, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	o = w
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	goto h
i:
	n = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if v == n {
		o = n
		goto j
	}
	goto f
	goto f
}
func Fn14265(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _ = o, q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(c) <= uint32(l1) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if !(uint32(l1) < uint32(f)) {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
		*(*int32)(unsafe.Add(a, uint32(l1))) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
		m.StepsLeft = b
		return
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if h != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn13925(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[114]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	k = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 75669840
	p = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = p - l
	q = 75669876
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = r - 1
	goto h
}
func Fn14307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, f, d, p, g, h, q, i, r, j, s, k, c, t, u int32
	var v, w, l, x, y, n int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = o
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if f == 0 {
		goto a
	}
	d = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 != 0 {
		goto f
	}
	g = f
g:
	m.StepsLeft = a - 1
	h = Fn14031(m, g, l1, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h != 0 {
		n = h
		goto h
	}
a:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+11)))
	if r == 0 {
		goto c
	}
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(j)
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if k == j {
		goto c
	}
	c = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if t&16 == 0 {
		goto d
	}
	u = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(u)
	v = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if v != l1 {
		goto d
	}
	w = 1
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(w)
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l != 0 {
		c = l
		goto i
	}
c:
	m.StepsLeft = a - 1
	x = Fn14332(m, e, l1, 0, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = x
h:
	m.StepsLeft = a
	return n
j:
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if i != 0 {
		d = i
		goto e
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if p != l1 {
		goto j
	}
	g = d
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn14321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, e, n, f, g, o, p, q, r, s, t int32
	var u, h int32
	m.StepsLeft = b - 1
	d = Fn14315(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	e = *(*int32)(unsafe.Add(a, uint32(k+l)+8))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(n)
	f = 16711935
	m.StepsLeft = b - 1
	g = Fn14330(m, l0, base.I32_rotr(e, int32(24))&f|base.I32_rotr(e&f, int32(8)))
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	q = p & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return h
c:
	h = 0
	goto b
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	s = r - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	u = t | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(u)
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	if d == 16 {
		goto d
	}
	h = d
	goto b
	goto d
}
func Fn14514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, e, l, n, o, p, f, d, q, r, s, t int32
	var g, u int64
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l <= e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	f = l1 + e<<4
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f+8))) = g
	*(*int64)(unsafe.Add(a, uint32(f+16))) = g
	d = l1
b:
	if base.B2i32(l3 == 0)&base.B2i32(l4 == -1) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+201)))
	if r != 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_rotl(u, int64(32))
	m.StepsLeft = b - 1
	Fn13984(m, l0, 9041232, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn14485(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn14492(m, i, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	o = Fn14561(m, n, l1, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn14660(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, o, p, q, r, g, e, h, s, t, f int32
	var d, u, v, w int32
	_, _ = l, q
	i = m.G0
	c = i - 32
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if j&128 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 != 0 {
		e = g
		goto b
	}
	f = g
	d = 0
f:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f)+83)))
	if u == 0 {
		goto g
	}
c:
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn13926(m, f, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	h = 0
	m.StepsLeft = a - 1
	s = Fn14550(m, e, l1, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = e
	d = s
	goto f
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 8597
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8598
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+24)) = uint16(k)
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	l = Fn14110(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = p
		goto b
	}
h:
	m.StepsLeft = a - 1
	q = Fn14706(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn14530(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14720(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var j, c, f, n, g, k, o, h, e, i, l, p, q, b, r int32
	j = 0
	c = l0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 2 <= uint32(f-173) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c = r
	goto b
d:
	m.StepsLeft = d
	return b
c:
	if f == 176 {
		goto e
	}
	g = f
f:
	switch g - 154 {
	case 0, 1, 2:
		b = j
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	case 14:
		goto h
	default:
	}
	if g == 118 {
		b = j
		goto a
	}
g:
	b = 1
a:
	goto d
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	g = n
	goto f
h:
	k = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if o&32 != 0 {
		b = k
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if h == 0 {
		b = k
		goto a
	}
	e = 0
	i = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if i < e {
		b = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l == 0 {
		b = e
		goto a
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(h)+34)))
	if p <= i {
		b = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l+i*12)+4)))
	m.StepsLeft = d
	return base.B2i32(q&15 == 0)
}
func Fn14729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, d, r, k, e, l, n, g, s, h, t, u, v, w, f int32
	var i, o, x, j int32
	var p int64
	c = 0
	if l1 == c {
		j = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn13945(m, l0, base.I64_extend_i32_u(q<<2+4))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		j = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	if 0 < k {
		goto d
	}
e:
	j = d
b:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
d:
	e = 4
	l = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1+e)))
	if g == n {
		i = n
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn26286(m, g)
	b = m.M
	a = m.StepsLeft
	h = s + 1
	p = base.I64_extend_i32_u(h)
	if l0 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	v = Fn13931(m, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
h:
	if f == 0 {
		i = 0
		goto c
	}
	if h != 0 {
		goto i
	}
j:
	i = f
c:
	*(*int32)(unsafe.Add(b, uint32(e+d))) = i
	o = l + 1
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o < x {
		e = e + 4
		l = o
		goto f
	}
	goto e
g:
	m.StepsLeft = a - 1
	t = Fn13945(m, l0, p)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto h
i:
	base.MemoryCopy(m, f, g, h)
	goto j
}
func Fn14821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, u, o, p, f, q, r, c, d, g, h, v, s, e, i, w int32
	var t, j, k, l, x int32
	n = 0
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if u != 118 {
	} else {
		o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
		p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
		if p != 0 {
			f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+20)))
			if f != 0 {
				q = 95
			} else {
				q = 63
			}
			if f != 0 {
				r = 37
			} else {
				r = 42
			}
			c = o
			d = p
			g = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = c + 1
				if f|base.B2i32(d != 91) == 0 {
					v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
					if v != 0 {
						s = c + 2
					} else {
						s = h
					}
					e = s
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						i = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
						if base.B2i32(i == 0)|base.B2i32(i == 93) != 0 {
							t = e
							j = i
							k = g
							break
						}
						e = e + 1
						continue
						break
					}
				} else {
					w = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
					t = h
					j = w
					k = g + base.B2i32(d != r)&base.B2i32(d != q)
				}
				if j != 0 {
					c = t
					d = j
					g = k
					continue
				}
				break
				break
			}
			l = k
		} else {
			l = n
		}
		x = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		if l <= x {
		} else {
			*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn14893(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, k, l, n, c, o, d, p, q, r, s int32
	var g, h, i, e float64
	var t int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = n
c:
	if c == 0 {
		e = float64(0)
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if o != 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+16))
	e = base.F64_convert_i64_s(t)
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if p&144 != 0 {
		goto e
	}
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(r)
f:
	if base.F64_eq(e, e) != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	k = Fn14081(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
i:
	m.StepsLeft = b
	return
d:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if uint64(base.I64_reinterpret_f64(h)&9223372036854775807) < 9218868437227405312 {
		goto j
	}
	i = g
k:
	e = i
	goto a
j:
	i = base.F64_add(g, h)
	goto k
e:
	m.StepsLeft = b - 1
	Fn13989(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	goto f
g:
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(s)
	*(*float64)(unsafe.Add(a, uint32(d))) = e
	goto h
}
func Fn14934(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, k, l, n, c, d, o, p, q, r, e, s, t, u int32
	var h, i int64
	var f float64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	if 0 <= j {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = n
e:
	if c == 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 2 <= i {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if s&144 != 0 {
		goto g
	}
b:
	u = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	k = Fn14081(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto e
	}
c:
	m.StepsLeft = b
	return
f:
	f = base.F64_div(base.F64_convert_i64_s(h), base.F64_convert_i64_u(i-1))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if o&144 != 0 {
		goto h
	}
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(q)
i:
	if base.F64_ne(f, f) != 0 {
		goto a
	}
	r = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(r)
	*(*float64)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn13989(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto i
g:
	m.StepsLeft = b - 1
	Fn13989(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn14951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, A, B, C, D, f, k, E, F, l, G, H, d, g, h int32
	var n, I, J, K, o, p, L, q, r, N, s, O, P, Q, R, S int32
	var t, u, T, U, i, V, W, X, j, Y, Z, aa int32
	var e, v, w, x, ab, y int64
	var ac float64
	z = m.G0
	b = z - 48
	m.G0 = b
	m.StepsLeft = c - 1
	A = Fn14949(m, l0, l1, l2, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if C != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if D == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l-10000) < 4294952583 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = G
	g = l
	h = H
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if n&1 == 0 {
		goto g
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	I = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(I)
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if U&4 != 0 {
		goto i
	}
	ab = base.I64_div_s(x, int64(1000))
	y = ab - 210866760000
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if Y&144 != 0 {
		goto j
	}
	aa = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(j))) = y
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
b:
	goto h
g:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(J)
	K = base.B2i32(d < 3)
	if d < 3 {
		goto k
	}
	o = d
l:
	p = 306001
	L = base.I32_div_s(o*p+p, int32(10000))
	q = g - K
	r = 100
	N = base.I32_div_u_s(q*36525+172251900, r)
	s = (q + 4800) & 65535
	O = base.I32_div_u_s(s, r)
	P = base.I32_div_u_s(s, int32(400))
	v = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(h+L+N-O+P+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+32))
	w = base.I64_extend_i32_s(R*60000+S*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(ac, float64(1000)), float64(0.5))) + v)
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto b
	}
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	T = n&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b))) = w - base.I64_extend_i32_s(t*60000)
	goto b
e:
	f = 1
	k = 2000
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if E == 0 {
		d = f
		g = k
		h = f
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F != 24 {
		d = f
		g = k
		h = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = f
	g = k
	h = 2
	goto d
k:
	o = d + 12
	goto l
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if V&144 != 0 {
		goto m
	}
n:
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(X)
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_div(base.F64_convert_i64_s(x-210866760000000), float64(1000))
	goto a
m:
	m.StepsLeft = c - 1
	Fn13989(m, i)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto n
j:
	m.StepsLeft = c - 1
	Fn13987(m, j, y)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn14981(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _, _ = i, p, r
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 <= 0 {
		goto b
	}
	if l1&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn14971(m, l0, l1, l2, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8754329
	m.StepsLeft = a - 1
	d = Fn13950(m, 8476866, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = e
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn13988(m, h, d, -1, e, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[114]))
	if k != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 75669840
	q = *(*int32)(unsafe.Add(b, _consts[117]))
	*(*int32)(unsafe.Add(b, _consts[117])) = q - n
	r = 75669876
	s = *(*int32)(unsafe.Add(b, _consts[118]))
	*(*int32)(unsafe.Add(b, _consts[118])) = s - 1
	goto e
}
func Fn15064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, n, d, f, o, j, g, p, k, q, c, r, s, l, t, u int32
	var e, v, h int32
	i = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn15088(m, l1, l0, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto b
	}
	if l2 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	k = Fn15127(m, 58523656)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	c = k
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	switch r - 1 {
	case 0, 4:
		e = c
		goto e
	default:
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s == 0 {
		e = c
		goto e
	}
	l = 0
	m.StepsLeft = a - 1
	Fn15125(m, d+12, l, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = u
e:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(e))) = 16
	h = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn15080(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	goto b
f:
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if j != 0 {
		c = j
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn15127(m, 58523656)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	c = g
	goto d
}
func Fn15068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, i, j, k, e, p, f, g, q, r, s, h, l, t, u int32
	var d, v, w, n int32
	o = m.G0
	c = o - 176
	m.G0 = c
	i = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	j = *(*int32)(unsafe.Add(b, _consts[119]))
	k = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	if j == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17710(m, j, k)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[119]))
	g = 0
	if base.B2i32(f == g)|base.B2i32(e < g) != 0 {
		h = g
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	if q <= e {
		h = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+e<<2)))
	h = s
c:
	d = h
g:
	if d == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if v&1 == 0 {
		n = d
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	i = w
	goto f
e:
	if l0 != 0 {
		goto h
	}
i:
	m.G0 = c + 176
	m.StepsLeft = a
	return n
j:
	n = 0
	goto e
d:
	goto j
a:
	m.StepsLeft = a - 1
	l = Fn17282(m, c+8, 58523024, 15, 4, 8951)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l)))
	d = u
	goto g
b:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto i
}
func Fn15212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, j, f, k, l, g, n, h, o, p, i, q, r, d int32
	e = -1
	if l0 == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c == 0 {
		d = e
		goto a
	}
	switch l1 - 79 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if base.B2i32(l1 != 1)&base.B2i32(l1 != 128) == 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	f = j
i:
	if f != 0 {
		goto j
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
j:
	if l0 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	i = p
l:
	m.StepsLeft = a - 1
	q = Fn15234(m, i, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = q
	goto a
e:
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a
	return o
d:
	h = 0
	if l2 < h {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	m.StepsLeft = a
	return 1
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn17010(m, k, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l3 == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	g = Fn17020(m, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a
	return base.B2i32(g != 0)
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	goto g
h:
	f = 0
	goto i
b:
	m.StepsLeft = a
	return 0
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a
	return 1
k:
	i = 0
	goto l
}
func Fn15220(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, j, k, f, l, n, o, p, g, q, r, s, t int32
	var h int32
	m.StepsLeft = a - 1
	c = Fn17007(m, 80, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	d = 1
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	e = c + 72
	m.StepsLeft = a - 1
	j = Fn16837(m, 12, c, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	h = c
	goto f
d:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 1
	goto c
h:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if t != 0 {
		goto c
	}
	goto d
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8413795)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 32, 786693, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16840(m, 12, c, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, c, e, s, h, i, t, j, f, k, l, u, g, n, v int32
	var o, w, x, y, z, p, A, q int32
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	e = Fn15117(m, l2, c+12, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn15231(m, l1, h, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != i {
		goto d
	}
c:
	o = 1
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17010(m, w, 9104394, 0)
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
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8574887)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 524301, p, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		q = d
		goto f
	}
a:
	m.StepsLeft = a
	return 0
d:
	j = e
	f = i
	k = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f <= 0 {
		o = d
		goto e
	}
	l = f + k
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = j - f
	m.StepsLeft = a - 1
	n = Fn15231(m, l1, l+u, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != g {
		j = g
		f = n
		k = l
		goto g
	}
	goto c
	goto c
}
func Fn15450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, h, n, o, p, e, q, f, c, r, i, s, t, j, u int32
	var v, w, g, x, y, z, d int32
	_ = y
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if k <= 0 {
		d = 1
		goto a
	}
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.StepsLeft = b - 1
	e = Fn15231(m, h, n+o, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e <= 0 {
		d = e
		goto a
	}
	f = l1 + 52
	c = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	i = r - c
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i <= 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = s + c
	if l0 == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.StepsLeft = b - 1
	g = Fn15231(m, j, u+v, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 0 < g {
		c = g
		goto f
	}
	d = g
a:
	m.StepsLeft = b
	return d
d:
	h = 0
	goto e
b:
	m.StepsLeft = b
	return 0
g:
	if l2 != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
	d = c
	goto a
h:
	j = 0
	goto i
j:
	m.StepsLeft = b - 1
	y = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+48, f, l1+60)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, e, r, s, f, t, g, u, d, v, w, h, x, i, y int32
	var j, z, k, A, B, C, D, E, l, n, F, G, H, o, I, p int32
	_ = v
	q = m.G0
	c = q - 16
	m.G0 = c
	e = c + 12
	if e != 0 {
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	f = Fn17280(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn15243(m, l1, 520)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8411344)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16184(m, 46, 131, o, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return p
b:
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(e))) = r
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	d = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn15234(m, d, 120, 0, c+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	i = x
i:
	y = *(*int32)(unsafe.Add(b, uint32(i)))
	if f != y {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	C = Fn16254(m, l0, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = C
	goto f
l:
	if d == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)+44))
	l = E
n:
	m.StepsLeft = a - 1
	n = Fn15243(m, l, 520)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto g
	}
	goto e
h:
	i = 0
	goto i
j:
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	k = z
p:
	A = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if f != A {
		goto l
	}
	goto k
o:
	k = 0
	goto p
m:
	l = 0
	goto n
}
func Fn15562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, i, j, e, f, k, l, n, o, p, q, r, s, t int32
	var u, g, v int32
	m.StepsLeft = a - 1
	d = Fn17705(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn17006(m, 12, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn26286(m, l1)
	b = m.M
	a = m.StepsLeft
	e = j + 1
	m.StepsLeft = a - 1
	f = Fn17006(m, e, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == 0 {
		goto b
	}
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	n = Fn16781(m, l, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(p)+56))
	if 0 < q {
		goto b
	}
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	Fn17010(m, g, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn15247(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn17010(m, t, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = c
	goto d
c:
	m.StepsLeft = a - 1
	Fn15247(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		g = 0
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, f, l1, e)
	goto f
}
func Fn15845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, t, u, v, w, x, y, z, A, B, k, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, e, g, R, S int32
	var l, h, n, T, f, i, U, V, o, j, p, W, c int32
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	s = Fn15314(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	m.StepsLeft = b - 1
	w = Fn15314(m, u, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	m.StepsLeft = b - 1
	A = Fn15314(m, y, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	I = base.I32_div_s(k+31, int32(32))
	m.StepsLeft = b - 1
	J = Fn15315(m, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = base.I32_div_s(N+31, int32(32))
	m.StepsLeft = b - 1
	P = Fn15315(m, L, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g < R {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i < U {
		goto f
	}
c:
	c = 1
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	l = g
	h = S + g<<2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	n = l + 1
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n < T {
		l = n
		h = h + 4
		goto g
	}
	goto e
f:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	o = i
	j = V + i<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	p = o + 1
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p < W {
		o = p
		j = j + 4
		goto h
	}
	goto c
	goto c
}
func Fn15887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, q, h, i, r, s, t, u, f, v, d, w, x, j int32
	var y, z, A, B, C, D, E, F, g, G, k, H, l, I, n, J int32
	var e int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	p = Fn15886(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = 0
		goto b
	}
	if c != 0 {
		goto f
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn15909(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		e = 0
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if y == 0 {
		g = 122
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	B = Fn15929(m, z, d, 0, A, j, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		g = 524304
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	E = Fn15925(m, D, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		n = 1
		goto g
	}
	g = 130
d:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, k, 8641448)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, g, l, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = k
g:
	m.StepsLeft = a - 1
	Fn15906(m, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = n
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
f:
	h = 1
	i = 0
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != h {
		f = i
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 1 {
		f = i
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = base.B2i32(u == 0)
e:
	if f != 0 {
		e = h
		goto b
	}
	goto c
	goto c
}
func Fn15902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, k, l, n, e, o, p, f, q, r, g, s int32
	var t int32
	m.StepsLeft = a - 1
	c = Fn17007(m, 60, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 1
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	j = *(*int32)(unsafe.Add(b, _consts[120]))
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	k = Fn16837(m, 8, c, c+40)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	f = 524303
g:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8442291)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, f, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	Fn15877(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	d = Fn17020(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	if d == 0 {
		goto h
	}
	goto e
f:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if e == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	o = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto j
	}
	f = 786693
	goto g
i:
	m.StepsLeft = a
	return c
j:
	m.StepsLeft = a
	return c
}
func Fn15920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, l, f, n, o, d, g, h, p, i, q, r, s, t int32
	var u, j, v int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != o {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != q {
		goto b
	}
e:
	m.StepsLeft = a - 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
c:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8569443)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, 786689, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8569443)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, 101, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d != g {
		goto f
	}
	h = 0
g:
	if h != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != p {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if base.B2i32(i == 0)|base.B2i32(i == d) != 0 {
		goto e
	}
	goto b
f:
	h = g
	goto g
}
func Fn15927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, l, f, n, o, d, g, h, p, i, q, r, s, t int32
	var u, j, v int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != o {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != q {
		goto b
	}
e:
	m.StepsLeft = a - 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
c:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8634914)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, 786689, f, f)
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
b:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8634914)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, 101, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d != g {
		goto f
	}
	h = 0
g:
	if h != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != p {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if base.B2i32(i == 0)|base.B2i32(i == d) != 0 {
		goto e
	}
	goto b
f:
	h = g
	goto g
}
func Fn16000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, c, h, i, j, k, l, n, o, p, q, d int32
	var r, s, t, u int64
	f = l5
	e = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(h)
	r = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	s = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	t = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	i = Fn16246(m, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if 255 < uint32(f) {
		d = e
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(base.B2i32(l3 != 0))
	m.StepsLeft = b - 1
	k = Fn16247(m, l0, g+-48, 32)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn16247(m, l0, g+-50, 2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn16247(m, l0, l4, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = base.B2i32(p != 0)
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
c:
	d = 1
	goto a
}
func Fn16095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, d, n, e, o, p, f, q, g, r, s, h, t int32
	var u, v, i, w int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678195)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, 140, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	e = Fn16636(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	f = Fn16636(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678195)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, 123, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if j != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	*(*int32)(unsafe.Add(b, uint32(l2))) = f + 9
	m.StepsLeft = a
	return 1
e:
	g = *(*int32)(unsafe.Add(b, uint32(e)+68))
	if g != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678195)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, 133, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn16263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, g, o, h, p, d, e, q, r, s, f int32
	var i, t, u int64
	j = m.G0
	c = j - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8641215)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h != 0 {
		goto g
	}
c:
	d = c + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8480173
	e = c + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	t = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = u
	m.StepsLeft = b - 1
	r = Fn16721(m, l0, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto b
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k&6 != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p != 116 {
		f = -1
		goto b
	}
	goto c
	goto c
}
func Fn16269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, R, aK, e, S, aL, v, aM, w, T, aN, U, V, f, n, o int32
	var p, W, x, X, y, Y, z, A, B, Z, g, aO, l, C, aP, aQ int32
	var aa, aR, aS, D, aT, ab, aU, ac, ad, ae, q, af, ag, ah, ai, r int32
	var i, aj, ak, al, am, E, h, aV, F, aW, aX, aY, aZ, G, H, I int32
	var J, a0, an, ao, ap, s, aq, ar, as, at, au, t, j, av, aw, ax int32
	var ay, K, d, a1, L, a2, a3, a4, a5, N, O, P, k, a6, a7, Q int32
	var a8, a9, ba, az, bb, aA, bc, aB, aC, u, aD, aE, aF, aG, bd, aH int32
	var be, aI, bf, aJ int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	R = Fn16398(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if R <= 0 {
		goto h
	}
	e = R << 3
	S = 0
	if l0 == S {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = aL
j:
	if v == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = aM & 983047
l:
	if w == 2 {
		goto m
	}
	T = S
n:
	if l3|base.B2i32(uint32(w-3) < 4294967294) == 0 {
		goto o
	}
	U = 0
	if base.B2i32(l1 == U)|base.B2i32(c == U) != 0 {
		u = -1
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto p
	}
	if e == 128 {
		goto q
	}
	if e == 192 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(V&f, n) | base.I32_rotr(V, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = base.I32_rotr(W&f, n) | base.I32_rotr(W, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_rotr(X&f, n) | base.I32_rotr(X, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = base.I32_rotr(Y&f, n) | base.I32_rotr(Y, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if e == 128 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	af = 8
	ag = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(ae&q, af) | base.I32_rotr(ae, ag)&q
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = base.I32_rotr(ah&q, af) | base.I32_rotr(ah, ag)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	if e == 192 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	aq = 8
	ar = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(ap&s, aq) | base.I32_rotr(ap, ar)&s
	as = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	at = base.I32_rotr(as&s, aq) | base.I32_rotr(as, ar)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	au = 0
	if e != 256 {
		u = au
		goto b
	}
	t = -192
	j = at
	av = x
	aw = y
	ax = p
	ay = z
	K = 25114704
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = 1020
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&L)+uint32(_consts[126]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&L)+uint32(_consts[127]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&L)+uint32(_consts[128]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[129]))))
	N = a1 ^ (a2 ^ (a3<<24 ^ ax ^ a4<<16 ^ a5<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = N
	O = av ^ N
	*(*int32)(unsafe.Add(a, uint32(d+228))) = O
	P = O ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+232))) = P
	k = P ^ ay
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		u = au
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[126]))))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	Q = 1020
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&Q)+uint32(_consts[127]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&Q)+uint32(_consts[128]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&Q)+uint32(_consts[129]))))
	az = a6 ^ (a7 ^ a8<<24 ^ a9<<16 ^ ba<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = az
	bb = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aA = bb ^ az
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aA
	bc = *(*int32)(unsafe.Add(a, uint32(d+216)))
	aB = bc ^ aA
	*(*int32)(unsafe.Add(a, uint32(d+248))) = aB
	aC = j ^ aB
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aC
	t = t + 32
	j = aC
	av = O
	aw = P
	ax = N
	ay = k
	K = K + 4
	goto u
d:
	m.StepsLeft = b
	return aJ
a:
	m.StepsLeft = b
	return 0
h:
	aG = 130
v:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aH = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, aH, 8403538)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aI = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, aG, aI, aI)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aJ = aH
	goto d
i:
	v = 0
	goto j
k:
	w = 0
	goto l
m:
	T = 9445
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aE
	if 0 <= aF {
		aJ = 1
		goto d
	}
	aG = 143
	goto v
o:
	m.StepsLeft = b - 1
	aN = Fn16265(m, l1, e, c)
	a = m.M
	b = m.StepsLeft
	aE = 9444
	aF = aN
	goto e
f:
	aE = 9443
	aF = aD
	goto e
b:
	aD = u
	goto f
p:
	aD = -2
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto c
g:
	u = 0
	goto b
s:
	A = 25114704
	B = -160
	Z = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + B
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	C = 1020
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&C)+uint32(_consts[127]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&C)+uint32(_consts[128]))))
	aa = 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[129]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&C)+uint32(_consts[126]))))
	D = aO ^ (aP<<24 ^ Z ^ aQ<<(uint(aa)%32) ^ aR<<8 ^ aS)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = D
	aT = *(*int32)(unsafe.Add(a, uint32(g+164)))
	ab = aT ^ D
	*(*int32)(unsafe.Add(a, uint32(g+180))) = ab
	aU = *(*int32)(unsafe.Add(a, uint32(g+168)))
	ac = aU ^ ab
	*(*int32)(unsafe.Add(a, uint32(g+184))) = ac
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ ac
	ad = B + aa
	if ad != 0 {
		A = A + 4
		B = ad
		Z = D
		goto w
	}
	goto g
t:
	r = -168
	i = ai
	aj = x
	ak = y
	al = p
	am = z
	E = 25114704
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 1020
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&F)+uint32(_consts[126]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&F)+uint32(_consts[127]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&F)+uint32(_consts[128]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[129]))))
	G = aV ^ (aW ^ (aX<<24 ^ al ^ aY<<16 ^ aZ<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = G
	H = aj ^ G
	*(*int32)(unsafe.Add(a, uint32(h+196))) = H
	I = H ^ ak
	*(*int32)(unsafe.Add(a, uint32(h+200))) = I
	J = I ^ am
	*(*int32)(unsafe.Add(a, uint32(h+204))) = J
	if r == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+184)))
	an = a0 ^ J
	*(*int32)(unsafe.Add(a, uint32(h+208))) = an
	ao = i ^ an
	*(*int32)(unsafe.Add(a, uint32(h+212))) = ao
	r = r + 24
	i = ao
	aj = H
	ak = I
	al = G
	am = J
	E = E + 4
	goto x
}
func Fn16284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Q, aC, e, R, S, f, o, p, q, T, v, U, w, V, x int32
	var y, z, W, g, aD, n, A, aE, aF, X, aG, aH, B, aI, Y, aJ int32
	var Z, aa, ab, r, ac, ad, ae, af, s, i, ag, ah, ai, aj, C, h int32
	var aK, D, aL, aM, aN, aO, E, F, G, H, aP, ak, al, am, t, an int32
	var ao, ap, aq, u, j, ar, as, at, au, I, d, aQ, J, aR, aS, aT int32
	var aU, K, L, N, k, aV, aW, O, aX, aY, aZ, av, a0, aw, a1, ax int32
	var ay, l, a2, a3, az, a4, a5, aA, a6, a7, aB, a8 int32
	var P int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 == 0 {
		goto c
	}
	if l1 != 0 {
		goto g
	}
h:
	if l2 == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	aA = 15 - a5
	if aA != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 1
c:
	m.StepsLeft = b
	return 1
k:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8403604)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 130, aB, aB)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Q = Fn16398(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if Q <= 0 {
		goto k
	}
	e = Q << 3
	R = 0
	if base.B2i32(l1 == R)|base.B2i32(c == R) != 0 {
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto d
	}
	if e == 128 {
		goto l
	}
	if e == 192 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	o = 8
	p = 24
	q = base.I32_rotr(S&f, o) | base.I32_rotr(S, p)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.I32_rotr(T&f, o) | base.I32_rotr(T, p)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_rotr(U&f, o) | base.I32_rotr(U, p)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = base.I32_rotr(V&f, o) | base.I32_rotr(V, p)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if e == 128 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = 16711935
	ac = 8
	ad = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(ab&r, ac) | base.I32_rotr(ab, ad)&r
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = base.I32_rotr(ae&r, ac) | base.I32_rotr(ae, ad)&r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	if e == 192 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = 16711935
	an = 8
	ao = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(am&t, an) | base.I32_rotr(am, ao)&t
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aq = base.I32_rotr(ap&t, an) | base.I32_rotr(ap, ao)&t
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aq
	if e != 256 {
		goto b
	}
	u = -192
	j = aq
	ar = v
	as = w
	at = q
	au = x
	I = 25114704
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = u + c
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[126]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[127]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[128]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[129]))))
	K = aQ ^ (aR ^ (aS<<24 ^ at ^ aT<<16 ^ aU<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = K
	L = ar ^ K
	*(*int32)(unsafe.Add(a, uint32(d+228))) = L
	N = L ^ as
	*(*int32)(unsafe.Add(a, uint32(d+232))) = N
	k = N ^ au
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if u == 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[126]))))
	aW = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[127]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[128]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[129]))))
	av = aV ^ (aW ^ aX<<24 ^ aY<<16 ^ aZ<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = av
	a0 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aw = a0 ^ av
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aw
	a1 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	ax = a1 ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+248))) = ax
	ay = j ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+252))) = ay
	u = u + 32
	j = ay
	ar = L
	as = N
	at = K
	au = k
	I = I + 4
	goto p
a:
	m.StepsLeft = b
	return 0
d:
	l = c + 280
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = P
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 9443
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = P
	az = 56
	a4 = (a3-1)&7 | (a2<<2+az)&az
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 0
	goto h
b:
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto e
f:
	goto b
n:
	y = 25114704
	z = -160
	W = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + z
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	n = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = 1020
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>14)&A)+uint32(_consts[127]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&A)+uint32(_consts[128]))))
	X = 16
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n&255<<2)+uint32(_consts[129]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>22)&A)+uint32(_consts[126]))))
	B = aD ^ (aE<<24 ^ W ^ aF<<(uint(X)%32) ^ aG<<8 ^ aH)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = B
	aI = *(*int32)(unsafe.Add(a, uint32(g+164)))
	Y = aI ^ B
	*(*int32)(unsafe.Add(a, uint32(g+180))) = Y
	aJ = *(*int32)(unsafe.Add(a, uint32(g+168)))
	Z = aJ ^ Y
	*(*int32)(unsafe.Add(a, uint32(g+184))) = Z
	*(*int32)(unsafe.Add(a, uint32(g+188))) = n ^ Z
	aa = z + X
	if aa != 0 {
		y = y + 4
		z = aa
		W = B
		goto q
	}
	goto f
o:
	s = -168
	i = af
	ag = v
	ah = w
	ai = q
	aj = x
	C = 25114704
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = s + c
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[126]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[127]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[128]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[129]))))
	E = aK ^ (aL ^ (aM<<24 ^ ai ^ aN<<16 ^ aO<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = E
	F = ag ^ E
	*(*int32)(unsafe.Add(a, uint32(h+196))) = F
	G = F ^ ah
	*(*int32)(unsafe.Add(a, uint32(h+200))) = G
	H = G ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+204))) = H
	if s == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+184)))
	ak = aP ^ H
	*(*int32)(unsafe.Add(a, uint32(h+208))) = ak
	al = i ^ ak
	*(*int32)(unsafe.Add(a, uint32(h+212))) = al
	s = s + 24
	i = al
	ag = F
	ah = G
	ai = E
	aj = H
	C = C + 4
	goto r
i:
	base.MemoryCopy(m, l0+32, l2, aA)
	goto j
}
func Fn16454(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, e, k, f, d, l, n, o, p, g, q, r, s, t int32
	var u, h, v, w int32
	if l0 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn17007(m, 8, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8418205)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 524294, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+108))
	f = k
g:
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8418205)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 524294, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	f = 0
	goto g
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = n + 1
	goto b
	goto b
}
func Fn16568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, I, p, J, q, r, c, K, g, s, h, e, i, t, u, v int32
	var L, w, x, y, z, A, j, B, C, D, E, N, F, k, l, G int32
	var d, O, n, P, Q, f, R, S, H, T int32
	m.StepsLeft = a - 1
	o = Fn16559(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if o <= 0 {
		f = o
		goto d
	}
	p = 0
	J = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if J != 2 {
		f = p
		goto d
	}
	switch l0 - 1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
e:
	m.StepsLeft = a - 1
	P = Fn16558(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
d:
	m.StepsLeft = a
	return f
f:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8970632)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	H = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 222, H, H)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 0
k:
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	if s == 0 {
		f = p
		goto d
	}
	h = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = h + 1
	i = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	t = i & 255
	if base.B2i32(t == 32)|base.B2i32(4294967290 < uint32(i-14)) != 0 {
		h = e
		goto l
	}
	u = 1
	switch t - 43 {
	case 0:
		v = u
		goto g
	default:
	case 2:
		goto m
	}
	w = e - 1
	x = i
	y = u
n:
	z = 0
	A = x - 48
	if uint32(A) <= 9 {
		goto o
	}
	k = z
p:
	if y != 0 {
		goto q
	}
	l = k
r:
	switch l - 1126 {
	case 0:
		G = 58555952
		goto h
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto w
	case 86:
		goto x
	case 87:
		goto y
	case 88:
		goto z
	case 89:
		goto A
	case 90:
		goto B
	case 91:
		goto C
	default:
	}
	switch l - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
w:
	d = 0
a:
	if d == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)))
	n = O
H:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = n
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
	goto e
j:
	q = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	switch q - 1126 {
	case 0:
		r = 58555952
		goto i
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto M
	case 86:
		goto N
	case 87:
		goto O
	case 88:
		goto P
	case 89:
		goto Q
	case 90:
		goto R
	case 91:
		goto S
	default:
	}
	switch q - 1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
M:
	c = 0
b:
	if c == 0 {
		goto W
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	g = K
X:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = g
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
	goto e
i:
	c = r
	goto b
V:
	r = 58556316
	goto i
U:
	c = 58556288
	goto b
T:
	c = 58556260
	goto b
S:
	c = 58556232
	goto b
R:
	c = 58556204
	goto b
Q:
	c = 58556176
	goto b
P:
	c = 58556148
	goto b
O:
	c = 58556120
	goto b
N:
	c = 58556092
	goto b
L:
	c = 58556064
	goto b
K:
	c = 58556036
	goto b
J:
	c = 58556008
	goto b
I:
	c = 58555980
	goto b
W:
	g = 0
	goto X
g:
	L = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	w = e
	x = L
	y = v
	goto n
m:
	v = 0
	goto g
o:
	j = w + 1
	B = A
	C = z
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 10
	E = C*D - B
	N = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	F = N - 48
	if uint32(F) < uint32(D) {
		j = j + 1
		B = F
		C = E
		goto Y
	}
	k = E
	goto p
q:
	l = 0 - k
	goto r
h:
	d = G
	goto a
F:
	G = 58556316
	goto h
E:
	d = 58556288
	goto a
D:
	d = 58556260
	goto a
C:
	d = 58556232
	goto a
B:
	d = 58556204
	goto a
A:
	d = 58556176
	goto a
z:
	d = 58556148
	goto a
y:
	d = 58556120
	goto a
x:
	d = 58556092
	goto a
v:
	d = 58556064
	goto a
u:
	d = 58556036
	goto a
t:
	d = 58556008
	goto a
s:
	d = 58555980
	goto a
G:
	n = 0
	goto H
}
func Fn16633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, l, n, o, p, q, f, r, s, t, u, d, g, h, v int32
	var w, i, j, x, y, c int32
	if l0 == l1 {
		goto c
	}
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		c = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if k == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	n = Fn16470(m, l0, 2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto f
	}
g:
	f = 7
h:
	m.StepsLeft = a - 1
	r = Fn16625(m, l0, l1, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return r
c:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return c
i:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t != u {
		goto j
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		c = -2
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+76))
	if g != 0 {
		goto k
	}
	i = d
l:
	j = *(*int32)(unsafe.Add(b, uint32(i)+28))
	if j == 0 {
		c = -2
		goto a
	}
	m.StepsLeft = a - 1
	x = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = x
	goto a
d:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if l == 0 {
		goto i
	}
	goto e
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	p = Fn16470(m, l1, 2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		f = 6
		goto h
	}
	goto g
j:
	m.StepsLeft = a
	return -1
k:
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h <= 0 {
		c = h
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = w
	goto l
}
func Fn16648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, f, b, d, u, n, g, v, o, w, x, e, h, i, p int32
	var q, j, y, k, r int32
	var s, z, A int64
	l = 0
	t = m.G0
	f = 80
	b = t - f
	m.G0 = b
	d = b + 32
	if base.B2i32(l1 == l)|f == l {
		goto b
	}
	n = f
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8567708
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(g))) = s
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	m.StepsLeft = c - 1
	o = Fn16649(m, l0, d)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if o == 0 {
		k = 0
		goto a
	}
	if d == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = base.B2i32(x != -1)
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(e == i) == i {
		goto g
	}
h:
	p = 0
	if h == 80 {
		goto i
	}
	q = p
j:
	if q != 0 {
		r = p
		goto k
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(e == j) != 0 {
		k = base.B2i32(e != j)
		goto a
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+h))) = uint8(y)
	k = 1
a:
	r = k & o
k:
	m.G0 = b + 80
	m.StepsLeft = c
	return r
b:
	m.StepsLeft = c - 1
	u = Fn26286(m, l1)
	a = m.M
	c = m.StepsLeft
	n = u
	goto c
d:
	m.StepsLeft = c
	return 0
e:
	e = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	goto h
i:
	q = e
	goto j
}
func Fn16692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, g, o, h, p, d, c, q, r, j, k, s, t, l, u int32
	var v, i, w, x, y, z, A, e int32
	_ = y
	n = m.G0
	f = n - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if o != 0 {
		goto c
	}
	d = 0
d:
	m.StepsLeft = a - 1
	c = Fn15741(m, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if j != 0 {
		goto f
	}
g:
	l = 0
	u = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	i = Fn16766(m, l, c+8, l, u, v, f+12, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15347(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < i {
		goto h
	}
	m.StepsLeft = a - 1
	Fn15742(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = i
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	h = Fn15346(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn15349(m, h, 9635, l0)
	b = m.M
	a = m.StepsLeft
	d = h
	goto d
a:
	m.StepsLeft = a
	return 0
i:
	e = 0
	goto b
e:
	m.StepsLeft = a - 1
	Fn15347(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	goto b
f:
	k = c + 8
	m.StepsLeft = a - 1
	s = Fn16401(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(k)+44)) = s
	goto g
h:
	m.StepsLeft = a - 1
	y = Fn16634(m, l1, 116, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = i
	goto b
}
func Fn16708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, e, n, f, o, p, q, c, g, r, s, t, u, v int32
	var h, w, i, x, y, j, z int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if k != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678486)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 16, 140, j, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	e = Fn16556(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if f == 0 {
		goto e
	}
	c = f
f:
	if l1 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	v = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	h = Fn15903(m, l1, u, v, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h <= 0 {
		i = 0
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
i:
	i = 1
h:
	m.StepsLeft = a
	return i
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if d != 0 {
		goto d
	}
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	p = Fn16556(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
	goto f
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	r = Fn15918(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = base.I32_div_s(r+7, int32(8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = t
	goto i
j:
	m.StepsLeft = a
	return 0
}
func Fn16795(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, p, q, f, r, g, c, s, h, i, t, e, u, v, w int32
	var x, y, z, A, B, C, j, k, l, n, D int32
	d = 0
	if l0 == d {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn17186(m, 75670648, 9682)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto c
	}
	q = *(*int32)(unsafe.Add(b, _consts[130]))
	if q == 0 {
		c = d
		goto c
	}
	f = *(*int32)(unsafe.Add(b, _consts[131]))
	if uint32(f) <= 255 {
		goto d
	}
	g = 0
e:
	c = g
c:
	s = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	if s&1 != 0 {
		goto f
	}
	h = c
g:
	if c != 0 {
		goto h
	}
	i = h
i:
	if l0 == i {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if t != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn17003(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16793(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16834(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn17185(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	j = l0 + 112
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(k) <= 255 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn17010(m, l0, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	r = *(*int32)(unsafe.Add(b, uint32(f<<3)+uint32(_consts[132])))
	g = r
	goto e
f:
	h = 75670480
	goto g
h:
	i = c
	goto i
j:
	m.StepsLeft = a - 1
	e = Fn16798(m, l0, 18)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
o:
	goto k
n:
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	w = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto o
l:
	*(*int32)(unsafe.Add(b, uint32(j))) = 257
	l = k << 3
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[132]))) = n
	*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[134]))) = uint8(n)
	goto m
}
func Fn16900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, q, ac, Y, ad, ae, af, Z, b, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, r, f, d, aB, g, aC, h int32
	var aD, i, j, aE, aF, aG, s, aH, aI, aJ, aK, t, aL, aM, aN, aO int32
	var u, aP, aQ, aR, aS, v, aT, aU, aV, aW, w, aX, aY, aZ, a0, x int32
	var a1, a2, a3, a4, y, a5, a6, a7, a8, z, a9, ba, bb, bc, A, bd int32
	var be, bf, bg, B, bh, bi, bj, bk, C, bl, bm, bn, bo, D, bp, bq int32
	var br, bs, E, bt, bu, bv, bw, F, bx, by, bz, bA, G, bB, bC, bD int32
	var bE, bF, bG, aa, c, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, H, k, e, bX, l, bY, n, bZ, o, p, b0 int32
	var b1, b2, I, b3, b4, b5, b6, J, b7, b8, b9, ca, K, cb, cc, cd int32
	var ce, L, cf, cg, ch, ci, N, cj, ck, cl, cm, O, cn, co, cp, cq int32
	var P, cr, cs, ct, cu, Q, cv, cw, cx, cy, R, cz, cA, cB, cC, S int32
	var cD, cE, cF, cG, T, cH, cI, cJ, cK, U, cL, cM, cN, cO, V, cP int32
	var cQ, cR, cS, W, cT, cU, cV, cW, X, cX, cY, cZ, c0, c1, c2, ag int32
	var ab, ah, ai, aj int32
	ak = m.G0
	q = ak - 16
	m.G0 = q
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = 16711935
	ad = 8
	ae = 24
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = base.I32_rotr(ac&Y, ad) | base.I32_rotr(ac, ae)&Y
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = base.I32_rotr(af&Y, ad) | base.I32_rotr(af, ae)&Y
	if l3 != 0 {
		Z = q + 8
		b = l2 + 72
		al = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		am = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		an = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		ao = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		ap = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		aq = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		ar = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		as = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		at = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		au = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		av = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		aw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		ax = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		az = *(*int32)(unsafe.Add(a, uint32(l2)))
		aA = *(*int32)(unsafe.Add(a, uint32(Z)))
		r = az ^ aA
		f = 14
		d = 1020
		aB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&d)+1024))
		g = 22
		aC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(g)%32))&d)))
		h = 6
		aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(h)%32))&d)+2048))
		i = 255
		j = 2
		aE = *(*int32)(unsafe.Add(a, uint32(b+r&i<<(uint(j)%32))+3072))
		aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		aG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
		s = aB + aC ^ aD + aE ^ (aF ^ aG)
		aH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&d)+1024))
		aI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(g)%32))&d)))
		aJ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(h)%32))&d)+2048))
		aK = *(*int32)(unsafe.Add(a, uint32(b+s&i<<(uint(j)%32))+3072))
		t = ay ^ (aH + aI ^ aJ + aK) ^ r
		aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&d)+1024))
		aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(g)%32))&d)))
		aN = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(h)%32))&d)+2048))
		aO = *(*int32)(unsafe.Add(a, uint32(b+t&i<<(uint(j)%32))+3072))
		u = ax ^ (aL + aM ^ aN + aO) ^ s
		aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&d)+1024))
		aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(g)%32))&d)))
		aR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(h)%32))&d)+2048))
		aS = *(*int32)(unsafe.Add(a, uint32(b+u&i<<(uint(j)%32))+3072))
		v = aw ^ (aP + aQ ^ aR + aS) ^ t
		aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&d)+1024))
		aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(g)%32))&d)))
		aV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(h)%32))&d)+2048))
		aW = *(*int32)(unsafe.Add(a, uint32(b+v&i<<(uint(j)%32))+3072))
		w = av ^ (aT + aU ^ aV + aW) ^ u
		aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&d)+1024))
		aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(g)%32))&d)))
		aZ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(h)%32))&d)+2048))
		a0 = *(*int32)(unsafe.Add(a, uint32(b+w&i<<(uint(j)%32))+3072))
		x = au ^ (aX + aY ^ aZ + a0) ^ v
		a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&d)+1024))
		a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(g)%32))&d)))
		a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(h)%32))&d)+2048))
		a4 = *(*int32)(unsafe.Add(a, uint32(b+x&i<<(uint(j)%32))+3072))
		y = at ^ (a1 + a2 ^ a3 + a4) ^ w
		a5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&d)+1024))
		a6 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(g)%32))&d)))
		a7 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(h)%32))&d)+2048))
		a8 = *(*int32)(unsafe.Add(a, uint32(b+y&i<<(uint(j)%32))+3072))
		z = as ^ (a5 + a6 ^ a7 + a8) ^ x
		a9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(f)%32))&d)+1024))
		ba = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(g)%32))&d)))
		bb = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(h)%32))&d)+2048))
		bc = *(*int32)(unsafe.Add(a, uint32(b+z&i<<(uint(j)%32))+3072))
		A = ar ^ (a9 + ba ^ bb + bc) ^ y
		bd = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(f)%32))&d)+1024))
		be = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(g)%32))&d)))
		bf = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(h)%32))&d)+2048))
		bg = *(*int32)(unsafe.Add(a, uint32(b+A&i<<(uint(j)%32))+3072))
		B = aq ^ (bd + be ^ bf + bg) ^ z
		bh = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(f)%32))&d)+1024))
		bi = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(g)%32))&d)))
		bj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(h)%32))&d)+2048))
		bk = *(*int32)(unsafe.Add(a, uint32(b+B&i<<(uint(j)%32))+3072))
		C = ap ^ (bh + bi ^ bj + bk) ^ A
		bl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(f)%32))&d)+1024))
		bm = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(g)%32))&d)))
		bn = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(h)%32))&d)+2048))
		bo = *(*int32)(unsafe.Add(a, uint32(b+C&i<<(uint(j)%32))+3072))
		D = ao ^ (bl + bm ^ bn + bo) ^ B
		bp = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(f)%32))&d)+1024))
		bq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(g)%32))&d)))
		br = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(h)%32))&d)+2048))
		bs = *(*int32)(unsafe.Add(a, uint32(b+D&i<<(uint(j)%32))+3072))
		E = an ^ (bp + bq ^ br + bs) ^ C
		bt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(f)%32))&d)+1024))
		bu = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(g)%32))&d)))
		bv = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(h)%32))&d)+2048))
		bw = *(*int32)(unsafe.Add(a, uint32(b+E&i<<(uint(j)%32))+3072))
		F = am ^ (bt + bu ^ bv + bw) ^ D
		bx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(f)%32))&d)+1024))
		by = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(g)%32))&d)))
		bz = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(h)%32))&d)+2048))
		bA = *(*int32)(unsafe.Add(a, uint32(b+F&i<<(uint(j)%32))+3072))
		G = al ^ (bx + by ^ bz + bA) ^ E
		bB = *(*int32)(unsafe.Add(a, uint32(b+G&i<<(uint(j)%32))+3072))
		bC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(h)%32))&d)+2048))
		bD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(f)%32))&d)+1024))
		bE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(g)%32))&d)))
		bF = *(*int32)(unsafe.Add(a, uint32(l2)+64))
		bG = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		*(*int32)(unsafe.Add(a, uint32(Z))) = bG ^ G
		*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bF ^ (bB + (bC ^ (bE + bD))) ^ F
	} else {
		aa = q + 8
		c = l2 + 72
		bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		bI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		bJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		bK = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		bL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		bM = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		bN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		bO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		bP = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		bQ = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		bR = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		bS = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		bT = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		bU = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		bV = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		bW = *(*int32)(unsafe.Add(a, uint32(aa)))
		H = bV ^ bW
		k = 14
		e = 1020
		bX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(H)>>(uint(k)%32))&e)+1024))
		l = 22
		bY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(H)>>(uint(l)%32))&e)))
		n = 6
		bZ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(H)>>(uint(n)%32))&e)+2048))
		o = 255
		p = 2
		b0 = *(*int32)(unsafe.Add(a, uint32(c+H&o<<(uint(p)%32))+3072))
		b1 = *(*int32)(unsafe.Add(a, uint32(l2)+64))
		b2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
		I = bX + bY ^ bZ + b0 ^ (b1 ^ b2)
		b3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(I)>>(uint(k)%32))&e)+1024))
		b4 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(I)>>(uint(l)%32))&e)))
		b5 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(I)>>(uint(n)%32))&e)+2048))
		b6 = *(*int32)(unsafe.Add(a, uint32(c+I&o<<(uint(p)%32))+3072))
		J = bU ^ (b3 + b4 ^ b5 + b6) ^ H
		b7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(J)>>(uint(k)%32))&e)+1024))
		b8 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(J)>>(uint(l)%32))&e)))
		b9 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(J)>>(uint(n)%32))&e)+2048))
		ca = *(*int32)(unsafe.Add(a, uint32(c+J&o<<(uint(p)%32))+3072))
		K = bT ^ (b7 + b8 ^ b9 + ca) ^ I
		cb = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(K)>>(uint(k)%32))&e)+1024))
		cc = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(K)>>(uint(l)%32))&e)))
		cd = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(K)>>(uint(n)%32))&e)+2048))
		ce = *(*int32)(unsafe.Add(a, uint32(c+K&o<<(uint(p)%32))+3072))
		L = bS ^ (cb + cc ^ cd + ce) ^ J
		cf = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(L)>>(uint(k)%32))&e)+1024))
		cg = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(L)>>(uint(l)%32))&e)))
		ch = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(L)>>(uint(n)%32))&e)+2048))
		ci = *(*int32)(unsafe.Add(a, uint32(c+L&o<<(uint(p)%32))+3072))
		N = bR ^ (cf + cg ^ ch + ci) ^ K
		cj = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(N)>>(uint(k)%32))&e)+1024))
		ck = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(N)>>(uint(l)%32))&e)))
		cl = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(N)>>(uint(n)%32))&e)+2048))
		cm = *(*int32)(unsafe.Add(a, uint32(c+N&o<<(uint(p)%32))+3072))
		O = bQ ^ (cj + ck ^ cl + cm) ^ L
		cn = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(k)%32))&e)+1024))
		co = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(l)%32))&e)))
		cp = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(n)%32))&e)+2048))
		cq = *(*int32)(unsafe.Add(a, uint32(c+O&o<<(uint(p)%32))+3072))
		P = bP ^ (cn + co ^ cp + cq) ^ N
		cr = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(k)%32))&e)+1024))
		cs = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(l)%32))&e)))
		ct = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(n)%32))&e)+2048))
		cu = *(*int32)(unsafe.Add(a, uint32(c+P&o<<(uint(p)%32))+3072))
		Q = bO ^ (cr + cs ^ ct + cu) ^ O
		cv = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(k)%32))&e)+1024))
		cw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(l)%32))&e)))
		cx = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(n)%32))&e)+2048))
		cy = *(*int32)(unsafe.Add(a, uint32(c+Q&o<<(uint(p)%32))+3072))
		R = bN ^ (cv + cw ^ cx + cy) ^ P
		cz = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(k)%32))&e)+1024))
		cA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(l)%32))&e)))
		cB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(n)%32))&e)+2048))
		cC = *(*int32)(unsafe.Add(a, uint32(c+R&o<<(uint(p)%32))+3072))
		S = bM ^ (cz + cA ^ cB + cC) ^ Q
		cD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(k)%32))&e)+1024))
		cE = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(l)%32))&e)))
		cF = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(n)%32))&e)+2048))
		cG = *(*int32)(unsafe.Add(a, uint32(c+S&o<<(uint(p)%32))+3072))
		T = bL ^ (cD + cE ^ cF + cG) ^ R
		cH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(k)%32))&e)+1024))
		cI = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(l)%32))&e)))
		cJ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(n)%32))&e)+2048))
		cK = *(*int32)(unsafe.Add(a, uint32(c+T&o<<(uint(p)%32))+3072))
		U = bK ^ (cH + cI ^ cJ + cK) ^ S
		cL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(k)%32))&e)+1024))
		cM = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(l)%32))&e)))
		cN = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(n)%32))&e)+2048))
		cO = *(*int32)(unsafe.Add(a, uint32(c+U&o<<(uint(p)%32))+3072))
		V = bJ ^ (cL + cM ^ cN + cO) ^ T
		cP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(k)%32))&e)+1024))
		cQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(l)%32))&e)))
		cR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(n)%32))&e)+2048))
		cS = *(*int32)(unsafe.Add(a, uint32(c+V&o<<(uint(p)%32))+3072))
		W = bI ^ (cP + cQ ^ cR + cS) ^ U
		cT = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(k)%32))&e)+1024))
		cU = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(l)%32))&e)))
		cV = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(n)%32))&e)+2048))
		cW = *(*int32)(unsafe.Add(a, uint32(c+W&o<<(uint(p)%32))+3072))
		X = bH ^ (cT + cU ^ cV + cW) ^ V
		cX = *(*int32)(unsafe.Add(a, uint32(c+X&o<<(uint(p)%32))+3072))
		cY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(n)%32))&e)+2048))
		cZ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(k)%32))&e)+1024))
		c0 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(l)%32))&e)))
		c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(aa))) = c2 ^ X
		*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c1 ^ (cX + (cY ^ (c0 + cZ))) ^ W
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = 16711935
	ah = 8
	ai = 24
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(ag&ab, ah) | base.I32_rotr(ag, ai)&ab
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(aj&ab, ah) | base.I32_rotr(aj, ai)&ab
	m.G0 = q + 16
	return
}
func Fn16912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, q, aq, r, ar, as, at, s, au, a5, a6, t, d, b, a7, a8 int32
	var a9, ba, bb, bc, e, bd, f, g, be, h, bf, av, bg, bh, u, bi int32
	var bj, bk, bl, aw, bm, v, bn, bo, bp, bq, ax, br, bs, w, bt, bu int32
	var bv, bw, ay, bx, by, x, bz, bA, bB, bC, az, bD, y, bE, bF, bG int32
	var bH, aA, bI, bJ, z, bK, bL, bM, bN, aB, bO, bP, A, bQ, bR, bS int32
	var bT, aC, bU, B, bV, bW, bX, bY, aD, bZ, b0, C, b1, b2, b3, b4 int32
	var aE, b5, b6, D, b7, b8, b9, ca, am, cb, E, cc, cd, ce, cf, an int32
	var cg, ch, ci, F, G, i, cj, ck, H, cl, I, J, cm, K, cn, aF int32
	var co, cp, L, cq, cr, cs, ct, aG, cu, N, cv, cw, cx, cy, aH, cz int32
	var cA, O, cB, cC, cD, cE, aI, aJ, P, ao, aK, cF, cG, cH, Q, R int32
	var j, cI, cJ, S, cK, T, U, cL, V, cM, aL, cN, W, cO, cP, cQ int32
	var cR, aM, cS, cT, X, cU, cV, cW, cX, aN, cY, cZ, Y, c0, c1, c2 int32
	var c3, ap, aO, c4, c5, c6, c7, c8, c9, da, Z, k, c, db, l, n int32
	var dc, o, dd, p, de, aP, df, dg, aa, dh, di, dj, dk, aQ, dl, dm int32
	var ab, dn, do, dp, dq, aR, dr, ac, ds, dt, du, dv, aS, dw, dx, ad int32
	var dy, dz, dA, dB, aT, dC, dD, ae, dE, dF, dG, dH, aU, dI, af, dJ int32
	var dK, dL, dM, aV, dN, dO, ag, dP, dQ, dR, dS, aW, dT, dU, ah, dV int32
	var dW, dX, dY, aX, dZ, ai, d0, d1, d2, d3, aY, d4, d5, aj, d6, d7 int32
	var d8, d9, aZ, ak, ea, eb, ec, ed, a0, al, a1, a2, a3 int32
	a4 = m.G0
	q = a4 - 16
	m.G0 = q
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 16711935
	ar = 8
	as = 24
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = base.I32_rotr(aq&r, ar) | base.I32_rotr(aq, as)&r
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = base.I32_rotr(at&r, ar) | base.I32_rotr(at, as)&r
	if l3 != 0 {
		s = q + 8
		au = *(*int32)(unsafe.Add(a, uint32(s)+4))
		a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
		a6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		t = base.I32_rotl(au+a5, a6)
		d = 6
		b = 1020
		a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[135])))
		a8 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
		a9 = *(*int32)(unsafe.Add(a, uint32(l2)+64))
		ba = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		bb = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		bc = *(*int32)(unsafe.Add(a, uint32(s)))
		e = 14
		bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[136])))
		f = 255
		g = 2
		be = *(*int32)(unsafe.Add(a, uint32(t&f<<(uint(g)%32))+uint32(_consts[137])))
		h = 22
		bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[138])))
		av = bc ^ (bd + (be ^ a7 - bf))
		bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		bh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		u = base.I32_rotl(av^bg, bh)
		bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[136])))
		bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bl = *(*int32)(unsafe.Add(a, uint32(u&f<<(uint(g)%32))+uint32(_consts[137])))
		aw = au ^ (bi ^ (bj + (bk - bl)))
		bm = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		v = base.I32_rotl(bb-aw, bm)
		bn = *(*int32)(unsafe.Add(a, uint32(v&f<<(uint(g)%32))+uint32(_consts[137])))
		bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(e)%32))&b)+uint32(_consts[136])))
		ax = bn + bo ^ bp - bq ^ av
		br = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		bs = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		w = base.I32_rotl(ax+br, bs)
		bt = *(*int32)(unsafe.Add(a, uint32(w&f<<(uint(g)%32))+uint32(_consts[137])))
		bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[136])))
		ay = bt ^ bu - bv + bw ^ aw
		bx = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		by = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		x = base.I32_rotl(ay^bx, by)
		bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[136])))
		bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bC = *(*int32)(unsafe.Add(a, uint32(x&f<<(uint(g)%32))+uint32(_consts[137])))
		az = bz ^ (bA + (bB - bC)) ^ ax
		bD = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		y = base.I32_rotl(ba-az, bD)
		bE = *(*int32)(unsafe.Add(a, uint32(y&f<<(uint(g)%32))+uint32(_consts[137])))
		bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(e)%32))&b)+uint32(_consts[136])))
		aA = bE + bF ^ bG - bH ^ ay
		bI = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		bJ = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		z = base.I32_rotl(aA+bI, bJ)
		bK = *(*int32)(unsafe.Add(a, uint32(z&f<<(uint(g)%32))+uint32(_consts[137])))
		bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[136])))
		aB = bK ^ bL - bM + bN ^ az
		bO = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		bP = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		A = base.I32_rotl(aB^bO, bP)
		bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&b)+uint32(_consts[136])))
		bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bT = *(*int32)(unsafe.Add(a, uint32(A&f<<(uint(g)%32))+uint32(_consts[137])))
		aC = bQ ^ (bR + (bS - bT)) ^ aA
		bU = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		B = base.I32_rotl(a9-aC, bU)
		bV = *(*int32)(unsafe.Add(a, uint32(B&f<<(uint(g)%32))+uint32(_consts[137])))
		bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[135])))
		bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[138])))
		bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[136])))
		aD = bV + bW ^ bX - bY ^ aB
		bZ = *(*int32)(unsafe.Add(a, uint32(l2)+72))
		b0 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
		C = base.I32_rotl(aD+bZ, b0)
		b1 = *(*int32)(unsafe.Add(a, uint32(C&f<<(uint(g)%32))+uint32(_consts[137])))
		b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[135])))
		b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&b)+uint32(_consts[138])))
		b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[136])))
		aE = b1 ^ b2 - b3 + b4 ^ aC
		b5 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
		b6 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
		D = base.I32_rotl(aE^b5, b6)
		b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[136])))
		b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&b)+uint32(_consts[138])))
		b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(d)%32))&b)+uint32(_consts[135])))
		ca = *(*int32)(unsafe.Add(a, uint32(D&f<<(uint(g)%32))+uint32(_consts[137])))
		am = b7 ^ (b8 + (b9 - ca)) ^ aD
		cb = *(*int32)(unsafe.Add(a, uint32(l2)+92))
		E = base.I32_rotl(a8-am, cb)
		cc = *(*int32)(unsafe.Add(a, uint32(E&f<<(uint(g)%32))+uint32(_consts[137])))
		cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(d)%32))&b)+uint32(_consts[135])))
		ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(h)%32))&b)+uint32(_consts[138])))
		cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&b)+uint32(_consts[136])))
		an = cc + cd ^ ce - cf ^ aE
		cg = *(*int32)(unsafe.Add(a, uint32(l2)+128))
		if cg != 0 {
			aI = am
			aJ = an
		} else {
			ch = *(*int32)(unsafe.Add(a, uint32(l2)+96))
			ci = *(*int32)(unsafe.Add(a, uint32(l2)+100))
			F = base.I32_rotl(ch+an, ci)
			G = 6
			i = 1020
			cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(G)%32))&i)+uint32(_consts[135])))
			ck = *(*int32)(unsafe.Add(a, uint32(l2)+112))
			H = 14
			cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(H)%32))&i)+uint32(_consts[136])))
			I = 255
			J = 2
			cm = *(*int32)(unsafe.Add(a, uint32(F&I<<(uint(J)%32))+uint32(_consts[137])))
			K = 22
			cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(K)%32))&i)+uint32(_consts[138])))
			aF = cl + (cm ^ cj - cn) ^ am
			co = *(*int32)(unsafe.Add(a, uint32(l2)+104))
			cp = *(*int32)(unsafe.Add(a, uint32(l2)+108))
			L = base.I32_rotl(aF^co, cp)
			cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(H)%32))&i)+uint32(_consts[136])))
			cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&i)+uint32(_consts[138])))
			cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(G)%32))&i)+uint32(_consts[135])))
			ct = *(*int32)(unsafe.Add(a, uint32(L&I<<(uint(J)%32))+uint32(_consts[137])))
			aG = an ^ (cq ^ (cr + (cs - ct)))
			cu = *(*int32)(unsafe.Add(a, uint32(l2)+116))
			N = base.I32_rotl(ck-aG, cu)
			cv = *(*int32)(unsafe.Add(a, uint32(N&I<<(uint(J)%32))+uint32(_consts[137])))
			cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(G)%32))&i)+uint32(_consts[135])))
			cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(K)%32))&i)+uint32(_consts[138])))
			cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(H)%32))&i)+uint32(_consts[136])))
			aH = cv + cw ^ cx - cy ^ aF
			cz = *(*int32)(unsafe.Add(a, uint32(l2)+120))
			cA = *(*int32)(unsafe.Add(a, uint32(l2)+124))
			O = base.I32_rotl(aH+cz, cA)
			cB = *(*int32)(unsafe.Add(a, uint32(O&I<<(uint(J)%32))+uint32(_consts[137])))
			cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(G)%32))&i)+uint32(_consts[135])))
			cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&i)+uint32(_consts[138])))
			cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(H)%32))&i)+uint32(_consts[136])))
			aI = aH
			aJ = cB ^ cC - cD + cE ^ aG
		}
		*(*int32)(unsafe.Add(a, uint32(s))) = aJ
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = aI
	} else {
		P = q + 8
		ao = *(*int32)(unsafe.Add(a, uint32(P)+4))
		aK = *(*int32)(unsafe.Add(a, uint32(P)))
		cF = *(*int32)(unsafe.Add(a, uint32(l2)+128))
		if cF == 0 {
			cG = *(*int32)(unsafe.Add(a, uint32(l2)+120))
			cH = *(*int32)(unsafe.Add(a, uint32(l2)+124))
			Q = base.I32_rotl(cG+ao, cH)
			R = 6
			j = 1020
			cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&j)+uint32(_consts[135])))
			cJ = *(*int32)(unsafe.Add(a, uint32(l2)+112))
			S = 14
			cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(S)%32))&j)+uint32(_consts[136])))
			T = 255
			U = 2
			cL = *(*int32)(unsafe.Add(a, uint32(Q&T<<(uint(U)%32))+uint32(_consts[137])))
			V = 22
			cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(V)%32))&j)+uint32(_consts[138])))
			aL = cK + (cL ^ cI - cM) ^ aK
			cN = *(*int32)(unsafe.Add(a, uint32(l2)+116))
			W = base.I32_rotl(cJ-aL, cN)
			cO = *(*int32)(unsafe.Add(a, uint32(W&T<<(uint(U)%32))+uint32(_consts[137])))
			cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&j)+uint32(_consts[135])))
			cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&j)+uint32(_consts[138])))
			cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&j)+uint32(_consts[136])))
			aM = ao ^ (cO + cP ^ cQ - cR)
			cS = *(*int32)(unsafe.Add(a, uint32(l2)+104))
			cT = *(*int32)(unsafe.Add(a, uint32(l2)+108))
			X = base.I32_rotl(aM^cS, cT)
			cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&j)+uint32(_consts[136])))
			cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(V)%32))&j)+uint32(_consts[138])))
			cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(R)%32))&j)+uint32(_consts[135])))
			cX = *(*int32)(unsafe.Add(a, uint32(X&T<<(uint(U)%32))+uint32(_consts[137])))
			aN = cU ^ (cV + (cW - cX)) ^ aL
			cY = *(*int32)(unsafe.Add(a, uint32(l2)+96))
			cZ = *(*int32)(unsafe.Add(a, uint32(l2)+100))
			Y = base.I32_rotl(aN+cY, cZ)
			c0 = *(*int32)(unsafe.Add(a, uint32(Y&T<<(uint(U)%32))+uint32(_consts[137])))
			c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(R)%32))&j)+uint32(_consts[135])))
			c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&j)+uint32(_consts[138])))
			c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(S)%32))&j)+uint32(_consts[136])))
			ap = c0 ^ c1 - c2 + c3 ^ aM
			aO = aN
		} else {
			ap = ao
			aO = aK
		}
		c4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
		c6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		c7 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		c8 = *(*int32)(unsafe.Add(a, uint32(l2)+64))
		c9 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
		da = *(*int32)(unsafe.Add(a, uint32(l2)+92))
		Z = base.I32_rotl(c9-ap, da)
		k = 6
		c = 1020
		db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(k)%32))&c)+uint32(_consts[135])))
		l = 255
		n = 2
		dc = *(*int32)(unsafe.Add(a, uint32(Z&l<<(uint(n)%32))+uint32(_consts[137])))
		o = 22
		dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(o)%32))&c)+uint32(_consts[138])))
		p = 14
		de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aP = aO ^ (db + dc ^ dd - de)
		df = *(*int32)(unsafe.Add(a, uint32(l2)+80))
		dg = *(*int32)(unsafe.Add(a, uint32(l2)+84))
		aa = base.I32_rotl(aP^df, dg)
		dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(p)%32))&c)+uint32(_consts[136])))
		di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dk = *(*int32)(unsafe.Add(a, uint32(aa&l<<(uint(n)%32))+uint32(_consts[137])))
		aQ = ap ^ (dh ^ (di + (dj - dk)))
		dl = *(*int32)(unsafe.Add(a, uint32(l2)+72))
		dm = *(*int32)(unsafe.Add(a, uint32(l2)+76))
		ab = base.I32_rotl(aQ+dl, dm)
		dn = *(*int32)(unsafe.Add(a, uint32(ab&l<<(uint(n)%32))+uint32(_consts[137])))
		do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aR = dn ^ do - dp + dq ^ aP
		dr = *(*int32)(unsafe.Add(a, uint32(l2)+68))
		ac = base.I32_rotl(c8-aR, dr)
		ds = *(*int32)(unsafe.Add(a, uint32(ac&l<<(uint(n)%32))+uint32(_consts[137])))
		dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(k)%32))&c)+uint32(_consts[135])))
		du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aS = ds + dt ^ du - dv ^ aQ
		dw = *(*int32)(unsafe.Add(a, uint32(l2)+56))
		dx = *(*int32)(unsafe.Add(a, uint32(l2)+60))
		ad = base.I32_rotl(aS^dw, dx)
		dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(p)%32))&c)+uint32(_consts[136])))
		dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dB = *(*int32)(unsafe.Add(a, uint32(ad&l<<(uint(n)%32))+uint32(_consts[137])))
		aT = dy ^ (dz + (dA - dB)) ^ aR
		dC = *(*int32)(unsafe.Add(a, uint32(l2)+48))
		dD = *(*int32)(unsafe.Add(a, uint32(l2)+52))
		ae = base.I32_rotl(aT+dC, dD)
		dE = *(*int32)(unsafe.Add(a, uint32(ae&l<<(uint(n)%32))+uint32(_consts[137])))
		dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aU = dE ^ dF - dG + dH ^ aS
		dI = *(*int32)(unsafe.Add(a, uint32(l2)+44))
		af = base.I32_rotl(c7-aU, dI)
		dJ = *(*int32)(unsafe.Add(a, uint32(af&l<<(uint(n)%32))+uint32(_consts[137])))
		dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aV = dJ + dK ^ dL - dM ^ aT
		dN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		dO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		ag = base.I32_rotl(aV^dN, dO)
		dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(p)%32))&c)+uint32(_consts[136])))
		dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dS = *(*int32)(unsafe.Add(a, uint32(ag&l<<(uint(n)%32))+uint32(_consts[137])))
		aW = dP ^ (dQ + (dR - dS)) ^ aU
		dT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
		dU = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		ah = base.I32_rotl(aW+dT, dU)
		dV = *(*int32)(unsafe.Add(a, uint32(ah&l<<(uint(n)%32))+uint32(_consts[137])))
		dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(k)%32))&c)+uint32(_consts[135])))
		dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(o)%32))&c)+uint32(_consts[138])))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aX = dV ^ dW - dX + dY ^ aV
		dZ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		ai = base.I32_rotl(c6-aX, dZ)
		d0 = *(*int32)(unsafe.Add(a, uint32(ai&l<<(uint(n)%32))+uint32(_consts[137])))
		d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(k)%32))&c)+uint32(_consts[135])))
		d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(o)%32))&c)+uint32(_consts[138])))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(p)%32))&c)+uint32(_consts[136])))
		aY = d0 + d1 ^ d2 - d3 ^ aW
		d4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		d5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		aj = base.I32_rotl(aY^d4, d5)
		d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(p)%32))&c)+uint32(_consts[136])))
		d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(o)%32))&c)+uint32(_consts[138])))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(k)%32))&c)+uint32(_consts[135])))
		d9 = *(*int32)(unsafe.Add(a, uint32(aj&l<<(uint(n)%32))+uint32(_consts[137])))
		aZ = d6 ^ (d7 + (d8 - d9)) ^ aX
		*(*int32)(unsafe.Add(a, uint32(P)+4)) = aZ
		ak = base.I32_rotl(aZ+c5, c4)
		ea = *(*int32)(unsafe.Add(a, uint32(ak&l<<(uint(n)%32))+uint32(_consts[137])))
		eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(k)%32))&c)+uint32(_consts[135])))
		ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(o)%32))&c)+uint32(_consts[138])))
		ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(p)%32))&c)+uint32(_consts[136])))
		*(*int32)(unsafe.Add(a, uint32(P))) = ea ^ eb - ec + ed ^ aY
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = 16711935
	a1 = 8
	a2 = 24
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(a0&al, a1) | base.I32_rotr(a0, a2)&al
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(a3&al, a1) | base.I32_rotr(a3, a2)&al
	m.G0 = q + 16
	return
}
func Fn17060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, j, f, k, c, l, g, n, o, p, q, r, h int32
	d = 0
	if l2|base.B2i32(l3 == d) != 0 {
		goto b
	}
	e = 1
c:
	if e != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn17007(m, 40, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a
	return h
b:
	e = base.B2i32(l0 == d) | base.B2i32(l1 == d)
	goto c
d:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8660305)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 786690, f, f)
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
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	g = int32(uint32(l3+7) >> 3)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = n + g
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	p = Fn17713(m, o, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if !(p <= 0) {
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = l2
		h = 1
		goto f
	}
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn17197(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var r, bf, ce, bg, bW, cf, cg, ch, ci, b, bX, p, s, Z, bh, bi int32
	var bj, bk, bl, bm, bn, bo, i, aa, aF, ab, k, ac, aG, ad, ae, bp int32
	var bq, br, af, ag, ah, ai, bs, bt, bu, aj, ak, al, am, bv, bw, bx int32
	var an, t, u, d, v, aH, w, l, x, aI, y, z, A, B, C, D int32
	var E, F, G, H, ao, by, bz, bY, e, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, bZ, bA, b0, b1, b2, b3, b4, bB, b5 int32
	var cj, ck, cl, cm, c, b6, q, I, ap, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, j, aq, aX, ar, n, as, aY, at, au, bK, bL, bM, av, aw, ax int32
	var ay, bN, bO, bP, az, aA, aB, aC, bQ, bR, bS, aD, J, K, f, L int32
	var aZ, N, o, O, a0, P, Q, R, S, T, U, V, W, X, Y, aE int32
	var bT, bU, b7, g, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, b8, bV, b9, ca, cb, cc, cd, cn, co, cp, cq, cr int32
	var cs int64
	r = l1 + 24
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ce = 128
	*(*uint8)(unsafe.Add(a, uint32(r+bf))) = uint8(ce)
	bg = bf + 1
	if uint32(bg) < 57 {
		bB = bg
	} else {
		bW = 63 - bf
		if bW != 0 {
			base.MemoryFill(m, r+bg, int32(0), bW)
		} else {
		}
		cf = *(*int32)(unsafe.Add(a, uint32(l1)))
		cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		b = r
		bX = 1
		p = cg
		s = ch
		Z = ci
		bh = cf
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			bi = *(*int32)(unsafe.Add(a, uint32(b+12)))
			bj = *(*int32)(unsafe.Add(a, uint32(b+4)))
			bk = *(*int32)(unsafe.Add(a, uint32(b+8)))
			bl = *(*int32)(unsafe.Add(a, uint32(b)))
			bm = *(*int32)(unsafe.Add(a, uint32(b+48)))
			bn = *(*int32)(unsafe.Add(a, uint32(b+32)))
			bo = *(*int32)(unsafe.Add(a, uint32(b+16)))
			i = 3
			aa = base.I32_rotl(bl+((s^Z)&p^Z+bh), i)
			aF = 7
			ab = base.I32_rotl(Z+bj+(aa&(p^s)^s), aF)
			k = 11
			ac = base.I32_rotl(s+bk+(ab&(aa^p)^p), k)
			aG = 19
			ad = base.I32_rotl(p+bi+(ac&(aa^ab)^aa), aG)
			ae = base.I32_rotl(bo+aa+(ad&(ac^ab)^ab), i)
			bp = *(*int32)(unsafe.Add(a, uint32(b+28)))
			bq = *(*int32)(unsafe.Add(a, uint32(b+24)))
			br = *(*int32)(unsafe.Add(a, uint32(b+20)))
			af = base.I32_rotl(br+ab+(ae&(ad^ac)^ac), aF)
			ag = base.I32_rotl(bq+ac+(af&(ad^ae)^ad), k)
			ah = base.I32_rotl(bp+ad+(ag&(af^ae)^ae), aG)
			ai = base.I32_rotl(bn+ae+(ah&(ag^af)^af), i)
			bs = *(*int32)(unsafe.Add(a, uint32(b+44)))
			bt = *(*int32)(unsafe.Add(a, uint32(b+40)))
			bu = *(*int32)(unsafe.Add(a, uint32(b+36)))
			aj = base.I32_rotl(af+bu+(ai&(ag^ah)^ag), aF)
			ak = base.I32_rotl(bt+ag+(aj&(ah^ai)^ah), k)
			al = base.I32_rotl(bs+ah+(ak&(aj^ai)^ai), aG)
			am = base.I32_rotl(bm+ai+(al&(aj^ak)^aj), i)
			bv = *(*int32)(unsafe.Add(a, uint32(b+60)))
			bw = *(*int32)(unsafe.Add(a, uint32(b+56)))
			bx = *(*int32)(unsafe.Add(a, uint32(b+52)))
			an = base.I32_rotl(aj+bx+(am&(al^ak)^ak), aF)
			t = base.I32_rotl(bw+ak+(an&(al^am)^al), k)
			u = base.I32_rotl(bv+al+(t&(am^an)^am), aG)
			d = 1518500249
			v = base.I32_rotl(bl+am+(u&(t|an)|t&an)+d, i)
			aH = 5
			w = base.I32_rotl(an+bo+(v&(t|u)|t&u)+d, aH)
			l = 9
			x = base.I32_rotl(t+bn+(w&(v|u)|v&u)+d, l)
			aI = 13
			y = base.I32_rotl(u+bm+(x&(w|v)|w&v)+d, aI)
			z = base.I32_rotl(bj+v+(y&(w|x)|w&x)+d, i)
			A = base.I32_rotl(w+br+(z&(y|x)|y&x)+d, aH)
			B = base.I32_rotl(x+bu+(A&(y|z)|y&z)+d, l)
			C = base.I32_rotl(y+bx+(B&(A|z)|A&z)+d, aI)
			D = base.I32_rotl(bk+z+(C&(A|B)|A&B)+d, i)
			E = base.I32_rotl(A+bq+(D&(C|B)|C&B)+d, aH)
			F = base.I32_rotl(B+bt+(E&(C|D)|C&D)+d, l)
			G = base.I32_rotl(C+bw+(F&(E|D)|E&D)+d, aI)
			H = base.I32_rotl(bi+D+(G&(E|F)|E&F)+d, i)
			ao = base.I32_rotl(E+bp+(H&(G|F)|G&F)+d, aH)
			by = base.I32_rotl(F+bs+(ao&(G|H)|G&H)+d, l)
			bz = base.I32_rotl(G+bv+(by&(ao|H)|ao&H)+d, aI)
			bY = bz ^ by
			e = 1859775393
			aJ = base.I32_rotl(bl+H+(bY^ao)+e, i)
			aK = base.I32_rotl(ao+bn+(aJ^bY)+e, l)
			aL = base.I32_rotl(by+bo+(aK^(aJ^bz))+e, k)
			aM = 15
			aN = base.I32_rotl(bz+bm+(aK^aJ^aL)+e, aM)
			aO = base.I32_rotl(bk+aJ+(aL^aK^aN)+e, i)
			aP = base.I32_rotl(aK+bt+(aL^aN^aO)+e, l)
			aQ = base.I32_rotl(aL+bq+(aP^(aN^aO))+e, k)
			aR = base.I32_rotl(aN+bw+(aP^aO^aQ)+e, aM)
			aS = base.I32_rotl(bj+aO+(aQ^aP^aR)+e, i)
			aT = base.I32_rotl(aP+bu+(aQ^aR^aS)+e, l)
			aU = base.I32_rotl(aQ+br+(aT^(aR^aS))+e, k)
			aV = base.I32_rotl(aR+bx+(aT^aS^aU)+e, aM)
			aW = base.I32_rotl(bi+aS+(aU^aT^aV)+e, i)
			bZ = bh + aW
			*(*int32)(unsafe.Add(a, uint32(l1))) = bZ
			bA = base.I32_rotl(aT+bs+(aU^aV^aW)+e, l)
			b0 = bA + Z
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b0
			b1 = base.I32_rotl(aU+bp+(aV^aW^bA)+e, k)
			b2 = b1 + s
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b2
			b3 = base.I32_rotl(aV+bv+(bA^aW^b1)+e, aM) + p
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b3
			b4 = bX - 1
			if b4 != 0 {
				b = b - -64
				bX = b4
				p = b3
				s = b2
				Z = b0
				bh = bZ
				continue
			}
			break
			break
		}
		bB = 0
	}
	b5 = 56 - bB
	if b5 != 0 {
		base.MemoryFill(m, r+bB, int32(0), b5)
	} else {
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = cs
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = r
	b6 = 1
	q = ck
	I = cl
	ap = cm
	bC = cj
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
		bE = *(*int32)(unsafe.Add(a, uint32(c+4)))
		bF = *(*int32)(unsafe.Add(a, uint32(c+8)))
		bG = *(*int32)(unsafe.Add(a, uint32(c)))
		bH = *(*int32)(unsafe.Add(a, uint32(c+48)))
		bI = *(*int32)(unsafe.Add(a, uint32(c+32)))
		bJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
		j = 3
		aq = base.I32_rotl(bG+((I^ap)&q^ap+bC), j)
		aX = 7
		ar = base.I32_rotl(ap+bE+(aq&(q^I)^I), aX)
		n = 11
		as = base.I32_rotl(I+bF+(ar&(aq^q)^q), n)
		aY = 19
		at = base.I32_rotl(q+bD+(as&(aq^ar)^aq), aY)
		au = base.I32_rotl(bJ+aq+(at&(as^ar)^ar), j)
		bK = *(*int32)(unsafe.Add(a, uint32(c+28)))
		bL = *(*int32)(unsafe.Add(a, uint32(c+24)))
		bM = *(*int32)(unsafe.Add(a, uint32(c+20)))
		av = base.I32_rotl(bM+ar+(au&(at^as)^as), aX)
		aw = base.I32_rotl(bL+as+(av&(at^au)^at), n)
		ax = base.I32_rotl(bK+at+(aw&(av^au)^au), aY)
		ay = base.I32_rotl(bI+au+(ax&(aw^av)^av), j)
		bN = *(*int32)(unsafe.Add(a, uint32(c+44)))
		bO = *(*int32)(unsafe.Add(a, uint32(c+40)))
		bP = *(*int32)(unsafe.Add(a, uint32(c+36)))
		az = base.I32_rotl(av+bP+(ay&(aw^ax)^aw), aX)
		aA = base.I32_rotl(bO+aw+(az&(ax^ay)^ax), n)
		aB = base.I32_rotl(bN+ax+(aA&(az^ay)^ay), aY)
		aC = base.I32_rotl(bH+ay+(aB&(az^aA)^az), j)
		bQ = *(*int32)(unsafe.Add(a, uint32(c+60)))
		bR = *(*int32)(unsafe.Add(a, uint32(c+56)))
		bS = *(*int32)(unsafe.Add(a, uint32(c+52)))
		aD = base.I32_rotl(az+bS+(aC&(aB^aA)^aA), aX)
		J = base.I32_rotl(bR+aA+(aD&(aB^aC)^aB), n)
		K = base.I32_rotl(bQ+aB+(J&(aC^aD)^aC), aY)
		f = 1518500249
		L = base.I32_rotl(bG+aC+(K&(J|aD)|J&aD)+f, j)
		aZ = 5
		N = base.I32_rotl(aD+bJ+(L&(J|K)|J&K)+f, aZ)
		o = 9
		O = base.I32_rotl(J+bI+(N&(L|K)|L&K)+f, o)
		a0 = 13
		P = base.I32_rotl(K+bH+(O&(N|L)|N&L)+f, a0)
		Q = base.I32_rotl(bE+L+(P&(N|O)|N&O)+f, j)
		R = base.I32_rotl(N+bM+(Q&(P|O)|P&O)+f, aZ)
		S = base.I32_rotl(O+bP+(R&(P|Q)|P&Q)+f, o)
		T = base.I32_rotl(P+bS+(S&(R|Q)|R&Q)+f, a0)
		U = base.I32_rotl(bF+Q+(T&(R|S)|R&S)+f, j)
		V = base.I32_rotl(R+bL+(U&(T|S)|T&S)+f, aZ)
		W = base.I32_rotl(S+bO+(V&(T|U)|T&U)+f, o)
		X = base.I32_rotl(T+bR+(W&(V|U)|V&U)+f, a0)
		Y = base.I32_rotl(bD+U+(X&(V|W)|V&W)+f, j)
		aE = base.I32_rotl(V+bK+(Y&(X|W)|X&W)+f, aZ)
		bT = base.I32_rotl(W+bN+(aE&(X|Y)|X&Y)+f, o)
		bU = base.I32_rotl(X+bQ+(bT&(aE|Y)|aE&Y)+f, a0)
		b7 = bU ^ bT
		g = 1859775393
		a1 = base.I32_rotl(bG+Y+(b7^aE)+g, j)
		a2 = base.I32_rotl(aE+bI+(a1^b7)+g, o)
		a3 = base.I32_rotl(bT+bJ+(a2^(a1^bU))+g, n)
		a4 = 15
		a5 = base.I32_rotl(bU+bH+(a2^a1^a3)+g, a4)
		a6 = base.I32_rotl(bF+a1+(a3^a2^a5)+g, j)
		a7 = base.I32_rotl(a2+bO+(a3^a5^a6)+g, o)
		a8 = base.I32_rotl(a3+bL+(a7^(a5^a6))+g, n)
		a9 = base.I32_rotl(a5+bR+(a7^a6^a8)+g, a4)
		ba = base.I32_rotl(bE+a6+(a8^a7^a9)+g, j)
		bb = base.I32_rotl(a7+bP+(a8^a9^ba)+g, o)
		bc = base.I32_rotl(a8+bM+(bb^(a9^ba))+g, n)
		bd = base.I32_rotl(a9+bS+(bb^ba^bc)+g, a4)
		be = base.I32_rotl(bD+ba+(bc^bb^bd)+g, j)
		b8 = bC + be
		*(*int32)(unsafe.Add(a, uint32(l1))) = b8
		bV = base.I32_rotl(bb+bN+(bc^bd^be)+g, o)
		b9 = bV + ap
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b9
		ca = base.I32_rotl(bc+bK+(bd^be^bV)+g, n)
		cb = ca + I
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cb
		cc = base.I32_rotl(bd+bQ+(bV^be^ca)+g, a4) + q
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cc
		cd = b6 - 1
		if cd != 0 {
			c = c - -64
			b6 = cd
			q = cc
			I = cb
			ap = b9
			bC = b8
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	m.StepsLeft = h - 1
	Fn17013(m, r, 64)
	a = m.M
	h = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		m.StepsLeft = h
		return 0
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cr
	m.StepsLeft = h
	return 1
}
func Fn17202(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, cB, cY, cC, cI, cZ, c0, c1, c2, b, cJ, g, j, ar, cD, as int32
	var bD, bE, bF, bG, bH, bI, at, bJ, au, bK, bL, k, av, bM, bN, l int32
	var bO, n, bP, o, p, bQ, bR, q, r, s, t, bS, bT, u, v, w int32
	var x, bU, bV, aw, y, z, bW, A, bX, B, bY, C, D, E, F, G int32
	var H, I, J, K, L, N, ax, bZ, cK, ay, az, b0, aA, aB, b1, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, d, b2, aP, b3 int32
	var aQ, b4, aR, b5, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, cL, b6 int32
	var cM, cE, cN, cO, cP, cF, cQ, c3, c4, c5, c6, c, cR, h, O, a2 int32
	var cG, a3, b7, b8, b9, ca, cb, cc, a4, cd, a5, ce, cf, P, a6, cg int32
	var ch, Q, ci, R, cj, S, T, ck, cl, U, V, W, X, cm, cn, Y int32
	var Z, aa, ab, co, cp, a7, ac, ad, cq, ae, cr, af, cs, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, a8, ct, cS, a9, ba, cu, bb, bc int32
	var cv, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, e, cw int32
	var bq, cx, br, cy, bs, cz, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var cT, cA, cU, cH, cV, cW, cX, c7, c8, c9, da, db int32
	var dc int64
	i = l1 + 24
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cY = 128
	*(*uint8)(unsafe.Add(a, uint32(i+cB))) = uint8(cY)
	cC = cB + 1
	if uint32(cC) < 57 {
		cF = cC
	} else {
		cI = 63 - cB
		if cI != 0 {
			base.MemoryFill(m, i+cC, int32(0), cI)
		} else {
		}
		cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
		c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		c2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		b = i
		cJ = 1
		g = c0
		j = c1
		ar = c2
		cD = cZ
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			as = 16
			bD = *(*int32)(unsafe.Add(a, uint32(b+as)))
			bE = *(*int32)(unsafe.Add(a, uint32(b+32)))
			bF = *(*int32)(unsafe.Add(a, uint32(b+48)))
			bG = *(*int32)(unsafe.Add(a, uint32(b)))
			bH = *(*int32)(unsafe.Add(a, uint32(b+36)))
			bI = *(*int32)(unsafe.Add(a, uint32(b+52)))
			at = 4
			bJ = *(*int32)(unsafe.Add(a, uint32(b+at)))
			au = 20
			bK = *(*int32)(unsafe.Add(a, uint32(b+au)))
			bL = 7
			k = base.I32_rotl(bG+(cD+((j^ar)&g^ar))-680876936, bL) + g
			av = 12
			bM = *(*int32)(unsafe.Add(a, uint32(b+av)))
			bN = *(*int32)(unsafe.Add(a, uint32(b+8)))
			l = base.I32_rotl(ar+bJ+(k&(g^j)^j)-389564586, av) + k
			bO = 17
			n = base.I32_rotl(j+bN+(l&(k^g)^g)+606105819, bO) + l
			bP = 22
			o = base.I32_rotl(g+bM+(n&(k^l)^k)-1044525330, bP) + n
			p = base.I32_rotl(bD+k+(o&(l^n)^l)-176418897, bL) + o
			bQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
			bR = *(*int32)(unsafe.Add(a, uint32(b+24)))
			q = base.I32_rotl(l+bK+(p&(o^n)^n)+1200080426, av) + p
			r = base.I32_rotl(n+bR+(q&(o^p)^o)-1473231341, bO) + q
			s = base.I32_rotl(o+bQ+(r&(q^p)^p)-45705983, bP) + r
			t = base.I32_rotl(bE+p+(s&(r^q)^q)+1770035416, bL) + s
			bS = *(*int32)(unsafe.Add(a, uint32(b+44)))
			bT = *(*int32)(unsafe.Add(a, uint32(b+40)))
			u = base.I32_rotl(q+bH+(t&(r^s)^r)-1958414417, av) + t
			v = base.I32_rotl(bT+r+(u&(s^t)^s)-42063, bO) + u
			w = base.I32_rotl(bS+s+(v&(u^t)^t)-1990404162, bP) + v
			x = base.I32_rotl(bF+t+(w&(u^v)^u)+1804603682, bL) + w
			bU = *(*int32)(unsafe.Add(a, uint32(b+60)))
			bV = *(*int32)(unsafe.Add(a, uint32(b+56)))
			aw = base.I32_rotl(u+bI+(x&(v^w)^v)-40341101, av) + x
			y = base.I32_rotl(bV+v+(aw&(w^x)^w)-1502002290, bO) + aw
			z = base.I32_rotl(bU+w+(y&(x^aw)^x)+1236535329, bP) + y
			bW = 5
			A = base.I32_rotl(bJ+x+((z^y)&aw^y)-165796510, bW) + z
			bX = 9
			B = base.I32_rotl(aw+bR+((z^A)&y^z)-1069501632, bX) + A
			bY = 14
			C = base.I32_rotl(y+bS+((B^A)&z^A)+643717713, bY) + B
			D = base.I32_rotl(z+bG+((C^B)&A^B)-373897302, au) + C
			E = base.I32_rotl(bK+A+((D^C)&B^C)-701558691, bW) + D
			F = base.I32_rotl(B+bT+((D^E)&C^D)+38016083, bX) + E
			G = base.I32_rotl(C+bU+((F^E)&D^E)-660478335, bY) + F
			H = base.I32_rotl(D+bD+((G^F)&E^F)-405537848, au) + G
			I = base.I32_rotl(bH+E+((H^G)&F^G)+568446438, bW) + H
			J = base.I32_rotl(F+bV+((H^I)&G^H)-1019803690, bX) + I
			K = base.I32_rotl(G+bM+((J^I)&H^I)-187363961, bY) + J
			L = base.I32_rotl(H+bE+((K^J)&I^J)+1163531501, au) + K
			N = base.I32_rotl(bI+I+((L^K)&J^K)-1444681467, bW) + L
			ax = base.I32_rotl(J+bN+((L^N)&K^L)-51403784, bX) + N
			bZ = base.I32_rotl(K+bQ+((ax^N)&L^N)+1735328473, bY) + ax
			cK = bZ ^ ax
			ay = base.I32_rotl(L+bF+(cK&N^ax)-1926607734, au) + bZ
			az = base.I32_rotl(bK+N+(cK^ay)-378558, at) + ay
			b0 = 11
			aA = base.I32_rotl(ax+bE+(ay^bZ^az)-2022574463, b0) + az
			aB = base.I32_rotl(bZ+bS+(aA^(ay^az))+1839030562, as) + aA
			b1 = 23
			aC = base.I32_rotl(ay+bV+(aA^az^aB)-35309556, b1) + aB
			aD = base.I32_rotl(bJ+az+(aB^aA^aC)-1530992060, at) + aC
			aE = base.I32_rotl(aA+bD+(aC^aB^aD)+1272893353, b0) + aD
			aF = base.I32_rotl(aB+bQ+(aE^(aC^aD))-155497632, as) + aE
			aG = base.I32_rotl(aC+bT+(aE^aD^aF)-1094730640, b1) + aF
			aH = base.I32_rotl(bI+aD+(aF^aE^aG)+681279174, at) + aG
			aI = base.I32_rotl(aE+bG+(aG^aF^aH)-358537222, b0) + aH
			aJ = base.I32_rotl(aF+bM+(aI^(aG^aH))-722521979, as) + aI
			aK = base.I32_rotl(aG+bR+(aI^aH^aJ)+76029189, b1) + aJ
			aL = base.I32_rotl(bH+aH+(aJ^aI^aK)-640364487, at) + aK
			aM = base.I32_rotl(aI+bF+(aK^aJ^aL)-421815835, b0) + aL
			aN = base.I32_rotl(aJ+bU+(aK^aL^aM)+530742520, as) + aM
			aO = base.I32_rotl(aK+bN+(aM^aL^aN)-995338651, b1) + aN
			d = -1
			b2 = 6
			aP = base.I32_rotl(bG+aL+(aO|(aM^d)^aN)-198630844, b2) + aO
			b3 = 10
			aQ = base.I32_rotl(aM+bQ+(aP|(aN^d)^aO)+1126891415, b3) + aP
			b4 = 15
			aR = base.I32_rotl(aN+bV+(aQ|(aO^d)^aP)-1416354905, b4) + aQ
			b5 = 21
			aS = base.I32_rotl(aO+bK+(aR|(aP^d)^aQ)-57434055, b5) + aR
			aT = base.I32_rotl(bF+aP+(aS|(aQ^d)^aR)+1700485571, b2) + aS
			aU = base.I32_rotl(aQ+bM+(aT|(aR^d)^aS)-1894986606, b3) + aT
			aV = base.I32_rotl(aR+bT+(aU|(aS^d)^aT)-1051523, b4) + aU
			aW = base.I32_rotl(aS+bJ+(aV|(aT^d)^aU)-2054922799, b5) + aV
			aX = base.I32_rotl(bE+aT+(aW|(aU^d)^aV)+1873313359, b2) + aW
			aY = base.I32_rotl(aU+bU+(aX|(aV^d)^aW)-30611744, b3) + aX
			aZ = base.I32_rotl(aV+bR+(aY|(aW^d)^aX)-1560198380, b4) + aY
			a0 = base.I32_rotl(aW+bI+(aZ|(aX^d)^aY)+1309151649, b5) + aZ
			a1 = base.I32_rotl(bD+aX+(a0|(aY^d)^aZ)-145523070, b2) + a0
			cL = cD + a1
			*(*int32)(unsafe.Add(a, uint32(l1))) = cL
			b6 = base.I32_rotl(aY+bS+(a1|(aZ^d)^a0)-1120210379, b3) + a1
			cM = b6 + ar
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cM
			cE = base.I32_rotl(aZ+bN+(b6|(a0^d)^a1)+718787259, b4) + b6
			cN = cE + j
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cN
			cO = cE + g + base.I32_rotl(a0+bH+(cE|(a1^d)^b6)-343485551, b5)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cO
			cP = cJ - 1
			if cP != 0 {
				b = b - -64
				cJ = cP
				g = cO
				j = cN
				ar = cM
				cD = cL
				continue
			}
			break
			break
		}
		cF = 0
	}
	cQ = 56 - cF
	if cQ != 0 {
		base.MemoryFill(m, i+cF, int32(0), cQ)
	} else {
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = dc
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = i
	cR = 1
	h = c4
	O = c5
	a2 = c6
	cG = c3
	for {
		f--
		if f < 0 {
			f = base.StepsOut(m, f)
		}
		a3 = 16
		b7 = *(*int32)(unsafe.Add(a, uint32(c+a3)))
		b8 = *(*int32)(unsafe.Add(a, uint32(c+32)))
		b9 = *(*int32)(unsafe.Add(a, uint32(c+48)))
		ca = *(*int32)(unsafe.Add(a, uint32(c)))
		cb = *(*int32)(unsafe.Add(a, uint32(c+36)))
		cc = *(*int32)(unsafe.Add(a, uint32(c+52)))
		a4 = 4
		cd = *(*int32)(unsafe.Add(a, uint32(c+a4)))
		a5 = 20
		ce = *(*int32)(unsafe.Add(a, uint32(c+a5)))
		cf = 7
		P = base.I32_rotl(ca+(cG+((O^a2)&h^a2))-680876936, cf) + h
		a6 = 12
		cg = *(*int32)(unsafe.Add(a, uint32(c+a6)))
		ch = *(*int32)(unsafe.Add(a, uint32(c+8)))
		Q = base.I32_rotl(a2+cd+(P&(h^O)^O)-389564586, a6) + P
		ci = 17
		R = base.I32_rotl(O+ch+(Q&(P^h)^h)+606105819, ci) + Q
		cj = 22
		S = base.I32_rotl(h+cg+(R&(P^Q)^P)-1044525330, cj) + R
		T = base.I32_rotl(b7+P+(S&(Q^R)^Q)-176418897, cf) + S
		ck = *(*int32)(unsafe.Add(a, uint32(c+28)))
		cl = *(*int32)(unsafe.Add(a, uint32(c+24)))
		U = base.I32_rotl(Q+ce+(T&(S^R)^R)+1200080426, a6) + T
		V = base.I32_rotl(R+cl+(U&(S^T)^S)-1473231341, ci) + U
		W = base.I32_rotl(S+ck+(V&(U^T)^T)-45705983, cj) + V
		X = base.I32_rotl(b8+T+(W&(V^U)^U)+1770035416, cf) + W
		cm = *(*int32)(unsafe.Add(a, uint32(c+44)))
		cn = *(*int32)(unsafe.Add(a, uint32(c+40)))
		Y = base.I32_rotl(U+cb+(X&(V^W)^V)-1958414417, a6) + X
		Z = base.I32_rotl(cn+V+(Y&(W^X)^W)-42063, ci) + Y
		aa = base.I32_rotl(cm+W+(Z&(Y^X)^X)-1990404162, cj) + Z
		ab = base.I32_rotl(b9+X+(aa&(Y^Z)^Y)+1804603682, cf) + aa
		co = *(*int32)(unsafe.Add(a, uint32(c+60)))
		cp = *(*int32)(unsafe.Add(a, uint32(c+56)))
		a7 = base.I32_rotl(Y+cc+(ab&(Z^aa)^Z)-40341101, a6) + ab
		ac = base.I32_rotl(cp+Z+(a7&(aa^ab)^aa)-1502002290, ci) + a7
		ad = base.I32_rotl(co+aa+(ac&(ab^a7)^ab)+1236535329, cj) + ac
		cq = 5
		ae = base.I32_rotl(cd+ab+((ad^ac)&a7^ac)-165796510, cq) + ad
		cr = 9
		af = base.I32_rotl(a7+cl+((ad^ae)&ac^ad)-1069501632, cr) + ae
		cs = 14
		ag = base.I32_rotl(ac+cm+((af^ae)&ad^ae)+643717713, cs) + af
		ah = base.I32_rotl(ad+ca+((ag^af)&ae^af)-373897302, a5) + ag
		ai = base.I32_rotl(ce+ae+((ah^ag)&af^ag)-701558691, cq) + ah
		aj = base.I32_rotl(af+cn+((ah^ai)&ag^ah)+38016083, cr) + ai
		ak = base.I32_rotl(ag+co+((aj^ai)&ah^ai)-660478335, cs) + aj
		al = base.I32_rotl(ah+b7+((ak^aj)&ai^aj)-405537848, a5) + ak
		am = base.I32_rotl(cb+ai+((al^ak)&aj^ak)+568446438, cq) + al
		an = base.I32_rotl(aj+cp+((al^am)&ak^al)-1019803690, cr) + am
		ao = base.I32_rotl(ak+cg+((an^am)&al^am)-187363961, cs) + an
		ap = base.I32_rotl(al+b8+((ao^an)&am^an)+1163531501, a5) + ao
		aq = base.I32_rotl(cc+am+((ap^ao)&an^ao)-1444681467, cq) + ap
		a8 = base.I32_rotl(an+ch+((ap^aq)&ao^ap)-51403784, cr) + aq
		ct = base.I32_rotl(ao+ck+((a8^aq)&ap^aq)+1735328473, cs) + a8
		cS = ct ^ a8
		a9 = base.I32_rotl(ap+b9+(cS&aq^a8)-1926607734, a5) + ct
		ba = base.I32_rotl(ce+aq+(cS^a9)-378558, a4) + a9
		cu = 11
		bb = base.I32_rotl(a8+b8+(a9^ct^ba)-2022574463, cu) + ba
		bc = base.I32_rotl(ct+cm+(bb^(a9^ba))+1839030562, a3) + bb
		cv = 23
		bd = base.I32_rotl(a9+cp+(bb^ba^bc)-35309556, cv) + bc
		be = base.I32_rotl(cd+ba+(bc^bb^bd)-1530992060, a4) + bd
		bf = base.I32_rotl(bb+b7+(bd^bc^be)+1272893353, cu) + be
		bg = base.I32_rotl(bc+ck+(bf^(bd^be))-155497632, a3) + bf
		bh = base.I32_rotl(bd+cn+(bf^be^bg)-1094730640, cv) + bg
		bi = base.I32_rotl(cc+be+(bg^bf^bh)+681279174, a4) + bh
		bj = base.I32_rotl(bf+ca+(bh^bg^bi)-358537222, cu) + bi
		bk = base.I32_rotl(bg+cg+(bj^(bh^bi))-722521979, a3) + bj
		bl = base.I32_rotl(bh+cl+(bj^bi^bk)+76029189, cv) + bk
		bm = base.I32_rotl(cb+bi+(bk^bj^bl)-640364487, a4) + bl
		bn = base.I32_rotl(bj+b9+(bl^bk^bm)-421815835, cu) + bm
		bo = base.I32_rotl(bk+co+(bl^bm^bn)+530742520, a3) + bn
		bp = base.I32_rotl(bl+ch+(bn^bm^bo)-995338651, cv) + bo
		e = -1
		cw = 6
		bq = base.I32_rotl(ca+bm+(bp|(bn^e)^bo)-198630844, cw) + bp
		cx = 10
		br = base.I32_rotl(bn+ck+(bq|(bo^e)^bp)+1126891415, cx) + bq
		cy = 15
		bs = base.I32_rotl(bo+cp+(br|(bp^e)^bq)-1416354905, cy) + br
		cz = 21
		bt = base.I32_rotl(bp+ce+(bs|(bq^e)^br)-57434055, cz) + bs
		bu = base.I32_rotl(b9+bq+(bt|(br^e)^bs)+1700485571, cw) + bt
		bv = base.I32_rotl(br+cg+(bu|(bs^e)^bt)-1894986606, cx) + bu
		bw = base.I32_rotl(bs+cn+(bv|(bt^e)^bu)-1051523, cy) + bv
		bx = base.I32_rotl(bt+cd+(bw|(bu^e)^bv)-2054922799, cz) + bw
		by = base.I32_rotl(b8+bu+(bx|(bv^e)^bw)+1873313359, cw) + bx
		bz = base.I32_rotl(bv+co+(by|(bw^e)^bx)-30611744, cx) + by
		bA = base.I32_rotl(bw+cl+(bz|(bx^e)^by)-1560198380, cy) + bz
		bB = base.I32_rotl(bx+cc+(bA|(by^e)^bz)+1309151649, cz) + bA
		bC = base.I32_rotl(b7+by+(bB|(bz^e)^bA)-145523070, cw) + bB
		cT = cG + bC
		*(*int32)(unsafe.Add(a, uint32(l1))) = cT
		cA = base.I32_rotl(bz+cm+(bC|(bA^e)^bB)-1120210379, cx) + bC
		cU = cA + a2
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cU
		cH = base.I32_rotl(bA+ch+(cA|(bB^e)^bC)+718787259, cy) + cA
		cV = cH + O
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cV
		cW = cH + h + base.I32_rotl(bB+cb+(cH|(bC^e)^cA)-343485551, cz)
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cW
		cX = cR - 1
		if cX != 0 {
			c = c - -64
			cR = cX
			h = cW
			O = cV
			a2 = cU
			cG = cT
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	m.StepsLeft = f - 1
	Fn17013(m, i, 64)
	a = m.M
	f = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		m.StepsLeft = f
		return 0
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = db
	m.StepsLeft = f
	return 1
}
func Fn17208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, e, u, Q, c, v, w, R, S, x, y, l, z, h int32
	var i, A, T, U, B, V, W, C, X, Y, D, E, n, o, p, Z int32
	var d, F, G, aa, ab, H, I, q, J, j, k, K, ac, ad, L, ae int32
	var af, N, ag, ah, O, P, f, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto c
	}
	n = l1
	o = l2
d:
	p = o & -8
	if p != 0 {
		goto e
	}
a:
	f = o & 7
	if f == 0 {
		goto f
	}
	if f == 0 {
		r = f
		goto b
	}
	base.MemoryCopy(m, l0+4, n+p, f)
	r = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
f:
	m.StepsLeft = b
	return 1
c:
	s = l0 + 4
	t = s + g
	e = 8 - g
	if uint32(l2) < uint32(e) {
		goto g
	}
	if e != 0 {
		goto h
	}
i:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	Q = m.G0
	c = Q - 144
	m.G0 = c
	v = l0 + 20
	w = l0 + 12
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	x = R
	y = S
	l = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = s + l
	h = *(*int32)(unsafe.Add(a, uint32(z+4)))
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 159
	T = x&A | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(T)
	U = y&A | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	m.StepsLeft = b - 1
	Fn16293(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16294(m, w, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	m.StepsLeft = b - 1
	Fn16295(m, c+136, c, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16293(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16294(m, v, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16295(m, c+128, c, B)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h ^ V
	W = *(*int32)(unsafe.Add(a, uint32(c)+128))
	C = i ^ W
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	X = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h ^ X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+136))
	D = i ^ Y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	E = l + 8
	if uint32(E) < 8 {
		x = C
		y = D
		l = E
		goto j
	}
	m.G0 = c + 144
	n = l1 + e
	o = l2 - e
	goto d
g:
	if l2 != 0 {
		goto k
	}
l:
	r = l2 + g
	goto b
k:
	base.MemoryCopy(m, t, l1, l2)
	goto l
h:
	base.MemoryCopy(m, t, l1, e)
	goto i
e:
	Z = m.G0
	d = Z - 144
	m.G0 = d
	F = l0 + 20
	G = l0 + 12
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	H = aa
	I = ab
	q = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = n + q
	j = *(*int32)(unsafe.Add(a, uint32(J+4)))
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 159
	ac = H&K | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ac)
	ad = I&K | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = j
	m.StepsLeft = b - 1
	Fn16293(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16294(m, G, d)
	a = m.M
	b = m.StepsLeft
	L = 1
	m.StepsLeft = b - 1
	Fn16295(m, d+136, d, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16293(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16294(m, F, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16295(m, d+128, d, L)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j ^ ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+128))
	N = k ^ af
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	ag = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j ^ ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+136))
	O = k ^ ah
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	P = q + 8
	if uint32(P) < uint32(p) {
		H = N
		I = O
		q = P
		goto m
	}
	m.G0 = d + 144
	goto a
	goto a
}
func Fn17412(m *base.Module, l0 int64, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, y, f, g, h, i, c, j, z, A, B, d, C, D, e int32
	var p, k, E, q, r, F, s, G, H, I, J, l, t, u, v, w int32
	var K, x, L, N, O, P, Q int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == n {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	f = y
f:
	if f <= 0 {
		goto b
	}
	g = f + 1
	h = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = g - 2
	j = 0
	if base.B2i32(i == j)|base.B2i32(c < j) != 0 {
		d = j
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z <= c {
		d = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	d = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C == D {
		goto h
	}
	l = h
i:
	t = 1
	u = g - t
	if uint32(t) < uint32(u) {
		g = u
		h = l
		goto g
	}
	if l <= 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+52))
	x = K
k:
	L = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L - x
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn16784(m, N, 9997)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn16780(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	f = -1
	goto f
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = 0
	if base.B2i32(e == p)|base.B2i32(c < p) != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k <= c {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = E + c<<2
	if k-1 != c {
		goto l
	}
	s = c
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = s
d:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, d, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = h + 1
	goto i
l:
	r = (k + (c ^ -1)) << 2
	if r != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	s = F - 1
	goto m
n:
	base.MemoryCopy(m, q, q+4, r)
	goto o
a:
	m.StepsLeft = b
	return
j:
	x = 0
	goto k
}
func Fn17468(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, d, e, f, g, h, i, j, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn17185(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= 255 {
		goto d
	}
e:
	g = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(h) <= 255 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn17446(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17446(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn17010(m, r, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn17010(m, t, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn17010(m, v, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn17010(m, x, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn17010(m, z, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn17010(m, B, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn17010(m, D, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, l0, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 257
	e = d << 3
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = f
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[134]))) = uint8(f)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = 257
	i = h << 3
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132]))) = j
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[134]))) = uint8(j)
	goto g
}
func Fn17830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, d, g, q, c, h, r, i, s, t, e, u, j, v, k int32
	var w, x, l, y, n, z, o int32
	m.StepsLeft = a - 1
	f = Fn15033(m, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q != f {
		goto c
	}
	i = g
d:
	m.StepsLeft = a - 1
	s = Fn17020(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return s
	}
a:
	m.StepsLeft = a
	return 0
b:
	if l1 != 0 {
		goto e
	}
	o = 0
f:
	m.StepsLeft = a
	return o
c:
	c = d + 12
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if h == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != r {
		c = c + 12
		goto g
	}
	i = h
	goto d
e:
	m.StepsLeft = a - 1
	e = Fn15031(m, l1, 0, 10)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	k = 524301
i:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8919287)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, k, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
j:
	m.StepsLeft = a - 1
	Fn15311(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = n
	goto f
h:
	m.StepsLeft = a - 1
	j = Fn18009(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		n = j
		goto j
	}
	k = 524322
	goto i
}
func Fn17838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, c, o, h, i, e, p, j, q, r, s, t, k, u int32
	var v, l, n, w, x int32
	f = 8
	d = base.I32_rem_s(l2, f)
	g = base.I32_div_s(l2+7, f)
	if base.B2i32(l2 < 0)|base.B2i32(uint32(l3<<3) < uint32(l2)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn15127(m, 58628792)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == h {
		goto d
	}
	j = i
e:
	m.StepsLeft = b - 1
	q = Fn15102(m, j, l1, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	if 0 < d {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = 8
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = (n-d)&7 | w&-16 | n
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn15122(m, c, 58628792)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	e = Fn15082(m, 3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		goto c
	}
	j = e
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	k = t + g - 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = u & (int32(-256) >> (uint(d) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(v)
	goto g
}
func Fn18028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, i, j, q, r, e, s, t, u, f, v, w, x, k int32
	var d, y, z, A, B, g, C, D, E, h, F, G, l, H, n int32
	_, _, _, _, _ = q, v, y, A, F
	o = m.G0
	c = o - 32
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = p
f:
	if i <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9104394
	j = l2 + 2
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = j
	m.StepsLeft = a - 1
	q = Fn15250(m, l0, 8520986, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l1 == e)|0 != 0 {
		f = e
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s <= e {
		f = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+0)))
	f = u
c:
	m.StepsLeft = a - 1
	v = Fn17972(m, l0, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = x
h:
	if k < 2 {
		goto b
	}
	d = 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn15235(m, l0, 9104343)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9104394
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	A = Fn15250(m, l0, 8520986, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	if base.B2i32(l1 == g)|base.B2i32(d < g) != 0 {
		h = g
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if C <= d {
		h = 0
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(b, uint32(D+d<<2)))
	h = E
d:
	m.StepsLeft = a - 1
	F = Fn17972(m, l0, h)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = d + 1
	if l1 == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = H
k:
	if l < n {
		d = l
		goto i
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return 1
e:
	i = -1
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	k = -1
	goto h
j:
	n = -1
	goto k
}
func Fn18042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, w, x, y, z, A, B, c, C, d, l, n, o, e, f int32
	var g, p, q, r, h, s, i, j, t, k int32
	if l1 == 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if u != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	w = Fn18175(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= w {
		goto b
	}
	m.StepsLeft = a
	return -2
f:
	m.StepsLeft = a
	return base.B2i32(l0 != 0)
g:
	m.StepsLeft = a
	return -1
b:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if y != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	A = Fn18175(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= A {
		goto c
	}
	m.StepsLeft = a
	return -2
h:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v == 0 {
		goto b
	}
	goto i
a:
	m.StepsLeft = a
	return 0
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	d = c - C
	if d|c == 0 {
		goto l
	}
	if d == 0 {
		goto m
	}
	j = d
n:
	t = 0
	k = base.B2i32(t < j) - base.B2i32(j < t)
d:
	m.StepsLeft = a
	return k
j:
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if z == 0 {
		goto c
	}
	goto k
l:
	m.StepsLeft = a
	return 0
m:
	l = -2
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n == 0 {
		k = l
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if o == 0 {
		k = l
		goto d
	}
	e = 0
	if c == e {
		i = e
		goto e
	}
	f = n
	g = o
	p = c
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q == r {
		goto p
	}
	i = q - r
e:
	j = i
	goto n
p:
	h = 1
	s = p - h
	if s != 0 {
		f = f + h
		g = g + h
		p = s
		goto o
	}
	i = e
	goto e
}
func Fn18093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, n, j, o, p, c, q, r, s, t, e, f, u, v int32
	var w, g, h, x, y, z, i int32
	k = m.G0
	d = k - 32
	m.G0 = d
	if l1 == 0 {
		goto e
	}
	if 9 <= uint32(l1) {
		goto f
	}
	h = l1*24 + 58638440
g:
	x = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, h, l0, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
b:
	m.G0 = d + 32
	m.StepsLeft = a
	return i
e:
	m.StepsLeft = a - 1
	l = Fn18094(m, 910, l0, l2|8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		i = l
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	e = *(*int32)(unsafe.Add(b, _consts[139]))
	f = 0
	if base.B2i32(e == f)|base.B2i32(c < f) != 0 {
		g = f
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	if u <= c {
		g = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+4))
	w = *(*int32)(unsafe.Add(b, uint32(v+c<<2)))
	g = w
c:
	h = g
	goto g
f:
	j = *(*int32)(unsafe.Add(b, _consts[139]))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l1
	m.StepsLeft = a - 1
	Fn17720(m, j)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[139]))
	m.StepsLeft = a - 1
	c = Fn17710(m, p, d+8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c < 0 {
		goto d
	}
	if uint32(c) < 2147483640 {
		goto h
	}
d:
	r = *(*int32)(unsafe.Add(b, _consts[140]))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
	goto b
}
func Fn18150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, d, e, j, k, l, n, c, o, p, q, h, r, s, t int32
	var u, v, w, x, y, z, f int32
	g = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn17274(m, l1, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn15127(m, 58639756)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn15041(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8422670)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	Fn16184(m, 11, 119, 8522208, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = g
	goto b
g:
	m.StepsLeft = a - 1
	Fn15041(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn18148(m, l0, c, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18172(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = x
	goto b
e:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn15041(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn17287(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	Fn18172(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
h:
	m.StepsLeft = a - 1
	s = Fn18149(m, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn18363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, A, l, n, c, B, C, o, D, E, F, p, e, q int32
	var G, r, s, f, H, I, t, u, g, v, J, w, x, h, K, L int32
	var N, O, y, P, z, Q, i int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	d = l1
	k = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn26279(m, 8670013, k)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto i
	}
	l = d + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		d = l
		k = n
		goto h
	}
c:
	c = 0
j:
	if c == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 5 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+408)))
	o = 5
	if C&o != o {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if D != 16 {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn17092(m, c, l0+108, 16)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	e = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn26279(m, 8615797, q)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto l
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto k
	}
e:
	f = 0
m:
	if f != 0 {
		goto n
	}
o:
	t = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	g = l1
	v = u
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn26279(m, 8615472, v)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto q
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto p
	}
f:
	h = 0
r:
	if h == 0 {
		i = t
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	L = Fn17077(m, h, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		i = t
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, y, 8498802)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 104, z, z)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = y
g:
	m.StepsLeft = a
	return i
i:
	c = d
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	f = e
	goto m
n:
	m.StepsLeft = a - 1
	H = Fn17077(m, f, 16)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto o
q:
	h = g
	goto r
}
func Fn18411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, A, l, n, c, B, C, o, D, E, F, p, e, q int32
	var G, r, s, f, H, I, J, t, u, g, v, K, w, x, h, L int32
	var N, O, P, y, Q, z, R, i int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	d = l1
	k = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn26279(m, 8670013, k)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto i
	}
	l = d + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		d = l
		k = n
		goto h
	}
c:
	c = 0
j:
	if c == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 5 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if C&1 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if o != D {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn17092(m, c, l0+32, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	e = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn26279(m, 8615797, q)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto l
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto k
	}
e:
	f = 0
m:
	if f != 0 {
		goto n
	}
o:
	t = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	g = l1
	v = u
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn26279(m, 8615472, v)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto q
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto p
	}
f:
	h = 0
r:
	if h == 0 {
		i = t
		goto g
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	N = Fn17077(m, h, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		i = t
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, y, 8498779)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 104, z, z)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = y
g:
	m.StepsLeft = a
	return i
i:
	c = d
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	f = e
	goto m
n:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	I = Fn17077(m, f, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	goto o
q:
	h = g
	goto r
}
func Fn18537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, e, w, k, g, l, x, n, o, h, y, z, A, p, i int32
	var q, B, r, s, j, C, D, E, f, F, t, G, u, H, d int32
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	if l1 == 0 {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		d = e
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto d
	}
	g = l1
	l = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn26279(m, 8615472, l)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto h
	}
	n = g + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		g = n
		l = o
		goto g
	}
d:
	h = 0
i:
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	y = Fn17074(m, h, c+12)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = 103
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if A == 32 {
		goto e
	}
	f = 105
c:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, t, 8498755)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, f, u, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = t
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto f
	}
	i = l1
	q = p
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn26279(m, 8615486, q)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto k
	}
	r = i + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		i = r
		q = s
		goto j
	}
f:
	j = 0
l:
	if j == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn17074(m, j, c+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		f = 103
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if E == 16 {
		d = e
		goto b
	}
	f = 109
	goto c
h:
	h = g
	goto i
a:
	m.StepsLeft = a
	return 0
k:
	j = i
	goto l
}
func Fn18565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, i, b, j, c, f, k, g, l, n, o, p, q, r, s int32
	var d int32
	var t, u int64
	e = 0
	if l2 != 13 {
		d = e
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+649)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	b = h | i<<8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if j&2 == 0 {
		goto b
	}
	g = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = n ^ o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = p ^ q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	s = r & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(s)
	d = 16
a:
	return d
b:
	if uint32(b) < 16 {
		d = e
		goto a
	}
	c = b - 16
	f = 8
	k = c<<(uint(f)%32) | int32(uint32(c&65280)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+655)) = uint16(k)
	g = c
	goto c
}
func Fn18639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, b, p, h, i, j, k, l, n, g, q, o int32
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = 1073741824
			p = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			h = 1
			m.StepsLeft = a - 1
			Fn16302(m, e, d, 8, b, l0+128, l0+256, l0+384, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
			c = m.M
			a = m.StepsLeft
			i = d + b
			j = e + b
			k = f - b
			if f < b {
				d = i
				e = j
				f = k
				continue
			}
			break
			break
		}
		l = i
		n = j
		g = k
	} else {
		l = l1
		n = l2
		g = l3
	}
	if g != 0 {
		q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		o = 1
		m.StepsLeft = a - 1
		Fn16302(m, n, l, 8, g, l0+128, l0+256, l0+384, l0+32, int32(uint32(q)>>(uint(o)%32))&o)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn18680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, f, g, h, i, l, n, o, p, j, q, r, s, e int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	if l4 == d {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn18678(m, l0, l1, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
e:
	e = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(f)
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if g&2 == f {
		e = d
		goto b
	}
	h = 0
	i = 9
	if base.B2i32(g&4 == h)|base.B2i32(g&i == i) == h {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto e
f:
	m.StepsLeft = a - 1
	l = Fn18678(m, l0, c+14, l2, c+15, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = d
		goto b
	}
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8557280)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 106, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn18722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, k, g, d, l, h, n, o, i, e, j, p int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	c = 64 - f
	if uint32(l2) <= uint32(c) {
		i = l1
		e = l2
		j = f
	} else {
		if f != 0 {
			k = l0 + 48
			if c != 0 {
				base.MemoryCopy(m, f+k, l1, c)
			} else {
			}
			m.StepsLeft = a - 1
			Fn18723(m, l0, k, 64)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+112)) = 0
			g = l1 + c
			d = l2 - c
		} else {
			g = l1
			d = l2
		}
		if uint32(d) < 65 {
			i = g
			e = d
			j = 0
		} else {
			l = d & 63
			if l != 0 {
				h = l
			} else {
				h = 64
			}
			n = d - h
			m.StepsLeft = a - 1
			Fn18723(m, l0, g, n)
			b = m.M
			a = m.StepsLeft
			o = *(*int32)(unsafe.Add(b, uint32(l0)+112))
			i = g + n
			e = h
			j = o
		}
	}
	if e != 0 {
		base.MemoryCopy(m, l0+j+48, i, e)
	} else {
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = p + e
	m.StepsLeft = a
	return 1
}
func Fn18856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, h, f, d, l, i, n, g, j, o, p, q, r, s, t int32
	var u, v, w, x, y, z, e int32
	c = 0
	k = m.G0
	h = 128
	f = k - h
	m.G0 = f
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l)+144))
	n = *(*int32)(unsafe.Add(b, uint32(i)+52))
	g = *(*int32)(unsafe.Add(b, uint32(i)+12))
	base.MemoryFill(m, f, c, h)
	j = l0 + 20
	m.StepsLeft = a - 1
	o = Fn16241(m, d, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn16247(m, d, l1, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn16247(m, d, f, n-g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn16247(m, d, l2, 22)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn16247(m, d, l3, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn16249(m, d, j, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = base.B2i32(y == 1)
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
	base.MemoryCopy(m, l5, j, g)
	goto d
}
func Fn19469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, n, d, o, p, q, j, r, e, s, t, u, v int32
	var k, w, x, y, l, z, A, f int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) != 0 {
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(b, uint32(g)+48))
	m.StepsLeft = a - 1
	d = Fn15284(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	e = 0
	if base.B2i32(h == e)|base.B2i32(i == e) == e {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8499879)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 203, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15288(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8499879)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 524291, j, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn15288(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = l + 1
	if base.B2i32(0 < l) == 0 {
		f = c
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn15877(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	f = 1
	goto b
e:
	m.StepsLeft = a - 1
	s = Fn15919(m, h, i, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn19480(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, d, f, l, n, g, o, e, h, p, q, i, r, s int32
	var t, u int32
	var v int64
	m.StepsLeft = a - 1
	c = Fn17007(m, 12, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	v = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(c))) = v
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+80))
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = f + 1
	if 0 < f {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8411207)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 786691, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+80))
	*(*int32)(unsafe.Add(b, uint32(e)+80)) = h + 1
	if 0 < h {
		goto g
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8411207)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 786691, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn16049(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return c
g:
	m.StepsLeft = a
	return c
}
func Fn19500(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, k, e, l, n, f, o, p, q, r, s, t int32
	var u, v, g, w int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if f != 0 {
		goto k
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	Fn16235(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	Fn16460(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn17010(m, u, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	base.MemoryFill(m, l0, g, int32(104))
	m.StepsLeft = a - 1
	Fn17010(m, l0, 9104394, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn17012(m, c, h, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn17012(m, d, j, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto h
i:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn17012(m, e, l, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn17012(m, f, o, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, e, f, n, i, o, p, q, r, s, t, g, u int32
	var h int32
	var j, v, w int64
	k = m.G0
	c = k - 80
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	m.StepsLeft = b - 1
	d = Fn16239(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	e = c + 32
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8674772
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	v = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = w
	i = 0
	m.StepsLeft = b - 1
	o = Fn16241(m, d, l0, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 1 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn16247(m, d, l3, 64)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn16249(m, d, l1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = base.B2i32(s == 1)
b:
	m.StepsLeft = b - 1
	Fn16240(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = g
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return h
d:
	h = 0
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	h = 0
	goto c
}
func Fn19541(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var c, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn16455(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn17012(m, h, i, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn17012(m, k, l, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn17012(m, o, p, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn17012(m, r, s, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
		d = 4294967296
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 32
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn19615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, k, l, n, o, p, q, r, s, t, u, f, v, g int32
	var w, x, h, y, i, z, A, B, C, c int32
	d = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	if d <= l1 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn17046(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn17048(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn17039(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn17047(m, l0, 4, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = d
		goto a
	}
	if l1 < 0 {
		goto e
	}
	f = e + 12
	if f == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(f))) = v
	g = 1
g:
	if g == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn17039(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = d
		goto a
	}
	h = e + 8
	if h == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(h))) = y
	i = 1
i:
	if i == 0 {
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)+12))
	A = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if z == A {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn17047(m, l0, base.I64_extend_i32_u(l1|160), 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = base.B2i32(B != 0)
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
c:
	if 30 < uint32(l1) {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn17046(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = d
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	c = 1
	goto a
f:
	g = 0
	goto g
h:
	i = 0
	goto i
}
func Fn19694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ab, ac, l, c, n, ad, o, p, d, ae, af, q, e, r, ag, s int32
	var t, u, v, f, w, ah, x, y, z, A, g, B, ai, C, D, E int32
	var F, h, G, aj, H, I, J, K, i, L, ak, N, O, P, Q, j int32
	var R, al, S, T, U, V, k, W, am, X, Y, Z, an, ao, aa, ap int32
	m.StepsLeft = a - 1
	ab = Fn19695(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto d
	}
	c = l1
	n = l
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = Fn26279(m, 8540118, n)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto m
	}
	o = c + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		c = o
		n = p
		goto l
	}
d:
	d = 0
n:
	if d != 0 {
		goto o
	}
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto e
	}
	e = l1
	r = q
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ag = Fn26279(m, 8413059, r)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		goto r
	}
	s = e + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		e = s
		r = t
		goto q
	}
e:
	u = 0
s:
	if u != 0 {
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto f
	}
	f = l1
	w = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn26279(m, 8550072, w)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto u
	}
	x = f + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		f = x
		w = y
		goto t
	}
f:
	z = 0
v:
	if z != 0 {
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto g
	}
	g = l1
	B = A
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ai = Fn26279(m, 8413052, B)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto x
	}
	C = g + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		g = C
		B = D
		goto w
	}
g:
	E = 0
y:
	if E != 0 {
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	if F == 0 {
		goto h
	}
	h = l1
	G = F
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aj = Fn26279(m, 8801983, G)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto A
	}
	H = h + 20
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	if I != 0 {
		h = H
		G = I
		goto z
	}
h:
	J = 0
B:
	if J != 0 {
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto i
	}
	i = l1
	L = K
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ak = Fn26279(m, 8480167, L)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto D
	}
	N = i + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		i = N
		L = O
		goto C
	}
i:
	P = 0
E:
	if P != 0 {
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		goto j
	}
	j = l1
	R = Q
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	al = Fn26279(m, 8432509, R)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto G
	}
	S = j + 20
	T = *(*int32)(unsafe.Add(b, uint32(S)))
	if T != 0 {
		j = S
		R = T
		goto F
	}
j:
	U = 0
H:
	if U != 0 {
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)))
	if V == 0 {
		goto k
	}
	k = l1
	W = V
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	am = Fn26279(m, 8514638, W)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto J
	}
	X = k + 20
	Y = *(*int32)(unsafe.Add(b, uint32(X)))
	if Y != 0 {
		k = X
		W = Y
		goto I
	}
k:
	Z = 0
K:
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
m:
	d = c
	goto n
o:
	m.StepsLeft = a - 1
	ae = Fn17069(m, d, l0+40)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto c
	}
	goto p
a:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8499443)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	aa = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 524550, aa, aa)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto c
r:
	u = e
	goto s
u:
	z = f
	goto v
x:
	E = g
	goto y
A:
	J = h
	goto B
D:
	P = i
	goto E
G:
	U = j
	goto H
J:
	Z = k
	goto K
}
func Fn19720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	_ = g
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = e
c:
	if l1&7 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
d:
	m.StepsLeft = a - 1
	c = Fn17007(m, 60, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = 962072676352
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int64)(unsafe.Add(b, uint32(c)+36)) = 4294967295
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = 12884901887
	m.StepsLeft = a - 1
	i = Fn19721(m, c, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	Fn17010(m, k, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	Fn17010(m, n, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+20))
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn17012(m, p, q, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	g = Fn19721(m, 0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return c
}
func Fn19820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, n, e, o, f, O, p, w, g, x, h, y, i, P, j int32
	var Q, z, R, S, A, T, U, B, V, W, q, r, s, C, t, u int32
	var D, E, X, Y, F, v, G, H, I, c, J, K, Z, L, N, aa int32
	var ab, ac, ad, k int32
	d = 0
	l = 1
	if l2&l == d {
		k = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto e
	}
	if n != 0 {
		o = n
		goto c
	}
	c = d
a:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto f
	}
	K = 0
	if c == K {
		k = K
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = Z
	N = J
g:
	m.StepsLeft = b - 1
	aa = Fn16399(m, L)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn16384(m, N, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	k = base.B2i32(ac != 0)
b:
	m.StepsLeft = b
	return k
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != O {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	if p == 0 {
		c = d
		goto a
	}
	if e == 0 {
		L = p
		N = w
		goto g
	}
i:
	g = 0
	if f == g {
		goto j
	}
	x = f & 3
	if 4 <= uint32(f) {
		goto k
	}
	s = g
	C = g
l:
	t = e + s
	u = o + s
	D = C
	E = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	F = X ^ Y | D
	v = 1
	G = E - v
	if G != 0 {
		t = t + v
		u = u + v
		D = F
		E = G
		goto m
	}
	H = F
n:
	I = H & 255
o:
	c = base.B2i32(I == 0)
	goto a
e:
	if n != 0 {
		c = d
		goto a
	}
	o = 0
	goto c
h:
	if p != 0 {
		c = d
		goto a
	}
	if e != 0 {
		goto i
	}
	k = l
	goto b
j:
	I = 0
	goto o
k:
	h = g
	y = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = e + h
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = o + h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	z = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j+z))))
	A = 2
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i+A))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+A))))
	B = 3
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+B))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j+B))))
	q = y | (P ^ Q) | (R ^ S) | (T ^ U) | (V ^ W)
	r = h + 4
	if f&-4 != r {
		h = r
		y = q
		goto p
	}
	if x == 0 {
		H = q
		goto n
	}
	s = r
	C = q
	goto l
f:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return 0
}
func Fn20045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, k, u, l, n, f, e, v, c, o, w, x, y, z, A int32
	var B, h, C, D, E, F, p, G, d, q, H, I, J, K, L, N int32
	var i, O, P, Q, R, S, r, T int32
	var s, t int64
	if base.B2i32(l3 == 0)|0 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j == 0 {
		goto b
	}
	g = l3
	k = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	u = Fn26279(m, 8406913, k)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto e
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto d
	}
b:
	f = 0
f:
	if f != 0 {
		goto g
	}
h:
	if l1 != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b
	return base.B2i32(Q == 0)
c:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8402907)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn16184(m, 57, 105, r, r)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	f = g
	goto f
g:
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v != 32 {
		goto c
	}
	c = l0 + 16
	o = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A & 268435455
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = 268435452
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B & h
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C & h
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D & h
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967296
	goto h
i:
	if l2 == 32 {
		d = l0 + 16
		q = 0
		H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+192)) = H
		I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+196)) = I
		J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+200)) = J
		K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		t = 0
		*(*int64)(unsafe.Add(a, uint32(d))) = t
		*(*int32)(unsafe.Add(a, uint32(d)+204)) = K
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
		L = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = L & 268435455
		N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = 268435452
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = N & i
		O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = O & i
		P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(d)+224)) = q
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = P & i
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967296
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8402907)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn16184(m, 57, 105, p, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn20052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b int64
	var e, f, g, c int32
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l2 != 0 {
		e = l2
	} else {
		e = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	if l3 != 0 {
		f = l3
	} else {
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b ^ 8387220255154660723
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		c = g
	} else {
		c = 16
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d ^ 8317987319222330741
	if c == 16 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b ^ 7237128888997146499
	} else {
	}
	return 1
}
func Fn20062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, d, i, j, f, c, e, n, o, p, q, r, s, t, k int32
	var u, g int32
	h = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	i = int32(uint32(l2+7) >> 3)
	if uint32(l3) < uint32(i) {
		goto c
	}
	j = l3
d:
	if l2 < 0 {
		goto e
	}
	f = j
f:
	if uint32(f) < uint32(l4) {
		goto g
	}
	c = l4
h:
	m.StepsLeft = a - 1
	e = Fn17014(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	p = Fn20063(m, l0, e, c, o, l5, d+12, 4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	g = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
c:
	j = i
	goto d
e:
	f = l3
	goto f
g:
	c = f
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn17017(m, e, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8801544)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 191, k, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = h
	goto b
}
func Fn20230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, c, l, d, g, n, o, p, q, r, s, t, u, h, i int32
	var v, w, x, e int32
	var j, y, z int64
	f = 0
	k = m.G0
	c = k - 80
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 32768 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if l4 != h {
		goto d
	}
	i = 0
e:
	if i != 0 {
		e = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	w = Fn15956(m, 0, l3, l4, l1, l2, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = w
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
c:
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8697314
	g = c + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(g))) = j
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	y = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = z
	m.StepsLeft = b - 1
	o = Fn20231(m, l0, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	m.StepsLeft = b - 1
	r = Fn16247(m, q, l3, l4)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn20232(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = t
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	i = h
	goto e
}
func Fn20323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, l, n, g, o, p, q, r, d, h, s, t, u, i, j int32
	var v, w, x, y, z, k, A, B, C, D, e int32
	c = 0
	if l0 == c {
		e = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l2|f == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	d = f
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if h != 0 {
		goto f
	}
	i = 0
	j = d
g:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(b, uint32(j)+28))
	m.StepsLeft = a - 1
	x = Fn18262(m, v, 0, i, l1, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = c
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(b, uint32(k)+8))
	B = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	C = Fn16527(m, z, A, B, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = base.B2i32(C != 0)
b:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8454141)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 114, g, g)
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
d:
	p = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = p + 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn19812(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l2
	d = l2
	goto e
f:
	m.StepsLeft = a - 1
	s = Fn16399(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = s
	j = u
	goto g
}
func Fn20362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, e, q, r, s, i, f, j, t, k, l, g, n, u int32
	var v, w, x, h int32
	var o, y, z int64
	p = m.G0
	c = p - 80
	m.G0 = c
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8697314
	e = c + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	y = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = z
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if r == 0 {
		h = 1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s != 32768 {
		goto b
	}
	if base.B2i32(d == 0)|0 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto c
	}
	f = d
	j = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	t = Fn26279(m, 8697314, j)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto f
	}
	k = f + 20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		f = k
		j = l
		goto e
	}
c:
	g = 0
g:
	if g == 0 {
		goto b
	}
	n = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn17010(m, u, 9104394, n)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = 0
	m.StepsLeft = b - 1
	w = Fn17089(m, g, l0+156, 0, l0+160)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w == 0 {
		h = n
		goto a
	}
b:
	h = 1
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return h
f:
	g = f
	goto g
d:
	m.StepsLeft = b
	return 0
}
func Fn20386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, o, p, q, g, r, s, t, d, u, v, h, e, w int32
	var i, x, y, z, A, j, B, k, c int32
	f = 0
	m.StepsLeft = a - 1
	l = Fn20356(m, l0, l1, 13191, l2, l4)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if o == 6 {
		goto d
	}
	m.StepsLeft = a - 1
	s = Fn20378(m, l0, l3, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = f
		goto b
	}
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = d
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	v = u&252 | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(v)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h != 0 {
		i = h
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn16239(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = e
	if e != 0 {
		i = e
		goto c
	}
	j = 0
e:
	m.StepsLeft = a - 1
	Fn16240(m, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = k
	c = k
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8453628)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 178, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	y = Fn16241(m, i, x, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = d
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	j = A
	goto e
}
func Fn20496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, n, o, p, q, r, s, f, t, u, g, v, w int32
	var x, h, i, y, z, A, B, j, e int32
	c = 0
	k = m.G0
	d = k - 96
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	if l == 0 {
		e = c
		goto a
	}
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn20495(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		e = c
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	f = d + 16
	m.StepsLeft = a - 1
	t = Fn16249(m, s, f, d+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	w = Fn15808(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if uint32(l3) < uint32(w) {
		e = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	if g != h {
		goto d
	}
	i = 0
e:
	if i != 0 {
		e = c
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	z = Fn20485(m, f, g, l1, d+92, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z <= 0 {
		e = c
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+92))
	j = B
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = j
	e = 1
a:
	m.G0 = d + 96
	m.StepsLeft = a
	return e
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = Fn15808(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		j = o
		goto f
	}
b:
	m.StepsLeft = a
	return 0
d:
	i = h
	goto e
}
func Fn20577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, f, g, c, r, j, k, l, n, o, p, h, s, q int32
	var t int32
	d = l0 + 128
	i = *(*int32)(unsafe.Add(b, uint32(l0)+256))
	if i == 0 {
		if 1073741824 <= uint32(l3) {
			e = l1
			f = l2
			g = l3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = 1073741824
				r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
				j = 1
				m.StepsLeft = a - 1
				Fn16299(m, f, e, c, d, l0+32, int32(uint32(r)>>(uint(j)%32))&j)
				b = m.M
				a = m.StepsLeft
				k = e + c
				l = f + c
				n = g - c
				if g < c {
					e = k
					f = l
					g = n
					continue
				}
				break
				break
			}
			o = k
			p = l
			h = n
		} else {
			o = l1
			p = l2
			h = l3
		}
		if h != 0 {
			s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			q = 1
			m.StepsLeft = a - 1
			Fn16299(m, p, o, h, d, l0+32, int32(uint32(s)>>(uint(q)%32))&q)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, d, l0+32)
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
func Fn20584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, b, p, h, i, j, k, l, n, g, q, o int32
	if 1073741824 <= uint32(l3) {
		d = l1
		e = l2
		f = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = 1073741824
			p = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			h = 1
			m.StepsLeft = a - 1
			Fn16855(m, e, d, b, l0+128, l0+32, l0+256, l0+384, int32(uint32(p)>>(uint(h)%32))&h)
			c = m.M
			a = m.StepsLeft
			i = d + b
			j = e + b
			k = f - b
			if f < b {
				d = i
				e = j
				f = k
				continue
			}
			break
			break
		}
		l = i
		n = j
		g = k
	} else {
		l = l1
		n = l2
		g = l3
	}
	if g != 0 {
		q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		o = 1
		m.StepsLeft = a - 1
		Fn16855(m, n, l, g, l0+128, l0+32, l0+256, l0+384, int32(uint32(q)>>(uint(o)%32))&o)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn20765(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, k, g, d, n, l, e, f, o, p, q int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	i = *(*int32)(unsafe.Add(b, uint32(h)+64))
	j = 1
	*(*int32)(unsafe.Add(b, uint32(h)+64)) = i - j
	if i <= j {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if k == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if n == l0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l != 0 {
		d = l
		goto g
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
h:
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
j:
	if e != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
l:
	o = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, g, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20766(m, g, l0, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
i:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = e
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	goto l
a:
	m.StepsLeft = a
	return
}
func Fn20823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var g, h, a, i, b, j, k, l, n, o, c, p, d, q, r, s int32
	var t, u, v, e, w, x, f, y, z, A, B int32
	g = 31
	h = l2 >> (uint(g) % 32)
	a = l2 ^ h - h
	i = l3 >> (uint(g) % 32)
	b = l3 ^ i - i
	if uint32(a) < uint32(b) {
		j = a
	} else {
		j = b
	}
	k = 3
	if uint32(b) < uint32(a) {
		l = a
	} else {
		l = b
	}
	n = 31
	o = l0 >> (uint(n) % 32)
	c = l0 ^ o - o
	p = l1 >> (uint(n) % 32)
	d = l1 ^ p - p
	if uint32(c) < uint32(d) {
		q = c
	} else {
		q = d
	}
	r = 3
	if uint32(d) < uint32(c) {
		s = c
	} else {
		s = d
	}
	t = l0 + l2
	u = 31
	v = t >> (uint(u) % 32)
	e = t ^ v - v
	w = l1 + l3
	x = w >> (uint(u) % 32)
	f = w ^ x - x
	if uint32(e) < uint32(f) {
		y = e
	} else {
		y = f
	}
	z = 3
	if uint32(f) < uint32(e) {
		A = e
	} else {
		A = f
	}
	B = int32(uint32(y*z)>>(uint(z)%32)) + A
	return base.B2i32(int32(uint32(j*k)>>(uint(k)%32))+l+(int32(uint32(q*r)>>(uint(r)%32))+s)-B < int32(uint32(B)>>4))
}
func Fn20868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, S, f, u, T, v, w, U, V, W, x, b, X, n, d int32
	var y, z, Y, e, Z, aa, A, B, g, ab, C, D, o, p, E, q int32
	var h, F, ac, G, r, ad, ae, H int32
	var i, I, J, K, af, L, N, ag, s, ah, O, j, k, l, ai, P int64
	var aj, Q, ak, R int64
	_ = ab
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = *(*int32)(unsafe.Add(a, uint32(c)+132))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u != 0 {
		goto b
	}
	v = t
c:
	w = (v + 32) >> 6
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch U {
	case 0:
		goto d
	case 1:
		goto e
	default:
		H = 7
	}
f:
	return H
b:
	T = base.I32_div_s(t*u+36, int32(72))
	v = T
	goto c
a:
	x = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = X + x
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = 32
	z = 6
	Y = int32(uint32(d+y) >> (uint(z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(Y)
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = int32(uint32(e+y) >> (uint(z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
	ac = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac << 6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
h:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+80)))
	r = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G << (uint(r) % 32)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(f)+102)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad << (uint(r) % 32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f)+96)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (G - ae) << (uint(r) % 32)
	H = x
	goto f
e:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f)+96)))
	if w == W {
		goto a
	}
	return 23
d:
	V = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if w == (V+32)>>6 {
		goto a
	}
	return 23
g:
	i = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if i == 0 {
		goto i
	}
	g = 0
	I = int64(uint64(i) >> 1)
	J = base.I64_extend_i32_s(d)
	ab = base.B2i32(d < g)
	if d < g {
		goto j
	}
	K = J
k:
	af = base.I64_div_u_s(I|K<<16, i)
	C = base.I32_wrap_i64(af)
	if d < g {
		goto l
	}
	D = C
m:
	L = base.I64_extend_i32_s(e)
	if e < 0 {
		goto n
	}
	N = L
o:
	ag = base.I64_div_u_s(I|N<<16, i)
	o = D
	p = base.I32_wrap_i64(ag)
	E = int32(uint32(e) >> 31)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if E != 0 {
		goto q
	}
	q = p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	s = base.I64_extend_i32_s(q)
	ah = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	O = s * ah
	j = 63
	k = 32768
	l = 16
	h = -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(O+O>>(uint(j)%64)+k)>>(uint(l)%64))) & h
	ai = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	P = ai * s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(P+P>>(uint(j)%64)+k)>>(uint(l)%64))) + 63) & h
	aj = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
	Q = aj * s
	F = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(Q+Q>>(uint(j)%64)+k)>>(uint(l)%64))) + F) & h
	ak = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	R = ak * base.I64_extend_i32_s(o)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(R+R>>(uint(j)%64)+k)>>(uint(l)%64))) + F) & h
	goto h
i:
	A = 2147483647
	if d < 0 {
		goto s
	}
	B = A
t:
	o = B
	p = A
	E = int32(uint32(e) >> 31)
	goto p
s:
	B = -2147483647
	goto t
j:
	K = 0 - J
	goto k
l:
	D = g - C
	goto m
n:
	N = 0 - L
	goto o
q:
	q = 0 - p
	goto r
}
func Fn20924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, f, R, u, S, v, w, T, U, V, W, x, b, X, n int32
	var d, y, z, Y, e, Z, aa, A, B, g, ab, C, D, o, p, E int32
	var q, h, F, ac, ad, r, ae, af, G int32
	var i, H, I, J, ag, K, L, ah, s, ai, N, j, k, l, aj, O int64
	var ak, P, al, Q int64
	_ = ab
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+140))
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u != 0 {
		goto b
	}
	v = t
c:
	w = (v + 32) >> 6
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch T {
	case 0:
		goto d
	case 1:
		goto e
	default:
		G = 7
	}
f:
	return G
b:
	S = base.I32_div_s(t*u+36, int32(72))
	v = S
	goto c
a:
	x = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = X + x
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = 32
	z = 6
	Y = int32(uint32(d+y) >> (uint(z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(Y)
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = int32(uint32(e+y) >> (uint(z) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
	ac = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac << 6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
h:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+36))
	r = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad << (uint(r) % 32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ae << (uint(r) % 32)
	af = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0 - af<<(uint(r)%32)
	G = x
	goto f
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)+40))
	W = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if w == V+W {
		goto a
	}
	return 23
d:
	U = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if w == (U+32)>>6 {
		goto a
	}
	return 23
g:
	i = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if i == 0 {
		goto i
	}
	g = 0
	H = int64(uint64(i) >> 1)
	I = base.I64_extend_i32_s(d)
	ab = base.B2i32(d < g)
	if d < g {
		goto j
	}
	J = I
k:
	ag = base.I64_div_u_s(H|J<<16, i)
	C = base.I32_wrap_i64(ag)
	if d < g {
		goto l
	}
	D = C
m:
	K = base.I64_extend_i32_s(e)
	if e < 0 {
		goto n
	}
	L = K
o:
	ah = base.I64_div_u_s(H|L<<16, i)
	o = D
	p = base.I32_wrap_i64(ah)
	E = int32(uint32(e) >> 31)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if E != 0 {
		goto q
	}
	q = p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	s = base.I64_extend_i32_s(q)
	ai = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	N = s * ai
	j = 63
	k = 32768
	l = 16
	h = -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(N+N>>(uint(j)%64)+k)>>(uint(l)%64))) & h
	aj = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	O = aj * s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(O+O>>(uint(j)%64)+k)>>(uint(l)%64))) + 63) & h
	ak = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
	P = ak * s
	F = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(P+P>>(uint(j)%64)+k)>>(uint(l)%64))) + F) & h
	al = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	Q = al * base.I64_extend_i32_s(o)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(Q+Q>>(uint(j)%64)+k)>>(uint(l)%64))) + F) & h
	goto h
i:
	A = 2147483647
	if d < 0 {
		goto s
	}
	B = A
t:
	o = B
	p = A
	E = int32(uint32(e) >> 31)
	goto p
s:
	B = -2147483647
	goto t
j:
	J = 0 - I
	goto k
l:
	D = g - C
	goto m
n:
	L = 0 - K
	goto o
q:
	q = 0 - p
	goto r
}
func Fn20954(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, i, j, k, l, n, o, p, q, r, s int32
	var d int64
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	if e != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	m.StepsLeft = b - 1
	Fn20723(m, l0, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+640)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+568))
	m.StepsLeft = b - 1
	Fn20723(m, l0, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+568)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+576))
	m.StepsLeft = b - 1
	Fn20723(m, l0, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+576)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+588))
	m.StepsLeft = b - 1
	Fn20723(m, l0, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+588)) = 0
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+636))
	if g != 0 {
		goto f
	}
g:
	c = l1 + 604
	i = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	m.StepsLeft = b - 1
	Fn20723(m, f, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	goto e
f:
	m.StepsLeft = b - 1
	Fn20805(m, e, l1+636)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
}
func Fn21041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, Q, t, R, u, v, S, T, U, V, w, c, W, l, d int32
	var x, y, X, e, Y, Z, z, A, f, aa, B, C, n, o, D, p int32
	var g, E, ab, ac, q, ad, ae, F int32
	var h, G, H, I, af, J, K, ag, r, ah, L, i, j, k, ai, N int64
	var aj, O, ak, P int64
	_ = aa
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t != 0 {
		goto b
	}
	u = s
c:
	v = (u + 32) >> 6
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch S {
	case 0:
		goto d
	case 1:
		goto e
	default:
		F = 7
	}
f:
	return F
b:
	R = base.I32_div_s(s*t+36, int32(72))
	u = R
	goto c
a:
	w = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = W + w
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = 32
	y = 6
	X = int32(uint32(d+x) >> (uint(y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(X)
	e = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = int32(uint32(e+x) >> (uint(y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Z&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 281474976776192
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab << 6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+204))
	q = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac << (uint(q) % 32)
	ad = int32(*(*int16)(unsafe.Add(a, uint32(b)+236)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad << (uint(q) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0 - ae<<(uint(q)%32)
	F = w
	goto f
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+208))
	V = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if v == U+V {
		goto a
	}
	return 23
d:
	T = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if v == (T+32)>>6 {
		goto a
	}
	return 23
g:
	h = int64(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	if h == 0 {
		goto i
	}
	f = 0
	G = int64(uint64(h) >> 1)
	H = base.I64_extend_i32_s(d)
	aa = base.B2i32(d < f)
	if d < f {
		goto j
	}
	I = H
k:
	af = base.I64_div_u_s(G|I<<16, h)
	B = base.I32_wrap_i64(af)
	if d < f {
		goto l
	}
	C = B
m:
	J = base.I64_extend_i32_s(e)
	if e < 0 {
		goto n
	}
	K = J
o:
	ag = base.I64_div_u_s(G|K<<16, h)
	n = C
	o = base.I32_wrap_i64(ag)
	D = int32(uint32(e) >> 31)
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	if D != 0 {
		goto q
	}
	p = o
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	r = base.I64_extend_i32_s(p)
	ah = int64(*(*int16)(unsafe.Add(a, uint32(b)+72)))
	L = r * ah
	i = 63
	j = 32768
	k = 16
	g = -64
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.I32_wrap_i64(int64(uint64(L+L>>(uint(i)%64)+j)>>(uint(k)%64))) & g
	ai = int64(*(*int16)(unsafe.Add(a, uint32(b)+70)))
	N = ai * r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = (base.I32_wrap_i64(int64(uint64(N+N>>(uint(i)%64)+j)>>(uint(k)%64))) + 63) & g
	aj = int64(*(*int16)(unsafe.Add(a, uint32(b)+74)))
	O = aj * r
	E = 32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = (base.I32_wrap_i64(int64(uint64(O+O>>(uint(i)%64)+j)>>(uint(k)%64))) + E) & g
	ak = int64(*(*int16)(unsafe.Add(a, uint32(b)+76)))
	P = ak * base.I64_extend_i32_s(n)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = (base.I32_wrap_i64(int64(uint64(P+P>>(uint(i)%64)+j)>>(uint(k)%64))) + E) & g
	goto h
i:
	z = 2147483647
	if d < 0 {
		goto s
	}
	A = z
t:
	n = A
	o = z
	D = int32(uint32(e) >> 31)
	goto p
s:
	A = -2147483647
	goto t
j:
	I = 0 - H
	goto k
l:
	C = f - B
	goto m
n:
	K = 0 - J
	goto o
q:
	p = 0 - o
	goto r
}
func Fn21072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, i, j, k, f, l, n, o, p, q, r, g int32
	var s, t int64
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	e = c + 12
	m.StepsLeft = b - 1
	i = Fn20726(m, l2, 4, d, l1, d, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	l = Fn20726(m, l2, 4, f, l1, f, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -2401053092612145152
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	s = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
	t = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = t
	g = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn20723(m, l2, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = r
	goto c
}
func Fn21197(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	g := m.M
	var h, i, a, l, n, o, j, e, f, u, b, d, p, q, k, r int32
	var s, t, v int32
	_ = u
	h = *(*int32)(unsafe.Add(g, uint32(l0)+16))
	if h != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return 0
a:
	v = *(*int32)(unsafe.Add(g, uint32(t)+4))
	m.StepsLeft = c
	return v
b:
	i = *(*int32)(unsafe.Add(g, uint32(l0)+20))
	a = i + h<<2&-8
	l = 0
	n = i
	o = i + h<<3
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = *(*int32)(unsafe.Add(g, uint32(a)))
	if l1 == j {
		goto e
	}
	e = j & 2147483647
	if l1 == e {
		goto f
	}
	f = l
g:
	u = base.B2i32(uint32(e) < uint32(l1))
	if uint32(e) < uint32(l1) {
		goto h
	}
	b = n
i:
	if uint32(e) < uint32(l1) {
		goto j
	}
	d = a
k:
	p = 3
	q = b + (d-b)>>4<<(uint(p)%32)
	k = a + (l1-j)<<(uint(p)%32)
	if uint32(k) < uint32(b) {
		goto l
	}
	r = k
m:
	if uint32(d) <= uint32(k) {
		goto n
	}
	s = r
o:
	if uint32(b) < uint32(d) {
		a = s
		l = f
		n = b
		o = d
		goto d
	}
	if f != 0 {
		t = f
		goto a
	}
	goto c
e:
	t = a
	goto a
f:
	f = a
	goto g
h:
	b = a + 8
	goto i
j:
	d = o
	goto k
l:
	r = q
	goto m
n:
	s = q
	goto o
}
func Fn21216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, h, b, i, j, k, f, l, n, o, c, p, q, r, g int32
	var s, t int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 0 - d
	if l2 != (l2+d-1)&e {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = l2 >> (uint(h) % 32)
		if b < 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			if i < b {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
				k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				f = j + l1>>3 - b*k
				l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				n = l | int32(base.Ui32(int32(128))>>(uint(l1&7)%32))
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(n)
			}
		}
	}
	if l3 != l3&e {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = l3 >> (uint(o) % 32)
		if c < 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			if p < c {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
				r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				g = q + l1>>3 - c*r
				s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				t = s | int32(base.Ui32(int32(128))>>(uint(l1&7)%32))
				*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(t)
			}
		}
	}
	return
}
func Fn21322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, f, n, g, o, p, h, q, r, i, s, t, u int32
	var v, d int32
	var j int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)+556))
	m.StepsLeft = a - 1
	e = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1330851634, l1, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto b
	}
	c = l0 + 388
	m.StepsLeft = a - 1
	f = Fn20816(m, l1, 25303904, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+484)) = g
	j = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+476)) = j
	*(*int64)(unsafe.Add(b, uint32(l0)+468)) = j
	o = 65535
	*(*uint16)(unsafe.Add(b, uint32(l0)+488)) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+388)))
	if p == g {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn20816(m, l1, 25304080, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if uint32(r) < 2 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn20816(m, l1, 25304096, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if uint32(t) < 5 {
		d = 0
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn20816(m, l1, 25304128, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn21484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, e, p, f, g, h, q, r, s int32
	var t int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if j != 3 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if d == k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	m.StepsLeft = b - 1
	e = Fn20779(m, l, 4, n, o, d, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = e
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = g
	h = g << 2
	if h != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = r
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	base.MemoryCopy(m, e, q, h)
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	*(*int32)(unsafe.Add(a, uint32(t+l1<<2))) = l2
	goto f
}
func Fn21939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var g, h, i, j, e, f, b, c, k, l, n, o, p, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if i != 0 {
		goto c
	}
	s = h
d:
	if s&255 != 0 {
		goto e
	}
	t = 0
f:
	u = t
g:
	m.StepsLeft = a
	return u
a:
	if l1 != 0 {
		goto h
	}
	g = 0
i:
	m.StepsLeft = a
	return g
h:
	g = -1
	goto i
b:
	m.StepsLeft = a
	return 1
c:
	j = 1
	e = l0 + j
	f = l1 + j
	b = h
	c = i
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b&255 == 0 {
		goto k
	}
	if uint32((c-65)&255) < 26 {
		goto l
	}
	k = c
m:
	l = 255
	if uint32((b-65)&l) < 26 {
		goto n
	}
	n = b
o:
	o = k&l - n&255
	if o != 0 {
		u = o
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	r = 1
	if q != 0 {
		e = e + r
		f = f + r
		b = p
		c = q
		goto j
	}
	s = p
	goto d
k:
	m.StepsLeft = a
	return 1
l:
	k = c | 32
	goto m
n:
	n = b | 32
	goto o
e:
	t = -1
	goto f
}
func Fn21965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, q, g, k, r, s, t, f, l, h, n, o, p, u int32
	var v, i, w, j int32
	d = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < q {
		j = d
		goto c
	}
	g = 0
	if l2|base.B2i32(l3 == g) != 0 {
		goto e
	}
	k = g
f:
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	Fn22820(m, e+-60, l0, e+-4)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < s {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn21964(m, 8605488, l1, 25348252, 0, p, p, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
d:
	m.StepsLeft = b - 1
	Fn21834(m, e+-60)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = i
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return j
e:
	k = base.B2i32(g <= l3)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = d
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	i = d
	goto d
i:
	f = 0
	if base.B2i32(l4 == f)|0 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < l {
		goto b
	}
	if f < l3 {
		goto j
	}
	if l3 == f {
		goto k
	}
	n = 15
l:
	o = n
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
b:
	i = f
	goto d
j:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+h))) = uint16(h)
	if l == -124 {
		o = h
		goto m
	}
	goto b
k:
	n = -124
	goto l
}
func Fn21966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, q, g, k, r, s, t, f, l, h, n, o, p, u int32
	var v, i, w, j int32
	d = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < q {
		j = d
		goto c
	}
	g = 0
	if l2|base.B2i32(l3 == g) != 0 {
		goto e
	}
	k = g
f:
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	Fn22821(m, e+-60, l0, e+-4)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < s {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn21964(m, 8668676, l1, 25348262, 0, p, p, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
d:
	m.StepsLeft = b - 1
	Fn21834(m, e+-60)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = i
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return j
e:
	k = base.B2i32(g <= l3)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = d
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	i = d
	goto d
i:
	f = 0
	if base.B2i32(l4 == f)|0 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < l {
		goto b
	}
	if f < l3 {
		goto j
	}
	if l3 == f {
		goto k
	}
	n = 15
l:
	o = n
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
b:
	i = f
	goto d
j:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+h))) = uint16(h)
	if l == -124 {
		o = h
		goto m
	}
	goto b
k:
	n = -124
	goto l
}
func Fn22153(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(d, uint32(a)+uint32(_consts[143]))))
	e = k & 1
	goto c
f:
	l = int32(*(*uint8)(unsafe.Add(d, uint32(int32(uint32(a+-8192)>>5))+uint32(_consts[144]))))
	n = *(*int32)(unsafe.Add(d, uint32(l<<2)+uint32(_consts[145])))
	e = int32(uint32(n)>>(uint(a)%32)) & 1
	goto c
}
func Fn22286(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, j, g, c, d, h, k, i, l, n, o, p, q int32
	var r int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < j {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if 99 <= g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = g + 1
	m.StepsLeft = b - 1
	h = Fn21882(m, 120)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = 7
	q = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(l0+q<<2+312))) = 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 66051
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == 0 {
		goto a
	}
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(d)
	r = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	i = Fn22272(m, h, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(l0+n<<2+312))) = i
	m.StepsLeft = b
	return i
}
func Fn22302(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 3
	if uint32(d-c) <= uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn22302(m, l0, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn22302(m, l0, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l - 8 {
	case 0:
		goto e
	case 1:
		goto f
	case 2, 3, 4:
		goto g
	default:
	}
b:
	m.StepsLeft = b
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+108))
	m.StepsLeft = b - 1
	Fn22305(m, l0, B, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn23377(m, e, l1, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+108))
	m.StepsLeft = b - 1
	Fn22305(m, l0, x, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+108))
	m.StepsLeft = b - 1
	Fn22305(m, l0, r, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+96)))
	if w == 0 {
		goto b
	}
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+108))
	m.StepsLeft = b - 1
	Fn22305(m, l0, n, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, k, l, n, o, p, q, r, s, t, u, v int32
	var g, w, x, y, e, z, A, B, C, D, E, F, G, H, f int32
	_, _, _ = p, x, G
	h = m.G0
	c = h + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+52))
	m.StepsLeft = b - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
b:
	e = 0
	if l1 == e {
		f = e
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = e
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return f
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		f = E
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+60))
	m.StepsLeft = b - 1
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c, l3, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	x = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, G, H, d, I, J, l, n, o, p, K, e, q, f, r int32
	var s, t, L, g, u, v, w, N, h, O, P, Q, R, S, x, y int32
	var z, A, T, i, B, j, C, D, E, U, k int32
	_ = P
	F = m.G0
	c = F - 16
	m.G0 = c
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	H = *(*int32)(unsafe.Add(b, uint32(G)+32))
	m.StepsLeft = a - 1
	d = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = -1
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	n = 12
	o = c + n
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	K = *(*int32)(unsafe.Add(b, uint32(l)+28))
	e = p * n
	q = p
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = q + 1
	if K <= f {
		g = 0
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l)))
	s = 12
	t = e + s
	L = *(*int32)(unsafe.Add(b, uint32(r+e+s)))
	if L < 0 {
		e = t
		q = f
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = f
	g = t + r
e:
	if g == 0 {
		goto b
	}
	u = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	w = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if J&1 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	h = Fn21882(m, 64)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	Fn22788(m, v, h, l0, l2)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < S {
		goto b
	}
i:
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	y = 12
	z = c + y
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	T = *(*int32)(unsafe.Add(b, uint32(x)+28))
	i = A * y
	B = A
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = B + 1
	if T <= j {
		k = 0
		goto k
	}
	C = *(*int32)(unsafe.Add(b, uint32(x)))
	D = 12
	E = i + D
	U = *(*int32)(unsafe.Add(b, uint32(C+i+D)))
	if U < 0 {
		i = E
		B = j
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(z))) = j
	k = E + C
k:
	if k != 0 {
		u = k
		goto f
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn22794(m, v, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
h:
	m.StepsLeft = a - 1
	P = Fn23015(m, h, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22455(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i, j int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[146]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[146]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 5364
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[147]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[146]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[146]))))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[148])))
	return j & d
}
func Fn22456(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, i, j, b, d, e, f int32
	if uint32(l0) <= 55295 {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[149]))))
		b = l0&31 + g<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[149]))))
			b = l0&31 + h<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4876
			} else {
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[150]))))
				j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+i<<1)+uint32(_consts[149]))))
				b = l0&31 + j<<2
			}
		}
	}
	d = 1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[149]))))
	if 704 <= uint32(e) {
		f = -1
	} else {
		f = int32(uint32(e)>>6) - d
	}
	return f
}
func Fn22510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, d, g, h, c, e, q, f, j, r, s, k, t, u, l int32
	var n, o, v, w, x, y int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b
	return y
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d = p + l2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g < d {
		goto f
	}
	l = g
	n = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	if l2 <= 0 {
		goto a
	}
	o = l2 << 1
	if o == 0 {
		goto a
	}
	base.MemoryCopy(m, n+(l-d)<<1, l1, o)
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b
	return v
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn21884(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto e
f:
	h = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = h << 1
	if c <= d {
		h = c
		goto i
	}
	m.StepsLeft = b - 1
	e = Fn21882(m, h<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f <= 0 {
		goto c
	}
	k = f << 1
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, e+(c-f)<<(uint(j)%32), r+(s-f)<<(uint(j)%32), k)
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn21884(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
		l = c
		n = e
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn22541(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, d, f, g, h, i, a, j, k, l, b int32
	e = 65535
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if d < f {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if g <= d {
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	i = h + d<<1
	a = int32(*(*uint16)(unsafe.Add(c, uint32(i))))
	if a&63488 != 55296 {
		b = a
		goto a
	}
	if a&1024 == 0 {
		goto b
	}
	if d <= f {
		b = a
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(c, uint32(i-2))))
	if l&64512 != 55296 {
		b = a
		goto a
	}
	b = a + l<<10 - 56613888
a:
	return b
b:
	j = d + 1
	if j == g {
		b = a
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(c, uint32(h+j<<1))))
	if k&64512 != 56320 {
		b = a
		goto a
	}
	return a<<10 + k - 56613888
}
func Fn22740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, e, p, f, g, c, h, i, q, d, j, k, r, l, s int32
	var n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if o != 0 {
		e = 128
	} else {
		e = 2040
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b+l1>>14<<1+e))))
	f = int32(*(*int16)(unsafe.Add(a, uint32(b+int32(uint32(l1)>>8)&62+p<<1))))
	g = f & 65535
	c = int32(uint32(l1) >> 4)
	h = c & 31
	if 0 <= f {
		i = 1
		q = int32(*(*uint16)(unsafe.Add(a, uint32(b+h<<(uint(i)%32)+g<<(uint(i)%32)))))
		n = q
	} else {
		d = 1
		j = 2
		k = b + g&32767<<(uint(d)%32) + c&24<<(uint(d)%32) + int32(uint32(h)>>(uint(j)%32))&6
		r = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
		l = c & 7 << (uint(d) % 32)
		s = int32(*(*uint16)(unsafe.Add(a, uint32(k+l)+2)))
		n = r<<(uint(l+j)%32)&196608 | s
	}
	return n + l1&15
}
func Fn22845(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var j, k, p, c, b, l, d, n, e, f, o, g, h int32
	j = 0
	k = *(*int32)(unsafe.Add(i, uint32(l0)+4))
	if k == j {
		goto b
	}
	p = *(*int32)(unsafe.Add(i, uint32(l0)))
	c = p
	b = j
	l = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	if d != 45 {
		goto d
	}
	n = 0
	if 2 < uint32(b-4) {
		g = n
		h = b
		goto a
	}
	e = n
e:
	f = 1
	o = l - f
	if o != 0 {
		c = c + f
		b = e
		l = o
		goto c
	}
	g = f
	h = e
a:
	m.StepsLeft = a
	return g & base.B2i32(uint32(h-4) < 3)
b:
	m.StepsLeft = a
	return 0
d:
	if uint32((d-48)&255) < 10 {
		goto f
	}
	switch d - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		g = 0
		h = b
		goto a
	}
f:
	e = b + 1
	goto e
}
func Fn22876(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, g, p, q, r, h, s, i, j, c, t, u, d, e int32
	var v, f, w, k, x int32
	_ = o
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	if n == 2 {
		goto b
	}
	o = 75677200
	g = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if p == g {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[151]))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	if s != 1 {
		i = g
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return base.B2i32(x <= 0)
b:
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	if k <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto a
h:
	if i == 0 {
		goto b
	}
	j = 0
	m.StepsLeft = b - 1
	c = Fn22761(m, j, 25677220, 25677224, 14845, j, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < u {
		goto j
	}
	d = 0
	if c == d {
		f = d
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		f = d
		goto d
	}
	m.StepsLeft = b - 1
	v = Fn22747(m, e)
	a = m.M
	b = m.StepsLeft
	f = v + e
d:
	*(*int32)(unsafe.Add(a, _consts[155])) = f
k:
	m.StepsLeft = b - 1
	Fn22872(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[156])) = 14846
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[152])) = w
	*(*int32)(unsafe.Add(a, _consts[151])) = 2
	goto a
e:
	m.StepsLeft = b - 1
	Fn22549(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(q)
	goto f
c:
	goto h
g:
	h = 1
	*(*int32)(unsafe.Add(a, _consts[151])) = h
	i = h
	goto c
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[154])) = 0
	goto k
}
func Fn23017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var t, d, u, e, v, a, f, i, j, k, g, l, h, n, w, o int32
	var p, q, r, s, x, y int32
	_ = x
	t = 2
	*(*uint16)(unsafe.Add(c, uint32(l0)+4)) = uint16(t)
	*(*int32)(unsafe.Add(c, uint32(l0))) = 25677816
	d = int32(*(*int16)(unsafe.Add(c, uint32(l1)+4)))
	if l2 < 0 {
		u = *(*int32)(unsafe.Add(c, uint32(l1)+8))
		if d < 0 {
			e = u
		} else {
			e = d >> 5
		}
		g = e
		l = e
		h = e >> 31 & e
	} else {
		v = *(*int32)(unsafe.Add(c, uint32(l1)+8))
		if d < 0 {
			a = v
		} else {
			a = d >> 5
		}
		if l2 < a {
			f = l2
		} else {
			f = a
		}
		if f < a {
			i = f
		} else {
			i = a
		}
		j = 0
		if j <= a {
			k = i
		} else {
			k = j
		}
		g = a - f
		l = a
		h = k
	}
	n = 0
	w = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	if d&2 != 0 {
		o = l1 + 6
	} else {
		o = w
	}
	p = l - h
	if g < p {
		q = g
	} else {
		q = p
	}
	r = 0
	if r <= g {
		s = q
	} else {
		s = r
	}
	m.StepsLeft = b - 1
	x = Fn23018(m, l0, n, n, o, h, s)
	c = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return l0
}
func Fn23026(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var e, n, j, b, o, c, f, p, h, i, k, g, l, q int32
	if l1 < -1 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if e&16 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = e & 2
	if j != 0 {
		goto c
	}
	b = n
d:
	if l1 == -1 {
		goto e
	}
	if l1 < b {
		goto f
	}
	k = b
g:
	g = k
h:
	if g <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	l = e | -32
j:
	q = l & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(q)
a:
	m.StepsLeft = d
	return
c:
	b = 29
	goto d
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto k
	}
	c = o
l:
	if b <= 0 {
		i = c
		goto b
	}
	f = c
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if p == 0 {
		i = f
		goto b
	}
	h = f + 2
	if uint32(h) < uint32(c+b<<1) {
		f = h
		goto m
	}
	i = h
b:
	g = (i - c) >> 1
	goto h
k:
	c = l0 + 6
	goto l
f:
	k = l1
	goto g
i:
	l = e&31 | g<<5
	goto j
}
func Fn23029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, e, f, l, n, c, g, h, i, o, p, q, r int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if j&4 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = k - 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e - f
	if e != f {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn21884(m, l-4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c)
	g = base.I32_extend16_s(c)
	if c&2 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	if g < 0 {
		goto e
	}
f:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
b:
	m.StepsLeft = b
	return l0
c:
	m.StepsLeft = b
	return 0
d:
	if l0 == l1 {
		goto b
	}
	h = g >> 5 << 1
	if h == 0 {
		goto b
	}
	i = 6
	base.MemoryCopy(m, l0+i, l1+i, h)
	m.StepsLeft = b
	return l0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	goto f
}
func Fn23048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, u, v, g, h, w, c, k, l, i, n, o, p, q int32
	var r, s, t, d int32
	e = 0
	f = -1
	if base.B2i32(l1 == e)|(base.B2i32(l3 == e)|base.B2i32(l2 < e)) != 0 {
		d = f
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if j&1 != 0 {
		d = f
		goto a
	}
	if l3 < 0 {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = base.I32_extend16_s(j)
	if g&2 != 0 {
		goto d
	}
	h = v
e:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g < 0 {
		goto f
	}
	c = g >> 5
g:
	if l4 < c {
		goto h
	}
	k = c
i:
	l = 0
	if l <= l4 {
		goto j
	}
	i = l
k:
	n = c - i
	if l5 < n {
		goto l
	}
	o = n
m:
	p = 0
	if p <= l5 {
		goto n
	}
	q = p
o:
	r = 1
	m.StepsLeft = a - 1
	s = Fn23268(m, h+i<<1, q, l1+l2<<(uint(r)%32), l3)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto p
	}
	t = -1
q:
	d = t
a:
	m.StepsLeft = a
	return d
b:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(l1+l2<<1))))
	if u == 0 {
		d = f
		goto a
	}
	goto c
d:
	h = l0 + 6
	goto e
f:
	c = w
	goto g
h:
	k = l4
	goto i
j:
	i = k
	goto k
l:
	o = l5
	goto m
n:
	q = o
	goto o
p:
	t = (s - h) >> (uint(r) % 32)
	goto q
}
func Fn23306(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, j, g, d, b, k, l, h, n, i, e int32
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < j {
		e = f
		goto a
	}
	if 18446744071562067967 <= uint64(l2-2147483648) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return e
d:
	m.StepsLeft = c - 1
	b = Fn23304(m, l0, 480, l3)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < l {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 25698052
	h = base.I32_wrap_i64(l2)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if l2 < 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 240
	e = b
	goto a
b:
	if l2 == 0 {
		goto h
	}
	g = l1
i:
	if l1 != 0 {
		goto j
	}
	d = g
k:
	if d != 0 {
		goto d
	}
	goto c
h:
	g = 25698048
	goto i
j:
	d = l1
	goto k
e:
	m.StepsLeft = c
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n | 2
	goto g
}
func Fn23342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var p, q, i, B, e, f, j, C, r, k, s, b, t, g, D, u int32
	var v, c, w, h, E, l, n, F, x, G, o, H, y, z, A int32
	p = 0
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	i = base.I32_extend16_s(q)
	if q&17 != 0 {
		e = p
		goto b
	}
	if i&2 != 0 {
		e = l0 + 6
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = B
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = e + f<<1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < 0 {
		goto c
	}
	r = i >> 5
d:
	k = r - f
	if k <= 0 {
		c = j
		goto a
	}
	s = 1
	b = j
	t = k + s
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 256 <= uint32(g) {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))))
	if D&4 == 0 {
		c = b
		goto a
	}
g:
	u = 1
	v = t - u
	if u < v {
		b = b + 2
		t = v
		goto e
	}
	c = j + k<<(uint(s)%32)
a:
	w = c - e
	h = w >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < 0 {
		goto h
	}
	n = l >> 5
i:
	if n != h {
		goto j
	}
	z = p
	A = f
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	m.StepsLeft = d
	return z
c:
	r = C
	goto d
f:
	if uint32((g-8234)&65535) < 65508 {
		c = b
		goto a
	}
	if 24 <= uint32((g-8208)&65535) {
		goto g
	}
	c = b
	goto a
h:
	n = E
	goto i
j:
	if uint32(h) < uint32(n) {
		goto l
	}
	o = 65535
m:
	H = base.B2i32(o == l2)
	if o == l2 {
		goto n
	}
	y = f
o:
	z = H
	A = y
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l&2 != 0 {
		goto p
	}
	x = F
q:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(x+w))))
	o = G
	goto m
p:
	x = l0 + 6
	goto q
n:
	y = h + 1
	goto o
}
func Fn23343(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, d, s, f, g, n, h, b, o, i, t, p, q, u, j, k int32
	var r, l int32
	e = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if f < e {
		goto b
	}
	g = f >> 5
c:
	if base.B2i32(g <= d)|base.B2i32(uint32(g) <= uint32(d)) != 0 {
		l = e
		goto a
	}
	n = 1
	h = d << (uint(n) % 32)
	b = d + n
	o = f
	i = e
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&2 != 0 {
		goto e
	}
	p = t
f:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+h))))
	if 9 < uint32((q-48)&65535) {
		l = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j < 0 {
		goto g
	}
	k = j >> 5
h:
	r = i*10 + q - 48
	if base.B2i32(b < k)&base.B2i32(uint32(b) < uint32(k)) != 0 {
		h = h + 2
		b = b + 1
		o = j
		i = r
		goto d
	}
	l = r
a:
	m.StepsLeft = c
	return l
b:
	g = s
	goto c
e:
	p = l0 + 6
	goto f
g:
	k = u
	goto h
}
func Fn23358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, d, e, h, l, f, g, n, o, i, p int32
	m.StepsLeft = a - 1
	c = Fn23355(m, l0, l1, 0, 1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = int32(*(*int16)(unsafe.Add(b, uint32(c)+4)))
	if d < 0 {
		goto d
	}
	e = d >> 5
e:
	if e < 254 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	if h&4 != 0 {
		goto a
	}
	if d&17 != 0 {
		f = 0
		goto b
	}
	if d&2 != 0 {
		f = c + 6
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	f = l
b:
	g = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(f+e<<1) {
		goto g
	}
	if e == 254 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l3))) = h | 4
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
d:
	e = k
	goto e
g:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if uint32(n) <= 127 {
		g = g + 2
		goto f
	}
	goto a
h:
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d&2 != 0 {
		goto j
	}
	i = o
k:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(i)+506)))
	if p == 46 {
		goto a
	}
	goto i
j:
	i = c + 6
	goto k
}
func Fn23377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, e, f, o, h, d, p, g, q, i, j, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= -2 {
		goto a
	}
	e = c + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < f {
		goto d
	}
	if 1073741824 <= f {
		goto a
	}
	h = f << 1
	if e < h {
		goto e
	}
	d = e
f:
	if 536870912 <= uint32(d) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	g = Fn21883(m, p, d<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = i
	k = g
	l = i + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k+j<<2))) = l1
	goto c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = c
	k = o
	l = e
	goto i
e:
	d = h
	goto f
g:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return
}
func Fn23466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, d, c, h, e, i int32
	var j int64
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f <= 0 {
		b = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+106)) = uint8(b)
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+127)) = uint8(b)
		*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 4294967297
		g = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+109)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(b)
		d = *(*int32)(unsafe.Add(a, uint32(l0)+284))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
		c = *(*int32)(unsafe.Add(a, uint32(l0)+280))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
		j = *(*int64)(unsafe.Add(a, uint32(l0)+288))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = base.I64_rotl(j, int64(32))
		h = base.B2i32(0 < c)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b
		if 0 < c {
			e = c
		} else {
			e = b - c
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
		i = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(i)
	} else {
	}
	return
}
func Fn23620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, f, g float64
	var k, d, h, l, n, c, o, i, p, q, r, s, t, u, v, w int32
	var x, y int32
	e = float64(0)
	k = m.G0
	d = k - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if h == 0 {
		g = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryFill(m, c+4, int32(0), int32(220))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if i == s {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	j = Fn23450(m, c, d+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u <= 0 {
		f = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = i
	f = float64(0)
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f
b:
	m.StepsLeft = b - 1
	Fn23852(m, l2, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn23689(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, e, i, d, j, k, l, n, o, f, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < g {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn21882(m, 56)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < o) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 7
		m.StepsLeft = b
		return 0
	}
c:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn23074(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn22781(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < i {
		goto b
	}
	d = c + 4
	m.StepsLeft = b - 1
	Fn22779(m, d, 15386, 15387, 0, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 14264
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 15388
	m.StepsLeft = b
	return c
}
func Fn23733(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, h, c, l, f, n, o, p, q, r, i, g, s, t int32
	var u, v, w, x int32
	var j int64
	_ = v
	k = m.G0
	d = k - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if e != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if h == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn23688(m, h, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn23696(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	c = Fn21882(m, 20)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	i = 0
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if g != 0 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = i
	goto f
a:
	m.StepsLeft = b
	return
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 57561528
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	f = Fn23688(m, c, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o <= 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
k:
	i = f
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, c, j, e, k, l, g, n, o, p, q, r, s, t, u int32
	var d, h, v, b int32
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < j {
		b = f
		goto a
	}
	e = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+204)))
	if k <= l {
		goto b
	}
	g = e
c:
	if g == 19 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if 0 < p {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if r <= 0 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = s
a:
	m.G0 = c + 16
	return b
b:
	g = 19
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if n <= 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = o
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if u <= 0 {
		goto h
	}
	d = t
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	h = d + -5500
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	if 1^base.B2i32(h < d) != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = v
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 1 {
		goto g
	}
	goto f
h:
	d = 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
	goto a
}
func Fn23940(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	q := m.M
	var a, i, j, b, k, d, l, n, o, e, c int32
	var f, g, h, p int64
	a = l0 - 1
	f = base.I64_extend_i32_s(a) * 365
	if 0 < l0 {
		i = base.I32_div_u_s(a, int32(400))
		j = base.I32_div_u_s(a, int32(100))
		g = base.I64_extend_i32_u(i) + (f + base.I64_extend_i32_u(int32(uint32(a)>>2)+1721423))
		h = base.I64_extend_i32_u(j)
	} else {
		b = 0 - l0
		k = base.I32_div_u_s(b, int32(400))
		d = -1
		l = base.I32_div_u_s(b, int32(100))
		g = base.I64_extend_i32_s(1721422-int32(uint32(b)>>2)) + base.I64_extend_i32_s(k^d) + f
		h = base.I64_extend_i32_s(l ^ d)
	}
	if l0&3 != 0 {
		c = 0
	} else {
		n = base.I32_rem_s(l0, int32(100))
		if n != 0 {
			c = 12
		} else {
			o = base.I32_rem_s(l0, int32(400))
			if o != 0 {
				e = 0
			} else {
				e = 12
			}
			c = e
		}
	}
	p = int64(*(*int16)(unsafe.Add(q, uint32(l1<<1+c<<1)+uint32(_consts[157]))))
	return p + (base.I64_extend_i32_s(l2) + g - h) - 2440586
}
func Fn24063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, E, e, f, p, F, ao, q, r, ap, g, G, H, s, I, J int32
	var K, L, N, O, t, P, c, aq, Q, h, d, u, ar, R, v, as int32
	var S, i, T, U, w, V, at, x, W, X, Y, y, j, Z, au, aa int32
	var ab, k, z, av, ac, ad, ae, A, B, af, aw, l, ag, ax, C, n int32
	var ah, ai, D, aj, ak, al, o, ay, am, az, aA int32
	_ = az
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E < 0 {
		goto b
	}
	e = E >> 5
c:
	f = e >> 31 & e
	p = e - f
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if F&1 != 0 {
		t = -1
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = base.I32_extend16_s(F)
	if q&2 != 0 {
		goto e
	}
	r = ao
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q < 0 {
		goto g
	}
	g = q >> 5
h:
	if f < g {
		goto i
	}
	G = g
j:
	H = 0
	if H <= f {
		goto k
	}
	s = H
l:
	I = g - s
	if p < I {
		goto m
	}
	J = I
n:
	K = 0
	if K <= p {
		goto o
	}
	L = K
p:
	m.StepsLeft = b - 1
	N = Fn23268(m, r+s<<1, L, 57572528, 12)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto q
	}
	O = -1
r:
	t = O
d:
	if 0 <= t {
		goto s
	}
t:
	m.StepsLeft = b
	return
b:
	e = an
	goto c
e:
	r = l1 + 6
	goto f
g:
	g = ap
	goto h
i:
	G = f
	goto j
k:
	s = G
	goto l
m:
	J = p
	goto n
o:
	L = J
	goto p
q:
	O = (N - r) >> 1
	goto r
s:
	P = 47
	c = t + 12
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if Q < 0 {
		goto u
	}
	h = Q >> 5
v:
	if c < h {
		goto w
	}
	d = h
x:
	u = h - d
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if R&2 != 0 {
		goto y
	}
	v = ar
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = base.I32_extend16_s(R)
	if S < 0 {
		goto A
	}
	i = S >> 5
B:
	if d < i {
		goto C
	}
	T = i
D:
	U = 0
	if U <= d {
		goto E
	}
	w = U
F:
	V = 0
	at = m.G0
	x = at - 16
	m.G0 = x
	*(*uint16)(unsafe.Add(a, uint32(x)+14)) = uint16(P)
	W = i - w
	if u < W {
		goto G
	}
	X = W
H:
	Y = 0
	if Y <= u {
		goto I
	}
	y = Y
J:
	if y <= 0 {
		k = V
		goto a
	}
	j = v + w<<1
	Z = y << 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if P == au {
		goto L
	}
	aa = 2
	ab = Z - aa
	if ab != 0 {
		j = j + aa
		Z = ab
		goto K
	}
	k = V
a:
	m.G0 = x + 16
	if k != 0 {
		goto M
	}
	z = -1
N:
	if z < 0 {
		goto O
	}
	ae = z
P:
	A = ae - c
	B = l0 + 260
	af = 25
	aw = m.G0
	l = aw - 16
	m.G0 = l
	ag = 0
	if base.B2i32(B == ag)|0 == ag {
		goto Q
	}
R:
	m.G0 = l + 16
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(aA)
	goto t
u:
	h = aq
	goto v
w:
	d = c
	goto x
y:
	v = l1 + 6
	goto z
A:
	i = as
	goto B
C:
	T = d
	goto D
E:
	w = T
	goto F
G:
	X = u
	goto H
I:
	y = X
	goto J
L:
	k = j
	goto a
M:
	z = (k - v) >> 1
	goto N
O:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ac < 0 {
		goto S
	}
	ad = ac >> 5
T:
	ae = ad
	goto P
S:
	ad = av
	goto T
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if C < 0 {
		goto U
	}
	n = C >> 5
V:
	if c < n {
		goto W
	}
	ah = n
X:
	ai = 0
	if ai <= c {
		goto Y
	}
	D = ai
Z:
	aj = n - D
	if A < aj {
		goto aa
	}
	ak = aj
ab:
	al = 0
	if al <= A {
		goto ac
	}
	o = al
ad:
	if o <= af {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	m.StepsLeft = b - 1
	az = Fn23285(m, B, af, o, l+12)
	a = m.M
	b = m.StepsLeft
	goto R
U:
	n = ax
	goto V
W:
	ah = c
	goto X
Y:
	D = ah
	goto Z
aa:
	ak = A
	goto ab
ac:
	o = ak
	goto ad
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if C&2 != 0 {
		goto ag
	}
	am = ay
ah:
	m.StepsLeft = b - 1
	Fn22807(m, D<<1+am, B, o)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	am = l1 + 6
	goto ah
}
func Fn24108(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, l, n, d, o, p, q, e, r, s, t, u, v, i, w int32
	var j, c, f, x, y, z, g, A, B, C int32
	_ = u
	h = l0 + 320
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	n = Fn26279(m, k, l)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(n == 0) == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+652)) = 0
	m.StepsLeft = b - 1
	u = Fn21980(m, h, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	w = m.G0
	j = 16
	c = w - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 161
	m.StepsLeft = b - 1
	Fn21961(m, c+8, i, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+672)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	if g != 0 {
		goto k
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = 0
	goto d
e:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var b, c, w, x, y, o, g, d, z, A, B, p, h, q, i, j int32
	var k, l, r, s, t, n, u, f, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= c {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b-c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+(c^-1)))))
	o = 1 - c
	g = x | y<<8
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 <= d {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b-d))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+(d^-1)))))
	p = 1 - d
	h = A | B<<8
e:
	q = g - h
	if q <= 0 {
		goto f
	}
	i = h
g:
	j = 0
	if i == j {
		f = j
		goto a
	}
	k = b + o
	l = b + p
	r = i
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == t {
		goto i
	}
	f = s - t
a:
	if f != 0 {
		goto j
	}
	v = q
k:
	m.StepsLeft = e
	return v
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	o = c + 1
	g = w
	goto c
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	p = d + 1
	h = z
	goto e
f:
	i = g
	goto g
i:
	n = 1
	u = r - n
	if u != 0 {
		k = k + n
		l = l + n
		r = u
		goto h
	}
	f = j
	goto a
j:
	v = f
	goto k
}
func Fn24259(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, i, f, g, j, c, d, p, q, r, s, k, e, t, u int32
	var l, n, v int32
	o = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b
	return v
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = i + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g <= i {
		goto d
	}
	l = g
	n = h
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*uint8)(unsafe.Add(a, uint32(n+(l-f)))) = uint8(o)
	goto c
d:
	j = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = j << 1
	if c <= f {
		j = c
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn21882(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn21884(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		l = c
		n = d
		goto e
	}
a:
	m.StepsLeft = b
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn21884(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b
	return s
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, d+(c-e), k+(t-e), e)
	goto i
}
func Fn24288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, k, c, l, f, j, n, o, p, q, r, d, s, t, u, v int32
	var w, e, g, x, y, z, A, B, h, C, D, E, F, G int32
	_, _, _, _ = q, v, A, F
	i = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = i
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(i)
	f = c + 24
	j = 8997040
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	m.StepsLeft = b - 1
	n = Fn26286(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	q = Fn21878(m, l3, o, p, l4)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn26286(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	v = Fn21878(m, l3, t, u, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = c + 8
	if l1 != 0 {
		goto d
	}
	g = 8435251
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn26286(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	A = Fn21878(m, l3, y, z, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l2 != 0 {
		goto h
	}
	h = 8469975
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn26286(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	F = Fn21878(m, l3, D, E, l4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto c
d:
	g = 8657600
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto g
h:
	h = 8469850
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto k
}
func Fn24320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, f, g, aa, ab, ac, s, h, ad, ae, t, af, c, ag, i, ah int32
	var e, ai, j, u, v, aj, w, x, y, z, k, A, B, ak, C, al int32
	var D, E, F, am, l, G, H, an, I, ao, J, K, L, N, ap, O int32
	var aq, P, Q, R, ar, n, o, S, as, p, at, T, U, V, au, q int32
	var W, X, av, d, Y, aw, ax, r, ay, az, aA int32
	_, _ = aw, ay
	Z = m.G0
	f = Z - 128
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if g != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	m.StepsLeft = b - 1
	h = Fn24181(m, f, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn24490(m, l2+96, h, l3)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	t = 5
	if s == 0 {
		r = t
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < af {
		r = t
		goto d
	}
	c = f - -64
	m.StepsLeft = b - 1
	Fn24905(m, c, s, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	i = 5
	ah = m.G0
	e = ah - 32
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if j < 0 {
		goto g
	}
	u = j >> (uint(i) % 32)
h:
	switch u - 1 {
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
	default:
	}
c:
	d = -1
a:
	m.G0 = e + 32
	if d < 0 {
		goto n
	}
	Y = d
o:
	m.StepsLeft = b - 1
	aw = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	r = Y
d:
	m.StepsLeft = b - 1
	ay = Fn24179(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = l0 + r*96 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = aA
	m.G0 = f + 128
	m.StepsLeft = b
	return
e:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32))(m, g, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return
m:
	q = 0
	W = 5
	X = 57607032
	m.StepsLeft = b - 1
	av = Fn23035(m, c, q, W, X, q, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	if av == q {
		d = i
		goto a
	}
	goto c
l:
	n = 4
	o = 0
	S = 57607012
	m.StepsLeft = b - 1
	as = Fn23035(m, c, o, n, S, o, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	if as == o {
		d = n
		goto a
	}
	p = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if T < p {
		goto p
	}
	U = T >> 5
q:
	V = 57607022
	m.StepsLeft = b - 1
	au = Fn23035(m, c, p, U, V, 0, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	if au != 0 {
		goto c
	}
	d = p
	goto a
k:
	l = 0
	G = 3
	H = 57606988
	m.StepsLeft = b - 1
	an = Fn23035(m, c, l, G, H, l, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	if an == l {
		goto r
	}
	I = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if J < I {
		goto s
	}
	K = J >> 5
t:
	L = 57606996
	N = 0
	m.StepsLeft = b - 1
	ap = Fn23035(m, c, I, K, L, N, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	if ap == N {
		goto u
	}
	O = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if P < O {
		goto v
	}
	Q = P >> 5
w:
	R = 57607004
	m.StepsLeft = b - 1
	ar = Fn23035(m, c, O, Q, R, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	if ar != 0 {
		goto c
	}
	d = 3
	goto a
j:
	k = 0
	A = 2
	B = 57606976
	m.StepsLeft = b - 1
	ak = Fn23035(m, c, k, A, B, k, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	if ak == k {
		goto x
	}
	C = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if D < C {
		goto y
	}
	E = D >> 5
z:
	F = 57606982
	m.StepsLeft = b - 1
	am = Fn23035(m, c, C, E, F, 0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if am != 0 {
		goto c
	}
	d = 7
	goto a
i:
	v = 6
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto A
	}
	w = aj
B:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if x == 49 {
		goto C
	}
	y = -1
D:
	if x == 48 {
		goto E
	}
	z = y
F:
	d = z
	goto a
g:
	u = ai
	goto h
A:
	w = c + v
	goto B
C:
	y = 7
	goto D
E:
	z = v
	goto F
x:
	d = 6
	goto a
y:
	E = al
	goto z
r:
	d = 1
	goto a
s:
	K = ao
	goto t
u:
	d = 2
	goto a
v:
	Q = aq
	goto w
p:
	U = at
	goto q
n:
	Y = i
	goto o
}
func Fn24339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, bI, c, aJ, aK, h, aL, s, t, aM, u, bJ, bK, aN, v, aO int32
	var w, x, aP, bL, y, z, A, i, B, bM, bN, aQ, aR, C, D, E int32
	var F, aS, G, aT, bO, aU, bP, bQ, aV, d, bR, bS, bT, H, bU, aW int32
	var aX, aY, aZ, j, a0, I, J, a1, K, bV, bW, a2, L, a3, N, O int32
	var a4, bX, P, Q, R, k, S, bY, bZ, a5, a6, T, U, V, W, a7 int32
	var X, a8, b0, a9, b1, b2, ba, e, bb, Y, bc, Z, aa, ab, l, bd int32
	var ac, ad, be, bf, bg, bh, n, bi, ae, af, bj, ag, b3, b4, bk, ah int32
	var bl, ai, aj, bm, b5, ak, al, am, o, an, b6, b7, bn, bo, ao, ap int32
	var aq, ar, bp, as, bq, b8, br, b9, ca, bs, f, bt, bu, bv, bw, p int32
	var bx, at, au, by, av, cb, cc, bz, aw, bA, ax, ay, bB, cd, az, aA int32
	var aB, q, aC, ce, cf, bC, bD, aD, aE, aF, aG, bE, aH, bF, cg, bG int32
	var ch, ci, bH, g, r int32
	var cj, ck, cl int64
	aI = 0
	bI = m.G0
	c = bI - 32
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aJ != 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aP <= 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	z = aP
	A = aI
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(z+A) >> 1)
	B = *(*int32)(unsafe.Add(a, uint32(bL+i<<2)))
	if 0 <= B {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aQ = bN + B&2147483647
p:
	m.StepsLeft = b - 1
	aR = Fn26279(m, l2, aQ)
	a = m.M
	b = m.StepsLeft
	if aR < 0 {
		goto q
	}
	if aR == 0 {
		E = i
		F = y
		goto f
	}
	C = z
	D = i + 1
r:
	if D < C {
		z = C
		A = D
		goto n
	}
	d = 0
a:
	if d == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l4)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	m.StepsLeft = b - 1
	m.T0[bS].(func(*base.Module, int32, int32, int32))(m, c+8, l4, l5)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto t
	}
	cj = *(*int64)(unsafe.Add(a, uint32(c)+21))
	*(*int64)(unsafe.Add(a, uint32(l3)+13)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cl
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bU == 0 {
		goto g
	}
	aW = 1
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aY != 0 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if a4 <= 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Q = a4
	R = aX
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(uint32(Q+R) >> 1)
	S = *(*int32)(unsafe.Add(a, uint32(bX+k<<2)))
	if 0 <= S {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	a5 = bZ + S&2147483647
y:
	m.StepsLeft = b - 1
	a6 = Fn26279(m, H, a5)
	a = m.M
	b = m.StepsLeft
	if a6 < 0 {
		goto z
	}
	if a6 == 0 {
		V = k
		W = P
		goto h
	}
	T = Q
	U = k + 1
A:
	if U < T {
		Q = T
		R = U
		goto w
	}
	e = 0
b:
	if e != 0 {
		r = aW
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if base.B2i32(Y == 0)|base.B2i32(Y != bc) != 0 {
		ac = Y
		ad = bc
		goto i
	}
	Z = bb + 1
	aa = 8677356
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if l == 0 {
		ac = l
		ad = ab
		goto i
	}
	bd = 1
	if l == ab {
		Z = Z + bd
		aa = aa + bd
		goto B
	}
	ac = l
	ad = ab
i:
	if ac-ad == 0 {
		goto g
	}
	be = 8677355
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bg != 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bm <= 0 {
		goto D
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	al = bm
	am = bf
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(uint32(al+am) >> 1)
	an = *(*int32)(unsafe.Add(a, uint32(b5+o<<2)))
	if 0 <= an {
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bn = b7 + an&2147483647
G:
	m.StepsLeft = b - 1
	bo = Fn26279(m, be, bn)
	a = m.M
	b = m.StepsLeft
	if bo < 0 {
		goto H
	}
	if bo == 0 {
		aq = o
		ar = ak
		goto j
	}
	ao = al
	ap = o + 1
I:
	if ap < ao {
		al = ao
		am = ap
		goto E
	}
	f = 0
c:
	if f != 0 {
		r = aW
		goto e
	}
g:
	bt = 8838203
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bv != 0 {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bB <= 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aA = bB
	aB = bu
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(uint32(aA+aB) >> 1)
	aC = *(*int32)(unsafe.Add(a, uint32(cd+q<<2)))
	if 0 <= aC {
		goto M
	}
	cf = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bC = cf + aC&2147483647
N:
	m.StepsLeft = b - 1
	bD = Fn26279(m, bt, bC)
	a = m.M
	b = m.StepsLeft
	if bD < 0 {
		goto O
	}
	if bD == 0 {
		aF = q
		aG = az
		goto k
	}
	aD = aA
	aE = q + 1
P:
	if aE < aD {
		aA = aD
		aB = aE
		goto L
	}
	g = 0
d:
	r = base.B2i32(g != 0)
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return r
f:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aS != 0 {
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+E<<2)))
	aV = bQ
R:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aV
	d = 1
	goto a
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aK <= 0 {
		goto S
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = aK
	t = aI
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s + t
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+aM&-2))))
	if u < aL {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = bK + u + (0 - aL)
V:
	v = int32(uint32(aM) >> 1)
	m.StepsLeft = b - 1
	aO = Fn26279(m, l2, aN)
	a = m.M
	b = m.StepsLeft
	if aO < 0 {
		goto W
	}
	if aO == 0 {
		E = v
		F = h
		goto f
	}
	w = s
	x = v + 1
X:
	if x < w {
		s = w
		t = x
		goto T
	}
	d = 0
	goto a
S:
	d = 0
	goto a
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = bJ + u
	goto V
W:
	w = v
	x = t
	goto X
m:
	d = 0
	goto a
o:
	bM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aQ = bM + B
	goto p
q:
	C = i
	D = A
	goto r
Q:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aS+E<<1))))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if aT <= G {
		goto Y
	}
	aU = G
Z:
	aV = aU | 1610612736
	goto R
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+28))
	aU = bO + (G - aT)
	goto Z
s:
	r = 0
	goto e
t:
	m.StepsLeft = b
	return 0
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 != 0 {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+V<<2)))
	ba = b2
ab:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = ba
	e = 1
	goto b
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aZ <= 0 {
		goto ac
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = aZ
	J = aX
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = I + J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aY+a1&-2))))
	if K < a0 {
		goto ae
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = bW + K + (0 - a0)
af:
	L = int32(uint32(a1) >> 1)
	m.StepsLeft = b - 1
	a3 = Fn26279(m, H, a2)
	a = m.M
	b = m.StepsLeft
	if a3 < 0 {
		goto ag
	}
	if a3 == 0 {
		V = L
		W = j
		goto h
	}
	N = I
	O = L + 1
ah:
	if O < N {
		I = N
		J = O
		goto ad
	}
	e = 0
	goto b
ac:
	e = 0
	goto b
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = bV + K
	goto af
ag:
	N = L
	O = J
	goto ah
v:
	e = 0
	goto b
x:
	bY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a5 = bY + S
	goto y
z:
	T = k
	U = R
	goto A
aa:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(a7+V<<1))))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if a8 <= X {
		goto ai
	}
	a9 = X
aj:
	ba = a9 | 1610612736
	goto ab
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	a9 = b0 + (X - a8)
	goto aj
j:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp != 0 {
		goto ak
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+aq<<2)))
	bs = ca
al:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bs
	f = 1
	goto c
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bh <= 0 {
		goto am
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ae = bh
	af = bf
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = ae + af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(bg+bj&-2))))
	if ag < bi {
		goto ao
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = b4 + ag + (0 - bi)
ap:
	ah = int32(uint32(bj) >> 1)
	m.StepsLeft = b - 1
	bl = Fn26279(m, be, bk)
	a = m.M
	b = m.StepsLeft
	if bl < 0 {
		goto aq
	}
	if bl == 0 {
		aq = ah
		ar = n
		goto j
	}
	ai = ae
	aj = ah + 1
ar:
	if aj < ai {
		ae = ai
		af = aj
		goto an
	}
	f = 0
	goto c
am:
	f = 0
	goto c
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bk = b3 + ag
	goto ap
aq:
	ai = ah
	aj = af
	goto ar
D:
	f = 0
	goto c
F:
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bn = b6 + an
	goto G
H:
	ao = o
	ap = am
	goto I
ak:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bp+aq<<1))))
	bq = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if bq <= as {
		goto as
	}
	br = as
at:
	bs = br | 1610612736
	goto al
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	br = b8 + (as - bq)
	goto at
k:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE != 0 {
		goto au
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+aF<<2)))
	bH = ci
av:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bH
	g = 1
	goto d
J:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bw <= 0 {
		goto aw
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+20))
	at = bw
	au = bu
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = at + au
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv+by&-2))))
	if av < bx {
		goto ay
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bz = cc + av + (0 - bx)
az:
	aw = int32(uint32(by) >> 1)
	m.StepsLeft = b - 1
	bA = Fn26279(m, bt, bz)
	a = m.M
	b = m.StepsLeft
	if bA < 0 {
		goto aA
	}
	if bA == 0 {
		aF = aw
		aG = p
		goto k
	}
	ax = at
	ay = aw + 1
aB:
	if ay < ax {
		at = ax
		au = ay
		goto ax
	}
	g = 0
	goto d
aw:
	g = 0
	goto d
ay:
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = cb + av
	goto az
aA:
	ax = aw
	ay = au
	goto aB
K:
	g = 0
	goto d
M:
	ce = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bC = ce + aC
	goto N
O:
	aD = q
	aE = aB
	goto P
au:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(bE+aF<<1))))
	bF = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	if bF <= aH {
		goto aC
	}
	bG = aH
aD:
	bH = bG | 1610612736
	goto av
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	bG = cg + (aH - bF)
	goto aD
}
func Fn24376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, f, o, p, q, g, r, s, t, u, d, e, v, h int32
	var w, x, y, z, A, i, j, k int32
	_, _ = s, x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n+c <= 0 {
		goto b
	}
	f = 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	p = Fn23876(m, l1, l2, l3, l0+4, f, c+f, o, l4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = p
c:
	m.StepsLeft = b
	return k
b:
	if 0 < c {
		goto d
	}
	d = c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < e {
		goto f
	}
	i = d
	j = e
g:
	k = j + i
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	g = 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	s = Fn23875(m, l1, l2, l0+4, g, c+g, r, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = u
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = v + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	x = Fn23875(m, l1, l3+d, l0+4, h, h+e, w, l4)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = z
	j = A
	goto g
}
func Fn24461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, o, i, j, p, c, k, q, l, r, n int32
	d = 1536
	if l1&d == d {
		b = 384
		goto a
	}
	if l1&1024 != 0 {
		b = 224
		goto a
	}
	e = 768
	if l1&e == e {
		b = 368
		goto a
	}
	if l1&512 != 0 {
		goto c
	}
	f = 216
d:
	if l1&256 != 0 {
		goto e
	}
	g = f
f:
	b = g
a:
	if l2 < 0 {
		goto b
	}
	h = l0 + b
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if o-i <= l2 {
		goto b
	}
	j = i + l2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if c < 0 {
		goto g
	}
	k = c >> 5
h:
	if uint32(j) < uint32(k) {
		goto i
	}
	n = 65535
j:
	return n & 65535
c:
	f = 376
	goto d
e:
	g = 208
	goto f
b:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = p
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&2 != 0 {
		goto k
	}
	l = q
l:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+l))))
	n = r
	goto j
k:
	l = l0 + 10
	goto l
}
func Fn24504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, o, d, p, q, e, r, s, t, f, g int32
	var u, v, h int32
	_, _, _, _, _ = j, n, p, s, u
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0|l1 == 0 {
		goto c
	}
	l = 46
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(l)
	m.StepsLeft = a - 1
	n = Fn23002(m, l2, c+12, 0, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 < l0 {
		goto d
	}
e:
	if l1 == -1 {
		goto f
	}
	f = l1 - l0
	if f <= 0 {
		goto b
	}
	g = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn23032(m, l2, 35)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = g - 1
	if h != 0 {
		g = h
		goto g
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	j = Fn23002(m, l2, 57583560, 0, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = 57583560
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	d = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn23032(m, l2, 48)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d - 1
	if e != 0 {
		d = e
		goto h
	}
	goto e
f:
	r = 42
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(r)
	m.StepsLeft = a - 1
	s = Fn23002(m, l2, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24521(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, d, s, c, t, k, l, e, n, o, u, p, v, w int32
	var f, q, x, y, z, A, B, g, r, C, D, E int32
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h < i {
		goto c
	}
d:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if C != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	j = i
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(s+d<<2)))
	if c != 0 {
		goto g
	}
	g = j
h:
	r = d + 1
	if r < g {
		j = g
		d = r
		goto f
	}
	goto d
g:
	m.StepsLeft = a - 1
	Fn21834(m, c+56)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < k {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	if x != 0 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn23074(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = B
		goto h
	}
a:
	m.StepsLeft = a
	return
i:
	l = 0
	e = l
	n = k
	o = l
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = *(*int32)(unsafe.Add(b, uint32(u+e)))
	if p != 0 {
		goto n
	}
	f = n
o:
	q = o + 1
	if q < f {
		e = e + 4
		n = f
		o = q
		goto m
	}
	goto j
n:
	m.StepsLeft = a - 1
	Fn23074(m, p)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = w
	goto o
k:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn21884(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn21884(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24751(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c int64
	var d, h, i, j, k, l, n, e, o, p, q, f, r, s, t, u int32
	var v, w int32
	g = *(*int64)(unsafe.Add(b, uint32(l1)))
	c = g + 6
	if uint64(c) <= 5 {
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn24857(m, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23074(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	switch base.I32_wrap_i64(c) - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if f != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+100)) = l1
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = l1
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn24752(m, l0, 3, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn24752(m, l0, 2, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn24752(m, l0, 1, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = l1
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	h = Fn24857(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23074(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto m
	}
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	o = Fn24857(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23074(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
i:
	m.StepsLeft = a - 1
	r = Fn24857(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23074(m, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, a, d, e, i, f, j, k, l, n, o, p, q, r int32
	var g int64
	_, _, _ = l, o, q
	h = m.G0
	a = h - 176
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+172)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+164)) = 4294967295
	*(*int32)(unsafe.Add(b, uint32(a)+160)) = 57565100
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+100)) = uint16(d)
	e = 25677816
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = e
	*(*uint16)(unsafe.Add(b, uint32(a)+32)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a))) = 57565004
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = e
	m.StepsLeft = c - 1
	Fn23004(m, a+28)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_s(l2)
	f = a + 96
	m.StepsLeft = c - 1
	j = Fn24877(m, l1, a, base.F64_convert_i32_s(l2), f, a+160, l3)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	l = Fn23015(m, l0, j)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	o = Fn23843(m, a)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	q = Fn23021(m, f)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 176
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn24903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, g, l, n, o, c, p, f, q, e, r, s, h, t, u int32
	var v, d, w, i int32
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn24901(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if n <= 0 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a - 1
	j = Fn24900(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	c = Fn21882(m, 16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = 57596924
	m.StepsLeft = a - 1
	e = Fn24891(m, c, o)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < s {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+4))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = a - 1
	Fn23403(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = d
	goto e
f:
	f = 0
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f < q {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	d = f
	goto b
}
func Fn24913(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, j, f, k, l, n, o, p, g, q, r, h, s, i, c int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57597016
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	if d < e {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn21882(m, 16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	h = Fn24913(m, g, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i <= 0 {
		goto a
	}
	c = i
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
a:
	m.StepsLeft = b
	return l0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	c = 7
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn21882(m, 36)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	n = Fn24910(m, f, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = 7
	goto c
}
func Fn25250(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, i, t, u, v, c, w, x, y, j, d, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, k int32
	var l, Q, R, n, S int64
	var e, o, p, f, q, r, g float64
	_ = z
	h = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= h {
		goto h
	}
	k = h
i:
	m.StepsLeft = b
	return k
h:
	m.StepsLeft = b - 1
	i = Fn21882(m, 648)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	u = Fn21982(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn23437(m, i, l0, u, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+644)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 1582
	l = -4420782155791597568
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 2299161
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 57565540
	y = m.G0
	j = 16
	d = y - j
	m.G0 = d
	m.StepsLeft = b - 1
	z = Fn26078(m, d)
	a = m.M
	b = m.StepsLeft
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + j
	n = 1000
	S = base.I64_div_s(R, n)
	e = base.F64_convert_i64_s(Q*n + S)
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A <= 0 {
		goto k
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= 0 {
		goto l
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+48))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		k = K
		goto i
	}
a:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto f
k:
	o = float64(1.838821689216e+17)
	if base.F64_gt(e, o) != 0 {
		goto m
	}
	p = float64(-1.84303902528e+17)
	if base.F64_lt(e, p) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	D = Fn22162(m, e)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		f = e
		goto d
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto f
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if B != 0 {
		f = o
		goto d
	}
	goto c
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if C != 0 {
		f = p
		goto d
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
l:
	q = float64(1.838821689216e+17)
	if base.F64_gt(l1, q) != 0 {
		goto o
	}
	r = float64(-1.84303902528e+17)
	if base.F64_lt(l1, r) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	H = Fn22162(m, l1)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		g = l1
		goto e
	}
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto g
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if F != 0 {
		g = q
		goto e
	}
	goto b
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if G != 0 {
		g = r
		goto e
	}
	goto b
	goto b
}
func Fn25301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, e, k, l, n, o, p, q, r, s, t int32
	var u, d, v, w, x, y int32
	m.StepsLeft = b - 1
	c = Fn24573(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+104))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn26044(m, c, 57585224, 57562016, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+92))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+120))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn21882(m, 20)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+264))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 57585052
	m.StepsLeft = b
	return d
}
func Fn25355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, f, ai, u, C, aj, D, v, ak, al, w, x, am, y, E, c int32
	var F, G, H, h, I, p, J, b, K, an, ao, L, ap, aq, ar, k int32
	var l, N, O, d, q, P, Q, R, as, S, at, au, z, T, U, V int32
	var av, W, aw, ax, r, i, ay, X, az, aA, aB, n, o, Y, Z, e int32
	var s, aa, ab, ac, aC, ad, aD, aE, A, ae, af, ag, aF, ah, aG, aH int32
	var t, j, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if u < 0 {
		goto n
	}
	C = u >> 5
o:
	if uint32(C) <= uint32(g) {
		p = 65535
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if u&2 != 0 {
		goto p
	}
	D = aj
q:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+D))))
	if v&64512 != 55296 {
		p = v
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak <= g+1 {
		p = v
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if w < 0 {
		goto r
	}
	x = w >> 5
s:
	if uint32(x) <= uint32(g) {
		h = 65535
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w&2 != 0 {
		goto t
	}
	y = am
u:
	E = y + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if c&63488 != 55296 {
		h = c
		goto a
	}
	if c&1024 == 0 {
		goto v
	}
	if g <= 0 {
		h = c
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(E-2))))
	if H&64512 != 55296 {
		h = c
		goto a
	}
	h = c + H<<10 - 56613888
a:
	I = h
w:
	b = I
x:
	K = base.B2i32(b == l1)
	if b == l1 {
		B = K
		goto i
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if an&1 == 0 {
		B = K
		goto i
	}
	if uint32(b) <= 55295 {
		goto y
	}
	if uint32(b) <= 65535 {
		goto z
	}
	if 1114111 < uint32(b) {
		k = 3596
		goto d
	}
	if 919551 < uint32(b) {
		k = 13368
		goto d
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[159]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aq<<1)+uint32(_consts[160]))))
	k = b&31 + ar<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[160]))))
	if l&8 == 0 {
		goto A
	}
	N = int32(uint32(l)>>3) & 8190
	O = int32(*(*int16)(unsafe.Add(a, uint32(N)+uint32(_consts[161]))))
	if 0 <= O {
		goto j
	}
	if b == 73 {
		i = 305
		goto b
	}
	if b != 304 {
		goto j
	}
	i = 105
b:
	if uint32(l1) <= 55295 {
		goto B
	}
	if uint32(l1) <= 65535 {
		goto C
	}
	if 1114111 < uint32(l1) {
		n = 3596
		goto e
	}
	if 919551 < uint32(l1) {
		n = 13368
		goto e
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[159]))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+aA<<1)+uint32(_consts[160]))))
	n = l1&31 + aB<<2
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[160]))))
	if o&8 == 0 {
		goto D
	}
	Y = int32(uint32(o)>>3) & 8190
	Z = int32(*(*int16)(unsafe.Add(a, uint32(Y)+uint32(_consts[161]))))
	if 0 <= Z {
		goto k
	}
	if l1 == 73 {
		j = 305
		goto c
	}
	if l1 != 304 {
		goto k
	}
	j = 105
c:
	B = base.B2i32(i == j)
i:
	return B
h:
	if p&63488 == 55296 {
		goto E
	}
	J = p
F:
	b = J
	goto x
n:
	C = ai
	goto o
p:
	D = f + 6
	goto q
r:
	x = al
	goto s
t:
	y = f + 6
	goto u
v:
	F = g + 1
	if F == x {
		h = c
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y+F<<1))))
	if G&64512 != 56320 {
		h = c
		goto a
	}
	I = c<<10 + G - 56613888
	goto w
E:
	J = -1
	goto F
f:
	i = r
	goto b
y:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[160]))))
	k = b&31 + ao<<2
	goto d
z:
	if uint32(b) < 56320 {
		goto G
	}
	L = 0
H:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+L)+uint32(_consts[160]))))
	k = b&31 + ap<<2
	goto d
G:
	L = 640
	goto H
A:
	if l&2 == 0 {
		r = b
		goto f
	}
	i = b + base.I32_extend16_s(l)>>7
	goto b
j:
	d = O & 65535
	if d&512 != 0 {
		r = b
		goto f
	}
	q = N + 25469762
	if d&16 != 0 {
		goto I
	}
	P = 0
J:
	if P == 0 {
		goto K
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[162]))))
	R = 0
	if d&256 == R {
		goto L
	}
	S = q + Q<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	z = at<<16 | au
M:
	if d&1024 != 0 {
		goto N
	}
	T = z
O:
	i = b + T
	goto b
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(U)%32))^int64(int32(-1)))&d)+uint32(_consts[162]))))
	if d&256 == 0 {
		goto P
	}
	W = q + V<<2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	r = aw<<16 | ax
	goto f
Q:
	if d&1 == 0 {
		r = b
		goto f
	}
	U = 0
	goto l
I:
	P = l & 2
	goto J
K:
	if d&2 == 0 {
		goto Q
	}
	U = 1
	goto l
L:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(q+Q<<1))))
	z = as
	goto M
N:
	T = R - z
	goto O
P:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(q+V<<1))))
	i = av
	goto b
g:
	j = t
	goto c
B:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[160]))))
	n = l1&31 + ay<<2
	goto e
C:
	if uint32(l1) < 56320 {
		goto R
	}
	X = 0
S:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+X)+uint32(_consts[160]))))
	n = l1&31 + az<<2
	goto e
R:
	X = 640
	goto S
D:
	if o&2 == 0 {
		t = l1
		goto g
	}
	j = l1 + base.I32_extend16_s(o)>>7
	goto c
k:
	e = Z & 65535
	if e&512 != 0 {
		t = l1
		goto g
	}
	s = Y + 25469762
	if e&16 != 0 {
		goto T
	}
	aa = 0
U:
	if aa == 0 {
		goto V
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[162]))))
	ac = 0
	if e&256 == ac {
		goto W
	}
	ad = s + ab<<2
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	A = aD<<16 | aE
X:
	if e&1024 != 0 {
		goto Y
	}
	ae = A
Z:
	j = l1 + ae
	goto c
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(af)%32))^int64(int32(-1)))&e)+uint32(_consts[162]))))
	if e&256 == 0 {
		goto aa
	}
	ah = s + ag<<2
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	t = aG<<16 | aH
	goto g
ab:
	if e&1 == 0 {
		t = l1
		goto g
	}
	af = 0
	goto m
T:
	aa = o & 2
	goto U
V:
	if e&2 == 0 {
		goto ab
	}
	af = 1
	goto m
W:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s+ab<<1))))
	A = aC
	goto X
Y:
	ae = ac - A
	goto Z
aa:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(s+ag<<1))))
	j = aF
	goto c
}
func Fn25396(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, i, j, k, d, l, e, f, n, o, p int32
	var g, q int64
	m.StepsLeft = c - 1
	b = Fn21882(m, 124)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25697720
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25677816
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 57607440
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
		p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
		q = *(*int64)(unsafe.Add(a, uint32(l0)+116))
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = q
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = c - 1
	d = Fn21882(m, k<<2)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
		m.StepsLeft = c
		return b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	f = e << 2
	if f != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	m.StepsLeft = c
	return b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	base.MemoryCopy(m, d, n, f)
	goto e
}
func Fn25601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, n, A, B, C, D, E, e, F, o, G, H, I, J, K int32
	var p, L, q, N, r, g, O, h, s, P, t, Q, R, S, T, U int32
	var c, u, V, W, i, X, Y, Z, j, k, l, v, w, d int32
	var x, y float64
	f = 0
	if l0 == l1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 4
	A = *(*int32)(unsafe.Add(a, uint32(z-n)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C-n)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if B != E {
		d = f
		goto a
	}
	e = 0
	if l0 == l1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 4
	G = *(*int32)(unsafe.Add(a, uint32(F-o)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I-o)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if H != K {
		c = e
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if p&1 != 0 {
		goto e
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if q&1 != 0 {
		c = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = base.I32_extend16_s(p)
	if r < 0 {
		goto f
	}
	g = r >> 5
g:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = base.I32_extend16_s(q)
	if h < 0 {
		goto h
	}
	s = h >> 5
i:
	if g != s {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h&2 != 0 {
		goto j
	}
	t = P
k:
	m.StepsLeft = b - 1
	Q = Fn23033(m, l0+4, t, g)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		c = e
		goto b
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if R != S {
		c = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	c = base.B2i32(T == U)
b:
	u = c
m:
	if u == 0 {
		d = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if V != W {
		d = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if i != X {
		d = f
		goto a
	}
	if i <= 0 {
		d = 1
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = Z
	k = Y
	l = i - 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*float64)(unsafe.Add(a, uint32(j)))
	y = *(*float64)(unsafe.Add(a, uint32(k)))
	v = base.F64_eq(x, y)
	if base.F64_ne(x, y) != 0 {
		d = v
		goto a
	}
	w = 8
	if l != 0 {
		j = j + w
		k = k + w
		l = l - 1
		goto n
	}
	d = v
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return 1
d:
	u = 1
	goto m
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L&1 != 0 {
		goto l
	}
	c = e
	goto b
f:
	g = N
	goto g
h:
	s = O
	goto i
j:
	t = l1 + 10
	goto k
}
func Fn25698(m *base.Module, l0 int32) {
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
	Fn25691(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+3128))
	m.StepsLeft = a - 1
	Fn25691(m, t)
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
	Fn21977(m, h)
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
	Fn21884(m, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21884(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn21884(m, c)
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
	Fn21884(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn25689(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23074(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn21977(m, j)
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
func Fn26036(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, f, o, q, E, d, g, F, r, s, t, u, h, i, v int32
	var j, G, w, k, H, x, p, y, I, J, l, z, A, B, C, n int32
	var e, K, L, N, O, P, Q, R, S int32
	_, _ = L, O
	D = m.G0
	c = D - 160
	m.G0 = c
	f = c + 16
	o = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = o + 2
	E = int32(*(*uint16)(unsafe.Add(b, uint32(l0+o))))
	if E != 0 {
		o = q
		goto c
	}
	d = (q - 2) >> 1
	if d <= 0 {
		goto b
	}
	if d&1 != 0 {
		goto d
	}
	s = l0
	t = f
	u = d
e:
	if d == 1 {
		goto b
	}
	h = s
	i = t
	v = u + 2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if uint32(j) <= 127 {
		goto g
	}
h:
	w = 0
i:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(w)
	k = int32(*(*uint16)(unsafe.Add(b, uint32(h+2))))
	if uint32(k) <= 127 {
		goto j
	}
k:
	x = 0
l:
	*(*uint8)(unsafe.Add(b, uint32(i+1))) = uint8(x)
	p = 2
	y = v - p
	if p < y {
		h = h + 4
		i = i + p
		v = y
		goto f
	}
b:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J != 0 {
		goto m
	}
n:
	C = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = C
	n = c + 12
	m.StepsLeft = a - 1
	e = Fn23176(m, C, 57618080, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn23163(m, e, 57618092, e, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn23163(m, e, 57618100, e, n)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn23165(m, e, c+16, 0, n)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23138(m, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = c + 160
	m.StepsLeft = a
	return Q
d:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if uint32(g) <= 127 {
		goto o
	}
p:
	r = 0
q:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(r)
	s = l0 + 2
	t = c + 17
	u = d - 1
	goto e
o:
	F = *(*int32)(unsafe.Add(b, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[163])))
	if int32(uint32(F)>>(uint(g)%32))&1 != 0 {
		r = g
		goto q
	}
	goto p
g:
	G = *(*int32)(unsafe.Add(b, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[163])))
	if int32(uint32(G)>>(uint(j)%32))&1 != 0 {
		w = j
		goto i
	}
	goto h
j:
	H = *(*int32)(unsafe.Add(b, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[163])))
	if int32(uint32(H)>>(uint(k)%32))&1 != 0 {
		x = k
		goto l
	}
	goto k
m:
	l = f | 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if z == 47 {
		goto s
	}
	B = z
t:
	if B != 0 {
		l = l + 1
		goto r
	}
	goto n
s:
	A = 58
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(A)
	B = A
	goto t
a:
	m.StepsLeft = a
	return 0
}
func Fn26120(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, h, i, j, f, g, k, o, l, c int32
	n = m.G0
	d = n - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn26106(m, l0, d+12, 75681456, 75681460, 1)
	b = m.M
	a = m.StepsLeft
	h = -1
	if e != h {
		goto c
	}
	l = h
d:
	*(*int32)(unsafe.Add(b, _consts[112])) = 44
	c = l
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	f = Fn26103(m, e, j)
	b = m.M
	a = m.StepsLeft
	if f == i {
		c = i
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[112]))
	switch g - 44 {
	case 0, 19:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		c = f
		goto a
	default:
	}
	if g == 31 {
		goto b
	}
	if g != 2 {
		c = f
		goto a
	}
b:
	m.StepsLeft = a - 1
	k = Fn26104(m, e, j)
	b = m.M
	a = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, _consts[112]))
	if o != 54 {
		c = k
		goto a
	}
	l = k
	goto d
}
func Fn26131(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[112])) = 28
	m.StepsLeft = a
	return -1
k:
	ac = *(*int32)(unsafe.Add(b, _consts[165]))
	if ac == -1 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(b, _consts[165]))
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
	Fn26108(m)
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
func Fn26241(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, o, e, p, q, d, i, j, k, f, r, l, s, n, g int32
	var t, u, v, w int32
	h = l0
	c = h & 255
	o = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c == o {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != p {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + 1
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
		m.StepsLeft = b
		return
	}
c:
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(c)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = j - 1 | j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&8 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f + r
	l = 0
f:
	if l != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = s
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n == g {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+15, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	if v != 1 {
		goto a
	}
	goto a
d:
	n = i
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k | 32
	l = -1
	goto f
h:
	m.StepsLeft = b
	return
}
func Fn26256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c != 0 {
		if c != 0 {
			base.MemoryCopy(m, h, i, c)
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = l
		g = k
	} else {
		f = e
		g = h
	}
	if uint32(f) < uint32(l2) {
		d = f
	} else {
		d = l2
	}
	if d != 0 {
		if d != 0 {
			base.MemoryCopy(m, g, l1, d)
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	} else {
		o = g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn26353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, e, i, j, k, l, n, f, o int32
	var d int64
	g = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = c - 1
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	f = 0
e:
	m.StepsLeft = c
	return f
f:
	m.StepsLeft = c - 1
	Fn12408(m, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if l1 != 0 {
		goto g
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[109]))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	f = b
	goto e
g:
	m.StepsLeft = c - 1
	e = Fn12619(m, l1)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn26381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, d, h, t, u, i, v, f, j, k, w, g, x, l, n int32
	var y, o, z, p, A, q, B, C, D, E, r, e int32
	c = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	h = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if h == c {
		goto d
	}
	o = h
e:
	if l0 != 0 {
		q = l0
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	p = Fn16798(m, z, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto c
	}
	e = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
d:
	t = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if t == 0 {
		e = c
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	i = Fn16819(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	j = 58
	m.StepsLeft = a - 1
	k = Fn26278(m, f, j)
	b = m.M
	a = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if w == j {
		goto f
	}
	g = 0
g:
	if g == 0 {
		goto h
	}
	l = g - f
i:
	if i == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn16823(m, i, f, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n == 0 {
		e = c
		goto b
	}
	o = n
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	g = k
	goto g
h:
	m.StepsLeft = a - 1
	x = Fn26286(m, f)
	b = m.M
	a = m.StepsLeft
	l = x
	goto i
c:
	B = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	C = Fn17416(m, q, o, B, l1, d+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if C != 0 {
		goto j
	}
	r = 0
k:
	e = r
	goto b
j:
	r = E
	goto k
}
func Fn26419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, d, p, c, q, r, s, i, t, u, j, v, e, w, k int32
	var l, n, f, x, y, g int32
	h = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	m.StepsLeft = a - 1
	c = Fn18196(m, d+12, l1, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		g = h
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	if r != l2 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(i == 28)|base.B2i32(i == 920) == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn16636(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(e)+84))
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = l + 1
	if k < l {
		goto f
	}
	n = k
g:
	f = n
c:
	m.StepsLeft = a - 1
	Fn16632(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		g = h
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l0))) = y
	g = f
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16632(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = h
	goto b
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8442343)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 128, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	goto c
f:
	n = e
	goto g
}
func Fn26472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, e, f, g, a, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[160]))))
		a = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[160]))))
			a = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				a = 3596
			} else {
				if 919551 < uint32(l0) {
					a = 13368
				} else {
					f = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[159]))))
					g = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[160]))))
					a = l0&31 + g<<2
				}
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[160]))))
	return h & l1
}
func Fn26488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, f, c, i, j, d, k, e, o, l, p, g int32
	h = 0
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if h < n {
		g = h
		goto b
	}
	if l1 < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l1 <= f {
		g = 1
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = 0
	if base.B2i32(c <= i)|base.B2i32(l1 <= c) == i {
		goto c
	}
	if 1073741824 <= f {
		goto a
	}
	j = f << 1
	if l1 < j {
		goto d
	}
	d = l1
e:
	if d < c {
		goto f
	}
	k = c
g:
	if 0 < c {
		goto h
	}
	e = d
i:
	if l4 <= e {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	l = Fn21883(m, o, e<<(uint(l3)%32))
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto j
	}
	if l == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l
	g = 1
b:
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 15
	m.StepsLeft = a
	return 0
d:
	d = j
	goto e
f:
	k = d
	goto g
h:
	e = k
	goto i
j:
	m.StepsLeft = a
	return 0
k:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return 0
}
func Fn26571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, d, f, k, g, r, s, t, l, c, n, u, v, w int32
	var x, y, o, z, A, B, C, D, p, q, h, E, F int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = l2 - l1
	e = l1
	d = i
	f = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k == 0 {
		l = d
		goto a
	}
	g = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[166]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[166]))))
	if s == t {
		e = e + g
		d = d + g
		f = f - g
		goto b
	}
	c = 0
d:
	if c == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
g:
	m.StepsLeft = b
	return l2
a:
	c = l
	goto d
c:
	l = i + j
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(n)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn5330(m, n, u, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5054(m, x, l1, 19)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		z = *(*int32)(unsafe.Add(a, uint32(o)+44))
		*(*int32)(unsafe.Add(a, uint32(o)+44)) = z | 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3699
		m.StepsLeft = b
		return l1
	}
h:
	m.StepsLeft = b
	return 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = l1 + (c - D)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	if l4 != 37 {
		goto i
	}
	q = 0
j:
	if 36 < uint32(l4) {
		goto k
	}
	h = l4*40 + 21818224
l:
	if h == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	m.StepsLeft = b
	return p + 1
i:
	q = l4
	goto j
k:
	h = q
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto g
}
