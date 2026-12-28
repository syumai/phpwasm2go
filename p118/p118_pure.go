package p118

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p112"
	"unsafe"
)

func Fn122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, k, u, d, c, v, w, x, g, l, n, y, z, o, A int32
	var B, h, C, D, E, F, i, j, e, p, q, r, G, H, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(t) < 1073741824 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn4429(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	c = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn115(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x + g
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(base.B2i32(l2 != l))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 9059816
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	m.StepsLeft = b - 1
	n = Fn121(m, d, g, g, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
	z = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(base.B2i32(z == 0))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	m.StepsLeft = b - 1
	h = m.T0[B].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(h)+20))
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = E * 24
	j = F
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if p != 0 {
		goto e
	}
	q = e
f:
	r = 24
	i = i - r
	j = j + r
	e = q
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	m.StepsLeft = b - 1
	G = Fn4580(m, h, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	m.StepsLeft = b
	return c
c:
	goto g
e:
	if p != 12 {
		goto c
	}
	q = e + 1
	goto f
}
func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, g, n, o, p, d, q, r, s, h, t, u, v, e int32
	var w, x, y, i, z, A, B, f, C, D, j, E int32
	var F, G, H int64
	c = 46102712
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s != 0 {
		goto d
	}
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+137)))
	if y != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (E - j) >> 4
	m.StepsLeft = b
	return 0
b:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == n {
		goto h
	}
	d = g
i:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = r + 16
	goto c
h:
	m.StepsLeft = b - 1
	Fn4694(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		d = p
		goto i
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == t {
		goto j
	}
	e = h
k:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn4694(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	e = v
	goto k
f:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == z {
		goto l
	}
	f = i
m:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = D + 16
	goto g
l:
	m.StepsLeft = b - 1
	Fn4694(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	f = B
	goto m
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, n, o, p, d, h, i, q, r, s, j, t, e, g, u int32
	var k, l, v, w int32
	var x, y int64
	f = m.G0
	c = f + -64
	m.G0 = c
	if l6 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	x = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	if l6 == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	y = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
b:
	if l1 != 0 {
		d = l1
		goto c
	}
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p
c:
	if l2 != 0 {
		goto f
	}
g:
	if d != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	j = Fn3332(m, l3, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	e = j
j:
	if l2 == 0 {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	g = e
d:
	if l0 != 0 {
		goto k
	}
	k = d
l:
	l = 0
	m.StepsLeft = b - 1
	Fn3256(m, g, l0, k, l5, l6, f+-32, l, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return l5
e:
	d = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn4517(m, 16, 8516630, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h != 0 {
		g = h
		goto d
	}
	goto g
h:
	m.StepsLeft = b - 1
	i = Fn4551(m, d+44, l3, l4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	m.StepsLeft = b - 1
	Fn4517(m, 16, 8513897, f+-48)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = u
	goto l
}
func Fn172(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, o, f, j, p, q, k, h, d, g, e, r, s, l, t, c int32
	var u, v, n, w, x, y int32
	var z int64
	i = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j == i {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if q&64 != 0 {
		goto e
	}
	k = 1
f:
	h = j - 20
	d = h
	g = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != p+k {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4982(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
d:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	k = 2
	goto f
h:
	if g == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	l = s - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = l
	if l != 0 {
		goto c
	}
	if l1 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(d+12)))
	if c == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if u&64 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	n = v - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	if n != 0 {
		goto a
	}
	if l1 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	z = *(*int64)(unsafe.Add(b, uint32(d+4)))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = z
	m.StepsLeft = a - 1
	Fn173(m, f+8, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = d + 20
	g = g + 1
	goto g
j:
	m.StepsLeft = a - 1
	Fn23726(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
b:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
i:
	m.StepsLeft = a - 1
	Fn23726(m, h)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, f, j, d, c, k, h, l, n, g, o, p, q, r, s int32
	var t, u, v int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = i
	f = 12
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = l0
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	u = *(*int32)(unsafe.Add(a, uint32(t+l1*28)+20))
	*(*int32)(unsafe.Add(a, _consts[5])) = u
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8747043, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = l0
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = *(*int32)(unsafe.Add(a, uint32(p+l1*28)+20))
	*(*int32)(unsafe.Add(a, _consts[5])) = q
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8747003, 0)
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
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = j + f
	c = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if c == 0 {
		goto a
	}
	k = base.B2i32(uint32(l1) < uint32(c))
	if k == 0 {
		goto g
	}
h:
	if uint32(c) <= uint32(l2) {
		goto i
	}
j:
	if uint32(l1) < uint32(c) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	g = n
k:
	if uint32(g) < uint32(l1) {
		goto a
	}
	if base.B2i32(uint32(l2) < uint32(c))|base.B2i32(uint32(g) < uint32(l2)) != 0 {
		goto e
	}
a:
	e = e - 1
	f = f + 16
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l1) < uint32(h) {
		g = h
		goto k
	}
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l2) <= uint32(l) {
		goto f
	}
	goto j
b:
	m.StepsLeft = b
	return
}
func Fn377(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, s, t, u, v, w, l, d, x, e, n, o, p int32
	var f, q, y, r, z, g, h, A, B, C, D int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	j = (c + i) << 2
	k = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if s == 1 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn5031(m, k, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = v
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+288)) = l
	d = i
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = z | 262144
	g = c << 2
	h = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if uint32(h) < uint32(A) {
		goto g
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	t = Fn5037(m, k, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		l = t
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	e = d - 1
	n = *(*int32)(unsafe.Add(b, uint32(x+e<<2)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	p = c + 1
	f = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = p - 1
	if q == 0 {
		r = *(*int32)(unsafe.Add(b, uint32(l0)+272))
		*(*int32)(unsafe.Add(b, uint32(l0)+272)) = r + 1
		*(*int32)(unsafe.Add(b, uint32(o+r<<2))) = n
		d = e
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	if n != y {
		p = q
		f = f + 4
		goto h
	}
	d = e
	goto b
g:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	C = *(*int32)(unsafe.Add(b, uint32(B+g)))
	m.StepsLeft = a - 1
	Fn384(m, l0, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = g + 4
	h = h + 1
	goto f
}
func Fn421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 4 {
		goto d
	}
	e = 0
	if c|32 != 102 {
		b = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o|32 != 97 {
		b = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if p|32 != 108 {
		b = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if q|32 != 115 {
		b = e
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r|32 != 101 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	b = s
a:
	return b
d:
	d = 0
	if c != 78 {
		goto e
	}
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if f|32 != 117 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g|32 != 108 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if h|32 != 108 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	return i
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if j|32 != 114 {
		b = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if k|32 != 117 {
		b = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l|32 != 101 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	return n
e:
	if base.B2i32(c == 84)|base.B2i32(c == 116) != 0 {
		goto c
	}
	if c != 110 {
		b = d
		goto a
	}
	goto f
b:
	if c != 84 {
		b = d
		goto a
	}
	goto c
	goto c
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, a, l int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn595(m, 24)
	b = m.M
	d = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = d
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(e)
	if l1 != 0 {
		h = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
		switch h + -64 {
		case 0:
			a = l1 + 20
		case 1:
			a = l1 + 20
		default:
			a = l1 + 4
		}
	} else {
		if l2 != 0 {
			i = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
			switch i + -64 {
			case 0:
				a = l2 + 20
			case 1:
				a = l2 + 20
			default:
				a = l2 + 4
			}
		} else {
			if l3 != 0 {
				j = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
				switch j + -64 {
				case 0:
					a = l3 + 20
				case 1:
					a = l3 + 20
				default:
					a = l3 + 4
				}
			} else {
				if l4 == 0 {
					a = 46101072
				} else {
					k = int32(*(*uint16)(unsafe.Add(b, uint32(l4))))
					switch k + -64 {
					case 0:
						a = l4 + 20
					case 1:
						a = l4 + 20
					default:
						a = l4 + 4
					}
				}
			}
		}
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	m.StepsLeft = d
	return c
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, s, g, t, u, h, v, e, f, w, i, j, k int32
	var x, l, y, n, z, o, A, p, B int32
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn3244(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	if base.B2i32(l1 == g)|base.B2i32(l2 == g) != 0 {
		e = g
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(t) < uint32(l2) {
		e = g
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = 20
	v = *(*int32)(unsafe.Add(a, uint32(u+l2*h-h)))
	e = v + 16
d:
	m.StepsLeft = b - 1
	f = Fn4497(m, 0, l3, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
	if e != 0 {
		goto e
	}
	i = 9059171
f:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	if e != 0 {
		goto g
	}
	j = 9059171
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if e != 0 {
		goto i
	}
	k = 9059171
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4521(m, l0, 8827748, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	p = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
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
e:
	i = 8989451
	goto f
g:
	j = e
	goto h
i:
	k = 8997889
	goto j
k:
	m.StepsLeft = b - 1
	Fn23726(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
l:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn963(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aF, c, D, aG, aH, aI, aJ, E, aK, aL, e, n, F, G, aM int32
	var aN, aO, d, H, I, J, o, h, K, L, N, aP, aQ, O, aR, P int32
	var Q, R, aS, S, aT, T, U, V, W, p, i, X, Y, Z, aU, aV int32
	var aa, aW, ab, ac, ad, aX, ae, aY, af, ag, ah, ai, q, j, aj, ak int32
	var al, aZ, a0, am, a1, an, ao, ap, a2, aq, a3, ar, as, at, au, g int32
	var r, av, a4, a5, s int32
	var a6, aw, ax, ay, az, f, aA, k, t, a7, a8, a9, aB, ba, bb, bc int64
	var u, bd, be, bf, v, bg, bh, bi, bj, w, bk, bl, bm, aC, bn, bo int64
	var bp, x, bq, br, bs, y, bt, bu, bv, bw, aD, l, z, bx, by, bz int64
	var aE, bA, bB, bC, A, bD, bE, bF, B, bG, bH, bI, bJ, bK, bL int64
	C = 0
	aF = m.G0
	c = aF - 336
	m.G0 = c
	base.MemoryFill(m, c+8, C, int32(104))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if aG == C {
		goto b
	}
	e = c + 112
	n = 0
	m.StepsLeft = b - 1
	Fn974(m, l1, e, c+120, c+128)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = n
	aw = 86400
	ax = base.I64_rem_s(l1, aw)
	ay = ax>>63&aw + ax
	F = base.I32_wrap_i64(ay)
	G = 60
	aM = base.I32_rem_u_s(F, G)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(aM)
	aN = base.I32_div_u_s(F, int32(3600))
	az = base.I64_extend_i32_u(aN)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	aO = base.I32_div_s(base.I32_wrap_i64(az*4294963696+ay), G)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_s(aO)
	f = *(*int64)(unsafe.Add(a, uint32(c)+112))
	aA = 1
	k = f - aA
	d = c + 8
	H = c + 16
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = I << 3
	o = H + J
	t = k - aA
	a7 = base.I64_div_s(t, int64(4))
	a8 = base.I64_div_s(t, int64(-100))
	a9 = base.I64_div_s(t, int64(400))
	aB = (k*365+a7+a8+a9)*86400 - 62167132800
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	K = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	ba = Fn962(m, K, k)
	a = m.M
	b = m.StepsLeft
	bb = int64(*(*int32)(unsafe.Add(a, uint32(K)+16)))
	bc = *(*int64)(unsafe.Add(a, uint32(h)+8))
	u = aB + ba + bb - bc
	L = *(*int32)(unsafe.Add(a, uint32(h)+36))
	m.StepsLeft = b - 1
	bd = Fn962(m, L, k)
	a = m.M
	b = m.StepsLeft
	be = int64(*(*int32)(unsafe.Add(a, uint32(L)+16)))
	bf = *(*int64)(unsafe.Add(a, uint32(h)+24))
	v = bd + aB + be - bf
	if u < v {
		goto c
	}
	O = 8
	*(*int64)(unsafe.Add(a, uint32(o+O))) = u
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	P = 3
	Q = aR << (uint(P) % 32)
	*(*int64)(unsafe.Add(a, uint32(H+Q))) = v
	R = c + 64
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(aS)+44)))
	*(*int64)(unsafe.Add(a, uint32(Q+R+O))) = bi
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bj = int64(*(*int32)(unsafe.Add(a, uint32(aT)+40)))
	*(*int64)(unsafe.Add(a, uint32(R+S<<(uint(P)%32)))) = bj
	T = S
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 2
	U = c + 16
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = V << 3
	p = U + W
	w = f - 1
	bk = base.I64_div_s(w, int64(4))
	bl = base.I64_div_s(w, int64(-100))
	bm = base.I64_div_s(w, int64(400))
	aC = (f*365+bk+bl+bm)*86400 - 62167132800
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	X = *(*int32)(unsafe.Add(a, uint32(i)+32))
	m.StepsLeft = b - 1
	bn = Fn962(m, X, f)
	a = m.M
	b = m.StepsLeft
	bo = int64(*(*int32)(unsafe.Add(a, uint32(X)+16)))
	bp = *(*int64)(unsafe.Add(a, uint32(i)+8))
	x = aC + bn + bo - bp
	Y = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	bq = Fn962(m, Y, f)
	a = m.M
	b = m.StepsLeft
	br = int64(*(*int32)(unsafe.Add(a, uint32(Y)+16)))
	bs = *(*int64)(unsafe.Add(a, uint32(i)+24))
	y = bq + aC + br - bs
	if x < y {
		goto e
	}
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(p+aa))) = x
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = 3
	ac = aW << (uint(ab) % 32)
	*(*int64)(unsafe.Add(a, uint32(U+ac))) = y
	ad = c + 64
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bv = int64(*(*int32)(unsafe.Add(a, uint32(aX)+44)))
	*(*int64)(unsafe.Add(a, uint32(ac+ad+aa))) = bv
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bw = int64(*(*int32)(unsafe.Add(a, uint32(aY)+40)))
	*(*int64)(unsafe.Add(a, uint32(ad+ae<<(uint(ab)%32)))) = bw
	af = ae
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 2
	aD = 1
	l = f + aD
	ag = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah << 3
	q = ag + ai
	z = l - aD
	bx = base.I64_div_s(z, int64(4))
	by = base.I64_div_s(z, int64(-100))
	bz = base.I64_div_s(z, int64(400))
	aE = (l*365+bx+by+bz)*86400 - 62167132800
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	m.StepsLeft = b - 1
	bA = Fn962(m, aj, l)
	a = m.M
	b = m.StepsLeft
	bB = int64(*(*int32)(unsafe.Add(a, uint32(aj)+16)))
	bC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	A = aE + bA + bB - bC
	ak = *(*int32)(unsafe.Add(a, uint32(j)+36))
	m.StepsLeft = b - 1
	bD = Fn962(m, ak, l)
	a = m.M
	b = m.StepsLeft
	bE = int64(*(*int32)(unsafe.Add(a, uint32(ak)+16)))
	bF = *(*int64)(unsafe.Add(a, uint32(j)+24))
	B = bD + aE + bE - bF
	if A < B {
		goto g
	}
	am = 8
	*(*int64)(unsafe.Add(a, uint32(q+am))) = A
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	an = 3
	ao = a1 << (uint(an) % 32)
	*(*int64)(unsafe.Add(a, uint32(ag+ao))) = B
	ap = c + 64
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bI = int64(*(*int32)(unsafe.Add(a, uint32(a2)+44)))
	*(*int64)(unsafe.Add(a, uint32(ao+ap+am))) = bI
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bJ = int64(*(*int32)(unsafe.Add(a, uint32(a3)+40)))
	*(*int64)(unsafe.Add(a, uint32(ap+aq<<(uint(an)%32)))) = bJ
	ar = aq
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 2
	as = 1
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(at) <= uint32(as) {
		goto i
	}
	au = at
j:
	g = c - -64
	r = au - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 0
	if r == av {
		s = av
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(g-40)))
	if l1 < bK {
		goto l
	}
	g = g + 8
	r = r - 1
	goto k
a:
	m.G0 = c + 336
	m.StepsLeft = b
	return s
b:
	if l2 != 0 {
		goto m
	}
	E = D
n:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(E)+40))
	s = aK + aL*20
	goto a
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int64)(unsafe.Add(a, uint32(aH+aI<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a6
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	E = aJ
	goto n
c:
	*(*int64)(unsafe.Add(a, uint32(o))) = u
	*(*int64)(unsafe.Add(a, uint32(o+8))) = v
	N = d + J
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(aP)+44)))
	*(*int64)(unsafe.Add(a, uint32(N)+56)) = bg
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(aQ)+40)))
	*(*int64)(unsafe.Add(a, uint32(N - -64))) = bh
	T = I
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(p))) = x
	*(*int64)(unsafe.Add(a, uint32(p+8))) = y
	Z = d + W
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bt = int64(*(*int32)(unsafe.Add(a, uint32(aU)+44)))
	*(*int64)(unsafe.Add(a, uint32(Z)+56)) = bt
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bu = int64(*(*int32)(unsafe.Add(a, uint32(aV)+40)))
	*(*int64)(unsafe.Add(a, uint32(Z - -64))) = bu
	af = V
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(q))) = A
	*(*int64)(unsafe.Add(a, uint32(q+8))) = B
	al = d + ai
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bG = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+44)))
	*(*int64)(unsafe.Add(a, uint32(al)+56)) = bG
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bH = int64(*(*int32)(unsafe.Add(a, uint32(a0)+40)))
	*(*int64)(unsafe.Add(a, uint32(al - -64))) = bH
	ar = ah
	goto h
i:
	au = as
	goto j
o:
	s = a4 + a5*20
	goto a
l:
	if l2 != 0 {
		goto p
	}
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	goto o
p:
	bL = *(*int64)(unsafe.Add(a, uint32(g-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bL
	goto q
}
func Fn1042(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, n, z, o, A, B, g, C, p, D, E, F, h, q, G int32
	var r, s, t, u, v, H, d, I, i, j, J, w, K, k, l, L int32
	var N, O int32
	var e, x, f, P, Q int64
	_ = N
	y = m.G0
	c = y - 16
	m.G0 = c
	n = 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != n {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C == 4 {
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn715(m, g, c+12, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		r = 9
		goto f
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = F
g:
	if 0 <= h {
		goto h
	}
	q = 1
	m.StepsLeft = a - 1
	Fn698(m, q, 8958705, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = q
f:
	s = r
	t = g
	u = 1
i:
	v = 0
	m.StepsLeft = a - 1
	Fn691(m, s, u, v, v, t)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	d = Fn1029(m, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = base.I64_extend_i32_u(h)
	if e == 0 {
		l = 12
		goto j
	}
	i = B - 16
	x = *(*int64)(unsafe.Add(b, uint32(i)))
	f = base.I64_div_u_s(x, e)
	P = int64(*(*uint32)(unsafe.Add(b, uint32(i)+8)))
	Q = base.I64_div_u_s(P+(x-e*f)*1000000000, e)
	j = base.I32_wrap_i64(Q)
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i)+12)))
	if 9223372035 < uint64(f) {
		goto k
	}
	if 999999999 < uint32(j) {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(d))) = f
	w = 0
	K = (base.B2i32(j != w) | base.B2i32(f != 0)) & J
	*(*uint8)(unsafe.Add(b, uint32(d)+12)) = uint8(K)
	k = w
c:
	l = k
j:
	if l != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	N = Fn1030(m, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	o = 1
	m.StepsLeft = a - 1
	Fn690(m, o, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		s = n
		t = 0
		u = 0
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	h = p
	goto g
k:
	k = 10
	goto c
l:
	k = 11
	goto c
m:
	m.StepsLeft = a - 1
	Fn1025(m, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, n, o, f, p, e, d, q, h, r, i, s, t int32
	var u, v, w, x, j, y, z, A, B, C, D, E int32
	k = m.G0
	c = k - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4819(m, l1, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p != 42 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn808(m, z, l0, A, B, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn808(m, D, l0, l1+16, g, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	e = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if e != 0 {
		goto f
	}
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(r)
	m.StepsLeft = b - 1
	i = Fn3261(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	base.MemoryCopy(m, h, f, e)
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn808(m, i, l0, t, u, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1174(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, d, e, q, r, h, s, t, u, v int32
	var w, x, y, z, A, f, g, B, C, i, D, E, F, G int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn740(m, l0, 8435502, 13, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4559(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	d = 0
	e = 12
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d < q {
		goto c
	}
	m.StepsLeft = a - 1
	Fn747(m, l0, 8495721, 8, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn740(m, l0, 8435473, 11, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn4559(m, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = z
	f = 0
	g = 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f < B {
		goto e
	}
	m.StepsLeft = a - 1
	Fn747(m, l0, 8479903, 6, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = r + e
	s = *(*int32)(unsafe.Add(b, uint32(h-8)))
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn751(m, c, s, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = d + 1
	e = e + 16
	goto b
e:
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = C + g
	D = *(*int32)(unsafe.Add(b, uint32(i-8)))
	E = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn751(m, c, D, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = f + 1
	g = g + 16
	goto d
}
func Fn1299(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, c, h, i, A, d, B, C, j, k, D, l, e, E, n int32
	var o, F, G, p, q, r, s, t, u, v, H, I, f, w, x, J int32
	var K, y int32
	g = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn708(m, d, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto c
	}
	p = d
	q = j
	r = 4
f:
	s = 9
	t = r
	u = p
	v = q
g:
	m.StepsLeft = b - 1
	Fn691(m, s, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	w = 0
	m.StepsLeft = b - 1
	x = Fn1288(m, l, w, f, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	K = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if K&64 != 0 {
		goto i
	}
	y = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto h
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = I
	goto b
d:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		s = i
		t = 0
		u = g
		v = g
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	if h == 1 {
		goto l
	}
	e = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto m
	}
	o = 2
	m.StepsLeft = b - 1
	F = Fn715(m, e, c+12, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto k
	}
	p = e
	q = o
	r = 0
	goto f
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = C
	goto c
l:
	f = 11
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	f = n
	goto b
i:
	y = 6
	goto j
}
func Fn1317(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, i, l, x, y, p, z, e, q, j, r, n, A, g, B, s int32
	var C, o, D, E, f, d, t, k, u, h, c, F, G, H, I, J int32
	var K, v, L int32
	_ = H
	w = m.G0
	i = w - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = 0
	if l1 != 0 {
		goto e
	}
	l = 46097804
f:
	m.StepsLeft = a - 1
	Fn4617(m, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	p = Fn5040(m, l0+16, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = p
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 8966688
	j = i + 12
	if e != 0 {
		n = e
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	if r != 0 {
		n = r
		goto d
	}
	f = 0
c:
	if f != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4982(m, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = i + 16
	m.StepsLeft = a
	return
e:
	l = 46097668
	goto f
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	A = Fn23720(m, n, q)
	b = m.M
	a = m.StepsLeft
	g = A + n
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	C = Fn23708(m, g, q)
	b = m.M
	a = m.StepsLeft
	o = C + g
	D = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if D != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	f = g
	goto c
h:
	s = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = s
	f = s
	goto c
i:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(E)
	*(*int32)(unsafe.Add(b, uint32(j))) = o + 1
	f = g
	goto c
g:
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = d + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if k != 0 {
		goto k
	}
	h = 0
	if d == h {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn4980(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 644245094401
	if d != 0 {
		goto l
	}
m:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(G)
	m.StepsLeft = a - 1
	H = Fn4600(m, l, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if J&64 != 0 {
		e = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	v = K - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	e = h
	goto b
k:
	if uint32(k-65) < 26 {
		goto n
	}
	u = k
o:
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(u)
	d = d + 1
	goto j
n:
	u = k | 32
	goto o
l:
	base.MemoryCopy(m, c+16, f, d)
	goto m
}
func Fn1375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, G, d, c, h, H, i, j, I, v, w, k, e, l, f, n int32
	var x, J, K, o, y, z, A, p, q, L, N, O, B, r, P, C int32
	var s, Q, D, E, t, R, F, u int32
	var S int64
	g = *(*int32)(unsafe.Add(b, _consts[10]))
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	G = Fn23713(m, g)
	b = m.M
	a = m.StepsLeft
	d = g
	c = G
f:
	h = *(*int32)(unsafe.Add(b, _consts[11]))
	if h == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	H = Fn23713(m, h)
	b = m.M
	a = m.StepsLeft
	i = h
	j = H
h:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		goto b
	}
	v = 8959609
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if w != 0 {
		goto i
	}
	A = v
j:
	p = A
	q = 0
c:
	m.StepsLeft = a - 1
	L = Fn23599(m, q)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	O = Fn23599(m, N)
	b = m.M
	a = m.StepsLeft
	if L-O != 0 {
		goto b
	}
	B = l0 + c + j
	*(*int32)(unsafe.Add(b, uint32(l1))) = B + 10
	m.StepsLeft = a - 1
	r = Fn5030(m, B+11)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	C = r + l0
	if c != 0 {
		goto k
	}
l:
	s = C + c
	Q = int32(*(*uint16)(unsafe.Add(b, _consts[12])))
	*(*uint16)(unsafe.Add(b, uint32(s)+8)) = uint16(Q)
	S = *(*int64)(unsafe.Add(b, _consts[13]))
	*(*int64)(unsafe.Add(b, uint32(s))) = S
	D = j + 1
	if D == 0 {
		u = r
		goto a
	}
	base.MemoryCopy(m, s+10, i, D)
	m.StepsLeft = a
	return r
e:
	d = 8614357
	c = 9
	goto f
g:
	i = 8918767
	j = 5
	goto h
a:
	m.StepsLeft = a
	return u
b:
	E = l0 + c
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	m.StepsLeft = a - 1
	t = Fn5030(m, E+1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	F = c + 1
	if F == 0 {
		u = t
		goto a
	}
	base.MemoryCopy(m, l0+t, d, F)
	u = t
	goto a
i:
	k = d + 1
	e = v
	l = 4
	f = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	x = 0
	if base.B2i32(n == x)|base.B2i32(l == x) != 0 {
		p = e
		q = f
		goto c
	}
	if f != n {
		goto n
	}
o:
	o = 1
	y = e + o
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if z != 0 {
		k = k + o
		e = y
		l = l - o
		f = z
		goto m
	}
	A = y
	goto j
n:
	m.StepsLeft = a - 1
	J = Fn23599(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn23599(m, n)
	b = m.M
	a = m.StepsLeft
	if J != K {
		p = e
		q = f
		goto c
	}
	goto o
d:
	m.StepsLeft = a
	return 0
k:
	base.MemoryCopy(m, C, d, c)
	goto l
}
func Fn1404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, D, E, h, F, G, p, H, e, g, I, i, j, q, r, s int32
	var k, t, u, l, n, v, w, x, o, y, z, A, B, J, c, K int32
	var L, C, N, d int32
	var O int64
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	if l0 == f {
		d = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if D != 7 {
		d = f
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn4552(m, E, 8712015, 15)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		d = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if F == 6 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn4723(m, h)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = p
	g = p
f:
	I = *(*int32)(unsafe.Add(b, uint32(g)+12))
	switch I - 5 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 3:
		goto i
	}
c:
	B = 0
	m.StepsLeft = a - 1
	Fn23443(m, B, 2, 8998322, B)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = -1
d:
	if e == 0 {
		d = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if K&64 != 0 {
		d = c
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	C = L - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = C
	if C != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	d = c
a:
	m.StepsLeft = a
	return d
h:
	l = g + 16
	n = 8457990
	v = 6
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if w == x {
		goto k
	}
	z = w - x
l:
	if z != 0 {
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	c = A
	goto d
g:
	i = g + 16
	j = 8453784
	q = 5
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if r == s {
		goto n
	}
	u = r - s
o:
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	c = 0
	goto d
i:
	O = *(*int64)(unsafe.Add(b, uint32(g)+16))
	if O != 7311156825135870576 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	c = 0
	goto d
e:
	G = *(*int32)(unsafe.Add(b, uint32(h)))
	e = f
	g = G
	goto f
b:
	m.StepsLeft = a
	return 0
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	u = 0
	goto o
k:
	o = 1
	y = v - o
	if y != 0 {
		l = l + o
		n = n + o
		v = y
		goto j
	}
	z = 0
	goto l
}
func Fn1440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, l, n, z, e, f, o, A, B, p, g, q, h, r, C int32
	var D, s, i, E, F, G, t, H, u, j, I, J, K, L, v, w int32
	var x, d, N, O, P, k int32
	y = m.G0
	c = y - 4112
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 47 {
		goto b
	}
	if l == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if c == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	C = Fn23713(m, h)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(C+1) {
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn23707(m, c, h)
	a = m.M
	b = m.StepsLeft
	s = D
j:
	i = s
c:
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn5039(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = E
	m.StepsLeft = b - 1
	G = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = G
	j = l0
d:
	m.StepsLeft = b - 1
	I = Fn1438(m, c+4104, j, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	k = P
e:
	m.G0 = c + 4112
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b - 1
	t = Fn5003(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = u
	j = l0
	goto d
g:
	m.StepsLeft = b - 1
	n = Fn5003(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = e
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if c == e {
		goto m
	}
	m.StepsLeft = b - 1
	A = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(A+1) {
		goto n
	}
	m.StepsLeft = b - 1
	B = Fn23707(m, c, f)
	a = m.M
	b = m.StepsLeft
	p = B
o:
	g = p
f:
	if g != 0 {
		goto p
	}
	q = l0
q:
	j = q
	goto d
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	o = Fn23709(m, f)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = o
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 48
	g = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, _consts[17])) = 68
	g = 0
	goto f
p:
	q = c
	goto q
h:
	m.StepsLeft = b - 1
	r = Fn23709(m, h)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		s = r
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 48
	i = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[17])) = 68
	i = 0
	goto c
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn4982(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	w = 4095
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if uint32(w) <= uint32(x) {
		goto r
	}
	d = x
s:
	if d != 0 {
		goto t
	}
u:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(N)
	m.StepsLeft = b - 1
	Fn4982(m, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = l1
	goto e
r:
	d = w
	goto s
t:
	base.MemoryCopy(m, l1, v, d)
	goto u
}
func Fn1523(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, j, v, k, w, g, x, l, n, y, z, o, p, q, r int32
	var A, B, f, C, e, c, D, s, h, i, E, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	j = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != j {
		goto c
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 4 {
		goto d
	}
	n = 1
	m.StepsLeft = a - 1
	y = Fn715(m, g, d+12, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	o = n
	p = g
	q = 9
f:
	r = 0
	m.StepsLeft = a - 1
	Fn691(m, q, o, r, r, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	C = base.I32_div_u_s((34-base.I32_clz(f))&255, int32(3))
	if f != 0 {
		goto h
	}
	e = 1
i:
	m.StepsLeft = a - 1
	c = Fn5030(m, e&120+24)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c)+16)) = uint8(s)
	h = f
	i = e + 15
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&7)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(E)
	t = int32(uint32(h) >> 3)
	if t != 0 {
		h = t
		i = i - 1
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = B
	goto b
c:
	k = 1
	m.StepsLeft = a - 1
	Fn690(m, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		o = 0
		p = 0
		q = j
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	f = l
	goto b
h:
	e = C
	goto i
}
func Fn1524(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, j, v, k, w, g, x, l, n, y, z, o, p, q, r int32
	var A, B, f, e, c, C, s, h, i, D, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	j = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != j {
		goto c
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 4 {
		goto d
	}
	n = 1
	m.StepsLeft = a - 1
	y = Fn715(m, g, d+12, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	o = n
	p = g
	q = 9
f:
	r = 0
	m.StepsLeft = a - 1
	Fn691(m, q, o, r, r, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	if f != 0 {
		goto h
	}
	e = 1
i:
	m.StepsLeft = a - 1
	c = Fn5030(m, e&8+24)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c+16))) = uint8(s)
	h = f
	i = e + 15
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(D)
	t = int32(uint32(h) >> 4)
	if t != 0 {
		h = t
		i = i - 1
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = B
	goto b
c:
	k = 1
	m.StepsLeft = a - 1
	Fn690(m, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		o = 0
		p = 0
		q = j
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	f = l
	goto b
h:
	e = int32(uint32(35-base.I32_clz(f)) >> 2)
	goto i
}
func Fn1834(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, s, t, n, f, u, g, h, o, p, v, w, e, x int32
	var y, q, z, A, B, c, r, i, j, C, D, E int32
	k = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == k {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if t&8 == 0 {
		goto d
	}
	n = 10
e:
	f = 0
	m.StepsLeft = a - 1
	Fn691(m, n, d, f, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	g = k
	h = l0 + 32
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == d {
		goto g
	}
	o = g + 1
	p = h + 16
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h+24))))
	if v == 7 {
		g = o
		h = p
		goto f
	}
	m.StepsLeft = a - 1
	Fn696(m, o, 6, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	l = 1
	m.StepsLeft = a - 1
	Fn690(m, l, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		n = l
		goto e
	}
a:
	m.StepsLeft = a
	return
g:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if x == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&192 != 0 {
		goto b
	}
	q = 1
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	if z == q {
		c = e
		r = q
		goto h
	}
b:
	m.StepsLeft = a - 1
	A = Fn4584(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
	r = 0
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	i = d - 1
	j = l0 - -64
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto j
	}
	if r != 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return
j:
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn4624(m, c, C, 303, 1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = i - 1
	j = j + 16
	goto i
k:
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = E + 1
	goto l
}
func Fn1835(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, s, t, n, f, u, g, h, o, p, v, w, e, x int32
	var y, q, z, A, B, c, r, i, j, C, D, E, F int32
	_ = D
	k = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == k {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if t&8 == 0 {
		goto d
	}
	n = 10
e:
	f = 0
	m.StepsLeft = a - 1
	Fn691(m, n, d, f, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	g = k
	h = l0 + 32
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == d {
		goto g
	}
	o = g + 1
	p = h + 16
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h+24))))
	if v == 7 {
		g = o
		h = p
		goto f
	}
	m.StepsLeft = a - 1
	Fn696(m, o, 6, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	l = 1
	m.StepsLeft = a - 1
	Fn690(m, l, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		n = l
		goto e
	}
a:
	m.StepsLeft = a
	return
g:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if x == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&192 != 0 {
		goto b
	}
	q = 1
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	if z == q {
		c = e
		r = q
		goto h
	}
b:
	m.StepsLeft = a - 1
	A = Fn4584(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
	r = 0
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	i = d - 1
	j = l0 - -64
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto j
	}
	if r != 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return
j:
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	D = Fn1831(m, c, C)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = i - 1
	j = j + 16
	goto i
k:
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = F + 1
	goto l
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, c, u, v, w, i, x, y, z, A, j, d, B, g, C int32
	var D, k, l, n, o, e, E, F, G, p, f, H, h, I, J, q int32
	var r, K int32
	if uint32(l2) <= uint32(l1) {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t != 91 {
		goto e
	}
	o = l1 + 1
	m.StepsLeft = a - 1
	e = Fn2302(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(F)+16)) = o
	if uint32(l2) <= uint32(e) {
		q = l2
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if G != 58 {
		goto g
	}
	p = e + 1
	f = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(l2) {
		goto i
	}
	h = l2
j:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(I)+40)) = p
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(J)+44)) = h
	q = h
f:
	r = q
k:
	m.StepsLeft = a
	return r
d:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(s)+20)) = l2
	m.StepsLeft = a
	return l2
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn2297(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
e:
	c = l1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c) {
		goto m
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch w - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
	}
	m.StepsLeft = a - 1
	y = Fn2310(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	if uint32(l2) <= uint32(c) {
		k = l2
		goto o
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if A != 58 {
		goto p
	}
	j = c + 1
	d = j
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l2) {
		goto r
	}
	g = l2
s:
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(C)+40)) = j
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(D)+44)) = g
	k = g
o:
	l = k
t:
	n = l
u:
	m.StepsLeft = a
	return n
m:
	m.StepsLeft = a - 1
	u = Fn2310(m, l0, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		n = l2
		goto u
	}
	goto c
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	i = Fn2303(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto l
	}
	goto b
p:
	l = c
	goto t
v:
	d = d + 1
	goto q
r:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((B-48)&255) <= 9 {
		goto v
	}
	g = d
	goto s
g:
	r = e
	goto k
w:
	f = f + 1
	goto h
i:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if uint32((H-48)&255) <= 9 {
		goto w
	}
	h = f
	goto j
}
func Fn2396(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, f, x, y, k, l, z, A, n, b, o, g, i, B, p, C int32
	var D, E, F, G, q, r, H, j, I, J, s, t, u, K, L, d int32
	var v, N, e, w int32
	h = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		d = h
		goto a
	}
	g = (o + 3) & -4
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = g + B
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(C) < uint32(p) {
		goto e
	}
	s = i
	t = p
f:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = K + (L - g)
a:
	v = 0
	if d == v {
		e = v
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N + 1
	e = d
b:
	if e == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), w)
c:
	m.StepsLeft = c
	return e
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + 1
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k == 0 {
		goto g
	}
	l = k - 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z+l<<2)))
	n = A
h:
	e = n
	goto b
g:
	n = 0
	goto h
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D == -1 {
		d = h
		goto a
	}
	m.StepsLeft = c - 1
	E = Fn2379(m, b, g)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = j
	t = J + g
	goto f
i:
	m.StepsLeft = c
	return 0
}
func Fn2402(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, b, d, u, e, v, w, f, g, h, x, n, o int32
	var i, y, p, q, j, z, r, k, s, t int64
	if base.B2i32(l0 == 0) == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return o
b:
	if l0 < 0 {
		goto e
	}
f:
	w = 0
	*(*uint8)(unsafe.Add(c, uint32(l1+e))) = uint8(w)
	if uint32(l2) < uint32(b) {
		goto g
	}
	f = b
h:
	k = r
	g = l - f
	h = l1 + f - 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		o = e
		goto a
	}
	s = 10
	t = base.I64_div_u_s(k, s)
	x = int32(*(*uint8)(unsafe.Add(c, uint32(base.I32_wrap_i64(k-t*s))+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(x)
	n = 1
	k = t
	g = g + n
	h = h - n
	goto i
d:
	u = 48
	*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(u)
	o = 1
	goto a
j:
	p = l0 >> 63
	q = l0 ^ p - p
	if uint32(b) <= uint32(l2) {
		goto k
	}
	j = q
	d = l2
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == d {
		goto m
	}
	z = base.I64_div_u_s(j, int64(10))
	j = z
	d = d + 1
	goto l
c:
	l = base.I32_wrap_i64(int64(uint64(l0) >> 63))
	i = l0
	b = l
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto j
	}
	y = base.I64_div_s(i, int64(10))
	i = y
	b = b + 1
	goto n
k:
	r = q
	e = b
	goto b
m:
	r = j
	e = l2
	goto b
e:
	v = 45
	*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(v)
	goto f
g:
	f = l2
	goto h
}
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, e, l, n, o, p, q, r, s, t, f, g, h, u, i int32
	var v, j, w, c int32
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	if l2&4 != 0 {
		goto d
	}
	if uint32(l1) < 4 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q|32 != 120 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r|32 != 110 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 45 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 45 {
		goto b
	}
	c = d
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
b:
	f = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = base.B2i32(uint32(l0+l1<<2) <= uint32(f))
	if uint32(l0+l1<<2) <= uint32(f) {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 4
	if h == 46 {
		c = g
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn2600(m, h)
	a = m.M
	b = m.StepsLeft
	i = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if i != 0 {
		goto f
	}
	j = 2
g:
	switch j&255 - 1 {
	case 0:
		goto h
	default:
		c = g
		goto a
	case 4:
		goto c
	}
d:
	if 5 <= uint32(l1) {
		goto i
	}
	if l1 == 0 {
		goto b
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 45 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2-4)))
	if p == 45 {
		c = d
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 45 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 45 {
		goto j
	}
	c = d
	goto a
c:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = w
	goto e
h:
	if l2&32 != 0 {
		c = g
		goto a
	}
	goto c
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[20]))))
	j = v
	goto g
}
func Fn2617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, f, g, d, u, v, l, n, o, w, c, x, y, p int32
	var h, z, q, r, A, s, B, t, C, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[14])))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21])))
	if uint32(j) < uint32(k+l1+6) {
		goto d
	}
	h = k
e:
	if l3 == 0 {
		goto f
	}
	r = h
g:
	if l1 != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21])))
	s = A + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21]))) = s + 1
	B = 46
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(t)
	i = t
a:
	m.StepsLeft = b
	return i
d:
	e = 2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[22])))
	g = l1 + (j-f)<<(uint(e)%32) + 6
	if l2 == f {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn2374(m, f, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if o == 0 {
		i = e
		goto a
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[14]))) = c + g
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[22]))) = c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21])))
	p = c + (y - x)
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21]))) = p
	h = p
	goto e
j:
	m.StepsLeft = b - 1
	d = Fn2373(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if d == 0 {
		i = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[22])))
	n = v - l
	if n == 0 {
		c = d
		goto c
	}
	base.MemoryCopy(m, d, l, n)
	c = d
	goto c
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = 757952120
	z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21])))
	q = z + 4
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21]))) = q
	r = q
	goto g
h:
	base.MemoryCopy(m, r, l0, l1)
	goto i
}
func Fn2650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, q, r, i, j, s, t, u, f, c, k, g, v, w, x int32
	var l, y, z, A, B, h, n, o, C, p int32
	d = l0
	e = l1 - l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(d) < uint32(l1) {
			q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(l4+q))))
			if l5&r != 0 {
				i = e + 2
			} else {
				i = e
			}
			d = d + 1
			e = i
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	j = Fn2648(m, l2, l3, e+1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	if j != 0 {
		p = j
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		f = l0
		c = t + u
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(f) < uint32(l1) {
				k = 0
				g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				if base.B2i32(l6 == k)|base.B2i32(g != 32) == k {
					v = 43
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
					h = c + 1
				} else {
					w = int32(*(*uint8)(unsafe.Add(a, uint32(g+l4))))
					if l5&w != 0 {
						x = 37
						*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
						l = g << 2
						y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
						*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(z)
						A = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
						B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
						*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(B)
						h = c + 3
					} else {
						*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
						h = c + 1
					}
				}
				f = f + 1
				c = h
				continue
			}
			break
			break
		}
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		C = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o + c - (C + o)
		p = n
	}
	m.StepsLeft = b
	return p
}
func Fn2698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, e, q, r, f, s, g, h, i, d, t, u, j, k int32
	var l, v, n, w, x, y, z, A, B, C, D int32
	var E int64
	_ = q
	o = m.G0
	c = o - 32
	m.G0 = c
	m.StepsLeft = a - 1
	Fn2637(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	q = Fn2644(m, e, l2, l0, l1, e, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[24]))
	s = *(*int32)(unsafe.Add(b, _consts[25]))
	if s == 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn5059(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	g = l4 | base.B2i32(f != 0)
	if g != 0 {
		goto e
	}
	h = 1
f:
	if h == 0 {
		goto b
	}
	i = c + 16
	m.StepsLeft = a - 1
	d = Fn2675(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[25]))
	if u == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4698(m, c+16)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
e:
	h = l3
	goto f
g:
	if g == 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4698(m, c+16)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	if d != 0 {
		goto k
	}
	j = 9059171
l:
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if d != 0 {
		goto m
	}
	k = 9059171
n:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	if d != 0 {
		goto o
	}
	l = 9059171
p:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	v = *(*int32)(unsafe.Add(b, _consts[26]))
	m.StepsLeft = a - 1
	n = Fn545(m, v, 0, 8511754, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(n)+16))
	m.StepsLeft = a - 1
	Fn808(m, x, n, 8479903, 6, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
k:
	j = 8989603
	goto l
m:
	k = d
	goto n
o:
	l = 8989451
	goto p
j:
	m.StepsLeft = a - 1
	Fn4698(m, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = A
	E = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l3))) = E
	goto b
}
func Fn2891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, d, q, r, f, s, t, e, u, v, l, n int32
	var w, x, g, y, o, p, z int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + l3
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(i) < uint32(j) {
		goto d
	}
	k = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = k << 1
	if uint32(d) <= uint32(i) {
		k = d
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 1 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5035(m, c, 1, d, 24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t & -513
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = g
	p = y
f:
	if l3 != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + l3
	m.StepsLeft = b
	return
d:
	o = c
	p = h
	goto f
a:
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = v + 1
	if l != 0 {
		goto i
	}
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		g = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x - 1
	g = e
	goto c
b:
	m.StepsLeft = b
	return
i:
	n = 16
	base.MemoryCopy(m, e+n, c+n, l)
	goto j
g:
	base.MemoryCopy(m, o+p+16, l2, l3)
	goto h
}
func Fn2964(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, u, i, v, j, f, k, w, l, n, o, p, x, y, z, d int32
	var A, g, c, q, e, r, B, C, D, E, s, F, G, H, t, I int32
	h = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != h {
		goto c
	}
	f = l0 + 48
	k = 9
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == k {
		goto d
	}
	l = 1
	n = k
	o = f
	p = 14
e:
	m.StepsLeft = a - 1
	Fn691(m, n, l, 0, p, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	z = *(*int32)(unsafe.Add(b, _consts[27]))
	m.StepsLeft = a - 1
	d = Fn100(m, y, 8539563, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
c:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = 0
		l = j
		n = h
		o = 0
		p = j
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	t = 0
	m.StepsLeft = a - 1
	Fn23443(m, t, 2, 8640337, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	g = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if g != 0 {
		goto h
	}
i:
	goto b
j:
	q = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if g == c+8 {
		goto k
	}
	e = 4096
l:
	if q&e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = e | q
	m.StepsLeft = a - 1
	C = Fn1409(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+84))
	s = -1
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = E & (e ^ s)
	if C == s {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn96(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1410(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto g
h:
	c = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if c != 0 {
		goto j
	}
	goto i
k:
	e = 2048
	goto l
m:
	r = 0
	m.StepsLeft = a - 1
	Fn23443(m, r, 2, 8773639, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn2966(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, u, j, v, k, w, x, c, y, z, A, B, l, n, o, p int32
	var C, q, r, s, D, d, e, f, g, E, h, F, G, H, t, I int32
	i = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	k = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 9 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(b, _consts[9]))
	if l != 0 {
		goto h
	}
	n = 9
i:
	if l != 0 {
		goto j
	}
	o = 14
k:
	d = n
	e = k
	f = o
	g = 1
c:
	m.StepsLeft = a - 1
	Fn691(m, d, g, 0, f, e)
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
	Fn3101(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn3180(m, p, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto l
	}
	t = 3
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a - 1
	Fn3104(m, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	h = base.B2i32(s != 0)
	goto b
o:
	h = 0
	goto b
e:
	j = 2
	m.StepsLeft = a - 1
	Fn690(m, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = 1
		e = i
		f = i
		g = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch C - 2 {
	case 0:
		goto o
	case 1:
		h = 1
		goto b
	default:
	}
	q = 2
	r = l0 - -64
	m.StepsLeft = a - 1
	s = Fn712(m, r, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 2 {
		goto n
	}
	d = 9
	e = r
	f = q
	g = 2
	goto c
f:
	x = *(*int32)(unsafe.Add(b, _consts[28]))
	c = *(*int32)(unsafe.Add(b, uint32(k)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == y {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[29]))
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z == A {
		goto d
	}
	m.StepsLeft = a - 1
	Fn697(m, 1, 8726504, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
h:
	n = 1
	goto i
j:
	o = 0
	goto k
l:
	t = 2
	goto m
}
func Fn2972(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, f, w, g, h, x, y, d, z, A, B, C, i, j, k int32
	var l, n, o, p, D, q, r, E, c, s, F, G, H, I, t int32
	var u int64
	e = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != e {
		goto c
	}
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[9]))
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
	l = k
	n = j
	o = h
	p = 1
j:
	m.StepsLeft = b - 1
	Fn691(m, n, p, 0, l, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	s = 8
	m.StepsLeft = b - 1
	F = Fn3180(m, q, s, r, c+s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3109(m, q, 8560885, 2, 1, 56, 8560845, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = r
l:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn690(m, f, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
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
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[29]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = H
	goto l
}
func Fn3049(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, p, C, q, D, r, s, t, E, d, u, e, F, v, w int32
	var G, x, H, f, y, z, I, g, h, i, j, J, A, B, l, n int32
	var o, K int32
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(k) {
		goto f
	}
	q = 0
	if k == q {
		l = c
		n = c
		o = q
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch D - 2 {
	case 0:
		goto g
	case 1:
		d = 1
		goto d
	default:
	}
	r = 1
	s = l0 + 48
	m.StepsLeft = a - 1
	t = Fn712(m, s, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if t == 2 {
		g = s
		h = r
		i = 2
		j = 9
		goto b
	}
	d = base.B2i32(t != 0)
d:
	if k != 2 {
		goto h
	}
	e = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if F != 6 {
		goto i
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	if x != 0 {
		f = x
		goto e
	}
	H = *(*int32)(unsafe.Add(b, 12))
	A = 0
	B = H
j:
	l = B
	n = d
	o = A + 16
c:
	m.StepsLeft = a - 1
	Fn3045(m, n, o, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m, j, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	p = 0
	m.StepsLeft = a - 1
	Fn690(m, p, 2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		g = p
		h = c
		i = c
		j = 1
		goto b
	}
a:
	m.StepsLeft = a
	return
g:
	d = 0
	goto d
h:
	u = 0
	l = u
	n = d
	o = u
	goto c
e:
	y = 16
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	I = Fn23713(m, f+y)
	b = m.M
	a = m.StepsLeft
	if z == I {
		A = f
		B = z
		goto j
	}
	g = e
	h = 2
	i = y
	j = 9
	goto b
i:
	v = 2
	m.StepsLeft = a - 1
	w = Fn708(m, e, v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto e
	}
	g = e
	h = v
	i = 16
	j = 9
	goto b
}
func Fn3070(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, e, l, d, n, o, f, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	_ = B
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	e = 46009936
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 46014032 <= uint32(e) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	d = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto g
	}
	e = e + 4
	goto e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	n = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if 0 <= f {
		goto h
	}
	m.StepsLeft = a - 1
	Fn743(m, c, 8405940, 3, base.F64_convert_i32_u(f))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+28)))
	m.StepsLeft = a - 1
	Fn742(m, c, 8536372, 6, r&1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(d)+26)))
	m.StepsLeft = a - 1
	Fn746(m, c, 8632472, 8, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn740(m, c, 8501269, 7, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	A = int32(*(*uint16)(unsafe.Add(b, uint32(d)+24)))
	m.StepsLeft = a - 1
	B = Fn4595(m, y, z, A, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	d = D
	goto f
h:
	m.StepsLeft = a - 1
	Fn740(m, c, 8405940, 3, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3080(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, p, q, j, r, s, t, u, k, v, e, l, n, w, x int32
	var i, d, y, z, f, A, B, o, C, g, D, E int32
	_, _ = s, w
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = -4294967296
	g = 0
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if D&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return g
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if p != q {
		goto i
	}
	m.StepsLeft = b - 1
	Fn23726(m, h-24)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto f
i:
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	goto j
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k == -1 {
		goto l
	}
	m.StepsLeft = b - 1
	v = Fn23524(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	e = v
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		g = e
		goto b
	}
	n = 16
	m.StepsLeft = b - 1
	w = Fn23551(m, l+n)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 46132120
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn23706(m, d+4, x+n)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		i = d
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
n:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if A&64 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	g = e
	goto b
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r&1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	t = Fn23659(m, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = t
	goto c
o:
	s = 62909680
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = 52
	e = -1
	goto c
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return g
}
func Fn3246(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, f, d, g, b int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 == a) != 0 {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(c, uint32(l0)+20))
		if uint32(e) < uint32(l1) {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, uint32(l0)+28))
			d = 20
			g = *(*int32)(unsafe.Add(c, uint32(f+l1*d-d)))
			b = g + 16
		}
	}
	return b
}
func Fn3276(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, j, f, d, g, k, l, n, e, o, p, q, r, s, t, b int32
	var i, u int32
	_, _ = l, q
	h = *(*int32)(unsafe.Add(a, _consts[30]))
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(f-16) <= uint32(l0) {
		goto c
	}
	d = f
d:
	if d == 16384 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o-e != d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[36])) = p
	q = 46102912
	r = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = r - 1
	b = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + d
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	*(*int32)(unsafe.Add(a, _consts[30])) = b
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[31])) = l0 + i
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[34])) = u
	m.StepsLeft = c
	return i
c:
	d = (l0 + f + 15) & (0 - f)
	goto d
a:
	m.StepsLeft = c - 1
	s = Fn5030(m, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	b = s
	goto b
e:
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, _consts[33])) = k
	l = 46102920
	n = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = n - 1
	b = g
	goto b
f:
	m.StepsLeft = c
	return 0
}
func Fn3334(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var f, e, c, v, w, h, x, y, i, g, j, z, k, d, l, n int32
	var o, p, q, r, s, t, u, A int32
	var B int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if v&1 == 0 {
		goto b
	}
c:
	h = f << 4
	x = *(*int32)(unsafe.Add(a, uint32(e)+44))
	y = *(*int32)(unsafe.Add(a, uint32(e)+60))
	i = x + y
	if c == i {
		goto d
	}
	d = l0 + h
	l = 0
	n = c - f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d + (i-c)<<4
	p = 40
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = r
	s = 32
	B = *(*int64)(unsafe.Add(a, uint32(d+s)))
	*(*int64)(unsafe.Add(a, uint32(o+s))) = B
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	t = l | r
	u = n + 1
	if u != 0 {
		d = d - 16
		l = t
		n = u
		goto e
	}
	if t&65280 == 0 {
		goto a
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A | 524288
a:
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + c*28
	goto c
d:
	g = l0 + h + 41
	j = c - f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if z != 0 {
		goto f
	}
	k = j + 1
	if k != 0 {
		g = g - 16
		j = k
		goto g
	}
	goto a
	goto a
}
func Fn3360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, d, p, q, r, e, h, i, j, k, s, t, u, v, w int32
	var x, l int32
	var n int64
	var y, z, A, B, f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	v = Fn3359(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.StepsLeft = b
	return v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_mul(g, f)
	m.StepsLeft = b
	return l1 + 28
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch t - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = y
	g = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.I64_extend_i32_s(h) * base.I64_extend_i32_s(i)
	j = base.I32_wrap_i64(n)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != j>>31 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_mul(base.F64_convert_i32_s(h), base.F64_convert_i32_s(i))
	k = 5
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	f = base.F64_convert_i32_s(u)
	g = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	f = z
	g = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, d, q, r, s, e, h, i, j, k, t, u, v, w int32
	var x, y, l int32
	var n int64
	var z, A, B, C, f, g float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch q - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	w = Fn3359(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	m.StepsLeft = b
	return w
a:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_mul(g, f)
	m.StepsLeft = b
	return l1 + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch u - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch r - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = z
	g = base.F64_convert_i32_s(t)
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + s
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.I64_extend_i32_s(h) * base.I64_extend_i32_s(i)
	j = base.I32_wrap_i64(n)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != j>>31 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_mul(base.F64_convert_i32_s(h), base.F64_convert_i32_s(i))
	k = 5
	goto j
f:
	C = *(*float64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	f = base.F64_convert_i32_s(v)
	g = C
	goto a
g:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	f = A
	g = B
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, q, r, d, h, i, s, t, u, c, v, w, j, x int32
	var k, l, y, n, z, o, p, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3321(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 46101488
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		c = 0
		goto c
	}
	if uint32(h) < 4 {
		c = 1
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn4760(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if v != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3344(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
e:
	if g != 10 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = q + 8
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w
d:
	m.StepsLeft = b
	return o
j:
	if c == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if z == 1 {
		p = n
		goto i
	}
	o = n
	goto d
g:
	if j == 34 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = k
	m.StepsLeft = b
	return l1 + 28
l:
	k = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, q, r, d, h, i, s, t, u, c, v, w, j, x int32
	var k, l, y, n, z, o, p, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3321(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 46101488
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		c = 1
		goto c
	}
	if uint32(h) < 4 {
		c = 0
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn4760(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t ^ 1
c:
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if v != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3344(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
e:
	if g != 10 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = q + 8
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w
d:
	m.StepsLeft = b
	return o
j:
	if c == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if z == 1 {
		p = n
		goto i
	}
	o = n
	goto d
g:
	if j == 34 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = k
	m.StepsLeft = b
	return l1 + 28
l:
	k = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3570(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, e, l, n, u, f, o, g, p, v, w, c, x, y, z int32
	var A, d, B, h, C, D, i, q, E, F, j, G, r, H, s, I int32
	var J, K int32
	_ = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == 12 {
		goto e
	}
	f = e
	o = l
f:
	if o != 10 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	p = g + 8
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if v == 0 {
		c = p
		goto b
	}
	m.StepsLeft = b - 1
	Fn3571(m, g, k, l1, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = p
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + D
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if q&65280 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if G == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	s = H - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4697(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K + 28
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[39])))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, c, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = c
	goto g
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	f = n
	o = u
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3606(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, d, r, f, s, t, e, u, v, g, w, x, h, j, y int32
	var c, z, k, A, l, B, n, C, o, p, D, E int32
	i = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if s == i {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	m.StepsLeft = b - 1
	Fn3603(m, e, f, d+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if j&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 26 {
		goto g
	}
	o = c
	p = l
h:
	if p&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4681(m, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return E + 28
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4697(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if B&2 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	p = C
	goto h
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, e, q, r, c, d, s, t, u, f, v, g, w, x, y int32
	var z, h, A, i, j, B, k, C, l, n, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 46101488
e:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto f
	}
	c = l3
g:
	m.StepsLeft = b - 1
	d = Fn4754(m, e, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if t&6 == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	if y != 0 {
		goto h
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h != 18 {
		goto i
	}
	if d == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if B != 1 {
		l = j
		goto c
	}
	n = j
k:
	m.StepsLeft = b - 1
	D = Fn3344(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
d:
	e = l2
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 46101488
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	m.StepsLeft = b
	return l
l:
	if d != 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if C == 1 {
		n = k
		goto k
	}
	l = k
	goto c
i:
	if h == 34 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	i = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = i
	m.StepsLeft = b
	return l1 + 28
n:
	i = 2
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, e, s, t, f, u, h, v, i, w, x, y, c int32
	var j, z, A, B, C, D, k, E, F, G, l, H, I, g, J, n int32
	var K, o, L, N, O int32
	_ = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4720(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		c = e
		j = e
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if u == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if z&10 != 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if A&16 == 0 {
		goto i
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = D
j:
	m.StepsLeft = b - 1
	Fn4611(m, k, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if J == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4697(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = r
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	k = 46101656
	goto j
i:
	m.StepsLeft = b - 1
	B = Fn3272(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3793(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, s, h, i, j, e, t, u, v, f, w, c, k, l int32
	var x, y, z, A, B, n, C, D, g, E, o, F, p, G, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 8 {
	case 0:
		j = d
		goto c
	default:
	case 2:
		goto f
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if E == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4697(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I + 28
e:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, l, k, 0)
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
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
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
g:
	m.StepsLeft = b - 1
	f = Fn4720(m, e)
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
	k = f
	goto e
h:
	if i != 0 {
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
	e = l0 + q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t != 6 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	k = u
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if i != 8 {
		goto h
	}
	j = h + 8
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn4028(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, j, q, r, s, t, c, u, v, w, e, f, x, k, l int32
	var y, n, z, A, B, C, g, h, D, o, E, i int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3340(m, j, r, d+12, s+t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= 12 {
		goto e
	}
	k = f - 1
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) <= uint32(k) {
		goto f
	}
	n = k
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+n*20)+11)))
	if A&2 == 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	B = Fn4029(m, l0, l1, f, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	i = B
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
	goto c
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 != 0 {
		goto i
	}
j:
	i = l1 + 28
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if int32(uint32(x)>>(uint(f<<1)%32))&64 != 0 {
		goto h
	}
	goto a
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if y&64 == 0 {
		goto a
	}
	n = l
	goto g
i:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto j
}
func Fn4035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, p, q, r, c, s, t, f, u, h, v, i, w, x int32
	var y, z, g, d, A, B, C, j, D, E, k, F, l int32
	var G, H int64
	n = m.G0
	e = n - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3340(m, l0+4, p, e+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = d
a:
	l = l1 + 28
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if u == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = y
	goto f
e:
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if E == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	goto a
g:
	m.StepsLeft = b - 1
	Fn5026(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4242(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, d, q, r, s, t, u, c, v, e, w, g, x, h, y int32
	var z, A, B, i, C, j, k, D, l, E, n, o, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 7 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4241(m, d, f, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4697(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	if A != 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3344(m, l0, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	s = Fn4240(m, r, f, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = s
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
c:
	m.StepsLeft = b
	return n
j:
	if c == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if E == 1 {
		o = l
		goto i
	}
	n = l
	goto c
g:
	if i == 34 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = j
	m.StepsLeft = b
	return l1 + 28
l:
	j = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4244(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, d, q, r, s, t, u, c, v, e, w, g, x, h, y int32
	var z, A, B, i, C, j, k, D, l, E, n, o, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + p
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 7 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4241(m, d, f, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4697(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	if A != 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3344(m, l0, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	s = Fn4240(m, r, f, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = s
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
c:
	m.StepsLeft = b
	return n
j:
	if c == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if E == 1 {
		o = l
		goto i
	}
	n = l
	goto c
g:
	if i == 34 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = j
	m.StepsLeft = b
	return l1 + 28
l:
	j = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, d, r, s, t, u, v, c, w, e, x, g, y, h int32
	var z, A, B, C, i, D, j, k, E, l, F, n, o, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 7 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4241(m, d, f, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4697(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	if B != 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if E != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	G = Fn3344(m, l0, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return G
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	t = Fn4240(m, s, f, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
c:
	m.StepsLeft = b
	return n
j:
	if c == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if F == 1 {
		o = l
		goto i
	}
	n = l
	goto c
g:
	if i == 34 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = j
	m.StepsLeft = b
	return l1 + 28
l:
	j = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, f, g, e, h, r, s, d, i, t, u, v, c, w, x, j int32
	var y, k, l, z, n, A, o, p, B, C int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3321(m, g, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 46101488
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i != t {
		c = 0
		goto c
	}
	if uint32(i) < 4 {
		c = 1
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn4760(m, f, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
c:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	if w != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if z != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	B = Fn3344(m, l0, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return B
e:
	if h != 10 {
		d = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	d = r + 8
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x
d:
	m.StepsLeft = b
	return o
j:
	if c == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if A == 1 {
		p = n
		goto i
	}
	o = n
	goto d
g:
	if j == 34 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = k
	m.StepsLeft = b
	return l1 + 28
l:
	k = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, h, c, f, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	g = m.G0
	d = g - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != 0 {
		goto d
	}
	c = d
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if f&65280 != 0 {
		goto f
	}
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if j&1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4773(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 5 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p&32 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn4404(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	c = l2
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	goto g
h:
	m.StepsLeft = b - 1
	Fn4771(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	u = Fn3288(m, l0, l1, int32(uint32(t)>>31))
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if c != d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4698(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn4698(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
}
func Fn4569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, q, h, r, s, t, u, v, w, x, d, i, y, j, k int32
	var l, c, e, f, z, n, A, o, B, C int32
	var D int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = p << 5
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r&128 != 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn5030(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
b:
	if d == 0 {
		goto e
	}
	i = h + q<<2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y & -5
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = d + j<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l - j<<1
	c = k
	e = l
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(z) {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn4570(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	s = Fn4980(m, g)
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
d:
	m.StepsLeft = b - 1
	u = Fn5042(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto b
e:
	m.StepsLeft = b
	return -1
g:
	n = 8
	A = *(*int32)(unsafe.Add(a, uint32(f+n)))
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c+o))) = e
	*(*int32)(unsafe.Add(a, uint32(c+n))) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	c = c + 24
	e = e + 1
	f = f + o
	goto f
h:
	m.StepsLeft = b - 1
	Fn23726(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn4623(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, j, u, v, w, d, e, g, h, k, l, x int32
	var f, i, y, z, A, n, o, p, B, C int32
	var D int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	c = Fn4559(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = j
	e = v
	g = t + j<<4
	h = w
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C + (d - B)
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if k != 10 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != 1 {
		f = e
		goto b
	}
	f = l + 8
b:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y != 0 {
		goto f
	}
	n = i
g:
	D = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	o = d + 1
	p = g + 16
h:
	d = o
	e = e + (u<<1&8 ^ 24)
	g = p
	h = h - 1
	goto c
e:
	if k != 0 {
		f = e
		goto b
	}
	o = d
	p = g
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	n = A
	goto g
}
func Fn4633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var i, c, j, s, n, o, f, k, t, u, p, g, l, v, w, h int32
	var q, x, r, e, y, z, A, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) < uint32(i) {
		goto c
	}
	j = c
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = s & 4
	if n != 0 {
		goto e
	}
	p = 1
	g = c
	l = c*24 + 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == j {
		d = p
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+l))))
	if w != 0 {
		h = g
		q = p
		goto b
	}
	g = g + 1
	l = l + 24
	goto f
c:
	j = i
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.StepsLeft = b
	return
b:
	if uint32(i) <= uint32(h) {
		d = q
		goto a
	}
	if n != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = x + h*24
	e = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if e != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
i:
	d = 4
	goto a
e:
	o = 1
	f = c
	k = c<<4 | 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == j {
		d = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+k))))
	if u != 0 {
		h = f
		q = o
		goto b
	}
	f = f + 1
	k = k + 16
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
		d = 262
		goto a
	}
	d = 6
	goto a
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, l, j, n, c, o, w, x, p, y, z, A, B, q, e int32
	var f, k, r, s, g, t, C, D, u, E, F, G, H, h, v int32
	d = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch i - 2 {
	case 0:
		e = l1
		f = d
		goto b
	case 1:
		q = l1
		goto d
	default:
	}
	if i != 10 {
		c = l1
		o = i
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	switch n - 2 {
	case 0:
		e = j
		f = d
		goto b
	case 1:
		q = j
		goto d
	default:
		c = j
		o = n
	}
i:
	if o != 8 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	p = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	y = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
e:
	m.StepsLeft = b - 1
	A = Fn4737(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = c
	f = A
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch k - 2 {
	case 0:
		h = d
		goto c
	case 1:
		goto g
	default:
	}
	if k == 10 {
		goto j
	}
	g = l2
	t = k
k:
	if t != 8 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	u = *(*int32)(unsafe.Add(a, uint32(D)+92))
	if u == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, e, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
h:
	m.StepsLeft = b - 1
	G = Fn4737(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
c:
	if f == h {
		goto l
	}
	v = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
f:
	m.StepsLeft = b
	return 0
d:
	e = q
	f = 1
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	h = 1
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	switch s - 2 {
	case 0:
		h = d
		goto c
	case 1:
		goto g
	default:
	}
	g = r + 8
	t = s
	goto k
l:
	v = 2
	goto m
}
func Fn4806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, t, h, c, k, l, n, u, v, o, e, w, p, q, f, r int32
	var i, s, x, y, z, d, A, B, C, D, j int32
	_, _ = y, C
	g = 0
	t = m.G0
	h = t - 16
	m.G0 = h
	c = g
	k = l1 + 12
	l = -1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + 1
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(u) <= uint32(n) {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	o = *(*int32)(unsafe.Add(b, uint32(v)+8))
	m.StepsLeft = a - 1
	e = Fn4804(m, l0, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if e == 0 {
		j = g
		goto d
	}
	p = 7
	if e&p != 0 {
		goto h
	}
	q = 0
i:
	if q != 0 {
		i = 8747644
		goto a
	}
	f = c | e
	r = 96
	if f&r == r {
		goto j
	}
	switch l0 {
	case 0, 3:
		goto e
	default:
		d = f
	}
b:
	if d == 0 {
		j = g
		goto d
	}
	if e&c == 0 {
		c = d
		k = k + 4
		l = n
		goto f
	}
	A = *(*int32)(unsafe.Add(b, _consts[40]))
	B = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(b, uint32(h))) = B
	m.StepsLeft = a - 1
	C = Fn545(m, A, 0, 8747565, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	j = g
d:
	m.G0 = h + 16
	m.StepsLeft = a
	return j
g:
	j = c
	goto d
c:
	m.StepsLeft = a
	return 0
a:
	s = 0
	x = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	y = Fn524(m, x, i, s)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	d = s
	goto b
h:
	q = c & p
	goto i
e:
	if c&7168 == 0 {
		d = f
		goto b
	}
	if e&7168 == 0 {
		d = f
		goto b
	}
	i = 8747644
	goto a
j:
	switch l0 {
	case 0:
	case 1:
		i = 8734801
		goto a
	default:
		d = f
		goto b
	case 3:
		goto e
	}
	i = 8390225
	goto a
}
func Fn4815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, e, v, w, x, h, i, j, k, L, N, y, z, l int32
	var O, P, d, A, B, Q, C, D, E, n, o, p, q, R, S, F int32
	var G, r, H, I, T, c, J, f, U, g, V, K, W, X, Y int32
	if l1 == 0 {
		c = l0
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+260))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if s == e {
		goto d
	}
	d = s
	A = t
e:
	B = *(*int32)(unsafe.Add(a, uint32(A)+264))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if d != Q {
		c = l0
		goto a
	}
	C = 16
	D = l0 + C
	E = B + C
	if D == E {
		goto f
	}
	n = D
	o = E
	p = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto h
	}
	q = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[43]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[43]))))
	if F == G {
		n = n + q
		o = o + q
		p = p - q
		goto g
	}
	r = F - G
b:
	if r != 0 {
		c = l0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		c = l0
		goto a
	}
	I = H
i:
	T = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = T
a:
	J = c + 16
	m.StepsLeft = b - 1
	f = Fn23713(m, J)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != U {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return c
d:
	v = 16
	w = l0 + v
	x = u + v
	if w == x {
		goto m
	}
	h = w
	i = x
	j = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto o
	}
	k = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[43]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[43]))))
	if y == z {
		h = h + k
		i = i + k
		j = j - k
		goto n
	}
	l = y - z
c:
	if l == 0 {
		I = l1
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[42]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = P
	A = O
	goto e
m:
	l = 0
	goto c
o:
	l = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto c
f:
	r = 0
	goto b
h:
	r = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
j:
	m.StepsLeft = b - 1
	g = Fn5030(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	K = g + 16
	if f != 0 {
		goto q
	}
r:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f+K))) = uint8(W)
	m.StepsLeft = b
	return g
p:
	m.StepsLeft = b
	return 0
q:
	base.MemoryCopy(m, K, J, f)
	goto r
k:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	goto l
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, j, q, k, r, s, g, f, h, t, l, u, c, n, v int32
	var w, o, x, y, z, A, B, i, C, D, d int32
	p = m.G0
	e = p - 160
	m.G0 = e
	j = -1
	if l0 == 0 {
		d = j
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if q == 0 {
		d = j
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		d = k
		goto a
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn23713(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	h = g + f
	if h < 149 {
		c = e
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	l = m.T0[t].(func(*base.Module, int32) int32)(m, h+2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if l != 0 {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = -5
	d = -1
a:
	m.G0 = e + 160
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	r = Fn5099(m, l0, l1, l3, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = r
		goto a
	}
b:
	m.StepsLeft = a
	return 0
c:
	if f != 0 {
		goto e
	}
f:
	n = c + f
	v = 124
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(v)
	if g != 0 {
		goto g
	}
h:
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(h+c+1))) = uint8(w)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(b, uint32(o)+40))
	if x != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	A = Fn5099(m, l0, c, l3, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	i = A
j:
	if c == e {
		d = i
		goto a
	}
	C = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = i
	goto a
e:
	base.MemoryCopy(m, c, l1, f)
	goto f
g:
	base.MemoryCopy(m, n+1, l2, g)
	goto h
i:
	m.StepsLeft = a - 1
	y = Fn5100(m, l0, o, c, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	i = y
	goto j
}
func Fn5205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, k, W, w, f, l, X, n, x, y, z, A, B, C, d int32
	var o, Y, p, D, E, F, G, Z, H, I, g, q, aa, r, J, K int32
	var L, N, O, P, e, s, ab, t, Q, R, S, ac, T, ad, ae, af int32
	var h, i, U, ag, ah, ai, aj, ak, u, v, j int32
	V = m.G0
	c = V - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if W != 47 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 1
	w = c + 12
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	X = Fn5206(m, l0, f)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto a
	}
	n = l - 33
	if 31 < uint32(n) {
		goto b
	}
	if int32(1)<<(uint(n)%32)&-1778380823 != 0 {
		goto a
	}
	if n != 4 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((x-48)&255) < 10 {
		goto j
	}
	switch x - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
	}
b:
	F = 1
r:
	if F != 0 {
		goto k
	}
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Z != 47 {
		goto k
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + H
	I = c + 12
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b - 1
	aa = Fn5206(m, l0, g)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto c
	}
	r = q - 33
	if 31 < uint32(r) {
		goto d
	}
	if int32(1)<<(uint(r)%32)&-1778380823 != 0 {
		goto c
	}
	if r != 4 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((J-48)&255) < 10 {
		goto l
	}
	switch J - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
	}
d:
	S = 0
t:
	if S == 0 {
		goto s
	}
	j = H
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
q:
	j = 1
	goto i
k:
	if l0 == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T != 0 {
		goto v
	}
	h = k
w:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != i {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	v = i
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	j = 0
	goto i
a:
	z = 0
	if l == z {
		goto b
	}
	A = f
	B = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 37 {
		goto z
	}
	C = 1
A:
	d = A + C
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	m.StepsLeft = b - 1
	Y = Fn5206(m, l0, d)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto e
	}
	p = o - 33
	if 31 < uint32(p) {
		goto f
	}
	if int32(1)<<(uint(p)%32)&-1778380823 != 0 {
		goto e
	}
	if p != 4 {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((D-48)&255) < 10 {
		goto n
	}
	switch D - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto n
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	F = 0
	goto r
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((y-48)&255) < 10 {
		goto a
	}
	switch y - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a
	default:
		goto b
	}
z:
	C = 3
	goto A
e:
	if z != o {
		A = d
		B = o
		goto y
	}
	goto f
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32((E-48)&255) < 10 {
		goto e
	}
	switch E - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
		goto f
	}
c:
	L = 0
	if q == L {
		goto d
	}
	N = g
	O = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 37 {
		goto C
	}
	P = 1
D:
	e = N + P
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	ab = Fn5206(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto g
	}
	t = s - 33
	if 31 < uint32(t) {
		goto h
	}
	if int32(1)<<(uint(t)%32)&-1778380823 != 0 {
		goto g
	}
	if t != 4 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((Q-48)&255) < 10 {
		goto o
	}
	switch Q - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto o
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	S = 0
	goto t
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((K-48)&255) < 10 {
		goto c
	}
	switch K - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
C:
	P = 3
	goto D
g:
	if L != s {
		N = e
		O = s
		goto B
	}
	goto h
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((R-48)&255) < 10 {
		goto g
	}
	switch R - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
		goto h
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = ac
	goto m
v:
	ad = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = af
		goto w
	}
p:
	m.StepsLeft = b
	return 0
x:
	U = i - h
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if ag&2 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aj = Fn5208(m, h, U)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto p
	}
	u = aj
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	if u != 0 {
		v = i
		goto m
	}
	j = -1
	goto i
E:
	m.StepsLeft = b - 1
	ah = Fn5073(m, h, U)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
	u = ah
	goto F
}
func Fn5206(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var d, c, a, e, f, b int32
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	c = 1
	a = int32(*(*uint8)(unsafe.Add(g, uint32(l1))))
	e = 255
	if base.B2i32(uint32((a-48)&e) < 10)|base.B2i32(uint32((a&223-65)&e) < 26)|(base.B2i32(a == 95)|base.B2i32(uint32(a-45) < 2))|base.B2i32(a == 126) != 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(g, uint32(l0)+36))
	if f&1 != 0 {
		goto c
	}
	if f&4 == 0 {
		goto b
	}
	if base.I32_extend8_s(a) < 33 {
		b = c
		goto a
	}
	switch a - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		b = c
		goto a
	default:
	}
b:
	b = 0
a:
	return b
c:
	switch a - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		b = c
		goto a
	default:
		goto b
	}
}
func Fn5262(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 2835
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 2836
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2837
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2838
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 2839
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2840
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 2841
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2842
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2843
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2844
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2845
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2846
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2847
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 2848
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2849
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 2850
	b = 2851
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2852
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2853
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2854
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2855
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2856
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2857
	c = 2858
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 2859
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2860
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 2861
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	return
}
func Fn5312(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, i, z, e, j, k, l, A, B, C, h, n, D, f int32
	var E, F, G, H, o, I, p, d, q, J, r, K, s, L, N, O int32
	var t, P, Q, R, S, u, v, w, T, U int32
	var g int64
	_ = N
	x = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	c = m.T0[x].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	w = 0
h:
	m.StepsLeft = b
	return w
c:
	T = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	i = Fn5171(m, 6000)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if i == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	e = c + 12
	j = 0
	if e == j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if uint32(l0-32) < 4294967265 {
		goto j
	}
	if l0 != 1 {
		goto k
	}
l:
	d = 0
b:
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q != 0 {
		goto m
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r != 0 {
		goto o
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t != 0 {
		goto s
	}
t:
	goto c
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 0 {
		goto u
	}
	u = 0
v:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	w = c
	goto h
i:
	d = 115
	goto b
j:
	d = 32
	goto b
k:
	k = l0 * 28
	l = int32(1) << (uint(l0) % 32)
	if l&3671025 == 0 {
		p = k + 10749504
		goto e
	}
	if l&385 != 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	if A == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	if B <= 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	h = 0
	n = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	f = *(*int32)(unsafe.Add(a, uint32(D+h)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn5080(m, C, E)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != 0 {
		p = f
		goto e
	}
f:
	o = n + 1
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	if o < I {
		h = h + 4
		n = o
		goto z
	}
	d = 32
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto l
w:
	d = 32
	goto b
x:
	d = 32
	goto b
y:
	d = 32
	goto b
m:
	m.StepsLeft = b - 1
	Fn5174(m, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn5293(m, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	N = m.T0[s].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5174(m, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto t
u:
	m.StepsLeft = b - 1
	R = Fn5171(m, 6000)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = R
	goto v
}
func Fn5338(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, c, n, e, f, g, o, p, i, q, r, s, j, d, t int32
	var k, u, v, w, x int32
	_ = u
	h = 0
	l = m.G0
	c = l - 1040
	m.G0 = c
	if base.B2i32(l0 == h)|base.B2i32(l1 == h) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	if 2147483647 <= uint32(e) {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5306(m, l1, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	if 2147483647 <= uint32(k) {
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn5308(m, l0, k, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.G0 = c + 1040
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 114
	goto a
d:
	if e == 0 {
		goto a
	}
	f = l1
	g = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 1024
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	m.StepsLeft = a - 1
	o = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+16, c+12, f, c+8)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	r = Fn5308(m, l0, q, c+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r < 0 {
		goto a
	}
	j = g - i
	if j != 0 {
		f = f + i
		g = j
		goto g
	}
	goto a
b:
	m.StepsLeft = a
	return
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 2
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 2
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 114
	goto a
}
func Fn5454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, E, e, o, h, i, p, q, j, r, s, F, G, H, I int32
	var J, t, f, k, u, v, w, K, x, y, z, L, g, d, N, O int32
	var P, Q, A, R, S, B, l, C, D int32
	_, _, _ = G, I, P
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if n != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return
g:
	c = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch E - 3 {
	case 0, 1:
		goto i
	case 2:
		goto j
	default:
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if B != 0 {
		c = B
		goto d
	}
a:
	l = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if C != 0 {
		c = C
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if D != l1 {
		l = D
		goto k
	}
	goto h
j:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == 0 {
		goto l
	}
	d = t
m:
	N = *(*int32)(unsafe.Add(b, uint32(d)+48))
	if N == 6 {
		goto n
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+72))
	if A&8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = A | 8
	m.StepsLeft = a - 1
	Fn5454(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(d)+72))
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = S & -9
	goto a
i:
	e = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if l2 != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	I = Fn5185(m, l0, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
o:
	if e != 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	G = Fn5185(m, l0, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
p:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if o != 0 {
		goto r
	}
	s = e
s:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(F)
	goto q
r:
	h = e
	i = o
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 32
	if uint32(i) <= uint32(p) {
		goto u
	}
	q = i
v:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(q)
	j = h + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if r != 0 {
		h = j
		i = r
		goto t
	}
	s = j
	goto s
u:
	q = p
	goto v
b:
	m.StepsLeft = a
	return
l:
	f = *(*int32)(unsafe.Add(b, uint32(c)+32))
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+44))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+48))
	if v == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	w = Fn5160(m, v, k)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		g = w
		goto f
	}
e:
	K = *(*int32)(unsafe.Add(b, uint32(f)+40))
	if K == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)+48))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(x)+48))
	if y == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn5160(m, y, k)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		g = z
		goto f
	}
c:
	m.StepsLeft = a - 1
	L = Fn5224(m, k)
	b = m.M
	a = m.StepsLeft
	g = L
f:
	if g == 0 {
		goto a
	}
	d = g
	goto m
n:
	O = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	P = Fn5185(m, l0, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, g, i, j, k, h, v, w, x, y, z, A, B int32
	var d, l, n, o, C, p, q, r, D, f, E, F, G, H, I, J int32
	var e int64
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 38 {
		goto j
	}
	m.StepsLeft = b - 1
	A = Fn5074(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if d != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5443(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
j:
	g = l1 + 1
	if g == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	j = 0
	if j < i {
		goto m
	}
	k = j
n:
	h = k
o:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if v == 59 {
		goto p
	}
	m.StepsLeft = b - 1
	y = Fn5073(m, g, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto c
l:
	h = 0
	goto o
m:
	k = i
	goto n
p:
	m.StepsLeft = b - 1
	w = Fn5073(m, g, h-1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto c
k:
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5160(m, n, d)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		f = o
		goto e
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C == 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn5160(m, q, d)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		f = r
		goto e
	}
b:
	m.StepsLeft = b - 1
	D = Fn5224(m, d)
	a = m.M
	b = m.StepsLeft
	f = D
e:
	if f != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[49]))
	if F == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	if G == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	E = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	goto r
s:
	m.StepsLeft = b
	return c
t:
	m.StepsLeft = b
	return c
}
func Fn5483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, o, l, p, n, d, q, r, s, t, u, v, w, g, h int32
	var x, y, z, c, i, j, A, B, C, D, e int32
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l0 == l1) != 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 18 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		e = f
		goto a
	}
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn5482(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
e:
	e = l0
a:
	m.StepsLeft = b
	return e
h:
	n = 2
	if base.B2i32(l == n)^base.B2i32(k == n) != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 0 {
		goto k
	}
l:
	if g != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	y = Fn5471(m, l1, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y < 0 {
		e = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i
	if i != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j
	if j != 0 {
		goto q
	}
r:
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A == 2 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l0 == C {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != 18 {
		goto h
	}
	goto g
d:
	m.StepsLeft = b
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 2 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l1 == t {
		goto w
	}
x:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto j
v:
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if r != l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	goto c
w:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = g
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l1
	goto r
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if B != l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	goto u
}
func Fn5503(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, N, u, d, O, k, v, l, n, w, P, x, f, Q, g int32
	var y, o, p, z, R, A, h, B, S, C, T, U, V, W, X, c int32
	var D, q, r, E, Y, F, i, G, s, t, H, Z, I, j, aa, ab int32
	var J, K, ac, ad int32
	if l0 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if L != 1 {
		goto a
	}
	e = l0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if N != 1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+44))
	if u == 0 {
		goto c
	}
	d = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if O == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+8))
	v = 8731710
	if k == v {
		goto m
	}
	if k == 0 {
		goto n
	}
	l = k
	n = v
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if w != P {
		goto p
	}
	x = 1
	if w != 0 {
		l = l + x
		n = n + x
		goto o
	}
	f = 1
d:
	if f == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+36))
	g = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if g == 8730950 {
		goto i
	}
	y = 8730950
	if g == y {
		goto q
	}
	if g == 0 {
		goto r
	}
	o = g
	p = y
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if z != R {
		goto t
	}
	A = 1
	if z != 0 {
		o = o + A
		p = p + A
		goto s
	}
	h = 1
e:
	if h != 0 {
		goto i
	}
h:
	B = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if B != 0 {
		d = B
		goto l
	}
c:
	J = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if J != 0 {
		e = J
		goto k
	}
a:
	m.StepsLeft = a
	return -1
j:
	ac = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	m.StepsLeft = a
	return K
u:
	S = *(*int32)(unsafe.Add(b, uint32(d)+4))
	C = S - 2
	if C != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	T = Fn5489(m, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = T
w:
	if c == 0 {
		goto a
	}
	D = 8657141
	if c == D {
		goto x
	}
	if c == 0 {
		goto y
	}
	q = c
	r = D
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if E != Y {
		goto A
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto z
	}
	i = 1
f:
	if i != 0 {
		goto B
	}
	G = 8447744
	if c == G {
		goto C
	}
	if c == 0 {
		goto D
	}
	s = c
	t = G
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if H != Z {
		goto F
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto E
	}
	j = 1
g:
	if j != 0 {
		goto G
	}
	aa = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto c
i:
	goto u
m:
	f = 1
	goto d
n:
	f = 0
	goto d
p:
	f = 0
	goto d
q:
	h = 1
	goto e
r:
	h = 0
	goto e
t:
	h = 0
	goto e
H:
	V = *(*int32)(unsafe.Add(b, uint32(d)+48))
	m.StepsLeft = a - 1
	W = Fn5074(m, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	c = W
	goto w
v:
	if C == 14 {
		goto H
	}
	goto a
b:
	m.StepsLeft = a
	return 0
x:
	i = 1
	goto f
y:
	i = 0
	goto f
A:
	i = 0
	goto f
B:
	K = 1
	goto j
C:
	j = 1
	goto g
D:
	j = 0
	goto g
F:
	j = 0
	goto g
G:
	K = 0
	goto j
}
func Fn5770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, d, j, r, c, s, k, t, l, u, v, w int32
	var x, n, y, o, p, z, q, A, B, C, D, E int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(f <= 0) {
		g = f - 1
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
		h = *(*int32)(unsafe.Add(a, uint32(e+g<<2)))
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		m.StepsLeft = b
		return h
	}
b:
	i = 16
	if l1 <= i {
		goto c
	}
	d = l1
d:
	j = d << 2
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	c = m.T0[r].(func(*base.Module, int32) int32)(m, j+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	x = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	n = m.T0[x].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if n != 0 {
		goto f
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == o {
		goto g
	}
	q = o
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, p, q, B, 19, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	d = i
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto i
	}
	l = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, k, l, v, 19, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = t
	goto j
f:
	m.StepsLeft = b
	return c
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = z
	goto h
}
func Fn5882(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, p, q, g, r, h, s, d, t, u, v, w, i int32
	var x, j, y, e, z, A, l, B int32
	var k int64
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	q = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	g = m.T0[q].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	i = m.T0[w].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	if l0 == l {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + 1
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	f = 0
	m.StepsLeft = b - 1
	Fn5532(m, f, f, f, 16, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	h = 0
	m.StepsLeft = b - 1
	Fn5532(m, h, h, h, 16, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn5532(m, d, d, d, 16, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	j = 0
	m.StepsLeft = b - 1
	Fn5532(m, j, j, j, 16, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	m.StepsLeft = b - 1
	Fn5532(m, e, e, e, 16, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5864(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
	goto b
}
func Fn5990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, e int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) == d {
		goto c
	}
	e = d
d:
	m.StepsLeft = b
	return e
c:
	f = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	p = Fn5909(m, o+48, 10, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		goto f
	}
	if 7 < uint32(l2) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	z = Fn5909(m, y+20, 10, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, C, D, E, 16, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	e = c
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, i, j, k, 16, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, s, t, u, 16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn6068(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, t, h, d, f, u, v, w, n, x, y, z, A, o, p, q int32
	var a, B, r, i, C, j, D, k, s, l, E, F, G, e int32
	g = 0
	t = m.G0
	h = t - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f == g {
		e = g
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+52)))
	if u&64 != 0 {
		e = g
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+362)))
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	n = *(*int32)(unsafe.Add(b, uint32(d)+16))
	x = *(*int32)(unsafe.Add(b, uint32(d)+20))
	y = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if y == 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if A != 0 {
		goto h
	}
	o = n - w
	if v&8 != 0 {
		goto i
	}
	p = 10000000
j:
	if uint32(p) < uint32(o) {
		goto k
	}
	if 249 < uint32(x-n) {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	j = Fn5335(m, f, 250)
	b = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+16))
	s = 0
	if base.B2i32(k == s)|base.B2i32(d == s) != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = o + l
	E = *(*int32)(unsafe.Add(b, uint32(k)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = l + E
d:
	if 0 <= j {
		e = j
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)+28))
	m.StepsLeft = c - 1
	Fn6062(m, l0, F)
	b = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	e = j
b:
	m.G0 = h + 16
	m.StepsLeft = c
	return e
f:
	z = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if z == 0 {
		e = g
		goto b
	}
	goto g
h:
	e = -1
	goto b
i:
	p = 1000000000
	goto j
k:
	switch int32(113) {
	case 0:
		goto l
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		q = 8662756
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 22:
		goto x
	case 23:
		goto y
	case 24:
		goto z
	case 31:
		goto A
	case 32:
		goto B
	case 33:
		goto C
	case 35, 36:
		goto D
	case 37:
		goto E
	case 38:
		goto F
	case 42:
		goto G
	case 43:
		goto H
	case 45:
		goto I
	case 47:
		goto J
	case 48:
		goto K
	case 49:
		goto L
	case 50:
		goto M
	case 51:
		goto N
	case 53:
		goto O
	case 54:
		goto P
	case 55:
		goto Q
	case 56:
		goto R
	case 58:
		goto S
	case 59:
		goto T
	case 60:
		goto U
	case 61:
		goto V
	case 63:
		goto W
	case 66:
		goto X
	case 68:
		goto Y
	case 69:
		goto Z
	case 70:
		goto aa
	case 72:
		goto ab
	case 73:
		goto ac
	case 74:
		goto ad
	case 77:
		goto ae
	case 78:
		goto af
	case 79:
		goto ag
	case 80:
		goto ah
	case 81:
		goto ai
	case 82:
		goto aj
	case 83:
		goto ak
	case 84:
		goto al
	case 85:
		goto am
	case 87:
		goto an
	case 88:
		goto ao
	case 91:
		goto ap
	case 94:
		goto aq
	case 95:
		goto ar
	case 109:
		goto as
	case 113:
		goto at
	case 114:
		goto e
	case 115:
		goto au
	case 116:
		goto av
	case 117:
		goto aw
	default:
	}
	switch int32(-1386) {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	case 8:
		goto aF
	case 9:
		goto aG
	case 10:
		goto aH
	case 11:
		goto aI
	case 12:
		goto aJ
	case 13:
		goto aK
	case 14:
		goto aL
	case 15:
		goto e
	case 16:
		goto aM
	case 17:
		goto aN
	case 18:
		goto aO
	case 19:
		goto aP
	case 20:
		goto aQ
	case 21:
		goto aR
	case 22:
		goto aS
	case 23:
		goto aT
	case 24:
		goto aU
	case 25:
		goto aV
	case 26:
		goto aW
	case 27:
		goto aX
	case 28:
		goto aY
	case 29:
		goto aZ
	case 30:
		goto a0
	case 31:
		goto a1
	case 32:
		goto a2
	case 33:
		goto a3
	case 34:
		goto a4
	case 35:
		goto a5
	case 36:
		goto a6
	case 37:
		goto a7
	case 38:
		goto a8
	case 39:
		goto a9
	case 40:
		goto ba
	case 41:
		goto bb
	case 42:
		goto bc
	case 43:
		goto bd
	case 44:
		goto be
	case 45:
		goto bf
	case 46:
		goto bg
	case 47:
		goto bh
	case 48:
		goto bi
	case 49:
		goto bj
	case 50:
		goto bk
	case 51:
		goto bl
	case 52:
		goto bm
	case 53:
		goto bn
	case 54:
		goto bo
	case 55:
		goto bp
	case 56:
		goto bq
	case 57:
		goto br
	default:
	}
m:
	q = 8710016
p:
	a = q
a:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = 9042171
	*(*int32)(unsafe.Add(b, uint32(h))) = a
	if B != 0 {
		goto bs
	}
	r = 1
bt:
	i = 0
	m.StepsLeft = c - 1
	Fn6063(m, l0, r, 114, 3, 9042171, i, i, i, 9030441, h)
	b = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	e = -1
	goto b
br:
	a = 8613822
	goto a
bq:
	a = 8400402
	goto a
bp:
	a = 8673358
	goto a
bo:
	a = 8673387
	goto a
bn:
	a = 8622232
	goto a
bm:
	a = 8761021
	goto a
bl:
	a = 8756096
	goto a
bk:
	a = 8455615
	goto a
bj:
	a = 8533606
	goto a
bi:
	a = 8615240
	goto a
bh:
	a = 8422310
	goto a
bg:
	a = 8533684
	goto a
bf:
	a = 8533411
	goto a
be:
	a = 8532240
	goto a
bd:
	a = 8391805
	goto a
bc:
	a = 8623319
	goto a
bb:
	a = 8422673
	goto a
ba:
	a = 8476560
	goto a
a9:
	a = 8623952
	goto a
a8:
	a = 8609269
	goto a
a7:
	a = 8706925
	goto a
a6:
	a = 8688533
	goto a
a5:
	a = 8749069
	goto a
a4:
	a = 8475685
	goto a
a3:
	a = 8582149
	goto a
a2:
	a = 8752225
	goto a
a1:
	a = 8390618
	goto a
a0:
	a = 8394511
	goto a
aZ:
	a = 8753575
	goto a
aY:
	a = 8730216
	goto a
aX:
	a = 8731644
	goto a
aW:
	a = 8703636
	goto a
aV:
	a = 8531892
	goto a
aU:
	a = 8394298
	goto a
aT:
	a = 8730240
	goto a
aS:
	a = 8609196
	goto a
aR:
	a = 8639939
	goto a
aQ:
	a = 8631233
	goto a
aP:
	a = 8493658
	goto a
aO:
	a = 8504096
	goto a
aN:
	a = 8394637
	goto a
aM:
	a = 8531529
	goto a
aL:
	a = 8616458
	goto a
aK:
	a = 8475633
	goto a
aJ:
	a = 8707345
	goto a
aI:
	a = 8475806
	goto a
aH:
	a = 8468000
	goto a
aG:
	a = 8532895
	goto a
aF:
	a = 8776822
	goto a
aE:
	a = 8500464
	goto a
aD:
	a = 8771942
	goto a
aC:
	a = 8393365
	goto a
aB:
	a = 8710207
	goto a
aA:
	a = 8526192
	goto a
az:
	a = 8703257
	goto a
ay:
	a = 8773425
	goto a
ax:
	a = 8534672
	goto a
s:
	a = 8541720
	goto a
A:
	a = 8649182
	goto a
av:
	a = 8391836
	goto a
au:
	a = 8507427
	goto a
e:
	a = 8441695
	goto a
at:
	a = 8777087
	goto a
ah:
	a = 8648843
	goto a
as:
	a = 8640038
	goto a
ar:
	a = 8589286
	goto a
am:
	a = 8622915
	goto a
al:
	a = 8777804
	goto a
o:
	a = 8441964
	goto a
n:
	a = 8390638
	goto a
ae:
	a = 8992545
	goto a
af:
	a = 8695997
	goto a
B:
	a = 9009173
	goto a
C:
	a = 8997613
	goto a
ad:
	a = 8996590
	goto a
ac:
	a = 8736104
	goto a
U:
	a = 8756274
	goto a
x:
	a = 8996607
	goto a
ai:
	a = 8689315
	goto a
R:
	a = 8755812
	goto a
Q:
	a = 8763548
	goto a
S:
	a = 8762475
	goto a
aq:
	a = 8755444
	goto a
T:
	a = 8453862
	goto a
aw:
	a = 8454002
	goto a
aj:
	a = 8755737
	goto a
ab:
	a = 8996577
	goto a
w:
	a = 8453941
	goto a
P:
	a = 8755891
	goto a
O:
	a = 8755929
	goto a
Y:
	a = 8755774
	goto a
N:
	a = 8755851
	goto a
M:
	a = 8582609
	goto a
X:
	a = 8582569
	goto a
L:
	a = 8582527
	goto a
ap:
	a = 8747109
	goto a
ak:
	a = 8763432
	goto a
K:
	a = 8583070
	goto a
J:
	a = 8679979
	goto a
W:
	a = 8696530
	goto a
I:
	a = 8695240
	goto a
ag:
	a = 8972772
	goto a
aa:
	a = 8641769
	goto a
Z:
	a = 8641920
	goto a
V:
	a = 8438657
	goto a
H:
	a = 8755994
	goto a
G:
	a = 8755964
	goto a
E:
	a = 8497485
	goto a
F:
	a = 8756070
	goto a
an:
	a = 8453899
	goto a
D:
	a = 8756041
	goto a
ao:
	a = 8557015
	goto a
z:
	a = 8996632
	goto a
y:
	a = 8695655
	goto a
v:
	a = 8638176
	goto a
u:
	a = 8638146
	goto a
t:
	a = 8441909
	goto a
l:
	a = 8533220
	goto a
r:
	a = 8663717
	goto a
q:
	a = 8662791
	goto a
bs:
	r = 5
	goto bt
c:
	m.StepsLeft = c
	return 0
	goto d
}
func Fn6113(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, k, b, l, g, d, n, o, p, q, h, r, e, s, t, u int32
	var i, v, w, x, y, z, A, j int32
	_ = o
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	if l&524288 != 0 {
		goto c
	}
	g = 10000000
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	o = Fn6114(m, l0, b+12, l1, d, d, b+8, n, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto e
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(q+h))) = uint8(u)
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch i {
	case 0:
		goto g
	default:
	case 2:
		goto b
	}
	m.StepsLeft = c - 1
	Fn6066(m, l0, i, 8639748)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = c - 1
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
c:
	g = 1000000000
	goto d
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	Fn6061(m, l0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
e:
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = c - 1
	e = m.T0[r].(func(*base.Module, int32) int32)(m, 1)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		t = 0
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = v
	goto i
}
func Fn6156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, j, d, o, p, k, q, r, s, f, t, l, u, g, v int32
	var h, w, i, e, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if c <= n {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if l != 0 {
		h = l
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	g = m.T0[u].(func(*base.Module, int32) int32)(m, c<<4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = g
	if g == 0 {
		goto b
	}
	h = g
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(w+i<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = i + 1
	e = h + i<<4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn6061(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	if c <= 0 {
		goto e
	}
	if 107374182 < uint32(c) {
		goto b
	}
	j = 1
	d = int32(uint32(c+j)>>(uint(j)%32)) + c
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	k = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, d<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	f = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, d<<4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	h = f
	goto c
e:
	d = 10
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, r, e, s, t, c, l, n, o, f, g, d, u, h, v int32
	var p, w, x, q, y, z, A, B, i int32
	_ = y
	j = 0
	k = -1
	if l1 == j {
		i = k
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	m.StepsLeft = a - 1
	e = Fn5323(m, l0, 0, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		i = k
		goto b
	}
	t = m.G0
	c = t - 112
	m.G0 = c
	base.MemoryFill(m, c+12, int32(0), int32(100))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if l != 0 {
		goto d
	}
	o = l3
e:
	if l2 != 0 {
		goto f
	}
	f = 32
g:
	g = *(*int32)(unsafe.Add(b, _consts[52]))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn23713(m, g)
	b = m.M
	a = m.StepsLeft
	if uint32(d-61) < 4294967236 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = d
	u = base.I32_div_u_s(int32(60), d&255)
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = u
	h = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto i
	}
j:
	p = h + 1
	w = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if p < w {
		h = p
		goto h
	}
c:
	if f&1 != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(b, _consts[53]))
	if x != 0 {
		goto m
	}
	q = f
n:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = q
	m.StepsLeft = a - 1
	y = Fn5347(m, c+12, l1, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = c + 112
	m.StepsLeft = a - 1
	A = Fn5315(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A
b:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	o = n
	goto e
f:
	f = 33
	goto g
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)+104))
	base.MemoryCopy(m, c+36+v*h, g, d)
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 1
	goto l
m:
	q = f | 4
	goto n
}
func Fn6341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, q, r, j, s, c, k, l, t, u, v, w, d, x, y int32
	var n, e, z, f, o, p, A, B, C, D, g int32
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612699)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 32, 121, j, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -2
c:
	m.StepsLeft = a
	return -1
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k == 0 {
		goto g
	}
	if c == 0 {
		goto h
	}
i:
	l = 0
	m.StepsLeft = a - 1
	t = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, l3, l, l1, l2, 1, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
j:
	if d <= 0 {
		g = d
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(b, uint32(x)+32))
	n = y
k:
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == 0 {
		goto l
	}
	if f == 0 {
		goto m
	}
n:
	p = 0
	m.StepsLeft = a - 1
	A = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, l3, p, l1, l2, e, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return A
d:
	i = *(*int32)(unsafe.Add(b, uint32(h)+32))
	if i != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return g
h:
	m.StepsLeft = a - 1
	v = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, l3, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto j
g:
	if c != 0 {
		goto i
	}
	n = i
	goto k
m:
	m.StepsLeft = a - 1
	C = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, l3, l1, l2, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
	goto b
l:
	if f != 0 {
		goto n
	}
	g = e
	goto b
}
func Fn6398(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, u, j, v, c, w, d, o, p, i, q, k, x, r, s int32
	var y, e, l int32
	var f, n, g int64
	h = 0
	if l0 == h {
		l = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		l = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G0
	c = v - 128
	m.G0 = c
	if j != 0 {
		goto c
	}
d:
	m.G0 = c + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	l = 1
b:
	m.StepsLeft = b
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	d = h
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d << 2
	p = o + (c - -64)
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	if 16 <= i {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i + 1
	if q == 0 {
		e = d
		g = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(q+i<<2)))
	if k == 0 {
		e = d
		g = f
		goto a
	}
	n = base.I64_extend_i32_s(i) | f&-16
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if d < x-1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6399(m, n, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	e = d
	g = n
a:
	if 0 <= e {
		d = e
		f = g
		goto e
	}
	goto d
f:
	e = d - 1
	g = int64(uint64(f) >> 4)
	goto a
g:
	r = d + 1
	s = r << 2
	*(*int32)(unsafe.Add(a, uint32(c+s))) = k
	*(*int32)(unsafe.Add(a, uint32(c - -64 + s))) = 0
	e = r
	g = n << 4
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn6404(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, p, q, r, s, t, h, e, u, v, w, x int32
	var y, i, f, z, A, B, C, D, n, g, E, F, G, H, o, I int32
	var J, K int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if j != -1 {
		goto c
	}
d:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11758(m, I, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	c = 64
	k = j + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l+c-56)))
	if d != 0 {
		goto f
	}
	h = l
g:
	e = *(*int32)(unsafe.Add(b, uint32(h+c-40)))
	if e != 0 {
		goto h
	}
	i = h
i:
	f = *(*int32)(unsafe.Add(b, uint32(i+c-24)))
	if f != 0 {
		goto j
	}
	n = i
k:
	g = *(*int32)(unsafe.Add(b, uint32(n+c-8)))
	if g != 0 {
		goto l
	}
b:
	o = k - 1
	if o != 0 {
		c = c - -64
		k = o
		goto e
	}
	goto d
f:
	p = *(*int32)(unsafe.Add(b, uint32(d)+16))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, d, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, uint32(l0)))
		h = t
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	u = *(*int32)(unsafe.Add(b, uint32(e)+16))
	v = *(*int32)(unsafe.Add(b, uint32(u)+4))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = y
	goto i
j:
	z = *(*int32)(unsafe.Add(b, uint32(f)+16))
	A = *(*int32)(unsafe.Add(b, uint32(z)+4))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = D
	goto k
l:
	E = *(*int32)(unsafe.Add(b, uint32(g)+16))
	F = *(*int32)(unsafe.Add(b, uint32(E)+4))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, g, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, c, t, u, v, w, x, d, y, h, z, l, f int32
	var i, j, A, B, C, k, D, E, F, G, H, I, J, n, o, K int32
	var p, g int32
	e = 0
	m.StepsLeft = b - 1
	q = Fn11769(m, 46104100, 3109)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		g = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	if s == 0 {
		g = e
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn11754(m, 16, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 & -32769
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v == 1) == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	d = Fn6249(m, x, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+56))
	if J != 0 {
		n = c
		o = e
		goto c
	}
	p = 1
h:
	g = p
b:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn11758(m, n, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = o
	goto h
g:
	h = *(*int32)(unsafe.Add(a, _consts[57]))
	if h == 0 {
		goto d
	}
	if h == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	l = z
j:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if l <= f {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[57]))
	j = 0
	if base.B2i32(i == j)|base.B2i32(f < j) != 0 {
		k = j
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A <= f {
		k = 0
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+f<<2)))
	k = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32))(m, D, E, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	n = d
	o = 1
	goto c
i:
	l = -1
	goto j
}
func Fn6446(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var n, u, o, e, v, c, f, d, g, p, h, q, w, x, i, j int32
	var r, k, y, z, l, A, B, s, t int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(v+o<<2)))
	if uint32(e) <= uint32(c) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = e - c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - d
	g = 1
	p = (f - g) & 15
	if d&g == 0 {
		i = d
		j = p
		goto b
	}
	h = 1
	q = d - h
	if f&15 != h {
		i = q
		j = p - h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	i = q
	j = 15
b:
	if e == c+g {
		goto a
	}
	r = i
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto g
	}
	l = k - 1
h:
	if l != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	s = 15
j:
	t = r - 2
	if t != 0 {
		r = t
		k = s
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n - 1
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	l = 15
	goto h
i:
	s = l - 1
	goto j
}
func Fn6513(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, e, o, f, d, p, q, r, g, h, s, t, u, i int32
	var v, j, k, w, x, y, z, A int32
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn11755(m, 20, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l&8 | 1
	if l0 == c {
		goto e
	}
	e = 4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o&e != 0 {
		goto f
	}
	f = e
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p < d {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < g {
		goto j
	}
	i = g
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return c
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if j&8 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11758(m, k, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if z&1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	f = 8
	goto g
h:
	m.StepsLeft = b - 1
	q = Fn6512(m, c, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto l
	}
	goto i
j:
	h = d << 2
	if h != 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = u
	goto k
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, s, t, h)
	goto o
m:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6439(m, k, w<<2, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6581(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, c, h, e, o, i, p, q, r, s, t, u, v, w, x int32
	var y, z, A, j, B, k, C, l, D, E, F, f, d int32
	_ = s
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	if l0 == g {
		d = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		d = h
		goto b
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == e {
		d = e
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn6258(m, c+12, 10787632, 1344, 4, 3125, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn11714(m, 64)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn11769(m, 46104132, 3122)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 1 {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8743472)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11752(m, 8, 786703, j, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q*24)+uint32(_consts[60])))
	d = r
	goto b
f:
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	if k == 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	m.StepsLeft = b - 1
	l = Fn6251(m, k, c+4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l == 0 {
		f = e
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f = F
d:
	d = f
	goto b
}
func Fn6590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, l, g, n, u, h, d, v, o, i, j, p, q, w, r int32
	var x, s, y, c, z, e, k int32
	f = 0
	if l1 < f {
		k = f
		goto a
	}
	if l0 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t & -16
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(uint32(l1) >> 3)
	if g < l {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = g + 1
	m.StepsLeft = b - 1
	d = Fn11759(m, u, l, h, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	if d == 0 {
		k = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h - o
	j = 0
	if base.B2i32(i <= j)|base.B2i32(i == j) == j {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	p = d
h:
	q = p + g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = (l1 ^ -1) & 7
	x = int32(int64(w&base.I32_rotl(int32(-2), r)) | int64(int32(1)<<(uint(r)%32)))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(x)
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s <= 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = s - 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+y))))
	if z != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	e = 1
	if e < c+e {
		c = c - e
		goto j
	}
	k = e
a:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		p = n
		goto h
	}
	goto d
e:
	m.StepsLeft = b
	return 0
f:
	base.MemoryFill(m, d+o, int32(0), i)
	goto g
i:
	m.StepsLeft = b
	return 1
k:
	m.StepsLeft = b
	return 1
}
func Fn7194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, c, s, t, u, k, l, v, w, n, g, h, i, j, o int32
	var x, y, z, A, B, C, p, D, E, f, q, F, G, e int32
	d = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	if l2 == d {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn6345(m, l0, l3, 128)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = d
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	k = l2 - 1
	if k != 0 {
		goto d
	}
	l = 9059171
e:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	m.StepsLeft = a - 1
	v = Fn6354(m, l0, 8511517, c+16)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		e = d
		goto b
	}
	if l2 == 1 {
		goto c
	}
	n = 1
	g = n
	h = -1
	i = k
	j = l1 + n
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 15
	x = base.I32_div_u_s(g, o)
	if h+x*o == 0 {
		goto g
	}
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	if i == 1 {
		goto i
	}
	p = 8913361
j:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	m.StepsLeft = a - 1
	D = Fn6354(m, l0, 8511517, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		e = d
		goto b
	}
	f = 1
	q = i - f
	if q != 0 {
		g = g + f
		h = h - f
		i = q
		j = j + f
		goto f
	}
c:
	m.StepsLeft = a - 1
	F = Fn6338(m, l0, 9059145, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = base.B2i32(0 < F)
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	l = 8913361
	goto e
g:
	m.StepsLeft = a - 1
	y = Fn6342(m, l0, 9059145)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn6345(m, l0, l3, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = d
		goto b
	}
	goto h
i:
	p = 9059171
	goto j
}
func Fn7459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, e, h, u, i, j, k, f, v, l, n, H, I, o, w, p int32
	var q, r, g, x, s, t, d, J, K, y, L, z, N, A, O, P int32
	var Q, R, S, T, B, C, U, D, V, E, W, F, X, Y, Z, c int32
	G = m.G0
	e = G - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if base.B2i32(h == 0)|base.B2i32(h != u) != 0 {
		l = h
		n = u
		goto c
	}
	i = l2 + 1
	j = 8689289
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if f == 0 {
		l = f
		n = k
		goto c
	}
	v = 1
	if f == k {
		i = i + v
		j = j + v
		goto f
	}
	l = f
	n = k
c:
	if l-n == 0 {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	w = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	if base.B2i32(o == 0)|base.B2i32(o != w) != 0 {
		s = o
		t = w
		goto d
	}
	p = l2 + 1
	q = 8634039
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if g == 0 {
		s = g
		t = r
		goto d
	}
	x = 1
	if g == r {
		p = p + x
		q = q + x
		goto h
	}
	s = g
	t = r
d:
	if s-t != 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, D, 8744828)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 125, E, E)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = D
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
g:
	m.StepsLeft = a - 1
	H = Fn6432(m, 4)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = H
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	d = Fn6432(m, 4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	A = Fn6315(m, l2, e+12)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = A
	if A == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	c = d
	goto b
l:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, y, 8867726)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, z, z)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = y
	goto b
m:
	m.StepsLeft = a - 1
	Fn6430(m, d)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	goto b
e:
	X = *(*int32)(unsafe.Add(b, uint32(F)))
	m.StepsLeft = a - 1
	Y = Fn7460(m, X)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
n:
	F = C + 20
	goto e
o:
	F = B + 44
	goto e
j:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if R&1 != 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if B != 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if C != 0 {
		goto n
	}
	goto k
p:
	m.StepsLeft = a - 1
	S = Fn6432(m, 4)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
	goto b
}
func Fn7560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, P, t, i, g, j, Q, R, S, d, T, u, v, U, V int32
	var k, l, W, w, e, n, X, Y, Z, f, aa, x, y, ab, ac, o int32
	var p, ad, z, q, ae, A, B, C, D, af, E, r, ag, F, G, H int32
	var I, J, K, ah, L, N, ai, O, c int32
	h = 0
	s = 1
	if base.B2i32(l1 == h)|base.B2i32(l0 == l1) != 0 {
		c = s
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = P
h:
	if t <= 0 {
		c = s
		goto a
	}
	i = h
	g = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(g < j) != 0 {
		d = j
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q <= g {
		d = 0
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+g<<2)))
	d = S
c:
	if d == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	switch T {
	case 0:
		goto j
	case 1:
		goto k
	default:
		c = 0
	}
a:
	m.StepsLeft = b
	return c
b:
	c = 0
	goto a
g:
	t = -1
	goto h
d:
	if l0 == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = W
m:
	if w <= i {
		goto b
	}
	e = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	if base.B2i32(l0 == n)|base.B2i32(e < n) != 0 {
		f = n
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X <= e {
		f = 0
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+e<<2)))
	f = Z
e:
	if f == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	switch aa {
	case 0:
		goto o
	case 1:
		goto p
	default:
		c = 0
		goto a
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	k = V
	l = U
	goto d
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = u
	l = u
	goto d
l:
	w = -1
	goto m
f:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = 256
	q = ad & z
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if q != ae&z {
		goto q
	}
	m.StepsLeft = b - 1
	B = Fn6434(m, p, l)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto r
	}
	C = B
s:
	D = C
t:
	if 0 <= D {
		goto u
	}
	N = e + 1
	if l0 == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = ai
w:
	if N < O {
		e = N
		goto n
	}
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	o = ac
	p = ab
	goto f
o:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = x
	p = x
	goto f
q:
	if q != 0 {
		goto x
	}
	A = 1
y:
	D = A
	goto t
x:
	A = -1
	goto y
r:
	C = 0 - B
	goto s
u:
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = 256
	r = af & E
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if r != ag&E {
		goto z
	}
	m.StepsLeft = b - 1
	G = Fn6434(m, o, k)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto A
	}
	H = G
B:
	I = H
C:
	if 0 < I {
		c = 0
		goto a
	}
	J = 1
	K = g + J
	if l1 == 0 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = ah
E:
	if L <= K {
		c = J
		goto a
	}
	i = e
	g = K
	goto i
z:
	if r != 0 {
		goto F
	}
	F = 1
G:
	I = F
	goto C
F:
	F = -1
	goto G
A:
	H = 0 - G
	goto B
D:
	L = -1
	goto E
v:
	O = -1
	goto w
}
func Fn7565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, e, D, E, d int32
	f = m.G0
	c = f - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if p != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9059171
	m.StepsLeft = a - 1
	y = Fn6354(m, l2, 9017086, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	B = Fn7099(m, l2, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	D = Fn6338(m, l2, 9059145, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < D {
		d = e
		goto c
	}
b:
	d = 0
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
d:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 9059171
	m.StepsLeft = a - 1
	h = Fn6354(m, l2, 9016730, c+32)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h <= 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	k = Fn6841(m, l2, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6338(m, l2, 9059145, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto b
	}
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9059171
	m.StepsLeft = a - 1
	q = Fn6354(m, l2, 9016577, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	t = Fn7561(m, l2, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn6338(m, l2, 9059145, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		goto b
	}
	goto g
h:
	d = 1
	goto c
}
func Fn7573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, s, i, t, u, v, j, w, k, e, g, h, x, y int32
	var z, f, A, B, C, D, E, F, G, H, I, J, l, n, o, K int32
	var p, d int32
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9059171
	m.StepsLeft = a - 1
	r = Fn6354(m, l2, 9016309, c+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		goto d
	}
	i = 0
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	u = Fn6860(m, l2, t, i, 8520479)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u <= 0 {
		d = i
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(j)))
	k = w
f:
	if k <= 0 {
		d = 1
		goto a
	}
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = 0
	if base.B2i32(g == h)|base.B2i32(e < h) != 0 {
		f = h
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)))
	if x <= e {
		f = 0
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)+4))
	z = *(*int32)(unsafe.Add(b, uint32(y+e<<2)))
	f = z
c:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9059171
	*(*int32)(unsafe.Add(b, uint32(c))) = l3 << 1
	m.StepsLeft = a - 1
	A = Fn6354(m, l2, 8511512, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A <= 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	D = Fn6558(m, l2, C)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D <= 0 {
		goto i
	}
	m.StepsLeft = a - 1
	F = Fn6342(m, l2, 9017678)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F <= 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	I = Fn7497(m, l2, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I <= 0 {
		d = 0
		goto a
	}
	l = 1
	n = e + l
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if o == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(b, uint32(o)))
	p = K
l:
	if n < p {
		e = n
		goto g
	}
	d = l
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	d = 0
	goto a
e:
	k = -1
	goto f
h:
	d = 0
	goto a
i:
	d = 0
	goto a
j:
	d = 0
	goto a
k:
	p = -1
	goto l
}
func Fn7579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, e, l, r, s, t, u, v, w, x, y, n, z, o, f int32
	var A, h, i, B, C, D, j, g, k, E, p, F, c int32
	d = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	if l0 == d {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	m.StepsLeft = b - 1
	l = Fn6583(m, e+4, 10883808, 68, 12, 3529)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l != 0 {
		k = l
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn11769(m, 46104260, 3530)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	if u == 0 {
		c = d
		goto a
	}
	if l3 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8495838)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11752(m, 8, 786703, n, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = d
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
c:
	if l1 != 0 {
		goto g
	}
h:
	p = 1
	if l2 == 0 {
		c = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	c = p
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	if o == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f = Fn6270(m, o, e+4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if f < 0 {
		g = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[66]))
	i = 0
	if base.B2i32(h == i)|base.B2i32(f < i) != 0 {
		j = i
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B <= f {
		j = 0
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+f<<2)))
	j = D
f:
	g = j
e:
	if l3 == 0 {
	}
	if g != 0 {
		k = g
		goto c
	}
	c = 0
	goto a
i:
	g = 0
	goto e
g:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto h
}
func Fn7585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, C, p, q, e, h, i, D, E, F, j, r, G, s, t int32
	var H, u, k, I, v, w, f, l, n, J, K, L, o, x, N, y int32
	var z, O, A, B, P, Q, R, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+200))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g == 0 {
		goto d
	}
	if g == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(g)))
	p = C
i:
	if p <= 0 {
		goto d
	}
	q = 0
	e = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = 0
	if base.B2i32(h == i)|base.B2i32(e < i) != 0 {
		j = i
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(h)))
	if D <= e {
		j = 0
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(h)+4))
	F = *(*int32)(unsafe.Add(b, uint32(E+e<<2)))
	j = F
e:
	m.StepsLeft = a - 1
	r = Fn6581(m, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.B2i32(r == l0)|base.B2i32(base.B2i32(l2&16 == q)|base.B2i32(r != 910) == 0) != 0 {
		d = 2
		goto a
	}
	s = e + 1
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(b, uint32(t)))
	u = H
l:
	if s < u {
		e = s
		goto j
	}
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k == 0 {
		goto c
	}
	if k == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(b, uint32(k)))
	v = I
n:
	if v <= 0 {
		goto o
	}
	w = 0
	f = w
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(f < n) != 0 {
		o = n
		goto f
	}
	J = *(*int32)(unsafe.Add(b, uint32(l)))
	if J <= f {
		o = 0
		goto f
	}
	K = *(*int32)(unsafe.Add(b, uint32(l)+4))
	L = *(*int32)(unsafe.Add(b, uint32(K+f<<2)))
	o = L
f:
	m.StepsLeft = a - 1
	x = Fn6581(m, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if base.B2i32(x == l0)|base.B2i32(base.B2i32(l2&16 == w)|base.B2i32(x != 910) == 0) != 0 {
		d = 1
		goto a
	}
	y = f + 1
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	if z == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(b, uint32(z)))
	A = O
r:
	if y < A {
		f = y
		goto p
	}
	m.StepsLeft = a
	return 2
a:
	m.StepsLeft = a
	return d
c:
	B = 3
	if l2&8 == 0 {
		d = B
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn7932(m, l1, -1, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 1 {
		d = B
		goto a
	}
	if l2&4 == 0 {
		goto s
	}
g:
	d = 3
	goto a
h:
	p = -1
	goto i
b:
	m.StepsLeft = a
	return 0
k:
	u = -1
	goto l
m:
	v = -1
	goto n
o:
	m.StepsLeft = a
	return 2
q:
	A = -1
	goto r
s:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+133)))
	if R&32 != 0 {
		d = 1
		goto a
	}
	goto g
	goto g
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, f, x, p, g, i, j, y, z, A, h, B, q, C, D int32
	var k, d, r, E, s, l, F, t, n, G, o, H, u, v, I, J int32
	var K, L, N, O, P, c int32
	e = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	if l0 == e {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = x
g:
	if 0 < p {
		goto h
	}
i:
	l = 0
	if l2 == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	c = l
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
e:
	if l2 == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	c = e
	goto a
j:
	if l2 != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	n = Fn7781(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	if d != 0 {
		goto n
	}
	o = 0
o:
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	v = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if v != 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, 0, f+12, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = O
	goto a
f:
	p = -1
	goto g
h:
	g = e
	i = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	if base.B2i32(l0 == j)|base.B2i32(g < j) != 0 {
		h = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= g {
		h = 0
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+g<<2)))
	h = A
c:
	if h == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	q = B
s:
	m.StepsLeft = b - 1
	C = Fn6581(m, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != l1 {
		goto t
	}
	if i == 0 {
		d = h
		goto d
	}
	k = 0
	if l2 == k {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -2
	c = k
	goto a
u:
	if d != 0 {
		goto j
	}
	goto i
d:
	r = g + 1
	if l0 == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = E
w:
	if r < s {
		g = r
		i = d
		goto q
	}
	goto u
r:
	q = 0
	goto s
b:
	m.StepsLeft = b
	return 0
t:
	d = i
	goto d
v:
	s = -1
	goto w
k:
	if d == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = base.B2i32(0 < F)
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	goto l
x:
	t = 0
	goto y
m:
	c = 0
	goto a
n:
	o = d + 8
	goto o
p:
	m.StepsLeft = b - 1
	I = m.T0[v].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	K = Fn6673(m, 0, f+12, u, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = K
	goto a
}
func Fn8061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, k, l, n, o, e, p, c, q, f, r, s, g, t int32
	var h, u, v, w, x, y, z, A, B, C, D, E int32
	if l2 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if l == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn11755(m, 112, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8411592)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 108, d, d)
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
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8411592)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786689, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = l0
	if l1 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if s&2 == 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	v = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		m.StepsLeft = a
		return c
	}
b:
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6511(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6511(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn11758(m, C, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	f = Fn6307(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = f
	if f == 0 {
		goto b
	}
	goto i
j:
	m.StepsLeft = a - 1
	g = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if h == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, c, g, h, f, d, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, i, D, j, E, F, G, H, k, I, J, l, K int32
	var L, n, N, O, P, Q, o int32
	e = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn23713(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn23713(m, l5)
	b = m.M
	a = m.StepsLeft
	f = l7 + g + h + 9
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	m.StepsLeft = a - 1
	d = Fn11754(m, f, 9059171, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	o = e
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	r = Fn6705(m, c, d, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn6712(m, c, 10884928, 7)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn6712(m, c, l3, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn6712(m, c, l4, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn6712(m, c, l5, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn6712(m, c, l6, l7)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	i = c + 28
	if i == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(i))) = D
	j = 1
f:
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn6709(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8461676)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 106, k, k)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = e
h:
	m.StepsLeft = a - 1
	Fn6714(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn6420(m, d, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, d, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = n
	goto d
g:
	J = *(*int32)(unsafe.Add(b, uint32(c)+28))
	l = 0
	m.StepsLeft = a - 1
	K = Fn8101(m, l0, l1, l2, 1, d, J, l, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = K
	goto h
e:
	j = 0
	goto f
}
func Fn8103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, c, g, h, f, d, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, i, E, j, F, G, H, I, k, J, K int32
	var L, N, l, O, P, n int32
	e = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn23713(m, l5)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn23713(m, l7)
	b = m.M
	a = m.StepsLeft
	f = g + (l2 + l4 + l9) + h + 11
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	m.StepsLeft = a - 1
	d = Fn11754(m, f, 9059171, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	n = e
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	q = Fn6705(m, c, d, f)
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
	s = Fn6711(m, c, base.I64_extend_i32_u(l2), 2)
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
	u = Fn6712(m, c, 10884928, 7)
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
	w = Fn6712(m, c, l5, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn6712(m, c, l6, 2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn6712(m, c, l7, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn6712(m, c, l8, l9)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	i = c + 28
	if i == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(i))) = E
	j = 1
f:
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn6709(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8739116)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 106, k, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = e
h:
	m.StepsLeft = a - 1
	Fn6714(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, d, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = l
	goto d
g:
	K = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	L = Fn8101(m, l0, l1, l2, 2, l3, l4, d, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = L
	goto h
e:
	j = 0
	goto f
}
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, S, C, D, E, F, G, T, H, U, I, J, K, c, h, L int32
	var i, j, k, d, N, l, n, o, O, p, q, r, e, P, s, t int32
	var u, Q, v, w, x, f, R, y, z, A, V, g int32
	m.StepsLeft = a - 1
	B = Fn8170(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if B <= 0 {
		g = B
		goto a
	}
	C = 1
	D = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	E = 0
	if base.B2i32(base.B2i32(l0 == C)&base.B2i32(D == 2) == E)&(base.B2i32(l0 != 8)|base.B2i32(D != C)) == E {
		goto g
	}
h:
	m.StepsLeft = a - 1
	H = Fn8169(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if H <= 0 {
		g = H
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if base.B2i32(l0 == 7)&base.B2i32(I == 2) == 0 {
		goto i
	}
j:
	K = 0
	c = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	L = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if base.B2i32(h == K)|base.B2i32(h != L) != 0 {
		l = h
		n = L
		goto c
	}
	i = c + 1
	j = 8882183
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if d == 0 {
		l = d
		n = k
		goto c
	}
	N = 1
	if d == k {
		i = i + N
		j = j + N
		goto k
	}
	l = d
	n = k
c:
	if l-n == 0 {
		A = K
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	if base.B2i32(o == 0)|base.B2i32(o != O) != 0 {
		s = o
		t = O
		goto e
	}
	p = c + 1
	q = 8810947
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if e == 0 {
		s = e
		t = r
		goto e
	}
	P = 1
	if e == r {
		p = p + P
		q = q + P
		goto l
	}
	s = e
	t = r
e:
	if s-t == 0 {
		A = 1
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	Q = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
	if base.B2i32(u == 0)|base.B2i32(u != Q) != 0 {
		y = u
		z = Q
		goto f
	}
	v = c + 1
	w = 8811035
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if f == 0 {
		y = f
		z = x
		goto f
	}
	R = 1
	if f == x {
		v = v + R
		w = w + R
		goto m
	}
	y = f
	z = x
f:
	if y-z != 0 {
		goto n
	}
	A = 2
d:
	if l0 != 2 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	g = 1
a:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
g:
	F = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if !(2 < uint32(F)) {
		G = *(*int32)(unsafe.Add(b, uint32(F<<3)+uint32(_consts[70])))
		*(*int32)(unsafe.Add(b, uint32(l2)+24)) = G
		m.StepsLeft = a - 1
		T = Fn23713(m, G)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l2)+20)) = T
		goto h
	}
	m.StepsLeft = a
	return 0
i:
	J = 1
	if base.B2i32(l0 != 2)|base.B2i32(I != J) != 0 {
		g = J
		goto a
	}
	goto j
n:
	m.StepsLeft = a
	return 0
o:
	V = *(*int32)(unsafe.Add(b, uint32(A<<3)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = V
	goto p
}
func Fn8303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, u, f, v, w, x, c, y, z, g, A, h, B, C, D int32
	var i, E, F, G, o, j, k, p, q, r, s, t, H, I, J, l int32
	var K, L, N, n, O int32
	_ = K
	e = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if u == e {
		goto e
	}
f:
	m.StepsLeft = a - 1
	c = Fn8690(m, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if z != 0 {
		goto h
	}
	h = e
i:
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	C = *(*int32)(unsafe.Add(b, uint32(d)+8))
	D = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	i = Fn7881(m, c, B, C, D, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6547(m, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 < i {
		goto j
	}
	m.StepsLeft = a - 1
	Fn8691(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = i
b:
	m.StepsLeft = a
	return n
c:
	m.StepsLeft = a - 1
	Fn8691(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	f = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	if f == 0 {
		n = e
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn6518(m, f, 65537)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		n = e
		goto b
	}
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	g = Fn6546(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6549(m, g, 3222, l0)
	b = m.M
	a = m.StepsLeft
	h = g
	goto i
j:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	o = *(*int32)(unsafe.Add(b, uint32(G)))
	if o != 912 {
		l = o
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	k = *(*int32)(unsafe.Add(b, uint32(j)+32))
	p = *(*int32)(unsafe.Add(b, uint32(j)+24))
	q = *(*int32)(unsafe.Add(b, uint32(j)+28))
	if p|q == 0 {
		goto k
	}
	r = q
l:
	if k != -2 {
		goto m
	}
	s = 0
n:
	m.StepsLeft = a - 1
	t = Fn8731(m, p, r, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = t
	if t == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	l = J
d:
	m.StepsLeft = a - 1
	K = Fn8245(m, l1, l, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
k:
	if k == -2 {
		l = 912
		goto d
	}
	r = 0
	goto l
m:
	s = k
	goto n
}
func Fn8320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, g, o, p, q, h, r, s, t, i, d, f, u, j, v int32
	var w, x, k, y, z, e int32
	var l, A, B int64
	n = m.G0
	c = n - 80
	m.G0 = c
	g = -1
	if l2 < 0 {
		e = g
		goto b
	}
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8624849)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, h, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 920 {
		goto c
	}
	if i != 28 {
		e = g
		goto b
	}
c:
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8606714
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	A = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = B
	m.StepsLeft = b - 1
	j = Fn8432(m, l0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	switch j + 2 {
	case 0:
		goto g
	default:
		e = j
		goto b
	case 3:
		goto h
	}
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o&8 != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn11758(m, l1, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 1
	goto b
g:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8606685)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = -2
	goto b
}
func Fn8424(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, j, k, t, u, v, e, w, f, l, n, x, y, z, g int32
	var A, o, p, q, B, h, r, s, C, D, E, i, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&49648 != 0 {
		goto g
	}
	if c&2048 != 0 {
		goto h
	}
	if c&12288|c&1536 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == 0 {
		i = h
		goto c
	}
	s = 0
	if h == s {
		i = s
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+40))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = E
c:
	m.StepsLeft = b - 1
	Fn7595(m, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	m.StepsLeft = b
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		e = d
		goto e
	}
	k = 0
	if d == k {
		e = k
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = v
e:
	m.StepsLeft = b - 1
	Fn7595(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		g = f
		goto f
	}
	n = 0
	if f == n {
		g = n
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = z
f:
	m.StepsLeft = b - 1
	Fn7595(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
i:
	if c&6 != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+80))
	if q != 0 {
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto k
l:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, p, q, r, j, s, t, u, h, v, w, x, y, z int32
	var A, B, C, D, E, f, d, g, F, k, i, G, H, I, e int32
	var l, J, K int64
	_, _, _ = t, w, y
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = m.G0
	c = o - 80
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8739490)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, j, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
e:
	if n == 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	f = 9059171
h:
	d = c + 32
	g = 0
	if base.B2i32(f == g)|g == g {
		goto i
	}
	k = g
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8428640
	i = c + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(i))) = l
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = G
	J = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = K
	m.StepsLeft = b - 1
	H = Fn8429(m, l0, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&49648 != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	t = Fn6322(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn8437(m, l0, -1, 49648, 1, l1, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == -2 {
		goto k
	}
	m.StepsLeft = b - 1
	y = Fn6325(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h <= 0 {
		e = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		e = 1
		goto b
	}
l:
	m.StepsLeft = b - 1
	B = Fn8435(m, l0, -1, 49648, 1, 0, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto b
k:
	m.StepsLeft = b - 1
	w = Fn6323(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
g:
	m.StepsLeft = b - 1
	D = Fn8591(m, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto h
i:
	m.StepsLeft = b - 1
	F = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	k = F
	goto j
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, x, d, g, h, y, z, A, i, j, k, p, q, r, l, s int32
	var n, f, B, C, t, D, u, o, E, F, v, G, H, w, I, J int32
	var K, L, N, c int32
	e = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		c = e
		goto a
	}
	if 0 < l1 {
		goto f
	}
	m.StepsLeft = a - 1
	o = Fn6864(m, d+12, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if 0 <= o {
		goto g
	}
c:
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
f:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 != y {
		c = e
		goto a
	}
	if l1 == 22 {
		goto h
	}
	if l5 != h {
		c = e
		goto a
	}
	i = 0
	if l5 == i {
		n = i
		goto d
	}
	j = g
	k = l4
	p = l5
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q == r {
		goto j
	}
	n = q - r
d:
	f = base.B2i32(n == 0)
k:
	if base.B2i32(l6 == 0)|base.B2i32(f <= 0) != 0 {
		c = f
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	t = Fn6308(m, B, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = t
	if t != 0 {
		goto l
	}
	u = -1
m:
	c = u
	goto a
h:
	m.StepsLeft = a - 1
	z = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, h, l4, l5, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		f = z
		goto k
	}
b:
	m.StepsLeft = a
	return 0
j:
	l = 1
	s = p - l
	if s != 0 {
		j = j + l
		k = k + l
		p = s
		goto i
	}
	n = i
	goto d
l:
	u = f
	goto m
e:
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11758(m, L, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = v
	goto a
g:
	F = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, F, o, l4, l5, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.B2i32(l6 == 0)|base.B2i32(v <= 0) != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	w = Fn6308(m, H, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = w
	if w != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11758(m, J, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, i, c, j, u, d, v, k, w, x, y, l, n, f, o int32
	var p, z, A, h, q, r, s, B, C, t, D int32
	if l0 == 0 {
		goto e
	}
	if l1&255 == 0 {
		goto f
	}
	g = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == 0 {
		c = g
		goto b
	}
	e = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(5 <= uint32(i-9))&base.B2i32(i != 32) != 0 {
		c = e
		goto b
	}
	e = e + 1
	goto h
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8426153)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, s, t, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	s = 115
	goto c
f:
	s = 524550
	goto c
i:
	m.StepsLeft = a
	return r
b:
	m.StepsLeft = a - 1
	j = Fn23705(m, c, l1)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if u == l1&255 {
		goto j
	}
	d = 0
k:
	if c != d {
		goto l
	}
m:
	k = 0
	m.StepsLeft = a - 1
	w = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, k, k, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
n:
	if 0 < h {
		goto o
	}
	r = h
p:
	goto i
q:
	if d != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	y = Fn23713(m, c)
	b = m.M
	a = m.StepsLeft
	l = y + c
s:
	n = l - 1
	if l2 == 0 {
		p = n
		goto d
	}
	f = n
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(5 <= uint32(o-9))&base.B2i32(o != 32) != 0 {
		p = f
		goto d
	}
	f = f - 1
	goto t
j:
	d = j
	goto k
l:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		goto q
	}
	goto m
a:
	m.StepsLeft = a
	return 0
r:
	l = d
	goto s
d:
	m.StepsLeft = a - 1
	z = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, c, p-c+1, l4)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
	goto n
o:
	q = 1
	if d != 0 {
		g = d + q
		goto g
	}
	r = q
	goto p
}
func Fn8851(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, s, b, j, t, k, e, g, l, n, h, u, o, v, p, w int32
	var q, x, r, y, i int32
	var d int64
	f = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	if l0 == f {
		goto c
	}
	k = l0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	if l1 == 0 {
		goto a
	}
	e = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = l1 + e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == 0 {
		goto a
	}
	n = 8
	h = b + n + e
	u = l & 223
	*(*uint8)(unsafe.Add(a, uint32(h+n))) = uint8(u)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if o == 0 {
		goto a
	}
	v = o & 223
	*(*uint8)(unsafe.Add(a, uint32(h+9))) = uint8(v)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if p == 0 {
		goto a
	}
	w = p & 223
	*(*uint8)(unsafe.Add(a, uint32(h+10))) = uint8(w)
	q = e + 3
	if q != 63 {
		e = q
		goto e
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = c - 1
	r = Fn6408(m, x, b+8)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	i = y
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return i
c:
	m.StepsLeft = c - 1
	j = Fn8852(m, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	if j == 0 {
		i = f
		goto b
	}
	k = j
	goto d
g:
	m.StepsLeft = c
	return 0
f:
	i = 0
	goto b
}
func Fn9180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, p, b, g, h, i, e, d, j, q, r, s, t, u, v, w int32
	var x, y, k, l, n, o int32
	var z, A, B, C int64
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	if l4&7|base.B2i32(uint32(l4+2147483647) < 2147483663) == f {
		goto a
	}
	o = f
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return o
a:
	if l4 != 0 {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
	g = 10896816
f:
	z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	h = 0
	i = 1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = 0
	d = i
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = e + l2 + 8
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	m.StepsLeft = c - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, b, b, l0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	s = r ^ d
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(s)
	if 256 <= uint32(d) {
		goto j
	}
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = B
	k = d + 1
	l = e + 8
	if uint32(l) < uint32(l4) {
		e = l
		d = k
		goto h
	}
	n = h + 1
	if n != 6 {
		h = n
		i = k
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = C
	o = l4 + 8
	goto b
c:
	base.MemoryCopy(m, l2+8, l3, l4)
	goto d
e:
	g = l1
	goto f
i:
	m.StepsLeft = c
	return 0
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	u = t ^ int32(uint32(d)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	w = v ^ int32(uint32(d)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	y = x ^ int32(uint32(d)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(y)
	goto k
}
func Fn9732(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, f, e, d, g, K int32
	var L, h, N, O, i, P, Q int32
	var R, S int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11755(m, 80, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	o = Fn8901(m, l, n, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	s = Fn8901(m, q, r, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	w = Fn8901(m, u, v, c+32, c+48)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	A = Fn8901(m, y, z, c+36, c+52)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	E = Fn8901(m, C, D, c+40, c+56)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	I = Fn8901(m, G, H, c+44, c+60)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	f = 4
	e = c + f
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	i = 1
g:
	if i != 0 {
		R = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		*(*int64)(unsafe.Add(a, uint32(c)+64)) = R
		S = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		*(*int64)(unsafe.Add(a, uint32(c)+72)) = S
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn9733(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	K = Fn8451(m, g)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = L
		goto f
	}
	i = 0
	goto g
}
func Fn9866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, B, C, f, h, i, j, k, l, n, o, p, q, r, s, t int32
	var g, u, v, w, x, y, z, A, d, e int32
	c = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(l2) {
		e = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == 0 {
		e = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(A) < uint32(l4) {
		goto c
	}
	d = l4
d:
	if base.B2i32(l1 == 0)|base.B2i32(d == 0) != 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, l1, z, d)
	e = d
a:
	m.StepsLeft = b
	return e
b:
	if l3 == 0 {
		e = c
		goto a
	}
	if l3 != 1 {
		goto e
	}
	u = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = v<<13 ^ v
	x = int32(uint32(w)>>17) ^ w
	y = x<<5 ^ x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	*(*uint8)(unsafe.Add(a, uint32(l1+u))) = uint8(y)
g:
	m.StepsLeft = b
	return l3
e:
	f = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = 13
	j = h<<(uint(i)%32) ^ h
	k = 17
	l = int32(uint32(j)>>(uint(k)%32)) ^ j
	n = 5
	o = l<<(uint(n)%32) ^ l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
	p = l1 + f
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = q<<(uint(i)%32) ^ q
	s = int32(uint32(r)>>(uint(k)%32)) ^ r
	t = s<<(uint(n)%32) ^ s
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(t)
	g = f + 2
	if l3&-2 != g {
		f = g
		goto h
	}
	if l3&1 == 0 {
		goto g
	}
	u = g
	goto f
c:
	d = A
	goto d
}
func Fn9983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, c, r, i, d, s, t, u, v, w, x, y, z, A, e int32
	var B, j, k, C, l, D, n, E, F, G, H, o, I, J, f, g int32
	var K, L, p int32
	h = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	r = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if r != 0 {
		goto c
	}
	i = 8914059
d:
	m.StepsLeft = a - 1
	d = Fn8100(m, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if uint32(l3) < uint32(t) {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = Fn8104(m, 8871114, y, z, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		p = h
		goto f
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	k = 8
	C = j<<(uint(k)%32) | int32(uint32(j)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(C)
	l = c + 16
	D = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = c + 14
	m.StepsLeft = a - 1
	E = Fn8102(m, e, l, D, 10914484, n, 8622216, l2, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = e
		g = 0
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+28))
	H = *(*int32)(unsafe.Add(b, uint32(d)+16))
	o = 0
	m.StepsLeft = a - 1
	I = Fn8103(m, e, l1, G, l, H, 10914484, n, 8622194, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = e
	g = base.B2i32(I != 0)
b:
	m.StepsLeft = a - 1
	Fn6420(m, c+16, 64)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7028(m, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = g
f:
	m.G0 = c + 80
	m.StepsLeft = a
	return p
c:
	i = 8917049
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8667265)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	m.StepsLeft = a - 1
	Fn11752(m, 57, 230, 8417434, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	g = h
	goto b
}
func Fn10011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, i, p, H, q, r, f, I, s, J, K, g, j, L, k int32
	var N, t, u, O, v, P, Q, w, R, x, l, y, S, z, A, h int32
	var T, U, V, W, B, X, C, n, D, Y, E, F, d, Z, aa, ab int32
	var ac, G, ad, ae, e int32
	c = 0
	if l0 == c {
		e = c
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	i = l1
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn23706(m, 8555779, p)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto k
	}
	q = i + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		i = q
		p = r
		goto j
	}
d:
	f = 0
l:
	if f == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	switch I {
	case 0:
		s = 8913995
		goto f
	case 1:
		goto m
	default:
	}
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8491621)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524550, w, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return e
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if x == 0 {
		goto h
	}
	l = l1
	y = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	S = Fn23706(m, 8505588, y)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto o
	}
	z = l + 20
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A != 0 {
		l = z
		y = A
		goto n
	}
h:
	h = 0
p:
	if h != 0 {
		goto q
	}
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if C == 0 {
		goto i
	}
	n = l1
	D = C
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn23706(m, 8606759, D)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto t
	}
	E = n + 20
	F = *(*int32)(unsafe.Add(b, uint32(E)))
	if F != 0 {
		n = E
		D = F
		goto s
	}
i:
	d = 0
u:
	if d == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn11758(m, ab, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = G
	m.StepsLeft = a - 1
	ad = Fn6737(m, d, l0+16, G, l0+20)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		e = c
		goto b
	}
c:
	e = 1
	goto b
k:
	f = i
	goto l
f:
	J = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if J != 4 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+8))
	g = K
	j = s
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	k = Fn6294(m, L)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	t = Fn6294(m, N)
	b = m.M
	a = m.StepsLeft
	if k != t {
		v = t
		goto w
	}
	u = 1
	O = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if O != 0 {
		g = g + u
		j = j + u
		goto v
	}
	v = k
w:
	if k-v == 0 {
		goto e
	}
	goto g
m:
	s = 8916990
	goto f
a:
	m.StepsLeft = a
	return 0
o:
	h = l
	goto p
q:
	T = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if T != 4 {
		e = c
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11758(m, U, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	B = Fn6307(m, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = B
	if B == 0 {
		e = c
		goto b
	}
	goto r
t:
	d = n
	goto u
}
func Fn10094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, l, z, n, o, c, A, B, C, D, p, q, r, f int32
	var E, g, F, s, h, t, G, u, v, d, H, w, I, J, K, x int32
	var L, N, O, P, Q, R, i, S, T, y, U int32
	j = 0
	if base.B2i32(l1 == j)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn23706(m, 8417031, l)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto h
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto g
	}
c:
	c = 0
i:
	if c != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto d
	}
	h = l1
	t = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn23706(m, 8505588, t)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto m
	}
	u = h + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		h = u
		t = v
		goto l
	}
d:
	d = 0
n:
	if d != 0 {
		goto o
	}
p:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	P = Fn8893(m, l0+16, l1, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800221)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524550, y, y)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return i
h:
	c = e
	goto i
j:
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if A != 5 {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6439(m, B, C, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 1
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(q) <= uint32(p) {
		goto q
	}
	r = q
r:
	m.StepsLeft = a - 1
	f = Fn6436(m, r, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	if f == 0 {
		i = j
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	goto k
a:
	m.StepsLeft = a
	return 0
q:
	r = p
	goto r
s:
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	base.MemoryCopy(m, f, F, g)
	goto t
m:
	d = h
	goto n
o:
	H = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if H != 4 {
		goto f
	}
	w = 0
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11758(m, I, 9059171, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	x = Fn6307(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = x
	if x == 0 {
		i = w
		goto b
	}
	goto p
e:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = base.B2i32(R != 0)
	goto b
}
func Fn10171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var d, y, z, A, B, C, D, E, F, c, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, e, f, g int32
	if l4 != 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	E = Fn10191(m, y, z, 8797163, l0, 0, l1, B, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	c = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	N = Fn10191(m, G, H, 8797163, l0, c, l1, J, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		f = c
		g = c
		goto e
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn8243(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn8243(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	e = 0
	f = e
	g = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b
	return g
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	o = Fn10191(m, h, i, 8417031, l0, 0, l3, k, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	w = Fn10191(m, q, r, 8417031, l0, 1, l3, t, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
d:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	m.StepsLeft = b
	return d
}
func Fn10180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, f, j, k, l, n, o, p, g, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	m.StepsLeft = a - 1
	c = Fn6310(m, l0, 28)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	e = Fn6307(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto b
	}
f:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f == 0 {
		goto g
	}
	switch l1 & 3 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8556248)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11752(m, 57, 250, 8751170, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11758(m, v, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn8243(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn8243(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11758(m, k, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a
	return c
i:
	m.StepsLeft = a - 1
	n = Fn8264(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	g = Fn8264(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if r == 0 {
		goto c
	}
	m.StepsLeft = a
	return c
h:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	m.StepsLeft = a
	return c
}
func Fn10679(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, f, g, d, l, n, e, o, p, h, q, i, r, s int32
	var t, u, v, w, x, y, z, A int32
	var B, C, D, E, F int64
	m.StepsLeft = b - 1
	c = Fn11755(m, 44, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == 0 {
		goto h
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if o == 0 {
		goto i
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	i = Fn6310(m, h, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	if i != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8691(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn8442(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn8442(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11758(m, y, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = g + 1
	if base.B2i32(0 < g) == 0 {
		goto l
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = n + 1
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = p + 1
	goto c
j:
	m.StepsLeft = b
	return c
k:
	m.StepsLeft = b
	return c
}
func Fn11288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, e, c, d, bc, bd, W, X, s, Y, j, k, Z, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, aa int32
	var ab, t, ac, u, l, ad, ae, af, n, v, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, w, as, o, x, y, z, at, au, A, h int32
	var av, bw, bx, by, B, aw, ax, ay, bz, C, D, E, az, f, F, aA int32
	var G, bA, bB, bC, aB, bD, aC, aD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, aE, aF, H, aG, I, p, aH, aI int32
	var aJ, q, J, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, K int32
	var aW, r, L, N, O, aX, aY, P, i, aZ, bU, bV, bW, Q, a0, a1 int32
	var a2, bX, R, S, T, a3, g, U, a4, V, bY, bZ, b0, a5, b1, a6 int32
	var a7, b2, b3, a8, b4, b5, a9, ba int32
	bb = m.G0
	e = bb - 144
	m.G0 = e
	c = l0 + 20
	d = l0 + 12
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	W = bc
	X = bd
	s = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		Y = l1 + s
		j = *(*int32)(unsafe.Add(a, uint32(Y+4)))
		k = *(*int32)(unsafe.Add(a, uint32(Y)))
		Z = 159
		be = W&Z | 32
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(be)
		bf = X&Z | 64
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bf)
		*(*int32)(unsafe.Add(a, uint32(e)+128)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+136)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+132)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+140)) = j
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bh)
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bj)
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bl)
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bn)
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bp)
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
		br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(br)
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(bt)
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(bv)
		aa = *(*int32)(unsafe.Add(a, uint32(d)))
		ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
		t = 4
		ac = (aa ^ int32(uint32(ab)>>(uint(t)%32))) & 252645135
		u = ac<<(uint(t)%32) ^ ab
		l = 18
		ad = -859045888
		ae = (u<<(uint(l)%32) ^ u) & ad
		af = int32(uint32(ae)>>(uint(l)%32)) | ae ^ u
		n = 1
		v = ac ^ aa
		ag = (v<<(uint(l)%32) ^ v) & ad
		ah = int32(uint32(ag)>>(uint(l)%32)) | ag ^ v
		ai = 1431655765
		aj = (int32(uint32(af)>>(uint(n)%32)) ^ ah) & ai
		ak = aj ^ ah
		al = 8
		am = aj<<(uint(n)%32) ^ af
		an = (int32(uint32(ak)>>(uint(al)%32)) ^ am) & 16711935
		ao = an ^ am
		ap = an<<(uint(al)%32) ^ ak
		aq = (int32(uint32(ao)>>(uint(n)%32)) ^ ap) & ai
		ar = aq ^ ap
		w = aq<<(uint(n)%32) ^ ao
		as = 16
		o = e
		x = int32(uint32(ar)>>(uint(t)%32))&251658240 | w&65280 | w<<(uint(as)%32)&16711680 | int32(uint32(w)>>(uint(as)%32))&255
		y = ar
		z = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			at = 1
			au = at << (uint(z) % 32) & 33027
			if au != 0 {
				A = at
			} else {
				A = 2
			}
			h = int32(uint32(x) >> (uint(A) % 32))
			av = 10905392
			bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>5)&12+av+int32(uint32(h)>>6)&240)+1280))
			bx = *(*int32)(unsafe.Add(a, uint32(h&63<<2)+uint32(_consts[73])))
			by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>13)&252)+uint32(_consts[74])))
			if au != 0 {
				B = 27
			} else {
				B = 26
			}
			aw = int32(int64(h) | int64(x<<(uint(B)%32)))
			ax = 20
			ay = 192
			bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>19)&60+av+int32(uint32(aw)>>(uint(ax)%32))&ay)+1792))
			C = bw | bx | by | bz
			D = 16
			E = 2
			az = 268435455
			f = int32(uint32(y&az) >> (uint(A) % 32))
			F = 4
			aA = 12
			G = 10905392
			bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(F)%32))&aA+G+int32(uint32(f)>>5)&240)+256))
			bB = *(*int32)(unsafe.Add(a, uint32(f&63<<(uint(E)%32))+uint32(_consts[75])))
			bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>11)&60+G+int32(uint32(f)>>(uint(aA)%32))&ay)+512))
			aB = int32(int64(f) | int64(y<<(uint(B)%32)))
			bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>18)&F+G+int32(uint32(f)>>19)&24+int32(uint32(aB)>>(uint(ax)%32))&224)+768))
			aC = bA | bB | bC | bD
			*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_rotl(C<<(uint(D)%32), E) | aC&65535<<(uint(E)%32)
			*(*int32)(unsafe.Add(a, uint32(o+F))) = (C&67043328|int32(uint32(aC)>>(uint(D)%32)))<<6 | int32(uint32(C)>>26)
			aD = z + 1
			if aD != D {
				o = o + 8
				x = aw & az
				y = aB
				z = aD
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn9288(m, e+136, e, 1)
		a = m.M
		b = m.StepsLeft
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bF)
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bH)
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bJ)
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bL)
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bN)
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bP)
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bR)
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[72]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bT)
		aE = *(*int32)(unsafe.Add(a, uint32(c)))
		aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
		H = 4
		aG = (aE ^ int32(uint32(aF)>>(uint(H)%32))) & 252645135
		I = aG<<(uint(H)%32) ^ aF
		p = 18
		aH = -859045888
		aI = (I<<(uint(p)%32) ^ I) & aH
		aJ = int32(uint32(aI)>>(uint(p)%32)) | aI ^ I
		q = 1
		J = aG ^ aE
		aK = (J<<(uint(p)%32) ^ J) & aH
		aL = int32(uint32(aK)>>(uint(p)%32)) | aK ^ J
		aM = 1431655765
		aN = (int32(uint32(aJ)>>(uint(q)%32)) ^ aL) & aM
		aO = aN ^ aL
		aP = 8
		aQ = aN<<(uint(q)%32) ^ aJ
		aR = (int32(uint32(aO)>>(uint(aP)%32)) ^ aQ) & 16711935
		aS = aR ^ aQ
		aT = aR<<(uint(aP)%32) ^ aO
		aU = (int32(uint32(aS)>>(uint(q)%32)) ^ aT) & aM
		aV = aU ^ aT
		K = aU<<(uint(q)%32) ^ aS
		aW = 16
		r = e
		L = int32(uint32(aV)>>(uint(H)%32))&251658240 | K&65280 | K<<(uint(aW)%32)&16711680 | int32(uint32(K)>>(uint(aW)%32))&255
		N = aV
		O = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aX = 1
			aY = aX << (uint(O) % 32) & 33027
			if aY != 0 {
				P = aX
			} else {
				P = 2
			}
			i = int32(uint32(L) >> (uint(P) % 32))
			aZ = 10905392
			bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>5)&12+aZ+int32(uint32(i)>>6)&240)+1280))
			bV = *(*int32)(unsafe.Add(a, uint32(i&63<<2)+uint32(_consts[73])))
			bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>13)&252)+uint32(_consts[74])))
			if aY != 0 {
				Q = 27
			} else {
				Q = 26
			}
			a0 = int32(int64(i) | int64(L<<(uint(Q)%32)))
			a1 = 20
			a2 = 192
			bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>19)&60+aZ+int32(uint32(a0)>>(uint(a1)%32))&a2)+1792))
			R = bU | bV | bW | bX
			S = 16
			T = 2
			a3 = 268435455
			g = int32(uint32(N&a3) >> (uint(P) % 32))
			U = 4
			a4 = 12
			V = 10905392
			bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(U)%32))&a4+V+int32(uint32(g)>>5)&240)+256))
			bZ = *(*int32)(unsafe.Add(a, uint32(g&63<<(uint(T)%32))+uint32(_consts[75])))
			b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>11)&60+V+int32(uint32(g)>>(uint(a4)%32))&a2)+512))
			a5 = int32(int64(g) | int64(N<<(uint(Q)%32)))
			b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>18)&U+V+int32(uint32(g)>>19)&24+int32(uint32(a5)>>(uint(a1)%32))&224)+768))
			a6 = bY | bZ | b0 | b1
			*(*int32)(unsafe.Add(a, uint32(r))) = base.I32_rotl(R<<(uint(S)%32), T) | a6&65535<<(uint(T)%32)
			*(*int32)(unsafe.Add(a, uint32(r+U))) = (R&67043328|int32(uint32(a6)>>(uint(S)%32)))<<6 | int32(uint32(R)>>26)
			a7 = O + 1
			if a7 != S {
				r = r + 8
				L = a0 & a3
				N = a5
				O = a7
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn9288(m, e+128, e, 1)
		a = m.M
		b = m.StepsLeft
		b2 = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j ^ b2
		b3 = *(*int32)(unsafe.Add(a, uint32(e)+128))
		a8 = k ^ b3
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8
		b4 = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j ^ b4
		b5 = *(*int32)(unsafe.Add(a, uint32(e)+136))
		a9 = k ^ b5
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9
		ba = s + 8
		if uint32(ba) < uint32(l2) {
			W = a8
			X = a9
			s = ba
			continue
		}
		break
		break
	}
	m.G0 = e + 144
	m.StepsLeft = b
	return
}
func Fn11395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	a := m.M
	var aN, c, aO, q, K, L, V, r, s, W, X, Y, d, l, N, t int32
	var e, Z, O, aP, aQ, u, v, aa, ab, f, aR, aS, ac, j, ad, n int32
	var ae, w, af, ag, P, ah, x, y, aT, ai, aU, aj, aV, ak, aW, al int32
	var am, an, aX, aY, ao, z, ap, aq, Q, R, ar, A, B, as, at, au int32
	var g, o, S, C, h, av, T, aZ, a0, D, E, aw, ax, i, a1, a2 int32
	var ay, k, az, p, aA, F, aB, aC, U, aD, G, H, a3, aE, a4, aF int32
	var a5, aG, a6, aH, aI, aJ, a7, aK, a8, I, aL, aM, J int32
	var a9, ba, bb, bc int64
	aN = m.G0
	c = aN - 16
	m.G0 = c
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	q = aO & 7
	if l6 != 0 {
		if l2 == 0 {
			J = q
		} else {
			K = l0
			L = l1
			V = l2
			r = q
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if r == 0 {
					a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
					s = c + 8
					W = *(*int32)(unsafe.Add(a, uint32(s)+4))
					X = 16
					Y = *(*int32)(unsafe.Add(a, uint32(s)))
					d = int32(uint32(W) >> (uint(X) % 32))
					l = W
					N = Y
					t = int32(uint32(Y) >> (uint(X) % 32))
					e = l3
					Z = 3
					O = 5
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						aP = *(*int32)(unsafe.Add(a, uint32(e+12)))
						aQ = *(*int32)(unsafe.Add(a, uint32(e)))
						u = -1
						v = 65535
						aa = (aQ + (t&(d^u) + N + d&l)) & v
						ab = 1
						f = aa<<(uint(ab)%32) | int32(uint32(aa)>>15)
						aR = *(*int32)(unsafe.Add(a, uint32(e+8)))
						aS = *(*int32)(unsafe.Add(a, uint32(e+4)))
						ac = (aS + t + l&(f^u) + d&f) & v
						j = ac<<2 | int32(uint32(ac)>>14)
						ad = (aR + l + d&(j^u) + f&j) & v
						n = ad<<3 | int32(uint32(ad)>>13)
						ae = (aP + d + f&(n^u) + n&j) & v
						w = ae<<5 | int32(uint32(ae)>>11)
						af = e + 16
						ag = O - ab
						if ag != 0 {
							d = w
							l = n
							N = f
							t = j
							e = af
							O = ag
							continue
						}
						P = Z - 1
						if P != 0 {
							if P == 2 {
								ah = 6
							} else {
								ah = 5
							}
							x = 63
							y = 2
							aT = *(*int32)(unsafe.Add(a, uint32(l3+w&x<<(uint(y)%32))))
							ai = aT + f
							aU = *(*int32)(unsafe.Add(a, uint32(l3+ai&x<<(uint(y)%32))))
							aj = aU + j
							aV = *(*int32)(unsafe.Add(a, uint32(l3+aj&x<<(uint(y)%32))))
							ak = aV + n
							aW = *(*int32)(unsafe.Add(a, uint32(l3+ak&x<<(uint(y)%32))))
							d = aW + w
							l = ak
							N = ai
							t = aj
							e = af
							Z = P
							O = ah
							continue
						}
						break
						break
					}
					al = 65535
					am = 16
					*(*int32)(unsafe.Add(a, uint32(s)+4)) = n&al | w<<(uint(am)%32)
					*(*int32)(unsafe.Add(a, uint32(s))) = f&al | j<<(uint(am)%32)
					ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(l4))) = ba
				} else {
				}
				an = l4 + r
				aX = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
				aY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
				ao = aX ^ aY
				*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ao)
				*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(ao)
				z = 1
				ap = (r + z) & 7
				aq = V - z
				if aq != 0 {
					K = K + z
					L = L + z
					V = aq
					r = ap
					continue
				}
				break
				break
			}
			J = ap
		}
	} else {
		if l2 == 0 {
			J = q
		} else {
			Q = l0
			R = l1
			ar = l2
			A = q
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if A == 0 {
					bb = *(*int64)(unsafe.Add(a, uint32(l4)))
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = bb
					B = c + 8
					as = *(*int32)(unsafe.Add(a, uint32(B)+4))
					at = 16
					au = *(*int32)(unsafe.Add(a, uint32(B)))
					g = int32(uint32(as) >> (uint(at) % 32))
					o = as
					S = au
					C = int32(uint32(au) >> (uint(at) % 32))
					h = l3
					av = 3
					T = 5
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						aZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
						a0 = *(*int32)(unsafe.Add(a, uint32(h)))
						D = -1
						E = 65535
						aw = (a0 + (C&(g^D) + S + g&o)) & E
						ax = 1
						i = aw<<(uint(ax)%32) | int32(uint32(aw)>>15)
						a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
						a2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
						ay = (a2 + C + o&(i^D) + g&i) & E
						k = ay<<2 | int32(uint32(ay)>>14)
						az = (a1 + o + g&(k^D) + i&k) & E
						p = az<<3 | int32(uint32(az)>>13)
						aA = (aZ + g + i&(p^D) + p&k) & E
						F = aA<<5 | int32(uint32(aA)>>11)
						aB = h + 16
						aC = T - ax
						if aC != 0 {
							g = F
							o = p
							S = i
							C = k
							h = aB
							T = aC
							continue
						}
						U = av - 1
						if U != 0 {
							if U == 2 {
								aD = 6
							} else {
								aD = 5
							}
							G = 63
							H = 2
							a3 = *(*int32)(unsafe.Add(a, uint32(l3+F&G<<(uint(H)%32))))
							aE = a3 + i
							a4 = *(*int32)(unsafe.Add(a, uint32(l3+aE&G<<(uint(H)%32))))
							aF = a4 + k
							a5 = *(*int32)(unsafe.Add(a, uint32(l3+aF&G<<(uint(H)%32))))
							aG = a5 + p
							a6 = *(*int32)(unsafe.Add(a, uint32(l3+aG&G<<(uint(H)%32))))
							g = a6 + F
							o = aG
							S = aE
							C = aF
							h = aB
							av = U
							T = aD
							continue
						}
						break
						break
					}
					aH = 65535
					aI = 16
					*(*int32)(unsafe.Add(a, uint32(B)+4)) = p&aH | F<<(uint(aI)%32)
					*(*int32)(unsafe.Add(a, uint32(B))) = i&aH | k<<(uint(aI)%32)
					bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(l4))) = bc
				} else {
				}
				aJ = l4 + A
				a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
				*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aK)
				a8 = aK ^ a7
				*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(a8)
				I = 1
				aL = (A + I) & 7
				aM = ar - I
				if aM != 0 {
					Q = Q + I
					R = R + I
					ar = aM
					A = aL
					continue
				}
				break
				break
			}
			J = aL
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = J
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn11519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, f, g, s, t, d, u, v, w, h, x, y, z, A, B int32
	var i, C, D, E, j, F, k, G, H, I, l, J, n, K, L, N int32
	var o, O, p, P, Q, R, q, c int32
	if l0 == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	f = 1
	m.StepsLeft = a - 1
	g = Fn11520(m, l0, f, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g <= 0 {
		goto f
	}
	if g != 1 {
		c = f
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	d = Fn11564(m, t, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+16))
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if base.B2i32(z == 1) == 0 {
		c = 0
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d)+36)))
	if A&2 != 0 {
		c = 1
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	i = Fn11564(m, B, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	j = 1
i:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	k = Fn11564(m, F, 10)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k != 0 {
		goto j
	}
	l = 1
k:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	n = Fn11564(m, J, 11)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n != 0 {
		goto l
	}
	o = 1
m:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	p = Fn11564(m, O, 15)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p != 0 {
		goto n
	}
	q = 1
o:
	c = base.B2i32(j+l+o+q == 4)
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
d:
	e = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if r&e == 0 {
		c = e
		goto b
	}
	goto e
a:
	m.StepsLeft = a
	return 0
f:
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
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8679459)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786691, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	D = Fn6398(m, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
	goto i
j:
	m.StepsLeft = a - 1
	H = Fn6398(m, k)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = H
	goto k
l:
	m.StepsLeft = a - 1
	L = Fn6398(m, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = L
	goto m
n:
	m.StepsLeft = a - 1
	Q = Fn6398(m, p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = Q
	goto o
}
func Fn11641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, q, e, f, j, r, s, t, u, v, w, x, g, k int32
	var l, h, n, o, i, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L int32
	p = m.G0
	c = p - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if q&8192 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	F = Fn8586(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = F
	H = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	Fn8948(m, l2, l1, l3, d, l0+32, H, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8587(m, l0, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
c:
	if 268435456 <= uint32(l3) {
		goto d
	}
	n = l1
	o = l2
	i = l3
e:
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn8586(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = y
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	Fn8948(m, o, n, i<<3, d, l0+32, A, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn8587(m, l0, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	e = l1
	f = l2
	j = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn8586(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	Fn8948(m, f, e, -2147483648, d, l0+32, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8587(m, l0, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 268435456
	k = f + g
	l = e + g
	h = j - g
	if 268435455 < uint32(h) {
		e = l
		f = k
		j = h
		goto f
	}
	n = l
	o = k
	i = h
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn11680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, q, e, f, j, r, s, t, u, v, w, x, g, k int32
	var l, h, n, o, i, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L int32
	p = m.G0
	c = p - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if q&8192 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	F = Fn8586(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = F
	H = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(b, uint32(d)+280))
	m.StepsLeft = a - 1
	Fn8948(m, l2, l1, l3, d, l0+32, H, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8587(m, l0, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
c:
	if 268435456 <= uint32(l3) {
		goto d
	}
	n = l1
	o = l2
	i = l3
e:
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn8586(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = y
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(b, uint32(d)+280))
	m.StepsLeft = a - 1
	Fn8948(m, o, n, i<<3, d, l0+32, A, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn8587(m, l0, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	e = l1
	f = l2
	j = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn8586(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(b, uint32(d)+280))
	m.StepsLeft = a - 1
	Fn8948(m, f, e, -2147483648, d, l0+32, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8587(m, l0, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 268435456
	k = f + g
	l = e + g
	h = j - g
	if 268435455 < uint32(h) {
		e = l
		f = k
		j = h
		goto f
	}
	n = l
	o = k
	i = h
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn11831(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, c, d, s, t, g, u, v, w, e, h, x, i, y, z int32
	var o, A, j, B, C, k, D, E, p, F, l, G, H, q, I, J int32
	var K, L, n int32
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn6265(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		n = f
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if t == 7 {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn11826(m, l0, c+15, 5, 0, 8468323)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if E == 0 {
		goto f
	}
	l = k
g:
	m.StepsLeft = a - 1
	G = Fn6273(m, d, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		goto b
	}
	q = l
h:
	m.StepsLeft = a - 1
	Fn7818(m, q)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11830(m, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = f
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
b:
	n = d
	goto c
d:
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(g)+8))
	v = *(*int32)(unsafe.Add(b, uint32(g)+16))
	w = *(*int32)(unsafe.Add(b, uint32(g)+20))
	e = v
	h = w
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if x != 0 {
		goto j
	}
k:
	e = e + (u<<1&8 ^ 24)
	h = h - 1
	goto i
j:
	m.StepsLeft = a - 1
	i = Fn11826(m, e, c+15, 5, 1, 8468323)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if z == 0 {
		goto l
	}
	j = i
m:
	m.StepsLeft = a - 1
	B = Fn6273(m, d, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		q = j
		goto h
	}
	goto k
l:
	m.StepsLeft = a - 1
	o = Fn7819(m, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	j = o
	goto m
f:
	m.StepsLeft = a - 1
	p = Fn7819(m, k)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	l = p
	goto g
}
func Fn12073(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, o, p, e, q, r, s, t, d int32
	var u, v, w, x, y, z, A, B, f, C int32
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	m.StepsLeft = b - 1
	j = Fn728(m, h, 8848780, c)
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
	if l < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(p-8)))
	m.StepsLeft = b - 1
	q = Fn8252(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 28 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	d = Fn8239(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn8232(m, d, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn8261(m, d, s, t)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < x {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
g:
	m.StepsLeft = b - 1
	Fn8243(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8639122, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	m.StepsLeft = b - 1
	A = Fn11837(m, e, d, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
}
func Fn12148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, d, c, D, h, i, j, q, r, s, k, t, E, F, G, H int32
	var e, f, I, u, J, K, g, v, L, N, O, w, x, l, n, o int32
	var y, z, A, p, B, P int32
	C = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	d = C
	c = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(D) <= uint32(c) {
		goto b
	}
	h = l0
	i = d + 2
	j = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != r {
		goto h
	}
	k = 1
	h = h + k
	i = i + k
	j = j - k
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	e = 1
	f = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l5)+136))
	u = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = J | K<<8
	if 32 <= uint32(g) {
		goto k
	}
	v = u << (uint(g) % 32)
l:
	*(*int32)(unsafe.Add(a, uint32(l5)+136)) = I | v
	L = *(*int32)(unsafe.Add(a, uint32(l5)+132))
	if uint32(L) < uint32(g) {
		goto m
	}
n:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(N) <= uint32(e+c) {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	w = f + O
	x = w + 2
	l = l0
	n = x
	o = l1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto p
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != z {
		goto q
	}
	p = 1
	l = l + p
	n = n + p
	o = o - p
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 153
	H = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = l0 - H
	m.StepsLeft = b
	return 0
r:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(c) < uint32(G) {
		goto i
	}
	goto b
c:
	if t == 0 {
		goto s
	}
t:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	d = d + F
	c = c + 1
	goto e
u:
	t = s
	goto c
g:
	t = 0
	goto c
h:
	if uint32(r) < uint32(q) {
		goto v
	}
	s = -1
w:
	goto u
v:
	s = 1
	goto w
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d+2))))
	if E == 0 {
		goto r
	}
	goto t
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	m.StepsLeft = b
	return 1
k:
	v = u
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l5)+132)) = g
	goto n
a:
	goto x
d:
	if B != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if P == 0 {
		e = e + 1
		f = w
		goto j
	}
	goto a
y:
	B = A
	goto d
p:
	B = 0
	goto d
q:
	if uint32(z) < uint32(y) {
		goto z
	}
	A = -1
A:
	goto y
z:
	A = 1
	goto A
}
func Fn12167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, o, c, g, h, p, i, d, j, k, q, e int32
	if l1 == 0 {
		goto d
	}
	switch l0 {
	case 0, 9, 14:
		goto e
	case 1, 8, 13:
		goto f
	default:
		e = -34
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
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	case 15:
		goto o
	}
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	goto a
m:
	d = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l1 + d
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[78]))))
	if k != 0 {
		goto q
	}
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(q)
	e = d + 1
	goto b
c:
	m.StepsLeft = a
	return i + 1
l:
	o = *(*int32)(unsafe.Add(b, _consts[77]))
	c = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l1 + c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(o+c))))
	if h != 0 {
		goto s
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(p)
	i = c
	goto c
t:
	l = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	n = Fn23713(m, l)
	b = m.M
	a = m.StepsLeft
	i = n
	goto c
d:
	f = -34
	if 15 < uint32(l0) {
		e = f
		goto b
	}
	if int32(1)<<(uint(l0)%32)&62459 != 0 {
		m.StepsLeft = a
		return 4
	}
	if l0 == 10 {
		goto t
	}
	if l0 != 11 {
		e = f
		goto b
	}
	m.StepsLeft = a
	return 17
o:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1088
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto a
j:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 250
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 2
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10000000
	goto a
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 2
	goto a
n:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 20000000
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10000000
	goto a
s:
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(h)
	c = c + 1
	goto r
q:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(k)
	d = d + 1
	goto p
}
func Fn12306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, g, j, u, v, k, l, w, x, y, z, f, n, o, h, p int32
	var c, A, B, C, D, i, E, F, G, q, r, H, I, s, J, K int32
	var L, N, O, d, P, Q, R, S, T, U, e int32
	_, _, _, _, _ = w, H, J, L, T
	t = m.G0
	g = t - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	u = Fn12264(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn12266(m, j, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		e = -1
		goto b
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n&9 != 1 {
		goto i
	}
	o = f
j:
	if o != 0 {
		e = f
		goto b
	}
	h = g + 12
	p = -1
	c = *(*int32)(unsafe.Add(a, _consts[79]))
	if c == 0 {
		i = p
		goto f
	}
	switch int32(1) {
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
	default:
		i = p
	}
f:
	if i != 0 {
		e = f
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if E&16 != 0 {
		e = f
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	if G == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[82]))
	if q != 15 {
		goto p
	}
	s = 1
	m.StepsLeft = b - 1
	J = Fn1380(m, 8668935, 25, s, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	L = Fn1380(m, 8649702, 21, 1, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	d = *(*int32)(unsafe.Add(a, _consts[79]))
	if d == O {
		goto g
	}
	switch int32(3) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
	}
g:
	e = f
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
h:
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(l == 11)|base.B2i32(l&1 == 0) != 0 {
		e = k
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn1380(m, 8649702, 21, 1, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = k
	goto b
i:
	o = n & 2
	goto j
c:
	i = 0
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D | 8192
	goto c
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C & -81
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 32
	goto c
e:
	m.StepsLeft = b - 1
	T = Fn12228(m, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = -1
	goto b
p:
	if q != 31 {
		goto e
	}
	r = 1
	m.StepsLeft = b - 1
	H = Fn1380(m, 8557944, 22, r, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto q
d:
	goto g
v:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S | 8192
	goto d
u:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R & -81
	goto d
t:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, 0)) = Q
	goto d
s:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, 0)) = P
	goto d
r:
	*(*int32)(unsafe.Add(a, 0)) = d + 32
	goto d
}
func Fn12327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, P, Q, R, v, w, S, o, e, x, T, y, p, q, U int32
	var z, A, c, V, B, W, C, r, X, D, f, g, E, h, i, F int32
	var Y, Z, aa, ab, ac, G, H, j, k, I, l, J, K, ad, ae, af int32
	var ag, L, N, s, n, ah, O, t, ai int32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(u) < uint32(l1) {
		d = u
	} else {
		d = l1
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if P != 0 {
		Q = *(*int32)(unsafe.Add(b, _consts[83]))
		if Q == l0 {
			p = 1
		} else {
			R = *(*int32)(unsafe.Add(b, uint32(l0)))
			v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			if uint32(d) < uint32(v) {
				w = d
			} else {
				w = v
			}
			S = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = S
			e = R + w
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				x = base.B2i32(e == 0)
				if e == 0 {
					p = x
					break
				}
				T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
				if T != 0 {
					p = x
					break
				}
				y = 1
				o = o + y
				e = e - y
				continue
				break
			}
		}
		q = p ^ 1
	} else {
		q = 0
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 != 0 {
		z = l1 + 1
	} else {
		z = 0
	}
	A = U + (z + q)
	m.StepsLeft = a - 1
	c = Fn5030(m, A&-8+24)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	B = c + 16
	if q != 0 {
		W = 45
		*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(W)
		C = c + 17
	} else {
		C = B
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = r + X
	f = C
	g = r
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		E = g + 4
		if uint32(D) < uint32(E) {
			break
		}
		aa = *(*int32)(unsafe.Add(b, uint32(g)))
		*(*int32)(unsafe.Add(b, uint32(f))) = aa ^ 808464432
		f = f + 4
		g = E
		continue
		break
	}
	h = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		i = f + h
		F = g + h
		if uint32(F) < uint32(D) {
			Y = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
			Z = Y ^ 48
			*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(Z)
			h = h + 1
			continue
		}
		break
		break
	}
	if l1 == 0 {
		t = i
	} else {
		ab = *(*int32)(unsafe.Add(b, uint32(l0)))
		ac = 46
		*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(ac)
		G = r + ab
		H = G + d
		j = i + 1
		k = G
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			I = k + 4
			if uint32(H) < uint32(I) {
				break
			}
			af = *(*int32)(unsafe.Add(b, uint32(k)))
			*(*int32)(unsafe.Add(b, uint32(j))) = af ^ 808464432
			j = j + 4
			k = I
			continue
			break
		}
		l = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			J = j + l
			K = k + l
			if uint32(K) < uint32(H) {
				ad = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
				ae = ad ^ 48
				*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(ae)
				l = l + 1
				continue
			}
			break
			break
		}
		ag = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		L = l1 - ag
		if uint32(L) <= uint32(l1) {
			N = L
		} else {
			N = 0
		}
		s = N
		n = J
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if s == 0 {
				t = n
				break
			}
			ah = 48
			*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(ah)
			O = 1
			s = s - O
			n = n + O
			continue
			break
		}
	}
	ai = 0
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(ai)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t - B
	m.StepsLeft = a
	return c
}
func Fn12385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, x, y, z, h, A, B, o, c, d, p, e, q, C, D, E int32
	var r, s, f, i, F, j, G, H, g, k, t, u, I, l, J, n int32
	var v int32
	if l2 != 0 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
	if l4 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, _consts[83]))
	J = *(*int32)(unsafe.Add(b, uint32(l)+12))
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = J + 1
	n = l
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	v = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return v
c:
	w = *(*int32)(unsafe.Add(b, uint32(l2-8)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	x = *(*int32)(unsafe.Add(b, uint32(l2-12)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	y = Fn12368(m, l0, l3, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = a
		return y
	}
b:
	m.StepsLeft = a
	return 0
e:
	if l4 == -2147483648 {
		goto f
	}
	r = l4 >> 31
	s = l4 ^ r - r
	f = 0
	i = s
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	j = Fn12311(m, f, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(j)+8))
	g = f
	k = s
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = int32(uint32(l4) >> 31)
	n = j
	goto a
f:
	m.StepsLeft = a - 1
	h = Fn12311(m, 10, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+8))
	o = 8916964
	c = B
	d = 8916954
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = d + 4
	if uint32(o) < uint32(p) {
		goto l
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c))) = E ^ 808464432
	c = c + 4
	d = p
	goto k
m:
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = 1
	n = h
	goto a
l:
	e = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = d + e
	if !(uint32(q) < uint32(o)) {
		goto m
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	D = C ^ 48
	*(*uint8)(unsafe.Add(b, uint32(c+e))) = uint8(D)
	e = e + 1
	goto n
h:
	F = base.I32_div_u_s(i, int32(10))
	f = f + 1
	i = F
	goto g
j:
	t = 10
	u = base.I32_div_u_s(k, t)
	I = k - u*t
	*(*uint8)(unsafe.Add(b, uint32(g+(H-1)))) = uint8(I)
	g = g - 1
	k = u
	goto i
}
func Fn12692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, i, j, k, l, g, n, o, p, h, q, r, e, s int32
	var t, u int32
	c = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == l2 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f = 2
	if base.B2i32(uint32(d-9) < uint32(f))|base.B2i32(uint32(d-12) < uint32(f)) != 0 {
		goto c
	}
	switch d - 32 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto g
	default:
	}
	if d == 39 {
		goto h
	}
	if d != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8144
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12640(m, i, c, 21)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if k&16 == 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if n&1 != 0 {
		goto k
	}
	h = g
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto m
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
e:
	m.StepsLeft = b
	return c + 1
b:
	m.StepsLeft = b
	return l2
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8185
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8184
	goto e
c:
	c = c + 1
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8183
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn12756(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = p
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
}
func Fn12822(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, z, o, e, p, f, c, g, A, B, q, r, i, j, k int32
	var s, t, u, l, v, C, D, E, w, x, F, G, H, y, I, J int32
	var K, d int32
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(n)+100))
	o = *(*int32)(unsafe.Add(a, uint32(n)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 37 {
		goto d
	}
	p = h
e:
	if 36 < uint32(e) {
		goto f
	}
	f = e*40 + 11103920
g:
	c = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 264 {
		d = h
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if g != A {
		goto c
	}
	if 17 <= uint32(g) {
		goto i
	}
	q = f
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	i = q
	j = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(k == s)|base.B2i32(k != t) == s {
		goto l
	}
	if base.B2i32(k == t) == 0 {
		goto c
	}
	if c != 216 {
		goto m
	}
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	d = 0
a:
	m.StepsLeft = b
	return d
d:
	p = e
	goto e
f:
	f = p
	goto g
c:
	c = c + 24
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	q = B
	goto j
l:
	u = 1
	i = i + u
	j = j + u
	goto k
m:
	l = 1
	m.StepsLeft = b - 1
	v = Fn12572(m, o, r, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if v == 0 {
		d = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	m.StepsLeft = b - 1
	x = Fn12575(m, o, E, g+(w^-1))
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if x == 0 {
		d = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	m.StepsLeft = b - 1
	y = Fn12570(m, z, H, w)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if y == 0 {
		d = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn12892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, l, i, f, n, o, p, q, r, j, s, t, u, v int32
	var w, x, y, z, g, A, B, e, C, D, k, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8275
		k = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
		E = *(*int32)(unsafe.Add(a, uint32(d)+20))
		m.StepsLeft = b
		return E
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if f == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	e = Fn2396(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8275
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8275
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(i)+48))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	j = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, n, p, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if t&4 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u|j != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.StepsLeft = b - 1
	x = Fn12894(m, l0, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return x
	}
a:
	m.StepsLeft = b
	return 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		m.StepsLeft = b
		return A
	}
	m.StepsLeft = b
	return 0
}
func Fn12931(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var i, g, c, b, j, k, l, n, u, v, o, h, p, w, e, q int32
	var f, x, r, y, s, z, t int32
	i = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(g == i)|base.B2i32(l1 == g) == i {
		c = *(*int32)(unsafe.Add(a, uint32(g)+24))
		b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		j = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		k = 511
		l = 261632
		n = 133955584
		u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if u == j {
			h = c&k + b&k | (c&l + b&l | (c&n + b&n | b&-134217728))
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if v == 1 {
				h = b | c
			} else {
				if uint32(b) < uint32(c) {
					o = c
				} else {
					o = b
				}
				h = o
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(w)+28)) = p
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	e = l1
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		q = *(*int32)(unsafe.Add(a, uint32(e)+16))
		if q != 0 {
			e = q
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	if f != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(f)+24))
		r = x * 36
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		if y == 7 {
			s = r + 11272992
		} else {
			s = r + 11273696
		}
		z = *(*int32)(unsafe.Add(a, uint32(s)+16))
		t = z
	} else {
		t = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	m.StepsLeft = d
	return
}
func Fn12932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, Y, e, b, Z, aa, ab, ac, ad, w, x, o, h, f, y, z int32
	var A, B, ae, af, C, p, D, ag, j, E, k, ah, F, ai, G, aj int32
	var H, ak, d, al, am, an, q, I, ao, r, ap, aq, ar, s, as, at int32
	var au, J, K, av, aw, L, ax, ay, az, N, t, i, g, O, P, Q int32
	var R, aA, aB, S, u, T, aC, l, U, n, aD, V, aE, W, aF, X int32
	_, _ = ac, am
	v = 0
	Y = m.G0
	e = Y - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(Z)+51)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = v
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aa == 27 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if az == 14 {
		goto h
	}
i:
	N = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(t == N)|base.B2i32(l2 == t) == N {
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	l = l2
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if U != 0 {
		l = U
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if n != 0 {
		goto o
	}
	X = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
q:
	m.G0 = e + 32
	m.StepsLeft = c
	return 0
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 11273732
	m.StepsLeft = c - 1
	ac = Fn12900(m, ab, 8576412, e+16)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto f
	}
a:
	m.StepsLeft = c
	return 0
g:
	x = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(o == x)|base.B2i32(l2 == o) == x {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	j = l2
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if E != 0 {
		j = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k != 0 {
		goto w
	}
	H = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = 11273732
	m.StepsLeft = c - 1
	am = Fn12900(m, al, 8988129, e)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+44))
	I = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if I != 0 {
		goto y
	}
z:
	if q != 0 {
		goto A
	}
B:
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == ap {
		goto C
	}
	s = r
D:
	as = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if d == as {
		goto E
	}
F:
	m.StepsLeft = c - 1
	Fn12948(m, d)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = J - 52
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(K) <= uint32(av) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aw) <= uint32(K) {
		goto b
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(J-L))) = uint8(L)
b:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ax)
	goto q
r:
	h = *(*int32)(unsafe.Add(a, uint32(o)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = 511
	A = 261632
	B = 133955584
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == y {
		p = h&z + f&z | (h&A + f&A | (h&B + f&B | f&-134217728))
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 1 {
		p = f | h
		goto c
	}
	if uint32(f) < uint32(h) {
		goto G
	}
	C = f
H:
	p = C
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = p
	goto s
G:
	C = h
	goto H
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = D
	goto u
w:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+24))
	F = ah * 36
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai == 7 {
		goto I
	}
	G = F + 11273696
J:
	aj = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = aj
	goto x
I:
	G = F + 11272992
	goto J
y:
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = q
	goto z
A:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = ao
	goto B
C:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+48))
	s = ar
	goto D
E:
	at = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = at
	goto F
h:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	goto i
j:
	i = *(*int32)(unsafe.Add(a, uint32(t)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = 511
	Q = 261632
	R = 133955584
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == O {
		u = i&P + g&P | (i&Q + g&Q | (i&R + g&R | g&-134217728))
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB == 1 {
		u = g | i
		goto d
	}
	if uint32(g) < uint32(i) {
		goto K
	}
	S = g
L:
	u = S
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	goto k
K:
	S = i
	goto L
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = T
	goto m
o:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	V = aD * 36
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if aE == 7 {
		goto M
	}
	W = V + 11273696
N:
	aF = *(*int32)(unsafe.Add(a, uint32(W)+16))
	X = aF
	goto p
M:
	W = V + 11272992
	goto N
}
func Fn12970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, c, n, f, o, p, q, g, r, s, t, h, u, d int32
	var i, v, w, j, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(e) < uint32(k) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = l + e
	c = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch c - 21 {
	case 0:
		d = 22
		goto b
	case 1, 5:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 6:
		f = 8329
		goto c
	default:
	}
	if c != 2 {
		goto a
	}
f:
	d = 24
b:
	m.StepsLeft = b - 1
	i = Fn13018(m, l0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	if i != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = w + 1
a:
	m.StepsLeft = b
	return l1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = x - 1
	m.StepsLeft = b
	return l1
h:
	d = 26
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = t - 4
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != c {
		goto a
	}
	j = h
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = q - 4
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 24 {
		goto a
	}
	j = g
	goto d
c:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p
	m.StepsLeft = b
	return l0 + 48
g:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if n != 0 {
		goto k
	}
	f = 8332
	goto c
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = i
	m.StepsLeft = b
	return 0
}
func Fn13028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, h, r, s, d, t, i, u, f, k, e, v, j, w, l int32
	var g, n, x, o, y, z, A, p, B int32
	q = m.G0
	c = q - 192
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn13029(m, c+24, c, l2, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
	p = 1
f:
	m.StepsLeft = a - 1
	Fn13031(m, c+24, c, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = c + 192
		m.StepsLeft = a
		return p
	}
a:
	m.StepsLeft = a
	return 0
e:
	s = m.G0
	d = s - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	i = Fn12867(m, c, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = f
	*(*uint8)(unsafe.Add(b, uint32(d)+44)) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l3
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if k == f {
		goto b
	}
	e = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if v == 1 {
		goto g
	}
h:
	g = e
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == l0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if n != 0 {
		e = n
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+20))
	g = x
	goto i
d:
	m.StepsLeft = a - 1
	Fn12866(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = d + 48
	m.StepsLeft = a - 1
	z = Fn13030(m, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto f
b:
	o = 0
	goto d
g:
	m.StepsLeft = a - 1
	j = Fn12868(m, c, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if l != 0 {
		e = l
		goto c
	}
	goto h
j:
	if j != 19 {
		o = j
		goto d
	}
	goto b
	goto b
}
func Fn13045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, g, y, aa, z, l, A, e, n, ab, B, ac, c, C, D, E int32
	var F, G, o, h, p, q, H, I, r, J, K, L, N, O, P, ad int32
	var Q, R, i, s, t, u, S, ae, T, f, v, af, U, ag, ah, ai int32
	var aj, ak, al, V, w, x, W, am, X, j, Y, k, an, ao, ap, aq int32
	var ar, d int32
	Z = m.G0
	g = Z - 16
	m.G0 = g
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if y != 0 {
		goto i
	}
j:
	z = g + 12
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(z == l) != 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if A == 58 {
		goto d
	}
	e = l
	n = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto f
	}
	if n != 58 {
		goto l
	}
	B = l2 + e + 1
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ac == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(z))) = e
	c = B
m:
	if c != 0 {
		goto n
	}
	V = 8488963
	if l2 == V {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	w = l2
	x = V
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if W != am {
		goto r
	}
	X = 1
	if W != 0 {
		w = w + X
		x = x + X
		goto q
	}
	j = 1
e:
	if j == 0 {
		goto g
	}
	Y = l1 + 48
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(Y)))
	if k == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if an != 0 {
		Y = k
		goto s
	}
	d = k
b:
	m.G0 = g + 16
	m.StepsLeft = a
	return d
h:
	d = 0
	goto b
t:
	m.StepsLeft = a - 1
	aq = Fn13563(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
	goto b
i:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(y)+24)))
	if aa == 2 {
		goto t
	}
	goto j
g:
	m.StepsLeft = a - 1
	ao = Fn5517(m, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
	goto b
d:
	c = 0
	goto m
f:
	goto d
l:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(e+(l2+1)))))
	e = e + 1
	n = ab
	goto k
n:
	C = 8912512
	D = *(*int32)(unsafe.Add(b, uint32(g)+12))
	E = D + 1
	if E == 0 {
		goto u
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if F == 0 {
		goto v
	}
	G = 1
	o = l2 + G
	h = C
	p = E - G
	q = F
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 0
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(p == H)|(base.B2i32(q != I)|base.B2i32(I == H)) != 0 {
		L = h
		N = q
		goto x
	}
	r = 1
	J = h + r
	K = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if K != 0 {
		o = o + r
		h = J
		p = p - r
		q = K
		goto w
	}
	L = J
	N = 0
x:
	O = L
	P = N
y:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	Q = P - ad
z:
	if Q == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	v = Fn5073(m, l2, D)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	U = Fn5513(m, l1, v)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if v != 0 {
		goto B
	}
C:
	if U == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(b, uint32(U)+8))
	m.StepsLeft = a - 1
	ak = Fn5517(m, l1, c, aj)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto b
u:
	Q = 0
	goto z
v:
	O = C
	P = 0
	goto y
A:
	R = l1 + 48
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(R)))
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if s == c {
		goto E
	}
	if s == 0 {
		goto F
	}
	if c == 0 {
		goto G
	}
	t = s
	u = c
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if S != ae {
		goto I
	}
	T = 1
	if S != 0 {
		t = t + T
		u = u + T
		goto H
	}
	f = 1
c:
	if f == 0 {
		R = i
		goto D
	}
	d = i
	goto b
E:
	f = 1
	goto c
F:
	f = 0
	goto c
G:
	f = 0
	goto c
I:
	f = 0
	goto c
a:
	m.StepsLeft = a
	return 0
B:
	ah = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[ah].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
o:
	j = 1
	goto e
p:
	j = 0
	goto e
r:
	j = 0
	goto e
}
func Fn13505(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, n, P, g, e, Q, u, v, o, p, w, x, R, S, y, h int32
	var z, i, A, j, f, T, B, C, q, r, D, E, U, V, F, k int32
	var G, l, H, I, J, d, s, t, W, X, Y, Z, aa, c, K, ab int32
	var L, ac, ad, ae, af, ag, N, ah int32
	O = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = Fn13527(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[90]))
	if g == e {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if Q&1 != 0 {
		goto g
	}
	y = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(h == e)
	if h == e {
		i = z
		goto d
	}
	if h != 0 {
		y = h
		goto h
	}
	i = z
d:
	A = i
i:
	if A != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, _consts[91]))
	if j == f {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if T&1 != 0 {
		goto j
	}
	F = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(F)+8))
	G = base.B2i32(k == f)
	if k == f {
		l = G
		goto e
	}
	if k != 0 {
		F = k
		goto k
	}
	l = G
e:
	H = l
l:
	if H == 0 {
		goto a
	}
c:
	I = l0 - 16
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(J)))
	if d == 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	if t == s {
		c = s
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(t)+24)))
	if W != 2 {
		c = s
		goto f
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch X - 9 {
	case 0, 4:
		goto m
	default:
	}
	aa = *(*int32)(unsafe.Add(b, uint32(t)+12))
	c = aa
f:
	if c != 0 {
		goto n
	}
	K = 0
o:
	ab = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	L = Fn13528(m, K, d, ab, 1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if L != 0 {
		goto p
	}
	if c == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch af - 9 {
	case 0, 4:
		goto q
	default:
	}
a:
	N = n + 16
	m.StepsLeft = a - 1
	Fn4415(m, N, l0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		m.StepsLeft = a
		return N
	}
b:
	m.StepsLeft = a
	return 0
g:
	u = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if u == 0 {
		goto r
	}
	v = u + 1
	o = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = v - 1
	w = 0
	x = base.B2i32(p != w)
	if p == w {
		i = x
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+288))
	S = *(*int32)(unsafe.Add(b, uint32(R+o)))
	if S != e {
		v = p
		o = o + 4
		goto s
	}
	i = x
	goto d
r:
	A = 0
	goto i
j:
	B = *(*int32)(unsafe.Add(b, uint32(j)+272))
	if B == 0 {
		goto t
	}
	C = B + 1
	q = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = C - 1
	D = 0
	E = base.B2i32(r != D)
	if r == D {
		l = E
		goto e
	}
	U = *(*int32)(unsafe.Add(b, uint32(j)+288))
	V = *(*int32)(unsafe.Add(b, uint32(U+q)))
	if V != f {
		C = r
		q = q + 4
		goto u
	}
	l = E
	goto e
t:
	H = 0
	goto l
m:
	m.StepsLeft = a - 1
	Y = Fn12448(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = Y
	goto f
n:
	K = c + 8
	goto o
p:
	m.StepsLeft = a - 1
	Fn13529(m, I, d, n, L)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(n)+4))
	*(*int32)(unsafe.Add(b, uint32(ae)+12)) = c
	goto a
q:
	m.StepsLeft = a - 1
	Fn12451(m, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn13525(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, o int32
	d = m.G0
	a = d - 128
	m.G0 = a
	m.StepsLeft = c - 1
	Fn1414(m)
	b = m.M
	c = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = 8772995
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 8857881
	m.StepsLeft = c - 1
	Fn1417(m, 2, a+112)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = 8913827
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 8590075
	m.StepsLeft = c - 1
	Fn1417(m, 2, a+96)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = 8935004
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 8589903
	m.StepsLeft = c - 1
	Fn1417(m, 2, a+80)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8772995
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8430240
	m.StepsLeft = c - 1
	Fn1417(m, 2, a - -64)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = 8772995
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 8429971
	m.StepsLeft = c - 1
	Fn1417(m, 2, a+48)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 8772995
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8429938
	m.StepsLeft = c - 1
	Fn1417(m, 2, a+32)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8772995
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8430146
	m.StepsLeft = c - 1
	Fn1417(m, 2, a+16)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8772995
	*(*int32)(unsafe.Add(b, uint32(a))) = 8430253
	m.StepsLeft = c - 1
	Fn1417(m, 2, a)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1416(m)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 128
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn13840(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, u, d, j, k, v, w, x, l, y, z, g, n, A, o int32
	var B, h, C, p, e, q, r, D, E, i, s, F, t, G, H, I int32
	var J, K int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto d
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	Fn13624(m, c, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn13624(m, c, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	m.StepsLeft = b
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != 0 {
		goto f
	}
	o = f
g:
	m.StepsLeft = b - 1
	Fn13624(m, c, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto c
f:
	d = 12
	j = f
	k = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+j-4)))
	m.StepsLeft = b - 1
	Fn13624(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = x + d
	*(*int32)(unsafe.Add(a, uint32(l-4))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn13624(m, c, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(g+d))) = 0
	n = k + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(n) < uint32(A) {
		d = d + 20
		j = g
		k = n
		goto h
	}
	o = g
	goto g
a:
	m.StepsLeft = b
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != 0 {
		goto i
	}
	t = h
j:
	m.StepsLeft = b - 1
	Fn13624(m, c, t)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto e
i:
	p = 0
	e = p
	q = h
	r = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+q)))
	m.StepsLeft = b - 1
	Fn13624(m, c, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(i+e))) = 0
	s = r + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(s) < uint32(F) {
		e = e + 4
		q = i
		r = s
		goto k
	}
	t = i
	goto j
}
func Fn14090(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, r, c, i, s, j, t, k, g, l, n, d, u, e, v int32
	var o, w, p, x, q, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 4096
	h = l0 + 4168
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = h
	f = l0 + 72
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	o = Fn2144(m, l0+12, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if o != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = z
	m.StepsLeft = b
	return 85
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == g {
		goto a
	}
	l = 4096
	n = k - g
	if uint32(l) <= uint32(n) {
		goto i
	}
	d = n
j:
	if d == 0 {
		e = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, u+g, d)
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + e
	goto f
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, s, f, 4096)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j != 0 {
		e = j
		goto c
	}
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	d = l
	goto j
g:
	if o != 1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = p
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if p == x {
		goto k
	}
	q = 0
l:
	m.StepsLeft = b
	return q
k:
	q = 85
	goto l
}
func Fn14152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, N, c, o, r, j, O, k, B, P, s, t, u, d, h, C int32
	var D, E, F, G, H, v, w, e, I, x, l, Q, n, J, R, y int32
	var z, A, i, S, K, T, U, p, L, f, g int32
	q = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(o) <= uint32(r) {
		u = r
		goto d
	}
	j = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch O {
	case 0, 9, 10, 12, 13, 32:
		s = j
		goto b
	default:
		u = j
	case 37:
		goto g
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if uint32(d) <= uint32(h) {
		f = h
		g = q
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 91 {
		goto h
	}
	if C != 123 {
		F = h
		G = q
		H = 1
		goto i
	}
	D = 125
j:
	E = h + 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = E
	F = E
	G = D
	H = 0
i:
	v = F
	w = l2
	e = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(v) {
		f = v
		g = e
		goto a
	}
	I = c + 12
	x = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(d) <= uint32(x) {
		A = x
		goto e
	}
	l = x
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	switch Q {
	case 0, 9, 10, 12, 13, 32:
		y = l
		goto c
	default:
		A = l
	case 37:
		goto m
	}
e:
	*(*int32)(unsafe.Add(b, uint32(I))) = A
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(d) <= uint32(i) {
		f = i
		g = e
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if S == G {
		goto n
	}
	K = 0
	if base.B2i32(l2 == K)|base.B2i32(e < l1) == K {
		f = i
		g = e
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn14149(m, c+12, d, 0)
	b = m.M
	a = m.StepsLeft
	if l2 != 0 {
		goto o
	}
p:
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i == p {
		goto q
	}
	L = e + 1
	if H == 0 {
		v = p
		w = w + 2
		e = L
		goto k
	}
	f = p
	g = L
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = c + 16
	m.StepsLeft = a
	return g
r:
	u = t
	goto d
b:
	t = s + 1
	if uint32(t) < uint32(o) {
		j = t
		goto f
	}
	goto r
g:
	k = j + 1
	B = 37
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch B - 10 {
	case 0, 3:
		goto t
	default:
	}
	if o != k {
		goto u
	}
	s = o
	goto b
t:
	s = k - 1
	goto b
u:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	k = k + 1
	B = P
	goto s
h:
	D = 93
	goto j
v:
	A = z
	goto e
c:
	z = y + 1
	if uint32(z) < uint32(d) {
		l = z
		goto l
	}
	goto v
m:
	n = l + 1
	J = 37
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch J - 10 {
	case 0, 3:
		goto x
	default:
	}
	if d != n {
		goto y
	}
	y = d
	goto c
x:
	y = n - 1
	goto c
y:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	n = n + 1
	J = R
	goto w
n:
	f = i + 1
	g = e
	goto a
o:
	U = int32(uint32(T) >> 16)
	*(*uint16)(unsafe.Add(b, uint32(w))) = uint16(U)
	goto p
q:
	f = p
	g = -1
	goto a
}
func Fn14166(m *base.Module, l0 int32) {
	a := m.M
	var f, b, e, u, j, v, w, g, k, c, h, l, i, n, o, p int32
	var x, q, y, z, A, B, r, C, s, d, t, D, E, F int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == f {
		goto b
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 2 <= uint32(e) {
		goto e
	}
	if e != 0 {
		g = f
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	c = w
	h = f
	l = 1
f:
	i = c & 65535
	if uint32(i) < 2 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 3
	p = n + h<<(uint(o)%32)
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	q = n + i<<(uint(o)%32)
	y = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if x != y {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if z != A {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+i-r))))
	if C != r {
		d = c
		goto a
	}
	s = c - 1
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(s)
	d = s
a:
	if l != 0 {
		goto b
	}
	t = d&65535 - 1
	if h == t {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint16)(unsafe.Add(a, uint32(E+e<<1-2))) = uint16(t)
b:
	return
d:
	F = e - 1
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(F)
	return
c:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if g != k {
		c = k
		h = g
		l = f
		goto f
	}
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = 1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u+e<<(uint(j)%32)-4))))
	g = v + j
	goto c
g:
	D = d - 1
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(D)
	goto d
}
func Fn14207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, e, t, u, v, h, w, i, x, j, y, z, A int32
	var k, f, B, C, D, l, E, d, F, G, n, o, p, H, I, J int32
	var K, g int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if q != 0 {
		g = 0
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(r)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if s != 0 {
		goto d
	}
e:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	k = A + 1
f:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f)+58)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(D) < uint32(B+C+1) {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if F != 0 {
		goto i
	}
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	K = J + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(K)
	g = 0
a:
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b
	return 3
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= uint32(t+u) {
		goto k
	}
l:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		k = 1
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	z = y - j
	*(*uint16)(unsafe.Add(a, uint32(x+i<<(uint(j)%32)-2))) = uint16(z)
	goto e
k:
	m.StepsLeft = b - 1
	h = Fn13628(m, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if h != 0 {
		g = h
		goto a
	}
	goto l
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	l = Fn13628(m, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l != 0 {
		g = l
		goto a
	}
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	o = G + n<<3
	p = 10
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2 >> (uint(p) % 32)
	*(*int32)(unsafe.Add(a, uint32(o))) = l1 >> (uint(p) % 32)
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(n+H))) = uint8(I)
	goto j
}
func Fn14224(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, e, q, r, d, i, s, t, u, j, v, k, w, x, l int32
	var f, y, g, z, n, o, h, A int32
	p = m.G0
	c = p - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = e<<1 + 16
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = base.I32_div_u_s(int32(2147483647), i)
	if uint32(s) < uint32(d) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = i * d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	k = Fn13680(m, t, 1, u, j, v, c+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l) <= uint32(d) {
		n = l
		o = k
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 130
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A + 1
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = e
	o = r
	goto c
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 64
	goto a
f:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, o+n*h, l1, h)
	goto h
}
func Fn14418(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var j, k, g, l, v, h, w, x, y, n, o, p, q, c, e, r int32
	var s, t, i, b, z, A, f, u, B int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = k >> 6
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g < l {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v <= g {
		goto b
	}
	h = j >> 6
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < w {
		goto c
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = x
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = f
	u = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = k << (uint(u) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = j << (uint(u) % 32)
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = d
	return B
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = y + (g-l)<<2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < q {
		goto d
	}
	c = h
e:
	if p <= c {
		goto f
	}
	i = n
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if b == z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = b + 16
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	f = b
	goto a
d:
	c = q - 1
	goto e
f:
	e = o
	r = p
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c == r {
		f = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t <= c {
		e = s
		r = t
		goto i
	}
	i = e + 12
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 98
	f = b
	goto a
}
func Fn14598(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var x, y, z, e, f, b, g, h, A, B, i, C, j, D, k, l int32
	var E, n, F, o, G, p, H, q, r, s, t, d, u, v, I, J int32
	var w int32
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if x != 16 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	e = y * z
	if e == 0 {
		goto a
	}
	f = e & 3
	if 4 <= uint32(e) {
		goto b
	}
	s = l1
c:
	t = f
	d = s
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = 1
	v = d + u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	w = t - u
	if w != 0 {
		t = w
		d = d + 2
		goto d
	}
a:
	m.StepsLeft = c
	return
b:
	b = l1
	g = e & -4
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = b + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	i = b + 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = b + 3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	k = 4
	l = b + k
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = b + 5
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	o = b + 6
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = b + 7
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(G)
	q = b + 8
	r = g - k
	if r != 0 {
		b = q
		g = r
		goto e
	}
	if f == 0 {
		goto a
	}
	s = q
	goto c
}
func Fn14609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, t, c, f, u, i, v, j, w, x, y, z, A, g, B int32
	var k, l, C, n, D, E, h, F, o, p, G, q, H, I, r, s int32
	var J, K int32
	e = l1
	d = l3
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn14572(m, l0, 8605283)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if d < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(e)
	f = 8
	u = int32(uint32(e) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(u)
	i = 16
	v = int32(uint32(e) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(v)
	j = 24
	w = int32(uint32(e) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(d)
	x = int32(uint32(d) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(x)
	y = int32(uint32(d) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(y)
	z = int32(uint32(d) >> (uint(j) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(z)
	m.StepsLeft = b - 1
	Fn14584(m, l0, c+4, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = e
	g = 0
	m.StepsLeft = b - 1
	B = Fn2139(m, g, g, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = B
	k = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	l = 768
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if C&32 != 0 {
		goto f
	}
	n = base.B2i32(k&2048 == 0)
g:
	if n == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	E = Fn2139(m, D, c+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = E
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	h = 0
	if base.B2i32(l2 == h)|base.B2i32(d == h) == h {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	s = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(r&s, int32(8)) | base.I32_rotr(r, int32(24))&s
	m.StepsLeft = b - 1
	Fn14584(m, l0, c+12, 4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	n = base.B2i32(k&l != l)
	goto g
i:
	m.StepsLeft = b - 1
	Fn14584(m, l0, l2, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	p = 768
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if G&32 != 0 {
		goto k
	}
	q = base.B2i32(o&2048 == 0)
l:
	if q == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	I = Fn2139(m, H, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
b:
	goto j
k:
	q = base.B2i32(o&p != p)
	goto l
}
func Fn14614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, c, g, v, w, x, y, e, z, h, i, A, j, B, C int32
	var f, k, D, l, E, n, o, F, p, G, H, q, r, s, t, I int32
	d = l2
	u = m.G0
	c = u - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	if 0 < d {
		goto e
	}
f:
	if l0 != 0 {
		goto g
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1716082789
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(d)
	g = 8
	v = int32(uint32(d) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(v)
	w = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(w)
	x = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(x)
	m.StepsLeft = b - 1
	Fn14584(m, l0, c+4, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1700284774
	e = 0
	m.StepsLeft = b - 1
	z = Fn2139(m, e, e, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = z
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if A&32 != 0 {
		goto h
	}
	j = base.B2i32(h&2048 == 0)
i:
	if j == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	C = Fn2139(m, B, c+8, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = C
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	goto d
a:
	m.StepsLeft = b
	return
h:
	j = base.B2i32(h&i != i)
	goto i
e:
	f = l1
	k = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(D)
	if l0 != 0 {
		goto l
	}
m:
	q = 1
	r = k - q
	if r != 0 {
		f = f + q
		k = r
		goto k
	}
	goto f
l:
	l = c + 3
	m.StepsLeft = b - 1
	Fn14584(m, l0, l, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	o = 768
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if F&32 != 0 {
		goto n
	}
	p = base.B2i32(n&2048 == 0)
o:
	if p == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	H = Fn2139(m, G, l, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = H
p:
	goto m
n:
	p = base.B2i32(n&o != o)
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	s = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	t = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(s&t, int32(8)) | base.I32_rotr(s, int32(24))&t
	m.StepsLeft = b - 1
	Fn14584(m, l0, c+12, 4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14625(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, f, q, r, g, h, i, d, s, t, u, e, v, j, k int32
	var w, l, x, y, z, n, o, A, B, C int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 33
	f = 8
	m.StepsLeft = b - 1
	Fn14620(m, l0, c+f, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	g = r << 24
	if 0 <= g {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14572(m, l0, 8708207)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn14578(m, l0, 8974299)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn14578(m, l0, 8973296)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = 16711935
	d = base.I32_rotr(h&i, int32(8)) | base.I32_rotr(h, int32(24))&i
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	e = 0
	m.StepsLeft = b - 1
	v = Fn2139(m, e, e, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = v
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	k = 768
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if w&32 != 0 {
		goto e
	}
	l = base.B2i32(j&2048 == 0)
f:
	if l == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	y = Fn2139(m, x, c+12, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = y
g:
	z = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if z < 0 {
		goto d
	}
	n = d & -538968097
	if (n-1094795585|(d&-1061101376^1077952576)|(1515870810-n))&-522133280 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 65
	o = 16
	m.G0 = c + o
	m.StepsLeft = b
	return u<<(uint(o)%32) | s | t<<8 | g
e:
	l = base.B2i32(j&k != k)
	goto f
}
func Fn14634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var w, c, e, k, f, l, x, y, z, i, n, o, j, g, d, h int32
	var A, B, C, p, q, D, E, F, r, s, G, H, I, t, u, J int32
	var K, L, v int32
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	c = int32(uint32(w+7) >> 3)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= uint32(c) {
	} else {
		k = (e - c) & 3
		if k == 0 {
			o = c
			j = c + l1
		} else {
			f = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				l = f + (l1 + c)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(f+l1))))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
				z = x + y
				*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(z)
				i = f + 1
				if k != i {
					f = i
					continue
				}
				break
				break
			}
			n = i + c
			o = n
			j = n + l1
		}
		if 4294967292 < uint32(c-e) {
		} else {
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				d = g + j
				h = g + (j - c)
				A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				C = A + B
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(C)
				p = 1
				q = d + p
				D = int32(*(*uint8)(unsafe.Add(a, uint32(h+p))))
				E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
				F = D + E
				*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(F)
				r = 2
				s = d + r
				G = int32(*(*uint8)(unsafe.Add(a, uint32(h+r))))
				H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				I = G + H
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(I)
				t = 3
				u = d + t
				J = int32(*(*uint8)(unsafe.Add(a, uint32(h+t))))
				K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
				L = J + K
				*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(L)
				v = g + 4
				if e-o != v {
					g = v
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn14636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var L, h, i, r, s, j, d, N, O, P, t, u, k, v, l, w int32
	var Q, x, y, z, e, c, R, n, A, B, o, C, D, f, p, E int32
	var g, S, F, G, H, I, J, T, q, K int32
	_ = S
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	h = int32(uint32(L+7) >> 3)
	if h == 0 {
		v = l2
		l = l1
		w = l1
	} else {
		i = l1 + h
		r = l1 + 1
		if uint32(r) < uint32(i) {
			s = i
		} else {
			s = r
		}
		j = l2
		d = l1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			P = N + O
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
			t = 1
			u = j + t
			k = d + t
			if uint32(k) < uint32(i) {
				j = u
				d = k
				continue
			}
			break
			break
		}
		v = u
		l = k
		w = s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = l1 + Q
	if uint32(l) < uint32(x) {
		y = 0 - h
		z = x - w
		e = v
		c = l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(y+e))))
			A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			B = int32(*(*uint8)(unsafe.Add(a, uint32(y+c))))
			o = B - n
			C = 31
			D = o >> (uint(C) % 32)
			f = o ^ D - D
			p = A - n
			E = p >> (uint(C) % 32)
			g = p ^ E - E
			S = base.B2i32(uint32(f) < uint32(g))
			if uint32(f) < uint32(g) {
				F = A
			} else {
				F = B
			}
			G = p + o
			H = G >> 31
			if uint32(f) < uint32(g) {
				I = f
			} else {
				I = g
			}
			if uint32(G^H-H) < uint32(I) {
				J = n
			} else {
				J = F
			}
			T = R + J
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
			q = 1
			K = z - q
			if K != 0 {
				z = K
				e = e + q
				c = c + q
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
func Fn14748(m *base.Module, l0 float64, l1 float64) float64 {
	if base.F64_lt(l0, float64(-2)) != 0 {
		goto a
	}
	if base.F64_lt(l0, float64(-1)) != 0 {
		goto b
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(l0, float64(1)) != 0 {
		goto d
	}
	if base.F64_lt(l0, float64(2)) != 0 {
		return base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, float64(-0.3888888657093048)), float64(2))), float64(-3.3333332538604736))), float64(1.7777777910232544))
	}
a:
	return float64(0)
b:
	return base.F64_sub(float64(1.7777777910232544), base.F64_mul(l0, base.F64_sub(float64(-3.3333332538604736), base.F64_mul(l0, base.F64_add(base.F64_mul(l0, float64(0.3888888657093048)), float64(2))))))
c:
	return base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(-1.1666666269302368)), float64(-2))), float64(0.8888888955116272))
d:
	return base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(1.1666666269302368)), float64(-2))), float64(0.8888888955116272))
}
func Fn14917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, J, d, p, K, q, L, f, r, s, j, g, N, t, u, n int32
	var o, v, w, O, P, x, k, y, l, z, Q, R, A, B, C, S int32
	var T, U, h, i, V, W, X, Y, Z, aa, D, ab, c, E, ac, ad int32
	var ae, F, G, H, I, af int32
	e = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	p = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != p {
		goto f
	}
	f = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 8 {
		goto g
	}
	A = r
h:
	if A&255 == 4 {
		goto i
	}
	C = 1
	m.StepsLeft = b - 1
	S = Fn715(m, f, d+12, C)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if S == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = 0
	i = U
b:
	if h != 0 {
		goto k
	}
	switch i - 1 {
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
	default:
	}
	if i <= 0 {
		goto q
	}
	D = 45994548
r:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	c = ab
a:
	if l2 != 0 {
		goto s
	}
	E = 8
t:
	ac = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn691(m, F, H, I, 0, G)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	goto u
f:
	q = 1
	m.StepsLeft = b - 1
	Fn690(m, q, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		F = p
		G = e
		H = e
		I = 0
		goto e
	}
d:
	m.StepsLeft = b
	return
j:
	ad = *(*int32)(unsafe.Add(a, _consts[94]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	F = 7
	G = f
	H = C
	I = ae + 16
	goto e
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	if j == g {
		h = s
		i = e
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if N&1 != 0 {
		goto v
	}
	x = j
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(k == g)
	if k == g {
		l = y
		goto c
	}
	if k != 0 {
		x = k
		goto w
	}
	l = y
c:
	z = l
x:
	if z != 0 {
		goto y
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	A = R
	goto h
v:
	t = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if t == 0 {
		goto z
	}
	u = t + 1
	n = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = u - 1
	v = 0
	w = base.B2i32(o != v)
	if o == v {
		l = w
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+288))
	P = *(*int32)(unsafe.Add(a, uint32(O+n)))
	if P != g {
		u = o
		n = n + 4
		goto A
	}
	l = w
	goto c
z:
	z = 0
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	h = Q
	i = e
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	h = 0
	i = B
	goto b
k:
	V = *(*int32)(unsafe.Add(a, uint32(h-8)))
	c = V
	goto a
p:
	aa = *(*int32)(unsafe.Add(a, _consts[95]))
	c = aa
	goto a
o:
	Z = *(*int32)(unsafe.Add(a, _consts[96]))
	c = Z
	goto a
n:
	Y = *(*int32)(unsafe.Add(a, _consts[97]))
	c = Y
	goto a
m:
	X = *(*int32)(unsafe.Add(a, _consts[98]))
	c = X
	goto a
l:
	W = *(*int32)(unsafe.Add(a, _consts[99]))
	c = W
	goto a
q:
	D = 45883828
	goto r
s:
	E = 12
	goto t
}
func Fn14952(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, s, G, e, c, H, I, f, J, t, u, o, p, v, w int32
	var K, L, x, g, y, h, z, N, q, A, O, B, C, D, P, Q int32
	var i, j, k, l, n, R, r, S, E, T int32
	d = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[100]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto g
	}
	q = c
h:
	A = 1
	if q != 0 {
		goto i
	}
	i = A
	j = 18
	k = e
	l = d
	n = 9
a:
	m.StepsLeft = b - 1
	Fn691(m, n, i, l, j, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	m.StepsLeft = b
	return
b:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(S-40)))
	T = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	if T != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
l:
	r = 0
	goto b
f:
	s = 2
	m.StepsLeft = b - 1
	Fn690(m, s, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
e:
	m.StepsLeft = b
	return
i:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = A
	j = 0
	k = e
	l = Q + 16
	n = 3
	goto a
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch O - 2 {
	case 0:
		goto l
	case 1:
		r = 1
		goto b
	default:
	}
	B = 2
	C = l0 - -64
	m.StepsLeft = b - 1
	D = Fn712(m, C, B)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	if D == 2 {
		goto m
	}
	r = base.B2i32(D != 0)
	goto b
g:
	if c == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if f == c {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto n
	}
	x = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto o
	}
	h = y
d:
	z = h
p:
	if z != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[100]))
	q = N
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if t == 0 {
		goto q
	}
	u = t + 1
	o = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = u - 1
	v = 0
	w = base.B2i32(p != v)
	if p == v {
		h = w
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+288))
	L = *(*int32)(unsafe.Add(a, uint32(K+o)))
	if L != c {
		u = p
		o = o + 4
		goto r
	}
	h = w
	goto d
q:
	z = 0
	goto p
m:
	i = 2
	j = B
	k = C
	l = d
	n = 9
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[102]))) = r
	goto k
}
func Fn14988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, p, g, f, q, h, r, s, t, u, v, i, w, x, y, z int32
	var A, B, j, C, k, D, d, e, E, F, G, H, l, I, J, K int32
	var L, N, O, P, Q, n, o int32
	c = 32 - l3
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(uint32(p) >> (uint(l3) % 32))
	f = l2 - 1
	if f == 0 {
		n = l0
		o = g
	} else {
		q = f & 3
		if q != 0 {
			h = l0
			r = l1
			s = q
			t = g
			u = f
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				v = 4
				i = r + v
				w = *(*int32)(unsafe.Add(a, uint32(i)))
				*(*int32)(unsafe.Add(a, uint32(h))) = int32(int64(t) + int64(w<<(uint(c)%32)))
				x = 1
				y = u - x
				z = h + v
				A = int32(uint32(w) >> (uint(l3) % 32))
				B = s - x
				if B != 0 {
					h = z
					r = i
					s = B
					t = A
					u = y
					continue
				}
				break
				break
			}
			j = z
			C = i
			k = A
			D = y
		} else {
			j = l0
			C = l1
			k = g
			D = f
		}
		if uint32(l2-2) < 3 {
			n = j
			o = k
		} else {
			d = j
			e = C + 16
			E = k
			F = D
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				G = 12
				H = *(*int32)(unsafe.Add(a, uint32(e-G)))
				*(*int32)(unsafe.Add(a, uint32(d))) = int32(int64(H<<(uint(c)%32)) + int64(E))
				l = 4
				I = 8
				J = *(*int32)(unsafe.Add(a, uint32(e-I)))
				*(*int32)(unsafe.Add(a, uint32(d+l))) = int32(int64(J<<(uint(c)%32)) | int64(int32(uint32(H)>>(uint(l3)%32))))
				K = *(*int32)(unsafe.Add(a, uint32(e-l)))
				*(*int32)(unsafe.Add(a, uint32(d+I))) = int32(int64(K<<(uint(c)%32)) | int64(int32(uint32(J)>>(uint(l3)%32))))
				L = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(d+G))) = int32(int64(L<<(uint(c)%32)) | int64(int32(uint32(K)>>(uint(l3)%32))))
				N = 16
				O = d + N
				P = int32(uint32(L) >> (uint(l3) % 32))
				Q = F - l
				if Q != 0 {
					d = O
					e = e + N
					E = P
					F = Q
					continue
				}
				break
				break
			}
			n = O
			o = P
		}
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.StepsLeft = b
	return p << (uint(c) % 32)
}
func Fn15201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aW, W, aX, X, Y, A, Z, aa, ab, o, p, aY, ac, e, ad, ae int32
	var B, j, af, ag, C, aZ, f, b, D, ah, ai, aj, ak, E, F, al int32
	var am, an, a0, k, q, a1, ao, G, H, I, ap, r, s, t, aq, g int32
	var a2, ar, a3, as, J, a4, at, au, K, av, aw, u, v, a5, ax, h int32
	var ay, az, L, l, aA, aB, N, a6, i, c, O, aC, aD, aE, aF, P int32
	var Q, aG, aH, aI, a7, n, w, a8, aJ, R, S, T, aK, x, y, z int32
	var aL, aM, aN, aO, aP, aQ int32
	var aR, U, aS, aT, V, aU, aV float64
	_, _ = a1, a8
	switch l2 - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	switch l2 - 18 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		aP = -1
	}
o:
	m.StepsLeft = d
	return aP
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aV
	m.StepsLeft = d
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	m.StepsLeft = d
	return 0
m:
	aL = 3
	aM = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if aM != 0 {
		goto p
	}
	aN = 2
q:
	if aM < 0 {
		goto r
	}
	aO = aN
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aO
	aP = 0
	goto o
n:
	aq = 1
	g = l0 - 16
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch a3 + aq {
	case 0:
		goto t
	case 1:
		as = aq
		goto u
	case 2:
		goto v
	default:
	}
	as = 0
u:
	J = as
e:
	if J != 0 {
		goto w
	}
	u = 0
	aT = float64(0)
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v == u {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = v >> 31
	h = v ^ ax - ax
	if h == 0 {
		V = aT
		goto f
	}
	ay = 1024
	az = h << 5
	if 2147483647 < uint32(az) {
		goto y
	}
	L = a5 + h<<2
	l = *(*int32)(unsafe.Add(a, uint32(L-4)))
	if uint32(l) < 256 {
		goto z
	}
	aA = 9
A:
	if uint32(l) < 16777216 {
		goto B
	}
	aB = 25
C:
	if uint32(l) < 65536 {
		goto D
	}
	N = aB
E:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(N)%32)))+uint32(_consts[103]))))
	i = N + a6
	c = az + i - 34
	O = l << (uint(33-i) % 32)
	aC = int32(uint32(O) >> 11)
	if 23 <= uint32(i) {
		goto F
	}
	if h < 2 {
		n = aC
		w = u
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(L-8)))
	aE = 1
	aF = h - aE
	P = int32(uint32(int32(int64(int32(uint32(aD)>>(uint(i-aE)%32)))|int64(O))) >> 11)
	Q = aD << (uint(22-i) % 32)
	aG = -8
	aH = 10
G:
	aI = aH + i
	if base.B2i32(aF < 2)|base.B2i32(31 < uint32(aI)) != 0 {
		n = P
		w = Q
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aG+L-4)))
	n = P
	w = int32(uint32(a7)>>(uint(aI)%32)) | Q
g:
	if 1023 < c {
		x = 0
		y = ay
		z = u
		goto a
	}
	if -1023 < c {
		goto H
	}
	if uint32(c) < 4294966222 {
		V = aT
		goto f
	}
	a8 = base.B2i32(uint32(c) < 4294966243)
	if uint32(c) < 4294966243 {
		goto I
	}
	aJ = w
J:
	if uint32(c) < 4294966243 {
		goto K
	}
	R = -1022
L:
	S = R - c
	if uint32(c) < 4294966243 {
		goto M
	}
	T = n
N:
	if c != R {
		goto O
	}
	aK = 0
P:
	x = int32(uint32(aJ)>>(uint(S)%32)) | aK
	y = -1023
	z = int32(uint32(T) >> (uint(S) % 32))
a:
	V = base.F64_reinterpret_i64(base.I64_extend_i32_u(x) | base.I64_extend_i32_u((y<<20+1072693248)&2146435072|(z&1048575|v&-2147483648))<<32)
f:
	aU = V
Q:
	aV = aU
	goto c
k:
	ab = l0 - 16
	o = 0
	aR = float64(0)
	p = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if p == o {
		goto R
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = p >> 31
	e = p ^ ac - ac
	if e == 0 {
		U = aR
		goto h
	}
	ad = 1024
	ae = e << 5
	if 2147483647 < uint32(ae) {
		goto S
	}
	B = aY + e<<2
	j = *(*int32)(unsafe.Add(a, uint32(B-4)))
	if uint32(j) < 256 {
		goto T
	}
	af = 9
U:
	if uint32(j) < 16777216 {
		goto V
	}
	ag = 25
W:
	if uint32(j) < 65536 {
		goto X
	}
	C = ag
Y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(C)%32)))+uint32(_consts[103]))))
	f = C + aZ
	b = ae + f - 34
	D = j << (uint(33-f) % 32)
	ah = int32(uint32(D) >> 11)
	if 23 <= uint32(f) {
		goto Z
	}
	if e < 2 {
		k = ah
		q = o
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B-8)))
	aj = 1
	ak = e - aj
	E = int32(uint32(int32(int64(int32(uint32(ai)>>(uint(f-aj)%32)))|int64(D))) >> 11)
	F = ai << (uint(22-f) % 32)
	al = -8
	am = 10
aa:
	an = am + f
	if base.B2i32(ak < 2)|base.B2i32(31 < uint32(an)) != 0 {
		k = E
		q = F
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(al+B-4)))
	k = E
	q = int32(uint32(a0)>>(uint(an)%32)) | F
i:
	if 1023 < b {
		r = 0
		s = ad
		t = o
		goto b
	}
	if -1023 < b {
		goto ab
	}
	if uint32(b) < 4294966222 {
		U = aR
		goto h
	}
	a1 = base.B2i32(uint32(b) < 4294966243)
	if uint32(b) < 4294966243 {
		goto ac
	}
	ao = q
ad:
	if uint32(b) < 4294966243 {
		goto ae
	}
	G = -1022
af:
	H = G - b
	if uint32(b) < 4294966243 {
		goto ag
	}
	I = k
ah:
	if b != G {
		goto ai
	}
	ap = 0
aj:
	r = int32(uint32(ao)>>(uint(H)%32)) | ap
	s = -1023
	t = int32(uint32(I) >> (uint(H) % 32))
b:
	U = base.F64_reinterpret_i64(base.I64_extend_i32_u(r) | base.I64_extend_i32_u((s<<20+1072693248)&2146435072|(t&1048575|p&-2147483648))<<32)
h:
	aS = U
ak:
	aV = aS
	goto c
j:
	W = l0 - 16
	aX = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = *(*int32)(unsafe.Add(a, uint32(aX)))
	Y = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if 0 < Y {
		goto al
	}
	A = 0
	if Y < A {
		goto am
	}
	Z = A
an:
	aa = Z
ao:
	aQ = aa
	goto d
l:
	m.StepsLeft = d - 1
	Fn15211(m, l1, l0-16, 10)
	a = m.M
	d = m.StepsLeft
	aW = m.ExcPending
	if aW == 0 {
		m.StepsLeft = d
		return 0
	}
	m.StepsLeft = d
	return 0
al:
	aa = X & 2147483647
	goto ao
am:
	Z = A - X | -2147483648
	goto an
R:
	aS = float64(0)
	goto ak
S:
	r = 0
	s = ad
	t = o
	goto b
T:
	af = 1
	goto U
V:
	ag = 17
	goto W
X:
	C = af
	goto Y
Z:
	ak = e
	E = ah
	F = D << 21
	al = -4
	am = -22
	goto aa
ab:
	r = q
	s = b
	t = k
	goto b
ac:
	ao = k
	goto ad
ae:
	G = -1054
	goto af
ag:
	I = 0
	goto ah
ai:
	ap = I << (uint(32-H) % 32)
	goto aj
t:
	J = base.B2i32(uint32(ar) < 2147483649)
	goto e
v:
	J = base.B2i32(0 <= ar)
	goto e
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(a4)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 < au {
		goto ap
	}
	K = 0
	if au < K {
		goto aq
	}
	av = K
ar:
	aw = av
as:
	aQ = aw
	goto d
ap:
	aw = at & 2147483647
	goto as
aq:
	av = K - at | -2147483648
	goto ar
x:
	aU = float64(0)
	goto Q
y:
	x = 0
	y = ay
	z = u
	goto a
z:
	aA = 1
	goto A
B:
	aB = 17
	goto C
D:
	N = aA
	goto E
F:
	aF = h
	P = aC
	Q = O << 21
	aG = -4
	aH = -22
	goto G
H:
	x = w
	y = c
	z = n
	goto a
I:
	aJ = n
	goto J
K:
	R = -1054
	goto L
M:
	T = 0
	goto N
O:
	aK = T << (uint(32-S) % 32)
	goto P
p:
	aN = aL
	goto q
r:
	aO = aL
	goto s
}
func Fn15246(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, k, x, l, d, y, z, A, n, o, B, p, f, C int32
	var D, E, F, q, e, G, g, H, r, s, I, J, K, t, L, N int32
	var O, P, Q, R, h, i, j, u, S int32
	v = m.G0
	c = v - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto g
	}
	l = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	y = Fn15223(m, d, c+24, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto h
	}
	g = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto i
	}
	s = 2
	m.StepsLeft = b - 1
	I = Fn715(m, g, c+20, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = K
k:
	if t < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+28)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn15046(m, O, P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	u = 0
	m.StepsLeft = b - 1
	Fn691(m, j, h, u, u, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	k = 2
	m.StepsLeft = b - 1
	Fn690(m, k, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		h = 0
		i = 0
		j = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	h = 1
	i = d
	j = l
	goto c
h:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	if A != 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 10 {
		goto m
	}
	p = d
	f = n
n:
	switch f {
	case 0:
		q = 8615200
		goto f
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	F = Fn686(m, f)
	a = m.M
	b = m.StepsLeft
	e = F
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	f = B
	goto n
f:
	e = q
	goto d
p:
	q = 8660671
	goto f
o:
	e = 8674610
	goto d
q:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = E + 16
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	t = r
	goto k
j:
	h = s
	i = g
	j = 9
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	m.StepsLeft = b - 1
	Fn698(m, 2, 8417982, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, B, c, C, p, D, j, d, E, F, G, q, r, H, s, k int32
	var I, J, K, L, t, h, N, l, e, O, P, Q, u, v, R, w int32
	var n, S, T, U, V, x, i, W, f, g, y, X, z, Y, Z, A int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	_ = aa
	o = 0
	B = m.G0
	c = B - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 2 {
		goto h
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	E = Fn15223(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	O = Fn15223(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	if Q != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto k
	}
	w = e
	n = u
l:
	switch n {
	case 0:
		x = 8615200
		goto f
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	V = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = V
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8594966, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn691(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Y == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	af = Fn15152(m, ad, ae, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4698(m, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
h:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	if G != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto q
	}
	s = d
	k = q
r:
	switch k {
	case 0:
		t = 8615200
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
	L = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = L
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = d
	g = j
	goto b
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = H
	goto r
g:
	h = t
	goto e
t:
	t = 8660671
	goto g
s:
	h = 8674610
	goto e
u:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h = K + 16
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = R
	goto l
f:
	i = x
	goto d
n:
	x = 8660671
	goto f
m:
	i = 8674610
	goto d
o:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i = U + 16
	goto d
p:
	Z = *(*int32)(unsafe.Add(a, _consts[104]))
	A = 0
	m.StepsLeft = b - 1
	aa = Fn545(m, Z, A, 8561596, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15267(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, q, I, r, d, J, K, L, s, t, N, u, i, O int32
	var P, Q, R, v, e, S, j, T, w, x, U, V, W, f, X, y int32
	var z, g, A, B, C, k, h, Y, l, D, E, n, o, p, F, Z int32
	G = m.G0
	c = G - 32
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 2 {
		goto h
	}
	r = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	J = Fn15223(m, d, c+24, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto i
	}
	j = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 4 {
		goto j
	}
	x = 2
	m.StepsLeft = b - 1
	U = Fn715(m, j, c+28, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = W
l:
	if f < 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = int32(uint32(f) >> 5)
	g = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = g >> 31
	if uint32(g^A-A) <= uint32(z) {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(y)+8))
	C = z << 2
	k = *(*int32)(unsafe.Add(a, uint32(B+C)))
	if 0 <= g {
		l = k
		goto d
	}
	h = C
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		l = 0 - k
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+(B-4))))
	if Y == 0 {
		h = h - 4
		goto o
	}
	l = k ^ -1
d:
	D = int32(uint32(l)>>(uint(f)%32)) & 1
p:
	if D != 0 {
		goto q
	}
	E = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	F = 0
	m.StepsLeft = b - 1
	Fn691(m, p, n, F, F, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
h:
	q = 2
	m.StepsLeft = b - 1
	Fn690(m, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		n = 0
		o = 0
		p = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	n = 1
	o = d
	p = r
	goto b
i:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	if L != 0 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 10 {
		goto s
	}
	u = d
	i = s
t:
	switch i {
	case 0:
		v = 8615200
		goto g
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	R = Fn686(m, i)
	a = m.M
	b = m.StepsLeft
	e = R
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
s:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	i = N
	goto t
g:
	e = v
	goto c
v:
	v = 8660671
	goto g
u:
	e = 8674610
	goto c
w:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	e = Q + 16
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	f = w
	goto l
k:
	n = x
	o = j
	p = 9
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(c))) = 139586437119
	m.StepsLeft = b - 1
	Fn698(m, 2, 8790440, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
n:
	D = int32(uint32(g) >> 31)
	goto p
q:
	E = 3
	goto r
}
func Fn15303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, d, c, C, e, n, o, f, p, q, r, g, s, t, u int32
	var h, v, w, x, y, i, j, k, l, z, A, D int32
	B = m.G0
	b = B - 16
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l4 != 0 {
		base.MemoryCopy(m, b+8+l3, l2, l4)
	} else {
	}
	d = 3
	c = l0 + l1<<(uint(d)%32)
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 1
	o = 572662306
	f = (int32(uint32(e)>>(uint(n)%32))^e)&o*d ^ e
	p = 2
	q = 202116108
	r = 5
	g = (int32(uint32(f)>>(uint(p)%32))^f)&q*r ^ f
	s = 4
	t = 15728880
	u = 17
	h = (int32(uint32(g)>>(uint(s)%32))^g)&t*u ^ g
	v = 8
	w = 65280
	x = 257
	y = (int32(uint32(h)>>(uint(v)%32))^h)&w*x ^ h
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = (int32(uint32(i)>>(uint(n)%32))^i)&o*d ^ i
	k = (int32(uint32(j)>>(uint(p)%32))^j)&q*r ^ j
	l = (int32(uint32(k)>>(uint(s)%32))^k)&t*u ^ k
	z = (int32(uint32(l)>>(uint(v)%32))^l)&w*x ^ l
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = C ^ (y&65535 | z<<(uint(A)%32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D ^ (z&-65536 | int32(uint32(y)>>(uint(A)%32)))
	return
}
func Fn15305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var D, d, e, f, l, a, b, g, n, o, p, q, r, s, t, u int32
	var h, v, w, x, i, y, z, A, B, C, j, k int32
	D = m.G0
	d = 16
	e = D - d
	f = 3
	l = l0 + l1<<(uint(f)%32)
	a = *(*int32)(unsafe.Add(c, uint32(l)+4))
	b = 8
	g = *(*int32)(unsafe.Add(c, uint32(l)))
	n = int32(uint32(g) >> (uint(d) % 32))
	o = 65280
	p = (int32(uint32(a)>>(uint(b)%32)) ^ n) & o
	q = p<<(uint(b)%32) ^ (a&-65536 | n)
	r = q ^ p
	s = 4
	t = 15728880
	u = 17
	h = (int32(uint32(r)>>(uint(s)%32))^q)&t*u ^ r
	v = 2
	w = 202116108
	x = 5
	i = (int32(uint32(h)>>(uint(v)%32))^h)&w*x ^ h
	y = 1
	z = 572662306
	*(*int32)(unsafe.Add(c, uint32(e)+12)) = (int32(uint32(i)>>(uint(y)%32))^i)&z*f ^ i
	A = (g ^ a<<(uint(b)%32)) & o
	B = g&65535 | a<<(uint(d)%32) ^ A<<(uint(b)%32)
	C = B ^ A
	j = (int32(uint32(C)>>(uint(s)%32))^B)&t*u ^ C
	k = (int32(uint32(j)>>(uint(v)%32))^j)&w*x ^ j
	*(*int32)(unsafe.Add(c, uint32(e)+8)) = (int32(uint32(k)>>(uint(y)%32))^k)&z*f ^ k
	if l4 != 0 {
		base.MemoryCopy(m, l2, e+8+l3, l4)
	} else {
	}
	return
}
func Fn15457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, d, l, b, n, o, p, q, r, s, t, u, f, g, h, i int32
	var j, k, v, y, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch d - 73 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	l = 2
	switch d - 81 {
	case 0:
		goto d
	case 1:
		goto a
	case 2:
		b = l
		goto b
	default:
	}
	switch d - 105 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	switch d - 113 {
	case 0:
		goto d
	case 1:
		goto a
	case 2:
		b = l
		goto b
	default:
	}
	b = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = o & (b - 1)
	if p != 0 {
		goto f
	}
	q = n
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + o
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(b) < uint32(r) {
		goto h
	}
	s = b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	t = e + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32((u-48)&255) {
		goto j
	}
	g = n
	i = t
	k = u
	f = g
	h = i
	j = k
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 9 < uint32((j-48)&255) {
		w = f
		x = h
		goto e
	}
	v = h + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	g = f*10 + j - 48
	i = v
	k = y
	f = g
	h = i
	j = k
	goto k
a:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 8
	goto b
c:
	b = 4
	goto b
f:
	q = b - p
	goto g
h:
	s = r
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.StepsLeft = c
	return w
j:
	w = 1
	x = t
	goto e
}
func Fn15497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, e, n, h, f, o, p, q, i, r, g, s int32
	var d int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == l {
		goto c
	}
	m.StepsLeft = c - 1
	e = Fn15498(m, l1, 45994848, 45994860, 0)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		g = 0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, e, b+20, h, f)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == 1 {
		goto e
	}
f:
	g = base.B2i32(i == 1)
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 487
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8894865
	*(*int32)(unsafe.Add(a, uint32(b))) = 8556737
	m.StepsLeft = c - 1
	Fn40(m, 8522151, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = 1
	goto b
a:
	m.StepsLeft = c
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	goto f
}
func Fn15621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var p, F, g, f, q, r, h, s, t, u, b, G, v, i, j, w int32
	var H, d, I, k, l, x, y, n, z, o, A, B, C, D, E, e int32
	p = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if p&1 != 0 {
		e = 255
		goto a
	}
	F = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	g = base.I32_extend16_s(p)
	if g < 0 {
		goto b
	}
	f = g >> 5
c:
	if l1 < f {
		goto d
	}
	q = f
e:
	r = 0
	if r <= l1 {
		goto f
	}
	h = r
g:
	s = f - h
	if l2 < s {
		goto h
	}
	t = s
i:
	u = 0
	if u <= l2 {
		goto j
	}
	b = u
k:
	if l3 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	v = l4 << 1
	i = l3 + v
	if l5 < 0 {
		goto m
	}
	d = l5
n:
	I = base.B2i32(b < d)
	k = base.B2i32(d < b) - I
	if b < d {
		goto o
	}
	l = d
p:
	if l <= 0 {
		e = k
		goto a
	}
	if g&2 != 0 {
		goto q
	}
	x = G
r:
	y = h<<1 + x
	if y == i {
		e = k
		goto a
	}
	n = y
	z = l + 1
	o = i
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint16)(unsafe.Add(c, uint32(n))))
	B = int32(*(*uint16)(unsafe.Add(c, uint32(o))))
	if A == B {
		goto t
	}
	e = int32(uint32(A-B)>>15) | 1
a:
	m.StepsLeft = a
	return base.I32_extend8_s(e)
b:
	f = F
	goto c
d:
	q = l1
	goto e
f:
	h = q
	goto g
h:
	t = l2
	goto i
j:
	b = t
	goto k
l:
	m.StepsLeft = a
	return base.I32_extend8_s(base.B2i32(b != 0))
m:
	j = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = j + 2
	H = int32(*(*uint16)(unsafe.Add(c, uint32(i+v+j))))
	if H != 0 {
		j = w
		goto u
	}
	d = (w - 2) >> 1
	goto n
o:
	l = b
	goto p
q:
	x = l0 + 6
	goto r
t:
	C = 2
	D = 1
	E = z - D
	if D < E {
		n = n + C
		z = E
		o = o + C
		goto s
	}
	e = k
	goto a
}
func Fn15631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, g, e, c, h, i, d, j, k, l, f, n, o, p, b int32
	var q, r, z, s, t, u, v, w int32
	x = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	e = base.I32_extend16_s(g)
	if e < 0 {
		goto b
	}
	c = e >> 5
c:
	if l2 < c {
		goto d
	}
	h = c
e:
	i = 0
	if i <= l2 {
		goto f
	}
	d = i
g:
	if g&17 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	q = l0 + 4
	r = l1 + d<<1 + 6
j:
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(z)
	s = 0
	u = s
	v = s
	w = r
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(x-16)+12)) = w
	return
b:
	c = y
	goto c
d:
	h = l2
	goto e
f:
	d = h
	goto g
l:
	if uint32(b) <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	t = 65512
n:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = b
	v = f
	w = f
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	l = l0 + 4
	f = k + d<<1
	n = c - d
	if l3 < n {
		goto o
	}
	o = n
p:
	p = 0
	if p <= l3 {
		goto q
	}
	b = p
r:
	if 0 <= b {
		goto l
	}
	q = l
	r = f
	goto j
h:
	if e&2 != 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j != 0 {
		k = j
		goto a
	}
	goto i
s:
	k = l1 + 6
	goto a
o:
	o = l3
	goto p
q:
	b = o
	goto r
m:
	t = b<<5 | 8
	goto n
}
func Fn15663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var w, b, x, y, z, A, B, C, e, k, l, n, o, p, q, r int32
	var f, g, s, D, E, F, t, h, i, d, j, u, v, G, H, I int32
	var J int32
	_, _, _, _ = y, B, E, H
	w = m.G0
	b = w - 16
	m.G0 = b
	if uint32(l2-37) <= 4294967260 {
		goto d
	}
	if l1 < 0 {
		goto e
	}
	e = l1
f:
	k = 1
	if uint32(l2) <= uint32(e) {
		goto g
	}
	f = l3
	g = k
h:
	if 2 <= f {
		goto i
	}
b:
	if g == 0 {
		goto c
	}
	i = e
	j = g
	h = i
	d = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = base.I32_div_s(h, d)
	v = 1
	G = int32(*(*uint16)(unsafe.Add(c, uint32(u<<(uint(v)%32))+uint32(_consts[105]))))
	*(*uint16)(unsafe.Add(c, uint32(b)+14)) = uint16(G)
	m.StepsLeft = a - 1
	H = Fn15588(m, l0, b+14, 0, v)
	c = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = base.I32_div_u_s(d, l2)
	if uint32(l2) <= uint32(d) {
		i = h - u*d
		j = J
		h = i
		d = j
		goto j
	}
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return
d:
	x = 63
	*(*uint16)(unsafe.Add(c, uint32(b)+8)) = uint16(x)
	m.StepsLeft = a - 1
	y = Fn15588(m, l0, b+8, 0, 1)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	A = 45
	*(*uint16)(unsafe.Add(c, uint32(b)+10)) = uint16(A)
	m.StepsLeft = a - 1
	B = Fn15588(m, l0, b+10, 0, 1)
	c = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0 - l1
	goto f
g:
	l = l3
	n = k
	o = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = l - 1
	q = l2 * n
	r = base.I32_div_u_s(o, l2)
	if uint32(l2) <= uint32(r) {
		l = p
		n = q
		o = r
		goto k
	}
	f = p
	g = q
	goto h
i:
	s = f + 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 48
	*(*uint16)(unsafe.Add(c, uint32(b)+12)) = uint16(D)
	m.StepsLeft = a - 1
	E = Fn15588(m, l0, b+12, 0, 1)
	c = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = s - 1
	if 2 < uint32(t) {
		s = t
		goto l
	}
	goto b
	goto b
}
func Fn15714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, c, n, o, f, i, d, p, q, e, j, g, r, s, k int32
	var t int32
	h = l3
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l <= 0 {
		goto c
	}
	k = 0
d:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b - 1
	Fn15495(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn15493(m, 52)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o <= 0 {
		goto f
	}
g:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(q)
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return 0
h:
	e = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	j = e + 12
	if uint32(j) < uint32(d+i) {
		e = j
		goto i
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(f), float32(0.5)))
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < s {
		goto b
	}
	k = c
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	f = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	i = f * 12
	m.StepsLeft = b - 1
	d = Fn15493(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto g
}
func Fn15750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, g, c, h, k, e, u, l, v, f, w, n, x, y, z, o int32
	var d, p, i, q, r, A, B, j, C, D, s, E int32
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < t {
		goto a
	}
	g = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c < 0 {
		f = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= h {
		n = c
		goto d
	}
	if 1073741823 < h {
		f = g
		goto c
	}
	k = h << 1
	if c < k {
		goto f
	}
	e = c
g:
	if 536870911 < uint32(e) {
		f = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	l = Fn15494(m, u, e<<2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l != 0 {
		goto h
	}
	f = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn15751(m, l0, n, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z <= 0 {
		goto a
	}
	o = 0
	d = o
	p = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i+d)))
	if q == 0 {
		j = i
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		j = i
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = B
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn16076(m, d+j, C+d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	s = p + 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s < E {
		d = d + 4
		p = s
		goto i
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = w
	goto d
f:
	e = k
	goto g
b:
	m.StepsLeft = b
	return
}
func Fn15792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var j, g, k, n, o, b, e, h, l, p, q, r, s, t, i, u int32
	var c, d int32
	j = 0
	if l1&-268435456 == 1610612736 {
		g = l1 & 268435455
		k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if g < k {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			b = n + g<<1
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			b = o + (g-k)<<1
		}
		e = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
		if e&64512 != 56320 {
			h = 0
			for {
				f--
				if f < 0 {
					f = base.StepsOut(m, f)
				}
				l = h + 2
				p = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
				if p != 0 {
					h = l
					continue
				}
				break
				break
			}
			c = b
			d = (l - 2) >> 1
		} else {
			if uint32(e) <= 57326 {
				c = b + 2
				d = e & 1023
			} else {
				if uint32(e) <= 57342 {
					q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
					c = b + 4
					d = q | e<<16 + 537985024
				} else {
					r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
					c = b + 6
					d = r | s<<16
				}
			}
		}
	} else {
		if 268435455 < uint32(l1) {
			c = j
			d = j
		} else {
			if l1 != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				i = t + l1<<2
			} else {
				i = 43373776
			}
			u = *(*int32)(unsafe.Add(a, uint32(i)))
			c = i + 4
			d = u
		}
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
	} else {
	}
	m.StepsLeft = f
	return c
}
func Fn15830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, aa, i, ab, ac, j, z, o, ad, n, k, p, ae, A, af, ag int32
	var ah, B, ai, q, C, aj, D, g, E, ak, F, al, am, an, ao, ap int32
	var aq, ar, b, h, f, l, G, H, r, I, s, J, t, as, K, at int32
	var au, L, N, O, P, u, av, aw, Q, R, v, S, ax, T, U, V int32
	var W, X, w, ay, Y, Z, az, e, x, aA, aB, aC, aD, aE, aF, d int32
	y = 0
	aa = m.G0
	i = aa - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	if l3 == y {
		d = l2
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ab {
		d = l2
		goto a
	}
	if l0 == 0 {
		goto g
	}
	if l1 < 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ac <= l1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	z = int32(uint32(j) >> 28)
	if 14 < uint32(z) {
		d = l2
		goto a
	}
	o = int32(1) << (uint(z) % 32)
	if o&16579 == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	ap = Fn15819(m, l2, l0, l3)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	d = ap
a:
	m.G0 = i + 16
	m.StepsLeft = c
	return d
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = l2
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	d = l2
	goto a
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = ar + 20
	h = i + 12
	f = -1
	if l1 < 0 {
		e = f
		goto b
	}
	l = j & 268435455
	switch int32(uint32(j)>>28) - 2 {
	case 0:
		goto j
	default:
		e = f
	case 2:
		goto k
	case 3:
		goto l
	}
b:
	x = e
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	aE = Fn15832(m, aA, x, aB, l1, aC, aD, 0, l2, l3)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	d = aE
	goto a
h:
	if o&52 != 0 {
		goto i
	}
	if o&768 == 0 {
		d = l2
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = ad + 20
	k = -1
	if l1 < 0 {
		g = k
		goto c
	}
	p = j & 268435455
	switch int32(uint32(j)>>28) - 8 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		g = k
	}
c:
	E = g
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	an = Fn15832(m, ak, E, F, l1, al, am, F, l2, l3)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	d = an
	goto a
n:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = ah + p<<1
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32(ai) <= uint32(l1) {
		g = k
		goto c
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(B+l1<<1)+2)))
	C = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if C <= q {
		goto p
	}
	D = q
q:
	g = D | 1610612736
	goto c
m:
	if p == 0 {
		g = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = ae + p<<2
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if af <= l1 {
		g = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A+l1<<2)+4))
	E = ag
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+28))
	D = aj + (q - C)
	goto q
d:
	m.StepsLeft = c
	return 0
k:
	if l == 0 {
		e = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = U + l<<2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W <= l1 {
		e = f
		goto b
	}
	X = V + 4
	if h != 0 {
		goto r
	}
s:
	Z = 2
	az = *(*int32)(unsafe.Add(a, uint32(X+W<<(uint(Z)%32)+l1<<(uint(Z)%32))))
	e = az
	goto b
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = au + l<<1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(N) <= uint32(l1) {
		e = f
		goto b
	}
	O = L + 2
	if h != 0 {
		goto t
	}
u:
	R = 1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(O+l1<<(uint(R)%32)+N<<(uint(R)%32)))))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S <= v {
		goto v
	}
	T = v
w:
	x = T | 1610612736
	goto f
j:
	if l == 0 {
		e = f
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = G + l<<2
	r = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if uint32(r) <= uint32(l1) {
		e = f
		goto b
	}
	I = H + 2
	s = 1
	if h != 0 {
		goto x
	}
y:
	at = *(*int32)(unsafe.Add(a, uint32(I+r<<(uint(s)%32)+(r^-1)&s<<(uint(s)%32)+l1<<2)))
	x = at
	goto f
x:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(I+l1<<1))))
	if t < J {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = as + t - J
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	goto y
z:
	K = t + G
	goto A
t:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(O+l1<<1))))
	if u < P {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = aw + u - P
C:
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	goto u
B:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = av + u
	goto C
v:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = ax + (v - S)
	goto w
r:
	w = *(*int32)(unsafe.Add(a, uint32(X+l1<<2)))
	if 0 <= w {
		goto D
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = ay + w&2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	goto s
D:
	Y = w + U
	goto E
}
func Fn15927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, t, g, d, u, e, h, v, n, i, o, p, w, x, y, z int32
	var A, c, B, f, j, C, D, q, E, F, G, r, H, k int32
	var s int64
	_ = F
	l = 0
	t = m.G0
	g = t - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == u {
		goto d
	}
e:
	m.StepsLeft = b - 1
	c = Fn15493(m, 56)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(H+r<<2))) = c
	k = c
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return k
d:
	if d == 8 {
		goto h
	}
	e = d << 1
i:
	if e <= 0 {
		k = l
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn15493(m, e<<2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == 0 {
		k = l
		goto b
	}
	if d <= 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < n {
		goto j
	}
	i = n
k:
	if i < e {
		goto l
	}
	o = e
m:
	p = o << 2
	if p == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, h, w, p)
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if x != 0 {
		goto n
	}
o:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto e
h:
	e = 32
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	i = d
	goto k
l:
	o = i
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn15495(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
f:
	f = g + 8
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	C = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
q:
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(q)
	m.StepsLeft = b - 1
	F = Fn15562(m, c, base.I32_wrap_i64(s), base.I32_wrap_i64(int64(uint64(s)>>32)), l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto q
}
func Fn15982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, w, x, k, y, g, z, l, A, n, B, h, o, f, p int32
	var C, D, q, r, E, F, s, G, c, t, i, H, j, u, I, J int32
	var K, v, L, N int32
	_ = C
	d = m.G0
	e = d + -64
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto d
	}
	g = d + -56
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(g))) = d + -47
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n != 0 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if E == 0 {
		goto g
	}
	c = d + -56
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(H)
	j = d + -47
	if t == j {
		goto h
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = j
a:
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
b:
	m.StepsLeft = b - 1
	Fn15975(m, d+-56)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
i:
	m.G0 = e - -64
	m.StepsLeft = b
	return
d:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(k)
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(v)
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = B
	o = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(base.B2i32(uint32((f&223-65)&255) < 26) == 0)&base.B2i32(10 <= uint32((f-48)&255)) != 0 {
		goto j
	}
	if uint32((f-65)&255) < 26 {
		goto l
	}
	p = f
m:
	m.StepsLeft = b - 1
	C = Fn15561(m, d+-56, p, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	q = 1
	r = o - q
	if r != 0 {
		h = h + q
		o = r
		goto k
	}
	goto f
l:
	p = f | 32
	goto m
c:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = s
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(s)
	goto b
h:
	u = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	if i == 0 {
		goto a
	}
	base.MemoryCopy(m, u, j, i)
	goto a
}
func Fn16106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, g, h, t, i, u, j, v, w, x, y, k, l, z, n int32
	var d, o, e, f, p, q, A, r, B int32
	s = m.G0
	c = s - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g|h != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j != 0 {
		goto f
	}
g:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = x
	l = y
h:
	if l|k != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if z&1 != 0 {
		goto a
	}
	n = 0
	if n < l2 {
		goto i
	}
	d = n
j:
	o = 0
	if o < l1 {
		goto k
	}
	e = o
l:
	if 1114111 <= e {
		goto m
	}
	f = e
n:
	if uint32(f) <= uint32(d) {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15495(m, r)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
c:
	k = h
	l = g
	goto h
d:
	m.StepsLeft = b - 1
	Fn15495(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn15748(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto g
i:
	d = l2
	goto j
k:
	e = l1
	goto l
m:
	f = 1114111
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	p = 1114111
	if uint32(p) <= uint32(d) {
		goto q
	}
	q = d
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + 1
	m.StepsLeft = b - 1
	Fn16107(m, l0, c+4, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto p
q:
	q = p
	goto r
}
func Fn16139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, F, G, H, c, I, s, t, d, h, J, u, f, K, g int32
	var i, L, l, n, v, j, w, N, o, x, O, P, p, q, y, k int32
	var Q, z, A, R, S, B, C, D, T, U, E, V int32
	if l1 != l2 {
		goto d
	}
e:
	m.StepsLeft = b
	return 1
d:
	r = l2 - l1
	e = r >> 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e <= F {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = I - s
	d = t >> 1
	if d < -1 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if h&16 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = h & 2
	if u != 0 {
		goto g
	}
	f = J
h:
	if d == -1 {
		goto i
	}
	if d < f {
		goto j
	}
	v = f
k:
	j = v
l:
	if j <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	w = h | -32
n:
	N = w & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(N)
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = e + d
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if P&2 != 0 {
		goto o
	}
	p = O << 1
p:
	if p < x {
		goto q
	}
	q = p
r:
	if q <= 256 {
		goto s
	}
	y = q
t:
	m.StepsLeft = b - 1
	k = Fn15611(m, o, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	if k == 0 {
		goto v
	}
	z = k + t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + (H - s)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)+12))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if S&2 != 0 {
		goto w
	}
	B = R
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B - d
	C = z
y:
	if e <= 0 {
		goto b
	}
	D = e << 1
	if D == 0 {
		goto b
	}
	base.MemoryCopy(m, C, l1, D)
b:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = U + r
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V - e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = G
	goto y
g:
	f = 29
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		goto z
	}
	g = K
A:
	if f <= 0 {
		n = g
		goto c
	}
	i = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if L == 0 {
		n = i
		goto c
	}
	l = i + 2
	if uint32(l) < uint32(g+f<<1) {
		i = l
		goto B
	}
	n = l
c:
	j = (n - g) >> 1
	goto l
z:
	g = c + 6
	goto A
j:
	v = d
	goto k
m:
	w = h&31 | j<<5
	goto n
o:
	p = 58
	goto p
q:
	q = x
	goto r
s:
	y = 256
	goto t
u:
	m.StepsLeft = b
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return 0
w:
	B = 29
	goto x
}
func Fn16156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, n, C, e, o, p, c, d, D, E, F, G, H, g, I int32
	var q, J, r, s, i, t, u, K, j, v, w, L, x, N, y, O int32
	var h, P, k, Q, z, A, B, R, S, T, U int32
	_ = T
	f = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if n&1 != 0 {
		goto d
	}
	e = l
	o = 4
e:
	p = 1
	c = int32(uint32(e) >> (uint(p) % 32))
	if e&p != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	T = Fn16072(m, l2, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if 0 <= base.I32_extend16_s(n) {
		f = f + o
		goto c
	}
	m.StepsLeft = b
	return
d:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	e = C | l&63<<16
	o = 6
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) <= 131071 {
		goto h
	}
	if uint32(e) <= 2228223 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = O - 1
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(D+h<<1))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(k) < uint32(z) {
		goto j
	}
	A = Q + (k - z)
k:
	B = P + A&65534
	R = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	m.StepsLeft = b - 1
	Fn16156(m, l0, B+R&31<<1+2, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E+int32(uint32(e)>>6)&65534))))
	h = F + c&63
	goto a
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G <= c {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if I != 0 {
		goto m
	}
	q = 2040
n:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g+c>>14<<1+q))))
	r = int32(*(*int16)(unsafe.Add(a, uint32(g+int32(uint32(c)>>8)&62+J<<1))))
	s = r & 65535
	i = int32(uint32(c) >> 4)
	t = i & 31
	if 0 <= r {
		goto o
	}
	j = 1
	v = 2
	w = g + s&32767<<(uint(j)%32) + i&24<<(uint(j)%32) + int32(uint32(t)>>(uint(v)%32))&6
	L = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	x = i & 7 << (uint(j) % 32)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
	y = L<<(uint(x+v)%32)&196608 | N
p:
	h = y + c&15
	goto a
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = H - 2
	goto a
m:
	q = 128
	goto n
o:
	u = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g+t<<(uint(u)%32)+s<<(uint(u)%32)))))
	y = K
	goto p
j:
	A = k
	goto k
b:
	m.StepsLeft = b
	return
}
func Fn16324(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, p, w, q, x, c, y, z, g, A, B, d, h, C, i, j int32
	var k, e, r, s, l, D, t, n, f, E, F, u, G, H, I, o int32
	var J, K, L, N, O int32
	v = m.G0
	p = v - 32
	m.G0 = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < w {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn15493(m, 332)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	c = Fn16309(m, q, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = p + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto b
h:
	m.StepsLeft = b - 1
	g = Fn15787(m, 8615435, 8418495, 8800802, 10274, c+292, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = g
	if 0 < B {
		goto c
	}
	d = 0
	if g == d {
		i = d
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		i = d
		goto e
	}
	m.StepsLeft = b - 1
	C = Fn15768(m, h)
	a = m.M
	b = m.StepsLeft
	i = C + h
e:
	j = -1
	k = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if k == 0 {
		f = j
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if e == 0 {
		f = j
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if r < 0 {
		f = j
		goto d
	}
	s = 0
	if e == s {
		n = s
		goto f
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 0 {
		n = l
		goto f
	}
	t = 8
	n = l<<(uint(t)%32) | int32(uint32(l&65280)>>(uint(t)%32))
f:
	f = r - n&65535
d:
	m.StepsLeft = b - 1
	Fn16322(m, d, i, f, c, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < F {
		goto c
	}
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[107])) = 10208
	*(*int32)(unsafe.Add(a, _consts[108])) = 10275
	m.StepsLeft = b - 1
	u = Fn15493(m, 224)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn15960(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn16348(m, u, H, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K + 1
	*(*int32)(unsafe.Add(a, _consts[109])) = o
	goto b
}
func Fn16388(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, e, c, r, d, s, t, u, k, v, l, n, f, i, w int32
	var x, y, h, z, A, o, B, C, D, p, E, F, G, H, I, J int32
	var j int32
	var K int64
	g = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	m.StepsLeft = b - 1
	c = Fn15493(m, 144)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		j = g
		goto b
	}
	d = e + 12
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 32
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 43437708
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(c))) = 43492464
	K = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = K
	m.StepsLeft = b - 1
	t = Fn15746(m, c+116, 10034, 0, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = k
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if k < v {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 0 < l {
		goto f
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = F
c:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G <= 0 {
		goto h
	}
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
	j = g
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
f:
	n = l0 + 116
	f = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	if f < i {
		h = i
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if w <= f {
		h = i
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+f<<2)))
	h = y
d:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+28))
	m.StepsLeft = b - 1
	o = m.T0[A].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < C {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
e:
	m.StepsLeft = b - 1
	Fn15753(m, t, o, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = f + 1
	if l != p {
		f = p
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < E {
		goto c
	}
	goto g
h:
	j = c
	goto b
}
func Fn16577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, d, k, l, n, e, f, o, g, p, q, r, s int32
	var t, u int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i {
		goto b
	}
	d = 0
	if l1|base.B2i32(l2 == d) == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l & -2147483648
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 43494656
	n = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 <= e {
		goto d
	}
	f = n
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if e < 0 {
		goto f
	}
	g = l3 + 12
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	m.StepsLeft = c - 1
	Fn16578(m, l0, l1, l2, b+8, l4)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 2 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = u&-2147483648 | t
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return l3
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = j & -2147483648
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k & -2147483648
	goto a
d:
	f = 32
	goto e
f:
	g = o
	goto g
h:
	m.StepsLeft = c
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = r & -2147483648
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
}
func Fn16658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, q, d, r, h, s, i, t, g, u, j, v, k, w, x int32
	var y, l, z, n, A, o, B, p, C, e int32
	f = -1
	m.StepsLeft = a - 1
	c = Fn16653(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn16653(m, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	g = 0
	u = *(*int32)(unsafe.Add(b, _consts[110]))
	j = 16
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = 1
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	x = Fn16416(m, u, c+j, int32(uint32(v)>>(uint(k)%32)), d+j, int32(uint32(w)>>(uint(k)%32)))
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	n = z - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o&64 != 0 {
		e = g
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	p = B - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = p
	if p != 0 {
		e = g
		goto b
	}
	if o&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = g
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&64 != 0 {
		e = f
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	i = s - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		e = f
		goto b
	}
	if h&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
g:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto c
f:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn16665(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, n, o, p, h, q, r, s, d, e, t, i, u int32
	var v, j, w, x, f, y, z, A, B, C int32
	g = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn16610(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if o == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	q = Fn729(m, n, h, 8621603, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	e = d - 16
	m.StepsLeft = b - 1
	Fn16610(m, e)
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = d - 12
	m.StepsLeft = b - 1
	y = Fn16600(m, i, x, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[112])) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = l0 + 16
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, _consts[112])) = u
	m.StepsLeft = b - 1
	Fn16618(m, e, 8746109)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8746109, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn16618(m, e, 8663268)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn16666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, n, o, p, h, q, r, s, d, e, t, i, u int32
	var v, j, w, x, y, f, z, A, B, C int32
	g = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	m.StepsLeft = b - 1
	Fn16610(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	if o == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	q = Fn729(m, n, h, 8616905, c)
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
	e = d - 16
	m.StepsLeft = b - 1
	Fn16610(m, e)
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = d - 12
	m.StepsLeft = b - 1
	Fn16599(m, i, x, y, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[112])) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < B {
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
	h = l0 + 16
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, _consts[112])) = u
	m.StepsLeft = b - 1
	Fn16618(m, e, 8746109)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8746109, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn16618(m, e, 8663238)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn16905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, d, g, k, q, c, r, s, t, u, v, e, w, h, x int32
	var y, z, A, i, j, B, l, n, C int32
	var o, D int64
	_ = r
	p = 0
	f = m.G0
	d = f + -64
	m.G0 = d
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = f + -56
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(g))) = f + -47
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = k
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(k)
	c = base.I32_wrap_i64(int64(uint64(o) >> 32))
	m.StepsLeft = b - 1
	r = Fn15562(m, g, base.I32_wrap_i64(o), c, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c <= 34 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn15493(m, c+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	D = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if y != 0 {
		goto f
	}
g:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	i = c
	j = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	m.StepsLeft = b - 1
	Fn16879(m, j, u, l0+60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l&1 != 0 {
		goto h
	}
	if l == 0 {
		goto b
	}
	n = 16
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
b:
	m.StepsLeft = b - 1
	Fn15975(m, f+-56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = d - -64
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 34
	j = v
	goto c
e:
	i = c
	j = h
	goto c
f:
	m.StepsLeft = b - 1
	Fn15495(m, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	n = 65808
	goto i
}
func Fn16913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, j, k, l, n, o, h, p, i, f, r, c, q, d, s int32
	var g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto d
	}
	b = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	j = 48
	k = l2 + j
	if base.B2i32(uint32(b-j) <= 9)&base.B2i32(uint32(b) < uint32(k)) != 0 {
		goto c
	}
	l = base.B2i32(uint32(l2) < 11)
	n = 0
	if base.B2i32(l|base.B2i32(b < 97) == n)&base.B2i32(uint32(b) < uint32(l2+87))|base.B2i32(l|base.B2i32(b < 65) == n)&base.B2i32(uint32(b) < uint32(l2+55)) != 0 {
		goto c
	}
	d = e + 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = base.B2i32(d == s)
b:
	return g
d:
	d = e + 1
	goto a
c:
	o = 1
	h = e + o
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h == p {
		g = o
		goto b
	}
	i = 0
	f = e + 2
	if f == p {
		g = i
		goto b
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if r != l1 {
		g = i
		goto b
	}
	c = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32(c-48) <= 9)&base.B2i32(uint32(c) < uint32(k)) != 0 {
		d = f
		goto a
	}
	q = base.B2i32(uint32(l2) < 11)
	if base.B2i32(q|base.B2i32(c < 97) == 0)&base.B2i32(uint32(c) < uint32(l2+87)) != 0 {
		d = f
		goto a
	}
	if q|base.B2i32(c < 65)|base.B2i32(uint32(l2+55) <= uint32(c)) != 0 {
		g = i
		goto b
	}
	d = f
	goto a
}
func Fn16920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, k, l, n, o, e, p, c, f, q, r, s, d, j, t, u int32
	var g, v, w, x int32
	var h, y, z, A int64
	var B float64
	i = 0
	if l0 != l1 {
		goto b
	}
c:
	m.StepsLeft = b
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 1 {
		goto d
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = h
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if p == 1 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = y
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = u
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	B = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = B
	z = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(x)
	A = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = A
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn15495(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(o)
		goto e
	}
g:
	m.StepsLeft = b
	return 0
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto h
	}
	d = i
	j = i
i:
	if d == 0 {
		g = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, j, t, d)
	g = d
	goto a
h:
	m.StepsLeft = b - 1
	f = Fn15493(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	if c != 0 {
		goto j
	}
k:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = s
	j = f
	goto i
j:
	base.MemoryFill(m, f, int32(0), c)
	goto k
}
func Fn17084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, H, e, I, J, K, L, s, t, u, d, v, N, w, x, f int32
	var y, O, P, Q, R, g, S, T, U, V, z, i, A, o, B, W int32
	var p, X, k, c, C, Y, D, E, h, F, Z, aa, ab, ac, j, G int32
	var l, ad, ae, af, q, ag, ah, ai, aj, r, ak, al int32
	_ = ai
	n = 0
	H = m.G0
	e = H + -64
	m.G0 = e
	if l3 <= l2 {
		j = n
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if I&1 != 0 {
		g = n
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if L != 0 {
		goto f
	}
	s = l1 + 4
g:
	t = J<<1 + s
	u = t + l2<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if d&63488 != 55296 {
		f = d
		goto b
	}
	if d&1024 == 0 {
		goto h
	}
	if l2 <= 0 {
		f = d
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	if x&64512 != 55296 {
		f = d
		goto b
	}
	f = d + x<<10 - 56613888
b:
	y = f
i:
	m.StepsLeft = b - 1
	O = Fn16092(m, l0+284, y)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		g = n
		goto e
	}
	m.StepsLeft = b - 1
	Q = Fn17052(m, l1, l2, l0+436, 0, l4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+520)))
	if S&1 != 0 {
		j = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V != 0 {
		goto j
	}
	z = l1 + 4
k:
	i = T<<1 + z
	A = 1
	o = l3 - A
	B = int32(*(*uint16)(unsafe.Add(a, uint32(i+o<<(uint(A)%32)))))
	if base.B2i32(B&-1024 != 56320)|base.B2i32(l3 < 2) != 0 {
		goto l
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(i+l3<<1-4))))
	if W&64512 == 55296 {
		goto m
	}
	p = o
n:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(i+p<<1))))
	k = p
	c = X
o:
	if c&63488 != 55296 {
		h = c
		goto c
	}
	if c&1024 == 0 {
		goto p
	}
	if k <= 0 {
		h = c
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i+k<<1-2))))
	if E&64512 != 55296 {
		h = c
		goto c
	}
	h = c + E<<10 - 56613888
c:
	F = h
q:
	m.StepsLeft = b - 1
	Z = Fn16092(m, l0+500, F)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		j = g
		goto d
	}
	m.StepsLeft = b - 1
	ab = Fn17052(m, l1, l3+g, l0+652, 0, l4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = ab + g
d:
	G = l3 + j
	m.StepsLeft = b - 1
	l = Fn17055(m, l1, l2, l0+4, l4)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if ae == 1 {
		goto r
	}
	r = l
s:
	m.StepsLeft = b - 1
	ak = Fn17055(m, l1, r+G, l0+136, l4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.G0 = e - -64
	m.StepsLeft = b
	return ak + (r + j)
f:
	s = K
	goto g
h:
	v = l2 + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if v == N {
		f = d
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(t+v<<1))))
	if w&64512 != 56320 {
		f = d
		goto b
	}
	y = d<<10 + w - 56613888
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	z = U
	goto k
l:
	k = o
	c = B
	goto o
m:
	p = l3 - 2
	goto n
p:
	C = k + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if C == Y {
		h = c
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i+C<<1))))
	if D&64512 != 56320 {
		h = c
		goto c
	}
	F = c<<10 + D - 56613888
	goto q
r:
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	q = 0
	m.StepsLeft = b - 1
	ag = Fn17054(m, l1, l2+l, l+G, e, q, q, q, l4)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = ag + l
	goto s
}
func Fn17305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, d, p, e, q, f, r, s, g, t, h, i, u, j, k int32
	var l, n, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p < 0 {
		goto c
	}
d:
	e = 0
	if base.B2i32(p <= e)|base.B2i32(e <= o) == e {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 2
	s = *(*int32)(unsafe.Add(a, uint32(q+f<<(uint(r)%32))))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(q+g<<(uint(r)%32))))
	if s < t {
		goto f
	}
	h = 1
	if t < s {
		b = h
		goto a
	}
	if f < g {
		goto g
	}
	if g < f {
		b = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = i + 51
	if uint32(u) < 4294967288 {
		goto h
	}
	j = i*3 + 180
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = k + 59
	if uint32(l) < 8 {
		goto j
	}
	n = k - 30
k:
	if j < n {
		b = h
		goto a
	}
	if n < j {
		b = -1
		goto a
	}
	v = base.B2i32(4294967287 < uint32(u))
	if v == 0 {
		goto l
	}
b:
	b = 0 - v&base.B2i32(7 < uint32(l))
a:
	return b
c:
	if 0 < o {
		b = 1
		goto a
	}
	goto d
e:
	return -1
f:
	return -1
g:
	return -1
h:
	j = i - 30
	goto i
j:
	n = k*3 + 180
	goto k
l:
	if uint32(l) < 8 {
		b = 1
		goto a
	}
	goto b
	goto b
}
func Fn17350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, h, l, n, o, p, q, r, i, e, f, d, g, s, t int32
	var u, v, w, x, y, z, A, j, B int32
	var C float64
	var D int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2)+396)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)+356))
	if k < c {
		goto d
	}
	i = c
e:
	if i <= 0 {
		goto a
	}
	e = 0
	f = e
	d = e
	g = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+d)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)+24))
	switch u - 1 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
d:
	if c <= 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn15493(m, c<<3)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+360)))
	if n != 0 {
		goto i
	}
j:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+360)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l2)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+352)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	i = r
	goto e
b:
	m.StepsLeft = b
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	m.StepsLeft = b - 1
	Fn15495(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto j
c:
	if base.B2i32(l3 <= e) == 0 {
		goto a
	}
	j = f + 1
	B = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if j < B {
		f = j
		d = d + 4
		g = g + 8
		goto f
	}
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+d)))
	D = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(y+g))) = D
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+d)))
	C = *(*float64)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	Fn16954(m, l1, C)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = f
	goto c
}
func Fn17501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, c, t, i, j, k, l, n, o, p, f, h, e, q, b, g int32
	var u, r, s int32
	d = l1
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(c) {
		b = d
		g = c
		goto a
	}
	if d <= 65535 {
		goto b
	}
	t = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	i = d&1023 | -9216
	j = 2
	k = c + j
	if uint32(l3) <= uint32(k) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(i)
	l = 1
	n = 4
d:
	o = l
	p = n
	f = -1
e:
	h = c + p
	if l4 == 0 {
		b = f
		g = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e == 0 {
		b = f
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l5
	if o != 0 {
		goto f
	}
	q = e + 4
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	b = f
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if 0 <= b {
		goto h
	}
i:
	return
b:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	l = 0
	n = 2
	goto d
c:
	o = 0
	p = j
	f = i & 57343
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l5
	q = e + 8
	goto g
h:
	if l0 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 15
	goto i
j:
	if uint32(b) <= 65535 {
		goto l
	}
	u = b&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l0)+118)) = uint16(u)
	r = int32(uint32(b)>>10) - 10304
	s = 2
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(l0)+116)) = uint16(r)
	goto k
l:
	r = b
	s = 1
	goto m
}
func Fn17807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cE, aX, cF, cG, d, cH, cI, cJ, K, p, cK, Y, aY, cL, aZ, Z int32
	var cM, cN, L, a0, a1, cO, N, aa, a2, cP, a3, a4, a5, q, r, cQ int32
	var ab, a6, cR, a7, a8, cS, ac, a9, O, ad, ba, cT, bb, cU, cV, e int32
	var cW, ae, af, bc, cX, bd, be, bf, s, t, cY, ag, bg, cZ, bh, bi int32
	var c0, ah, bj, P, ai, bk, c1, bl, c2, c3, f, c4, aj, ak, bm, c5 int32
	var bn, bo, bp, u, v, c6, al, bq, c7, br, bs, c8, am, bt, Q, an int32
	var bu, c9, bv, da, db, g, dc, ao, ap, bw, dd, bx, by, bz, w, x int32
	var de, aq, bA, df, bB, bC, dg, ar, bD, R, as, bE, dh, bF, di, dj int32
	var h, dk, at, au, bG, dl, bH, bI, bJ, y, z, dm, av, bK, dn, bL int32
	var bM, do, aw, bN, S, ax, bO, dp, bP, dq, dr, i, ds, ay, az, bQ int32
	var dt, bR, bS, bT, A, B, du, aA, bU, dv, bV, bW, dw, aB, bX, T int32
	var aC, bY, dx, bZ, dy, dz, j, dA, aD, aE, b0, dB, b1, b2, b3, C int32
	var D, dC, aF, b4, dD, b5, b6, dE, aG, b7, U, aH, b8, dF, b9, dG int32
	var dH, k, dI, aI, aJ, ca, dJ, cb, cc, cd, E, F, dK, aK, ce, dL int32
	var cf, cg, dM, aL, ch, V, aM, ci, dN, cj, dO, dP, l, dQ, aN, aO int32
	var ck, dR, cl, cm, cn, G, H, dS, aP, co, dT, cp, cq, dU, aQ, cr int32
	var W, aR, cs, dV, ct, dW, dX, n, dY, aS, aT, cu, dZ, cv, cw, cx int32
	var I, J, d0, aU, cy, d1, cz, cA, d2, aV, cB, X, aW, cC, d3, cD int32
	var d4, d5, o, c int32
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if cE != 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aX == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	cF = Fn17109(m, l1, aX)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto n
	}
	m.StepsLeft = b
	return cF
m:
	d = 1
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	cI = Fn17109(m, l1, cH)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto n
	}
	if cI != 0 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if Y < 0 {
		goto y
	}
	aY = Y >> 5
z:
	if uint32(aY) <= uint32(K) {
		L = 65535
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if Y&2 != 0 {
		goto A
	}
	aZ = cL
B:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1+aZ))))
	if Z&64512 != 55296 {
		L = Z
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cM <= K+1 {
		L = Z
		goto l
	}
	m.StepsLeft = b - 1
	cN = Fn15624(m, p, K)
	a = m.M
	b = m.StepsLeft
	a1 = cN
C:
	m.StepsLeft = b - 1
	cO = Fn23874(m, a1, 9)
	a = m.M
	b = m.StepsLeft
	if cO != 0 {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if N == 0 {
		goto D
	}
	aa = 0
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if a2&1 != 0 {
		e = aa
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a3 = base.I32_extend16_s(a2)
	if a3 < 0 {
		goto E
	}
	a4 = a3 >> 5
F:
	if a4 == 0 {
		e = aa
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 == q {
		e = aa
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if ab < 0 {
		goto G
	}
	a6 = ab >> 5
H:
	if uint32(a6) <= uint32(q) {
		ac = 65535
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ab&2 != 0 {
		goto I
	}
	a7 = cR
J:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1+a7))))
	if base.B2i32(a8&64512 != 55296)|base.B2i32(a5 <= q+1) != 0 {
		ac = a8
		goto o
	}
	m.StepsLeft = b - 1
	cS = Fn15624(m, r, q)
	a = m.M
	b = m.StepsLeft
	O = cS
K:
	m.StepsLeft = b - 1
	ad = Fn15624(m, N, 0)
	a = m.M
	b = m.StepsLeft
	ba = base.B2i32(O == ad)
	if O == ad {
		e = ba
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cT&1 == 0 {
		e = ba
		goto b
	}
	bb = 1
	m.StepsLeft = b - 1
	cU = Fn16702(m, O, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cV = Fn16702(m, ad, bb)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(cU == cV)
b:
	if e != 0 {
		c = d
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	ae = cW - -64
	af = 0
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	if bc&1 != 0 {
		f = af
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bd = base.I32_extend16_s(bc)
	if bd < 0 {
		goto L
	}
	be = bd >> 5
M:
	if be == 0 {
		f = af
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bf == s {
		f = af
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if ag < 0 {
		goto N
	}
	bg = ag >> 5
O:
	if uint32(bg) <= uint32(s) {
		ah = 65535
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ag&2 != 0 {
		goto P
	}
	bh = cZ
Q:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1+bh))))
	if base.B2i32(bi&64512 != 55296)|base.B2i32(bf <= s+1) != 0 {
		ah = bi
		goto p
	}
	m.StepsLeft = b - 1
	c0 = Fn15624(m, t, s)
	a = m.M
	b = m.StepsLeft
	P = c0
R:
	m.StepsLeft = b - 1
	ai = Fn15624(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	bk = base.B2i32(P == ai)
	if P == ai {
		f = bk
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if c1&1 == 0 {
		f = bk
		goto c
	}
	bl = 1
	m.StepsLeft = b - 1
	c2 = Fn16702(m, P, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c3 = Fn16702(m, ai, bl)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(c2 == c3)
c:
	if f != 0 {
		c = d
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aj = c4 + 128
	ak = 0
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	if bm&1 != 0 {
		g = ak
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bn = base.I32_extend16_s(bm)
	if bn < 0 {
		goto S
	}
	bo = bn >> 5
T:
	if bo == 0 {
		g = ak
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bp == u {
		g = ak
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if al < 0 {
		goto U
	}
	bq = al >> 5
V:
	if uint32(bq) <= uint32(u) {
		am = 65535
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if al&2 != 0 {
		goto W
	}
	br = c7
X:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1+br))))
	if base.B2i32(bs&64512 != 55296)|base.B2i32(bp <= u+1) != 0 {
		am = bs
		goto q
	}
	m.StepsLeft = b - 1
	c8 = Fn15624(m, v, u)
	a = m.M
	b = m.StepsLeft
	Q = c8
Y:
	m.StepsLeft = b - 1
	an = Fn15624(m, aj, 0)
	a = m.M
	b = m.StepsLeft
	bu = base.B2i32(Q == an)
	if Q == an {
		g = bu
		goto d
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if c9&1 == 0 {
		g = bu
		goto d
	}
	bv = 1
	m.StepsLeft = b - 1
	da = Fn16702(m, Q, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	db = Fn16702(m, an, bv)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(da == db)
d:
	if g != 0 {
		c = d
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	ao = dc + 192
	ap = 0
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+4)))
	if bw&1 != 0 {
		h = ap
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bx = base.I32_extend16_s(bw)
	if bx < 0 {
		goto Z
	}
	by = bx >> 5
aa:
	if by == 0 {
		h = ap
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bz == w {
		h = ap
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	de = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if aq < 0 {
		goto ab
	}
	bA = aq >> 5
ac:
	if uint32(bA) <= uint32(w) {
		ar = 65535
		goto r
	}
	df = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aq&2 != 0 {
		goto ad
	}
	bB = df
ae:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1+bB))))
	if base.B2i32(bC&64512 != 55296)|base.B2i32(bz <= w+1) != 0 {
		ar = bC
		goto r
	}
	m.StepsLeft = b - 1
	dg = Fn15624(m, x, w)
	a = m.M
	b = m.StepsLeft
	R = dg
af:
	m.StepsLeft = b - 1
	as = Fn15624(m, ao, 0)
	a = m.M
	b = m.StepsLeft
	bE = base.B2i32(R == as)
	if R == as {
		h = bE
		goto e
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dh&1 == 0 {
		h = bE
		goto e
	}
	bF = 1
	m.StepsLeft = b - 1
	di = Fn16702(m, R, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn16702(m, as, bF)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(di == dj)
e:
	if h != 0 {
		c = d
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	at = dk + 256
	au = 0
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(at)+4)))
	if bG&1 != 0 {
		i = au
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(at)+8))
	bH = base.I32_extend16_s(bG)
	if bH < 0 {
		goto ag
	}
	bI = bH >> 5
ah:
	if bI == 0 {
		i = au
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bJ == y {
		i = au
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if av < 0 {
		goto ai
	}
	bK = av >> 5
aj:
	if uint32(bK) <= uint32(y) {
		aw = 65535
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if av&2 != 0 {
		goto ak
	}
	bL = dn
al:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+bL))))
	if base.B2i32(bM&64512 != 55296)|base.B2i32(bJ <= y+1) != 0 {
		aw = bM
		goto s
	}
	m.StepsLeft = b - 1
	do = Fn15624(m, z, y)
	a = m.M
	b = m.StepsLeft
	S = do
am:
	m.StepsLeft = b - 1
	ax = Fn15624(m, at, 0)
	a = m.M
	b = m.StepsLeft
	bO = base.B2i32(S == ax)
	if S == ax {
		i = bO
		goto f
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dp&1 == 0 {
		i = bO
		goto f
	}
	bP = 1
	m.StepsLeft = b - 1
	dq = Fn16702(m, S, bP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dr = Fn16702(m, ax, bP)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(dq == dr)
f:
	if i != 0 {
		c = d
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	ay = ds + 320
	az = 0
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+4)))
	if bQ&1 != 0 {
		j = az
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bR = base.I32_extend16_s(bQ)
	if bR < 0 {
		goto an
	}
	bS = bR >> 5
ao:
	if bS == 0 {
		j = az
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bT == A {
		j = az
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if aA < 0 {
		goto ap
	}
	bU = aA >> 5
aq:
	if uint32(bU) <= uint32(A) {
		aB = 65535
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if aA&2 != 0 {
		goto ar
	}
	bV = dv
as:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1+bV))))
	if base.B2i32(bW&64512 != 55296)|base.B2i32(bT <= A+1) != 0 {
		aB = bW
		goto t
	}
	m.StepsLeft = b - 1
	dw = Fn15624(m, B, A)
	a = m.M
	b = m.StepsLeft
	T = dw
at:
	m.StepsLeft = b - 1
	aC = Fn15624(m, ay, 0)
	a = m.M
	b = m.StepsLeft
	bY = base.B2i32(T == aC)
	if T == aC {
		j = bY
		goto g
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dx&1 == 0 {
		j = bY
		goto g
	}
	bZ = 1
	m.StepsLeft = b - 1
	dy = Fn16702(m, T, bZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dz = Fn16702(m, aC, bZ)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(dy == dz)
g:
	if j != 0 {
		c = d
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aD = dA + 384
	aE = 0
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+4)))
	if b0&1 != 0 {
		k = aE
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	b1 = base.I32_extend16_s(b0)
	if b1 < 0 {
		goto au
	}
	b2 = b1 >> 5
av:
	if b2 == 0 {
		k = aE
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b3 == C {
		k = aE
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if aF < 0 {
		goto aw
	}
	b4 = aF >> 5
ax:
	if uint32(b4) <= uint32(C) {
		aG = 65535
		goto u
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if aF&2 != 0 {
		goto ay
	}
	b5 = dD
az:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1+b5))))
	if base.B2i32(b6&64512 != 55296)|base.B2i32(b3 <= C+1) != 0 {
		aG = b6
		goto u
	}
	m.StepsLeft = b - 1
	dE = Fn15624(m, D, C)
	a = m.M
	b = m.StepsLeft
	U = dE
aA:
	m.StepsLeft = b - 1
	aH = Fn15624(m, aD, 0)
	a = m.M
	b = m.StepsLeft
	b8 = base.B2i32(U == aH)
	if U == aH {
		k = b8
		goto h
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dF&1 == 0 {
		k = b8
		goto h
	}
	b9 = 1
	m.StepsLeft = b - 1
	dG = Fn16702(m, U, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dH = Fn16702(m, aH, b9)
	a = m.M
	b = m.StepsLeft
	k = base.B2i32(dG == dH)
h:
	if k != 0 {
		c = d
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aI = dI + 448
	aJ = 0
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+4)))
	if ca&1 != 0 {
		l = aJ
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cb = base.I32_extend16_s(ca)
	if cb < 0 {
		goto aB
	}
	cc = cb >> 5
aC:
	if cc == 0 {
		l = aJ
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cd == E {
		l = aJ
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(F)+4)))
	if aK < 0 {
		goto aD
	}
	ce = aK >> 5
aE:
	if uint32(ce) <= uint32(E) {
		aL = 65535
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if aK&2 != 0 {
		goto aF
	}
	cf = dL
aG:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1+cf))))
	if base.B2i32(cg&64512 != 55296)|base.B2i32(cd <= E+1) != 0 {
		aL = cg
		goto v
	}
	m.StepsLeft = b - 1
	dM = Fn15624(m, F, E)
	a = m.M
	b = m.StepsLeft
	V = dM
aH:
	m.StepsLeft = b - 1
	aM = Fn15624(m, aI, 0)
	a = m.M
	b = m.StepsLeft
	ci = base.B2i32(V == aM)
	if V == aM {
		l = ci
		goto i
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dN&1 == 0 {
		l = ci
		goto i
	}
	cj = 1
	m.StepsLeft = b - 1
	dO = Fn16702(m, V, cj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dP = Fn16702(m, aM, cj)
	a = m.M
	b = m.StepsLeft
	l = base.B2i32(dO == dP)
i:
	if l != 0 {
		c = d
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aN = dQ + 512
	aO = 0
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+4)))
	if ck&1 != 0 {
		n = aO
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	cl = base.I32_extend16_s(ck)
	if cl < 0 {
		goto aI
	}
	cm = cl >> 5
aJ:
	if cm == 0 {
		n = aO
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cn == G {
		n = aO
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if aP < 0 {
		goto aK
	}
	co = aP >> 5
aL:
	if uint32(co) <= uint32(G) {
		aQ = 65535
		goto w
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if aP&2 != 0 {
		goto aM
	}
	cp = dT
aN:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1+cp))))
	if base.B2i32(cq&64512 != 55296)|base.B2i32(cn <= G+1) != 0 {
		aQ = cq
		goto w
	}
	m.StepsLeft = b - 1
	dU = Fn15624(m, H, G)
	a = m.M
	b = m.StepsLeft
	W = dU
aO:
	m.StepsLeft = b - 1
	aR = Fn15624(m, aN, 0)
	a = m.M
	b = m.StepsLeft
	cs = base.B2i32(W == aR)
	if W == aR {
		n = cs
		goto j
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dV&1 == 0 {
		n = cs
		goto j
	}
	ct = 1
	m.StepsLeft = b - 1
	dW = Fn16702(m, W, ct)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dX = Fn16702(m, aR, ct)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(dW == dX)
j:
	if n != 0 {
		c = d
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aS = dY + 576
	aT = 0
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+4)))
	if cu&1 != 0 {
		o = aT
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	cv = base.I32_extend16_s(cu)
	if cv < 0 {
		goto aP
	}
	cw = cv >> 5
aQ:
	if cw == 0 {
		o = aT
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cx == I {
		o = aT
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(J)+4)))
	if aU < 0 {
		goto aR
	}
	cy = aU >> 5
aS:
	if uint32(cy) <= uint32(I) {
		aV = 65535
		goto x
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if aU&2 != 0 {
		goto aT
	}
	cz = d1
aU:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1+cz))))
	if base.B2i32(cA&64512 != 55296)|base.B2i32(cx <= I+1) != 0 {
		aV = cA
		goto x
	}
	m.StepsLeft = b - 1
	d2 = Fn15624(m, J, I)
	a = m.M
	b = m.StepsLeft
	X = d2
aV:
	m.StepsLeft = b - 1
	aW = Fn15624(m, aS, 0)
	a = m.M
	b = m.StepsLeft
	cC = base.B2i32(X == aW)
	if X == aW {
		o = cC
		goto k
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if d3&1 == 0 {
		o = cC
		goto k
	}
	cD = 1
	m.StepsLeft = b - 1
	d4 = Fn16702(m, X, cD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d5 = Fn16702(m, aW, cD)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(d4 == d5)
k:
	c = o
a:
	m.StepsLeft = b
	return c
n:
	m.StepsLeft = b
	return 0
l:
	if L&63488 == 55296 {
		goto aW
	}
	a0 = L
aX:
	a1 = a0
	goto C
y:
	aY = cK
	goto z
A:
	aZ = p + 6
	goto B
aW:
	a0 = -1
	goto aX
D:
	m.StepsLeft = b
	return 0
E:
	a4 = cP
	goto F
o:
	if ac&63488 == 55296 {
		goto aY
	}
	a9 = ac
aZ:
	O = a9
	goto K
G:
	a6 = cQ
	goto H
I:
	a7 = r + 6
	goto J
aY:
	a9 = -1
	goto aZ
L:
	be = cX
	goto M
p:
	if ah&63488 == 55296 {
		goto a0
	}
	bj = ah
a1:
	P = bj
	goto R
N:
	bg = cY
	goto O
P:
	bh = t + 6
	goto Q
a0:
	bj = -1
	goto a1
S:
	bo = c5
	goto T
q:
	if am&63488 == 55296 {
		goto a2
	}
	bt = am
a3:
	Q = bt
	goto Y
U:
	bq = c6
	goto V
W:
	br = v + 6
	goto X
a2:
	bt = -1
	goto a3
Z:
	by = dd
	goto aa
r:
	if ar&63488 == 55296 {
		goto a4
	}
	bD = ar
a5:
	R = bD
	goto af
ab:
	bA = de
	goto ac
ad:
	bB = x + 6
	goto ae
a4:
	bD = -1
	goto a5
ag:
	bI = dl
	goto ah
s:
	if aw&63488 == 55296 {
		goto a6
	}
	bN = aw
a7:
	S = bN
	goto am
ai:
	bK = dm
	goto aj
ak:
	bL = z + 6
	goto al
a6:
	bN = -1
	goto a7
an:
	bS = dt
	goto ao
t:
	if aB&63488 == 55296 {
		goto a8
	}
	bX = aB
a9:
	T = bX
	goto at
ap:
	bU = du
	goto aq
ar:
	bV = B + 6
	goto as
a8:
	bX = -1
	goto a9
au:
	b2 = dB
	goto av
u:
	if aG&63488 == 55296 {
		goto ba
	}
	b7 = aG
bb:
	U = b7
	goto aA
aw:
	b4 = dC
	goto ax
ay:
	b5 = D + 6
	goto az
ba:
	b7 = -1
	goto bb
aB:
	cc = dJ
	goto aC
v:
	if aL&63488 == 55296 {
		goto bc
	}
	ch = aL
bd:
	V = ch
	goto aH
aD:
	ce = dK
	goto aE
aF:
	cf = F + 6
	goto aG
bc:
	ch = -1
	goto bd
aI:
	cm = dR
	goto aJ
w:
	if aQ&63488 == 55296 {
		goto be
	}
	cr = aQ
bf:
	W = cr
	goto aO
aK:
	co = dS
	goto aL
aM:
	cp = H + 6
	goto aN
be:
	cr = -1
	goto bf
aP:
	cw = dZ
	goto aQ
x:
	if aV&63488 == 55296 {
		goto bg
	}
	cB = aV
bh:
	X = cB
	goto aV
aR:
	cy = d0
	goto aS
aT:
	cz = J + 6
	goto aU
bg:
	cB = -1
	goto bh
}
func Fn17857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, s, k, c, t, h, e, i, g, u, l, v, w int32
	var x, y, z, n, A, j, B, o, C, D, E, F, G, H, I int32
	var f int64
	_, _, _, _, _ = t, v, D, F, H
	p = m.G0
	d = p - 400
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if r == 0 {
		goto d
	}
	k = 8
	c = d + k
	*(*int32)(unsafe.Add(a, uint32(c))) = 43715468
	m.StepsLeft = b - 1
	t = Fn17043(m, d+12)
	a = m.M
	b = m.StepsLeft
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d + 160
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 43715612
	e = d + 296
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e))) = 43711492
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(i)
	g = d + 360
	u = 16
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(u)
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = 43712032
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9059171
	m.StepsLeft = b - 1
	v = Fn16920(m, e, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = b - 1
	Fn17470(m, x+752, c, l4)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < z {
		goto c
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	j = Fn17729(m, d+376, l3, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n < 0 {
		goto e
	}
	o = n >> 5
f:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	m.StepsLeft = b - 1
	Fn17142(m, c, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn17730(m, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = 11519624
	m.StepsLeft = b - 1
	F = Fn17138(m, c, d+376, l4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn17150(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = d + 400
	m.StepsLeft = b
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b - 1
	Fn15590(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	o = A
	goto f
}
func Fn17858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, s, t, u, v, j, d, k, i, w, l, x, y, z, A int32
	var B, n, C, D, E, e, o, f, p, g, F, q, G, H, I, J int32
	var K int32
	var h int64
	_, _, _, _ = v, x, H, J
	r = m.G0
	b = r - 384
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < s {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 43715468
	m.StepsLeft = c - 1
	v = Fn17043(m, b+4)
	a = m.M
	c = m.StepsLeft
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 43715612
	d = b + 288
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = 43711492
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(k)
	i = b + 352
	w = 16
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(w)
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i))) = 43712032
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9059171
	m.StepsLeft = c - 1
	x = Fn16920(m, d, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = c - 1
	Fn17470(m, z+752, b, l4)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < B {
		goto b
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	m.StepsLeft = c - 1
	D = Fn17141(m, b, l3, l4)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n < 0 {
		goto e
	}
	e = n >> 5
f:
	o = 0
	if base.B2i32(e == o)|base.B2i32(D == o) != 0 {
		goto b
	}
	f = b + 368
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = 43741820
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e + q
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G + e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 11519624
	m.StepsLeft = c - 1
	H = Fn17138(m, b, b+368, l4)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	J = Fn17150(m, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 384
	m.StepsLeft = c
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = c - 1
	Fn15590(m, l2)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = c
	return 0
e:
	e = C
	goto f
}
func Fn17967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, f, n, o, p, q, d, r, s, t, u, v int32
	var w, x, y, e, z, A, B, C, D, E, F, G, g, H, h int32
	var I, J, K float64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	m.StepsLeft = b - 1
	I = m.T0[k].(func(*base.Module, int32, float64) float64)(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+80))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l8, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C != 0 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn16984(m, l8, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = g
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn18074(m, f, l1, l2, I, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l5 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+120)))
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	d = Fn17927(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s <= 0 {
		goto f
	}
	if d == 0 {
		goto b
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+80))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, d, l1, l8, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	J = Fn16981(m, l8, c+8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+44))
	m.StepsLeft = b - 1
	K = m.T0[F].(func(*base.Module, int32, float64, float64) float64)(m, l0, J, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16983(m, l8, K)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 1
	goto e
}
func Fn18054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, t, u, v, k, w, l, x, n, e, y, f, o, p, z int32
	var q, A, B, r, C, g, h, D, E, F, G, i, j, H, I, J int32
	var K, c int32
	var L, N int64
	d = 0
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	if L != N {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != t {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if u != v {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if k&1 != 0 {
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if l&1 != 0 {
		c = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = base.I32_extend16_s(k)
	if n < 0 {
		goto e
	}
	e = n >> 5
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = base.I32_extend16_s(l)
	if f < 0 {
		goto g
	}
	o = f >> 5
h:
	if e != o {
		c = d
		goto b
	}
	p = l0 + 16
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f&2 != 0 {
		goto i
	}
	q = z
j:
	A = *(*int32)(unsafe.Add(a, uint32(p)+16))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if B&2 != 0 {
		goto k
	}
	r = A
l:
	m.StepsLeft = b - 1
	C = Fn23700(m, r, q, e<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(C == 0) == 0 {
		c = d
		goto b
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h != 0 {
		goto n
	}
	if g != 0 {
		goto a
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if j != 0 {
		goto p
	}
	if i != 0 {
		goto a
	}
	c = 1
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if w&1 != 0 {
		goto m
	}
	goto a
e:
	e = x
	goto f
g:
	o = y
	goto h
i:
	q = l1 + 22
	goto j
k:
	r = l0 + 22
	goto l
n:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, h, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto a
	}
	goto o
c:
	m.StepsLeft = b
	return 0
p:
	if i == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, j, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	m.StepsLeft = b
	return J
}
func Fn18076(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, c, h, r, d, i, D, s, t, j, e, k, E, l, F, n int32
	var u, v, G, w, x, f, g, H, I, y, z, A int32
	var o, p, B, q int64
	if l0 < 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	o = l0
	c = 512
	h = l1
e:
	r = 0
	if base.B2i32(c == r)|base.B2i32(o == 0) != 0 {
		e = h
		k = base.B2i32(c != r)
		goto a
	}
	p = o
	d = c - 1
	i = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 10
	q = base.I64_div_s(p, B)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(p-q*B))+uint32(_consts[114]))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(D)
	s = 0
	t = base.B2i32(d != s)
	j = i + 2
	if d == s {
		e = j
		k = t
		goto a
	}
	if q != 0 {
		p = q
		d = d - 1
		i = j
		goto f
	}
	e = j
	k = t
a:
	if k == 0 {
		n = e
		goto g
	}
	l = e
h:
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(F)
	n = l
g:
	u = 2
	v = n - u
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if G == 45 {
		goto i
	}
	w = 0
j:
	x = l1 + w
	if uint32(x) < uint32(v) {
		goto k
	}
b:
	m.StepsLeft = b
	return (n - l1) >> 1
d:
	E = 48
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(E)
	l = l1 + 2
	goto h
c:
	C = 45
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(C)
	o = 0 - l0
	c = 511
	h = l1 + 2
	goto e
i:
	w = u
	goto j
k:
	f = v
	g = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(H)
	y = 2
	z = f - y
	A = g + y
	if uint32(A) < uint32(z) {
		f = z
		g = A
		goto l
	}
	goto b
	goto b
}
func Fn18145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, l, h, n, o, d, p, q, r, b, s, t, g, i, u, v int32
	var w, x, e int32
	var j, y, z, A, k int64
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < l {
		e = f
		goto a
	}
	if l2 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = c - 1
	d = m.T0[o].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < q {
		e = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < r {
		goto d
	}
	m.StepsLeft = c - 1
	b = Fn18120(m, l0, 64, l3)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 43748560
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	j = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	y = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g + 32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i <= u {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	w = *(*int32)(unsafe.Add(a, uint32(v)+40))
	m.StepsLeft = c - 1
	A = m.T0[w].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	c = m.StepsLeft
	k = A
f:
	m.StepsLeft = c - 1
	Fn18113(m, b, k)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	e = b
a:
	m.StepsLeft = c
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	m.StepsLeft = c
	return 0
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	k = z + base.I64_extend_i32_s(i)
	goto f
}
func Fn18252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, n, o, p, q, r, s, t, u, i, v, w, e, x, y int32
	var z, A, B, d, C, f, D, E, j, c, k, F, G, H, I, J int32
	var K, L, g, N, O, P, Q, R, S int32
	_, _ = s, K
	if l1 != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
f:
	h = 46124328
	n = *(*int32)(unsafe.Add(a, _consts[115]))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[115]))
	if o != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if p == 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[115]))
	if r != 0 {
		goto c
	}
	s = 46120644
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = h
	*(*int32)(unsafe.Add(a, _consts[118])) = t
	*(*int32)(unsafe.Add(a, _consts[115])) = h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	e = Fn18200(m, i, 10034, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y <= 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	d = Fn15493(m, 8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < E {
		c = l1
		goto d
	}
	j = l1
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	c = j
d:
	k = 46124352
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[119]))
	if G != 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if H == 0 {
		goto n
	}
o:
	J = *(*int32)(unsafe.Add(a, _consts[119]))
	if J != 0 {
		goto e
	}
	K = 46120644
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = k
	*(*int32)(unsafe.Add(a, _consts[120])) = L
	*(*int32)(unsafe.Add(a, _consts[119])) = k
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if N != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn15752(m, g, d, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
q:
	if c != 0 {
		goto r
	}
g:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(q)
	goto i
a:
	m.StepsLeft = b
	return
j:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 43752540
	f = 0
	if l1 != 0 {
		c = f
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D <= 0 {
		j = f
		goto m
	}
	c = f
	goto d
n:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(I)
	goto o
p:
	m.StepsLeft = b - 1
	Fn15753(m, g, d, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto q
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn18473(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, e, n, g, o, c, p, h, q, r, s, t, u, v int32
	var w, x, y, z, A, B, j, i, C, D int32
	var f int64
	_, _ = u, z
	k = m.G0
	d = k - 112
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < l {
		goto b
	}
	if l1 == int64(-9223372036854775807-1) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if j < 0 {
		goto d
	}
	i = j >> 5
e:
	m.StepsLeft = b - 1
	Fn18068(m, l2, l1, l3, i, 0, l4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18474(m, l0, i, l3, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = d + 112
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	e = Fn17929(m, l0+368, 1, l4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn16970(m, d+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d))) = 43709456
	m.StepsLeft = b - 1
	c = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 43711492
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(h)
	m.StepsLeft = b - 1
	Fn16933(m, c, int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16991(m, g, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, g, l3, d, l4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn16977(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto g
d:
	i = B
	goto e
}
func Fn18885(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Q, c, r, R, s, e, S, t, i, T, u, f, j, v, U int32
	var k, w, x, y, l, g, z, V, A, B, h, C, W, X, D, E int32
	var Y, n, F, G, H, o, I, Z, J, K, aa, L, ab, ac, N, ad int32
	var ae, p, O, af, q, P int32
	_, _, _ = W, ab, ad
	d = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	r = 39
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < d {
		goto e
	}
	e = s >> 5
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if t&2 != 0 {
		goto g
	}
	i = S
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = base.I32_extend16_s(t)
	if u < 0 {
		goto i
	}
	f = u >> 5
j:
	if d < f {
		goto k
	}
	j = f
l:
	v = 0
	U = m.G0
	k = U - 16
	m.G0 = k
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(r)
	w = f - j
	if e < w {
		goto m
	}
	x = w
n:
	y = 0
	if y <= e {
		goto o
	}
	l = y
p:
	if l <= 0 {
		h = v
		goto a
	}
	g = i + j<<1
	z = l << 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if r == V {
		goto r
	}
	A = 2
	B = z - A
	if B != 0 {
		g = g + A
		z = B
		goto q
	}
	h = v
a:
	m.G0 = k + 16
	if h != 0 {
		goto s
	}
	C = -1
t:
	if C < 0 {
		goto u
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if D&1 != 0 {
		goto v
	}
	E = D & 30
w:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(E)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < 0 {
		goto x
	}
	F = n >> 5
y:
	if F <= 0 {
		goto b
	}
	G = 0
	H = n
	o = d
	I = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H&2 != 0 {
		goto A
	}
	J = Z
B:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J+o))))
	if K == 39 {
		goto C
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(K)
	N = 0
	m.StepsLeft = b - 1
	ad = Fn15588(m, l1, c+14, N, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	p = N
d:
	O = I + 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto D
	}
	P = q >> 5
E:
	if O < P {
		G = p
		H = q
		o = o + 2
		I = O
		goto z
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	e = R
	goto f
g:
	i = l0 + 6
	goto h
i:
	f = T
	goto j
k:
	j = d
	goto l
m:
	x = e
	goto n
o:
	l = x
	goto p
r:
	h = g
	goto a
s:
	C = (h - i) >> 1
	goto t
u:
	m.StepsLeft = b - 1
	W = Fn15589(m, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
v:
	E = 2
	goto w
x:
	F = Y
	goto y
A:
	J = l0 + 6
	goto B
C:
	if G == 0 {
		p = 1
		goto d
	}
	aa = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aa)
	L = 0
	m.StepsLeft = b - 1
	ab = Fn15588(m, l1, c+12, L, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	p = L
	goto d
D:
	P = af
	goto E
}
func Fn18915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	i := m.StepsLeft
	a := m.M
	var n, u, Q, v, w, R, o, p, S, q, x, d, y, z, A, f int32
	var b, T, U, V, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, ag int32
	var j, C, D, r, c, ah, E, F, g, G, H, I, ai, k, e, J int32
	var aj, K, L, h, ak, N, l, O, P, s, t int32
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	u = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if v < n {
		goto g
	}
	w = v >> 5
h:
	if w <= l2 {
		t = u
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if o < 0 {
		goto i
	}
	p = o >> 5
j:
	if uint32(p) <= uint32(l2) {
		f = 65535
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o&2 != 0 {
		goto k
	}
	q = S
l:
	x = q + l2<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if d&63488 != 55296 {
		f = d
		goto b
	}
	if d&1024 == 0 {
		goto m
	}
	if l2 <= 0 {
		f = d
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(x-2))))
	if A&64512 != 55296 {
		f = d
		goto b
	}
	f = d + A<<10 - 56613888
b:
	b = f
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	if b == T {
		c = n
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if U == b {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if V == b {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+996))
	if W == b {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	if X == b {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	if Y == b {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if Z == b {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	if aa == b {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+1016))
	if ab == b {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+1020))
	if ac == b {
		goto w
	}
	if uint32(b) <= 55295 {
		goto x
	}
	if uint32(b) <= 65535 {
		goto y
	}
	if 1114111 < uint32(b) {
		j = 4876
		goto c
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[121]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+af<<1)+uint32(_consts[122]))))
	j = b&31 + ag<<2
c:
	C = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(C)%32))+uint32(_consts[122]))))
	if 704 <= uint32(D) {
		goto z
	}
	r = int32(uint32(D)>>6) - C
A:
	if 9 < uint32(r) {
		t = u
		goto d
	}
	c = r
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	F = base.I32_extend16_s(E)
	if F < 0 {
		goto B
	}
	g = F >> 5
C:
	if l2 < g {
		goto D
	}
	G = g
E:
	H = 0
	if H <= l2 {
		goto F
	}
	I = H
G:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E&2 != 0 {
		goto H
	}
	k = ai
I:
	e = I
	J = 2
J:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if e < g {
		goto K
	}
	if 0 <= g {
		s = e
		goto e
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(k+e<<1))))
	if K == 0 {
		s = e
		goto e
	}
	L = K
L:
	h = e + 1
	if L&64512 != 55296 {
		l = h
		goto f
	}
	if h == g {
		l = h
		goto f
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(k+h<<1))))
	if ak&64512 == 56320 {
		goto M
	}
	N = h
N:
	l = N
f:
	O = 1
	P = J - O
	if O < P {
		e = l
		J = P
		goto J
	}
	s = l
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = s - l2
	t = c
d:
	m.StepsLeft = i
	return t
g:
	w = Q
	goto h
i:
	p = R
	goto j
k:
	q = l1 + 6
	goto l
m:
	y = l2 + 1
	if y == p {
		f = d
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(q+y<<1))))
	if z&64512 != 56320 {
		f = d
		goto b
	}
	b = d<<10 + z - 56613888
	goto n
o:
	c = 1
	goto a
p:
	c = 2
	goto a
q:
	c = 3
	goto a
r:
	c = 4
	goto a
s:
	c = 5
	goto a
t:
	c = 6
	goto a
u:
	c = 7
	goto a
v:
	c = 8
	goto a
w:
	c = 9
	goto a
x:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[122]))))
	j = b&31 + ad<<2
	goto c
y:
	if uint32(b) < 56320 {
		goto O
	}
	B = 0
P:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+B)+uint32(_consts[122]))))
	j = b&31 + ae<<2
	goto c
O:
	B = 640
	goto P
z:
	r = -1
	goto A
B:
	g = ah
	goto C
D:
	G = l2
	goto E
F:
	I = G
	goto G
H:
	k = l1 + 6
	goto I
K:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(k+e<<1))))
	L = aj
	goto L
M:
	N = e + 2
	goto N
}
func Fn19002(m *base.Module, l0 float64, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, E, F, w, c, R, q, r, S, T, U, V, h, W, s float64
	var t, X, Y, Z, aa, i, G, H, I, k, ab, ac, ad, ae, u, f float64
	var g, d, x, e, J, K, af, ag, L, N, y, v, O float64
	var ah, l, z, ai, aj, n, A, ak, al, o, B, am, j, p, P int32
	var Q int64
	C = base.F64_mul(base.F64_add(l0, float64(-2.4478915e+06)), float64(0.017202791632524146))
	D = float64(6.283185307179586)
	E = float64(-6.283185307179586)
	F = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(C, D)), E), C), float64(4.87650757829735)), float64(-4.935239984568769))
	w = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(F, D)), E), F)
	*(*float64)(unsafe.Add(b, uint32(l2))) = w
	c = w
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = m.G0
	l = ah - 16
	m.G0 = l
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(z) <= 1072243195 {
		goto h
	}
	if 2146435072 <= uint32(z) {
		h = base.F64_sub(c, c)
		goto a
	}
	m.StepsLeft = a - 1
	ai = Fn23617(m, c, l)
	b = m.M
	a = m.StepsLeft
	q = *(*float64)(unsafe.Add(b, uint32(l)+8))
	r = *(*float64)(unsafe.Add(b, uint32(l)))
	switch ai&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	m.StepsLeft = a - 1
	S = Fn23616(m, r, q)
	b = m.M
	a = m.StepsLeft
	h = S
a:
	m.G0 = l + 16
	aj = m.G0
	n = aj - 16
	m.G0 = n
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto l
	}
	if 2146435072 <= uint32(A) {
		goto m
	}
	m.StepsLeft = a - 1
	ak = Fn23617(m, c, n)
	b = m.M
	a = m.StepsLeft
	s = *(*float64)(unsafe.Add(b, uint32(n)+8))
	t = *(*float64)(unsafe.Add(b, uint32(n)))
	switch ak&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	m.StepsLeft = a - 1
	X = Fn23618(m, t, s, 1)
	b = m.M
	a = m.StepsLeft
	i = X
b:
	m.G0 = n + 16
	G = float64(-0.016713)
	H = base.F64_sub(base.F64_add(base.F64_mul(i, G), c), w)
	I = base.F64_sub(c, base.F64_div(H, base.F64_add(base.F64_mul(h, G), float64(1))))
	if base.F64_gt(base.F64_abs(H), float64(1e-05)) != 0 {
		c = I
		goto g
	}
	k = base.F64_mul(I, float64(0.5))
	al = m.G0
	o = al - 16
	m.G0 = o
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if uint32(B) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(B) {
		goto r
	}
	m.StepsLeft = a - 1
	am = Fn23617(m, k, o)
	b = m.M
	a = m.StepsLeft
	ac = *(*float64)(unsafe.Add(b, uint32(o)))
	ad = *(*float64)(unsafe.Add(b, uint32(o)+8))
	m.StepsLeft = a - 1
	ae = Fn23642(m, ac, ad, am&1)
	b = m.M
	a = m.StepsLeft
	u = ae
d:
	m.G0 = o + 16
	f = base.F64_mul(u, float64(1.016855026112798))
	Q = base.I64_reinterpret_f64(f)
	j = base.I32_wrap_i64(int64(uint64(Q)>>32)) & 2147483647
	if 1141899264 <= uint32(j) {
		goto s
	}
	if uint32(j) <= 1071382527 {
		goto t
	}
	g = base.F64_abs(f)
	if uint32(j) <= 1072889855 {
		goto u
	}
	if uint32(j) <= 1073971199 {
		goto v
	}
	d = base.F64_div(float64(-1), g)
	p = 3
c:
	x = base.F64_mul(d, d)
	e = base.F64_mul(x, x)
	J = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	K = base.F64_mul(x, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(j) <= 1071382527 {
		goto w
	}
	P = p << 3
	af = *(*float64)(unsafe.Add(b, uint32(P)+uint32(_consts[123])))
	ag = *(*float64)(unsafe.Add(b, uint32(P)+uint32(_consts[124])))
	L = base.F64_sub(af, base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_add(J, K)), ag), d))
	if Q < 0 {
		goto x
	}
	N = L
y:
	y = N
e:
	v = y
f:
	O = base.F64_add(base.F64_add(v, v), float64(4.935239984568769))
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(O, float64(6.283185307179586))), float64(-6.283185307179586)), O)
	m.StepsLeft = a
	return
h:
	if uint32(z) < 1044816030 {
		h = float64(1)
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn23616(m, c, float64(0))
	b = m.M
	a = m.StepsLeft
	h = R
	goto a
k:
	m.StepsLeft = a - 1
	V = Fn23618(m, r, q, 1)
	b = m.M
	a = m.StepsLeft
	h = V
	goto a
j:
	m.StepsLeft = a - 1
	U = Fn23616(m, r, q)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(U)
	goto a
i:
	m.StepsLeft = a - 1
	T = Fn23618(m, r, q, 1)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(T)
	goto a
l:
	if uint32(A) < 1045430272 {
		i = c
		goto b
	}
	m.StepsLeft = a - 1
	W = Fn23618(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	i = W
	goto b
m:
	i = base.F64_sub(c, c)
	goto b
p:
	m.StepsLeft = a - 1
	aa = Fn23616(m, t, s)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(aa)
	goto b
o:
	m.StepsLeft = a - 1
	Z = Fn23618(m, t, s, 1)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(Z)
	goto b
n:
	m.StepsLeft = a - 1
	Y = Fn23616(m, t, s)
	b = m.M
	a = m.StepsLeft
	i = Y
	goto b
q:
	if uint32(B) < 1044381696 {
		u = k
		goto d
	}
	m.StepsLeft = a - 1
	ab = Fn23642(m, k, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	u = ab
	goto d
r:
	u = base.F64_sub(k, k)
	goto d
s:
	if base.F64_ne(f, f) != 0 {
		y = f
		goto e
	}
	v = base.F64_copysign(float64(1.5707963267948966), f)
	goto f
t:
	if 1044381696 <= uint32(j) {
		d = f
		p = -1
		goto c
	}
	y = f
	goto e
u:
	if !(uint32(j) <= 1072037887) {
		d = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		p = 1
		goto c
	}
	d = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	p = 0
	goto c
v:
	d = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	p = 2
	goto c
w:
	v = base.F64_sub(d, base.F64_mul(d, base.F64_add(J, K)))
	goto f
x:
	N = base.F64_neg(L)
	goto y
}
func Fn19266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, u, v, w, x, y, h, z, A, B, i, j, C, D, E int32
	var k, F, G, c, l, n, H, e int32
	var d, o, I, p, J, q, r, K, s, L, t int64
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+645)) = uint8(g)
	m.StepsLeft = b - 1
	f = Fn19238(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < v {
		e = g
		goto a
	}
	if l1 != 3 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	if base.B2i32(x != y)|base.B2i32(f < h) != 0 {
		i = h
		goto c
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+645)) = uint8(z)
	m.StepsLeft = b - 1
	A = Fn19238(m, l0, 3, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = b
		return A
	}
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return e
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+644)))
	if j != base.B2i32(i <= f) {
		goto e
	}
	c = f
	l = j
f:
	if l&255 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if n != H {
		goto h
	}
	d = base.I64_extend_i32_s(n) - 1
	o = 400
	if 0 <= d {
		goto i
	}
	p = 1
	J = base.I64_div_s(d+p, o)
	q = J - p
j:
	r = 100
	if 0 <= d {
		goto k
	}
	s = 1
	L = base.I64_div_s(d+s, r)
	t = L - s
l:
	switch l1 - 4 {
	case 0:
		goto m
	default:
		e = c
		goto a
	case 2:
		goto n
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	i = w
	goto c
e:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+645)) = uint8(C)
	m.StepsLeft = b - 1
	D = Fn19238(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = 0
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < F {
		e = k
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+644)))
	c = D
	l = G
	goto f
g:
	m.StepsLeft = b
	return c
h:
	m.StepsLeft = b
	return c
i:
	I = base.I64_div_s(d, o)
	q = I
	goto j
k:
	K = base.I64_div_s(d, r)
	t = K
	goto l
m:
	e = c + 14
	goto a
n:
	m.StepsLeft = b
	return c + base.I32_wrap_i64(t-q) - 2
}
func Fn19479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, an, g, ao, y, ap, aq, ar, as, at, z, h, e, d, au, av int32
	var A, aw, B, ax, C, n, ay, o, D, az, E, aA, p, aB, aC, F int32
	var aD, G, k, H, i, aE, j, aF, I, aG, aH, J, aI, aJ, K, aK int32
	var aL, L, aM, aN, N, c, O, aO, aP, aQ, P, q, Q, aR, R, r int32
	var s, aS, aT, S, T, U, V, W, X, aU, t, Y, u, Z, aa, ab int32
	var aV, ac, ad, ae, af, aW, v, ag, w, ah, ai, aj, aX, x, ak, aY int32
	var aZ, al, a0, a1, a2, a3, a4, a5, a6, a7, a8, am, f int32
	l = 0
	an = m.G0
	g = an - 16
	m.G0 = g
	if l0 == l1 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 4
	ap = *(*int32)(unsafe.Add(a, uint32(ao-y)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar-y)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if base.B2i32(aq == at) == 0 {
		f = l
		goto b
	}
	z = 524
	h = l0 + z
	e = l1 + z
	d = 0
	if h == e {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au != av {
		c = d
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if A&1 != 0 {
		goto f
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if B&1 != 0 {
		c = d
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = base.I32_extend16_s(A)
	if C < 0 {
		goto g
	}
	n = C >> 5
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = base.I32_extend16_s(B)
	if o < 0 {
		goto i
	}
	D = o >> 5
j:
	if n != D {
		c = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o&2 != 0 {
		goto k
	}
	E = az
l:
	m.StepsLeft = b - 1
	aA = Fn15619(m, l0+532, E, n)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		c = d
		goto a
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(h)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if p != aB {
		c = d
		goto a
	}
	if p <= 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+72))
	F = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+72))
	G = *(*int32)(unsafe.Add(a, uint32(aD)))
	k = 0
	H = p
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != G {
		goto o
	}
p:
	N = H - 1
	if N != 0 {
		k = k + 16
		H = N
		goto n
	}
e:
	c = 1
a:
	if c == 0 {
		f = l
		goto b
	}
	O = 320
	aO = *(*int32)(unsafe.Add(a, uint32(l1+O)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+O)+32))
	m.StepsLeft = b - 1
	aQ = Fn23706(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aQ == 0) == 0 {
		f = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	q = 0
	Q = base.B2i32(P == q)
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+660))
	R = base.B2i32(aR == q)
	if Q|R != 0 {
		f = base.B2i32(Q^R == q)
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(P)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+660))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if s != aT {
		f = r
		goto b
	}
	S = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	if s <= 0 {
		goto d
	}
	T = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	V = 12
	W = g + V
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+28))
	t = X * V
	Y = X
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = Y + 1
	if aU <= u {
		ac = 0
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(U)))
	aa = 12
	ab = t + aa
	aV = *(*int32)(unsafe.Add(a, uint32(Z+t+aa)))
	if aV < 0 {
		t = ab
		Y = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	ac = ab + Z
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+660))
	ae = g + 8
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	v = af * 12
	ag = af
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = ag + 1
	if aW <= w {
		x = 0
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ad)))
	ai = 12
	aj = v + ai
	aX = *(*int32)(unsafe.Add(a, uint32(ah+v+ai)))
	if aX < 0 {
		v = aj
		ag = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = w
	x = aj + ah
u:
	ak = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ak != aY {
		f = r
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	m.StepsLeft = b - 1
	al = Fn15723(m, aZ, ak)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	a3 = Fn15723(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, al, a3)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if a7 == 0 {
		f = r
		goto b
	}
	am = T - 1
	if am != 0 {
		T = am
		goto q
	}
d:
	f = 1
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aw&1 != 0 {
		goto m
	}
	c = d
	goto a
g:
	n = ax
	goto h
i:
	D = ay
	goto j
k:
	E = l1 + 538
	goto l
o:
	i = k + G
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	j = k + F
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if aE != aF {
		c = d
		goto a
	}
	I = 4
	aG = *(*int32)(unsafe.Add(a, uint32(i+I)))
	aH = *(*int32)(unsafe.Add(a, uint32(j+I)))
	if aG != aH {
		c = d
		goto a
	}
	J = 8
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(i+J))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(j+J))))
	if aI != aJ {
		c = d
		goto a
	}
	K = 10
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(i+K))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(j+K))))
	if aK != aL {
		c = d
		goto a
	}
	L = 12
	aM = *(*int32)(unsafe.Add(a, uint32(i+L)))
	aN = *(*int32)(unsafe.Add(a, uint32(j+L)))
	if aM != aN {
		c = d
		goto a
	}
	goto p
c:
	m.StepsLeft = b
	return 0
}
func Fn19586(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, x, h, y, i, z, c, g, j, A, k, l, B, n, o, p int32
	var q, C, D, r, d, e, s, t, E, u, F, v, G, w, H, I int32
	var J int32
	f = 0
	m.StepsLeft = a - 1
	Fn16610(m, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y != h {
		goto e
	}
	c = l0 + 48
	g = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch j - 6 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if j != 1 {
		goto b
	}
	r = g
h:
	d = r
	e = 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = s - 16
	m.StepsLeft = a - 1
	Fn16610(m, t)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = s - 8
	F = *(*int32)(unsafe.Add(b, uint32(u)))
	if F == 0 {
		goto i
	}
	if d|e == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	w = Fn19569(m, d, e, t, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(u)))
	m.StepsLeft = a - 1
	Fn19190(m, I, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	d = g
	e = D
	goto c
d:
	m.StepsLeft = a - 1
	Fn691(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = h
	o = f
	p = f
	q = 0
	goto d
b:
	k = 1
	m.StepsLeft = a - 1
	l = Fn708(m, c, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		d = g
		e = l
		goto c
	}
	n = 9
	o = c
	p = k
	q = 35
	goto d
g:
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	r = A
	goto h
i:
	v = 0
	m.StepsLeft = a - 1
	Fn4521(m, v, 8553925, v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn19654(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, c, n, o, p, q, h, r, s, t, f, u, v, i, w int32
	var j, d, e, x, k, y int32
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
	q = *(*int32)(unsafe.Add(a, _consts[125]))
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
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn16610(m, f-32)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if v == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(f-20)))
	if j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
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
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8538631, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(f-16)))
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(y)
	goto b
g:
	base.MemoryCopy(m, k, j, d)
	goto h
}
func Fn19656(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, c, o, p, q, r, i, s, t, u, j, v, f, k, w int32
	var x, y, z, A, B, g, d, e, C, l, D int32
	h = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	m.StepsLeft = b - 1
	Fn16610(m, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if q == 8 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b - 1
	s = Fn729(m, p, i, 8849953, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn16610(m, j-32)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if f == 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
	g = 9059171
g:
	m.StepsLeft = b - 1
	d = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(D)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = l0 + 16
	goto d
e:
	k = 0
	m.StepsLeft = b - 1
	Fn4521(m, k, 8538631, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(z)+32))
	g = B
	goto g
h:
	base.MemoryCopy(m, l, g, d)
	goto i
}
func Fn19833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, l, s, t, n, u, e, f, v, w, x, g, h, o, p int32
	var i, y, q, z, j, d, A, B, C, D, k int32
	_ = v
	r = m.G0
	c = r - 16
	m.G0 = c
	l = l0 + 220
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s)+1110)))
	n = t - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+224)))
	if e < 0 {
		goto d
	}
	f = e >> 5
e:
	if f < l1 {
		goto b
	}
	o = e
	p = f
f:
	i = l1 - 1
	if uint32(i) < uint32(p) {
		goto g
	}
	j = 65535
h:
	if j != n&65535 {
		k = j
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+308)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if uint32(A) <= uint32(d) {
		goto i
	}
	B = d + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(B)
	m.StepsLeft = b - 1
	Fn15752(m, l0+140, 0, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15641(m, l, i, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = d
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
d:
	f = u
	goto e
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(n)
	m.StepsLeft = b - 1
	v = Fn15588(m, l, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+224)))
	if g < 0 {
		goto j
	}
	h = g >> 5
k:
	if h < l1 {
		goto b
	}
	o = g
	p = h
	goto f
a:
	m.StepsLeft = b
	return 0
j:
	h = x
	goto k
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if o&2 != 0 {
		goto l
	}
	q = y
m:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1+q))))
	j = z
	goto h
l:
	q = l0 + 226
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65565
	k = 0
	goto c
}
func Fn19859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, n, o, p, q, r, h, i, e, f, g, s, t int32
	var j, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = w, y, A, C
	k = m.G0
	c = k - 272
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn15493(m, 84)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(h)
	i = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	e = c + 208
	f = c + 144
	g = c + 80
	m.StepsLeft = b - 1
	Fn19736(m, q, e, f, g, c+79)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11519572
	j = c + 12
	m.StepsLeft = b - 1
	Fn19737(m, e, f, g, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19860(m, l0, j, e, f, g, d, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn15607(m, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn15607(m, g)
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
	C = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = c + 272
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
}
func Fn19870(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, j, k, o, e, p, q, r, f, s, t, u, l, g int32
	var v, w, x, h, y, z, A, B, n, C int32
	c = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < 0 {
		goto d
	}
	if c != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	if 0 <= o {
		g = k
		goto a
	}
	e = k
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e <= p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+40))
	m.StepsLeft = b - 1
	f = m.T0[r].(func(*base.Module, int32, int32) int32)(m, d, e-1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if f < 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(f) < 65536 {
		goto h
	}
	l = -2
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u + l
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return -1
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g < v {
		goto j
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(C)
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	e = i
	goto f
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	g = j
	goto a
c:
	m.StepsLeft = b
	return 0
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	m.StepsLeft = b
	return -1
h:
	l = -1
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+40))
	m.StepsLeft = b - 1
	h = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if h < 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < 65536 {
		goto l
	}
	n = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B + n
	m.StepsLeft = b
	return h
k:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	m.StepsLeft = b
	return -1
l:
	n = 1
	goto m
}
func Fn20123(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, c, k, r, s, t, u, l, h, j, n, v, i, w, x, y int32
	var z, b, A, B, C, D, E, F, G, H, o, e, I, f, g, J int32
	var p, K int32
	q = m.G0
	c = q - 144
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 127
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	m.StepsLeft = d - 1
	Fn16620(m, k-16)
	a = m.M
	d = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	l = k + -64
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == 0 {
		goto f
	}
	j = c + 15
	n = c + 8
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v <= 0 {
		goto g
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < b {
		goto h
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	m.StepsLeft = d - 1
	g = Fn5030(m, f&-8+24)
	a = m.M
	d = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	p = g + 16
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(K)
d:
	m.G0 = c + 144
	m.StepsLeft = d
	return
e:
	m.StepsLeft = d - 1
	Fn689(m)
	a = m.M
	d = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto d
	}
b:
	m.StepsLeft = d
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
g:
	i = int32(*(*int8)(unsafe.Add(a, uint32(h)+61)))
	if i <= 0 {
		goto k
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if x < i {
		goto l
	}
	if i != 0 {
		goto m
	}
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+61)))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(z)
	goto c
k:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(w)
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = 8
	goto c
m:
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	base.MemoryCopy(m, c+16, y, i)
	goto n
h:
	if uint32(b) <= 31 {
		goto o
	}
	if uint32(b+128) <= 8 {
		goto p
	}
	if uint32(b-65536) <= 34 {
		goto q
	}
	if b&-32 == 65792 {
		goto r
	}
	if uint32(b-66048) <= 13 {
		goto s
	}
	if uint32(b-66304) <= 21 {
		goto t
	}
	if uint32(b-66560) <= 8 {
		goto u
	}
	if b&-2 == 66816 {
		goto v
	}
	o = 8809306
w:
	e = o
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	m.StepsLeft = d - 1
	Fn20108(m, l, b, 8522161, c)
	a = m.M
	d = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[126])))
	e = A
	goto a
p:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[127])))
	e = B
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[128])))
	e = C
	goto a
r:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[129])))
	e = D
	goto a
s:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[130])))
	e = E
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[131])))
	e = F
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[132])))
	e = G
	goto a
v:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[133])))
	o = H
	goto w
i:
	base.MemoryCopy(m, p, c+16, f)
	goto j
}
func Fn20346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, o, i, p, q, d, e, f, g, h, j, r, s, t int32
	var u, v, w, k, x, y int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	i = l1 << 2
	m.StepsLeft = c - 1
	p = Fn20312(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	d = l0
	e = l1
	f = i - 4
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	m.StepsLeft = c - 1
	Fn20559(m, -1, 13299, l2)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	m.StepsLeft = c - 1
	v = Fn20312(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
f:
	k = 4
	d = d + k
	e = e - 1
	f = f - k
	goto c
e:
	j = 16711935
	*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_rotr(h, int32(24))&j | base.I32_rotr(h&j, int32(8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 4
	goto f
}
func Fn20356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, i, o, p, f, g, h, d, e, q, r, s, t int32
	var u, v, w, x, y, j, z, A int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	i = l1 << 2
	m.StepsLeft = c - 1
	o = Fn20312(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	f = l0
	g = l1
	h = i - 4
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(e) <= 1114111 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
	m.StepsLeft = c - 1
	Fn20559(m, e, 13309, l2)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	m.StepsLeft = c - 1
	x = Fn20312(m, l2, b+12, b+8, h)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
f:
	j = 4
	f = f + j
	g = g - 1
	h = h - j
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(e)
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	r = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	s = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 4
	goto f
}
func Fn20357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, i, o, p, f, g, h, d, e, q, r, s, t int32
	var u, v, w, x, y, j, z, A int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	i = l1 << 2
	m.StepsLeft = c - 1
	o = Fn20312(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	f = l0
	g = l1
	h = i - 4
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(e) <= 1114111 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
	m.StepsLeft = c - 1
	Fn20559(m, e, 13310, l2)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	m.StepsLeft = c - 1
	x = Fn20312(m, l2, b+12, b+8, h)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
f:
	j = 4
	f = f + j
	g = g - 1
	h = h - j
	goto c
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	r = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	s = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 4
	goto f
}
func Fn20696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, n, d, G, H, h, o, I, p, J, e, k, i, K int32
	var q, r, s, t, j, u, v, L, w, N, f, x, y, O, P, Q int32
	var R, S, z, A, B, T, l, U, V, C, D, W, g int32
	_ = K
	E = m.G0
	c = E - 160
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = F
g:
	m.StepsLeft = b - 1
	d = Fn1587(m, n, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H == 0 {
		A = 0
		goto c
	}
	h = -1
	o = d + 16
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	p = Fn12136(m, o, h, 8, c+152, c+156, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p != 0 {
		A = p
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+152))
	k = c + 16
	if 100 <= e {
		goto h
	}
	i = 0
	K = base.B2i32(e < i)
	if e < i {
		goto i
	}
	q = 1
j:
	if e < i {
		goto k
	}
	r = 11092069
l:
	s = q
	t = r
m:
	j = t
	u = s + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u - 1
	if v <= 0 {
		goto o
	}
	m.StepsLeft = b - 1
	L = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	w = L + j + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if N != 0 {
		j = w
		u = v
		goto n
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	P = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8522498, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R&64 != 0 {
		g = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	z = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		D = h
		goto d
	}
	g = h
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return g
d:
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = D
	goto b
c:
	B = *(*int32)(unsafe.Add(a, _consts[135]))
	if B != 0 {
		goto q
	}
e:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = A
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		g = l
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		g = l
		goto b
	}
	D = l
	goto d
f:
	n = l1
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	s = e - 100
	t = 11085008
	goto m
i:
	q = i - e
	goto j
k:
	r = 11089552
	goto l
o:
	f = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+f))))
	if x == 0 {
		goto s
	}
	if f != 127 {
		goto t
	}
	y = 127
u:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(k+y))) = uint8(O)
	goto p
t:
	*(*uint8)(unsafe.Add(a, uint32(k+f))) = uint8(x)
	f = f + 1
	goto r
s:
	y = f
	goto u
q:
	m.StepsLeft = b - 1
	Fn12132(m, B)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20866(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, V, W, i, X, A, Y, Z, aa, ab, ac, ad, ae, e int32
	var c, q, r, af, j, B, h, ag, s, t, C, D, f, k, ah, ai int32
	var E, g, l, aj, ak, al, F, am, G, an, H, I, n, ao, ap, u int32
	var J, aq, ar, v, w, as, K, x, L, o, p, at, N, au, av, O int32
	var y, P, z, Q, R, S int32
	_, _ = ad, aq
	T = m.G0
	d = T - 32
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 24
	m.StepsLeft = b - 1
	V = Fn728(m, U, 8838992, d+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if V == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(i-48)))
	if X == -1 {
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i-39))))
	if Z&1 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(i-16)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q <= 47 {
		goto m
	}
n:
	j = c + 16
	B = d + 28
	h = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = base.B2i32(ag == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(j+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		g = h
		goto a
	}
	C = r - s
	D = 10
	if base.B2i32(D < C)|base.B2i32(C == D)&base.B2i32(51 <= t) != 0 {
		g = h
		goto a
	}
	f = t - 48
	k = s + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	if r == k {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	E = (ai - 48) & 255
	if 9 < uint32(E) {
		g = h
		goto a
	}
	f = f*10 + E
	k = k + 1
	goto o
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
k:
	A = 0
	m.StepsLeft = b - 1
	Fn4521(m, A, 8767551, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	ad = Fn545(m, ac, 0, 8969492, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	goto b
g:
	if R != 0 {
		goto q
	}
	S = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto s
	}
	v = J
t:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w+(as|v)<<2)))
	if K == -1 {
		goto h
	}
	x = K + w
	L = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if L == c {
		z = x
		goto i
	}
	o = x
	p = L
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(at != v) != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != au {
		goto j
	}
	m.StepsLeft = b - 1
	av = Fn23700(m, p+16, c+16, N)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		z = o
		goto i
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if O == -1 {
		goto h
	}
	y = O + w
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P != c {
		o = y
		p = P
		goto u
	}
	z = y
i:
	Q = z
v:
	R = Q
	goto g
m:
	if q != 45 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((af-58)&255) < 246 {
		goto c
	}
	goto n
w:
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj&4 != 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = G + (an|l)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto e
	}
	n = I + G
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if l == ao {
		goto z
	}
A:
	H = n + 12
	goto y
a:
	goto w
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah == 45 {
		goto B
	}
	if f < 0 {
		g = h
		goto a
	}
C:
	g = 1
	goto a
B:
	if f-1 < 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - f
	goto C
D:
	R = u
	goto g
f:
	goto D
e:
	u = 0
	goto f
x:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ak) <= uint32(l) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = al + l<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if am != 0 {
		u = F
		goto f
	}
	goto e
z:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ap == 0 {
		u = n
		goto f
	}
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn4536(m, c)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = ar
	goto t
h:
	Q = 0
	goto v
q:
	S = 3
	goto r
}
func Fn20868(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, t, u, g, v, i, w, c, e, x, h, f, j, k int32
	var y, z, A, l, n, B, C, D, o, E, F, G, H, p, q int32
	_, _ = z, C
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	t = Fn728(m, s, 8621711, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g-48)))
	if v == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 1
	if uint32(e) < uint32(int32(uint32(c)>>(uint(e)%32))&e+c&e+int32(uint32(c)>>2)&e+int32(uint32(c)>>3)&e) {
		goto d
	}
	h = g - 40
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 1
	k = 0
	if base.B2i32(f&j == k)|c&j == k {
		goto e
	}
	l = 8
	n = 0
	if base.B2i32(f&l == n)|c&l == n {
		goto f
	}
	o = 256
	if base.B2i32(c&o == 0)|f&o != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(g-16)))
	m.StepsLeft = b - 1
	Fn4617(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	p = G
	q = H
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = q&65535 | p&-65536
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8767551, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8844748, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	z = Fn524(m, y, 8701611, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	C = Fn524(m, B, 8701561, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	p = f
	q = c
	goto h
}
func Fn21049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, n, g, h, o, i, e, j, v, w, f, c, x, k, p int32
	var y, z, A, B, C, D, q, E, F, G, H, l, I, r, s, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = n
	i = n
	j = 1
	g = h
	o = i
	e = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(e-1) < uint32(v) {
		goto d
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	t = s
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w != 0 {
		goto f
	}
	l = o
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 1
	h = l + (I<<(uint(r)%32)&8^24)*e
	i = l
	j = e + r
	g = h
	o = i
	e = j
	goto c
f:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if p&65280 != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	A = Fn21039(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	if A == 0 {
		t = -1
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = H
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn4420(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, n, o, p, c, e, q, d, r, j, s, t, u, f, v int32
	var g, w, x, y, z, h, A, B, k, C, D, E int32
	var F int64
	i = 46102712
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	o = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	p = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	c = o
	e = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (C - k) >> 4
	m.StepsLeft = b - 1
	D = Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if j == s {
		goto e
	}
	f = j
f:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	g = v + 16
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if x == g {
		goto g
	}
	h = g
h:
	F = *(*int64)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = F
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = B + 16
b:
	c = c + (n<<1&8 ^ 24)
	e = e - 1
	goto c
e:
	m.StepsLeft = b - 1
	Fn4694(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[1]))
		f = u
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4694(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	h = z
	goto h
}
func Fn21108(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, z, f, j, k, A, B, C, D, l, n, o, p int32
	var q, g, d, r, E, F, h, s, t, u, G, i, v, H, e, I int32
	var J int64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	y = Fn728(m, x, 8621711, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= f {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	Fn701(m, B, 1, 8708112, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(j-12)))
	l = D & 2
	n = 0
	if l != 0 {
		goto g
	}
	o = 4
h:
	if l != 0 {
		goto i
	}
	p = 0
j:
	q = k + p
	g = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	if base.B2i32(d == r)|base.B2i32(f <= g) == r {
		goto l
	}
	if d == 0 {
		goto m
	}
	h = d + 8
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s&65280 == 0 {
		e = h
		goto c
	}
	if s&255 == 10 {
		goto n
	}
	i = h
o:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	e = i
c:
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l1))) = J
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j-24)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f < A {
		goto f
	}
	goto e
g:
	o = n
	goto h
i:
	p = 4
	goto j
l:
	q = d + o
	g = g + 1
	goto k
m:
	E = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	Fn701(m, E, 1, 8453563, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if G == 0 {
		e = u
		goto c
	}
	i = u
	goto o
}
func Fn21189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, n, f, o, p, g, q, h, r, s, c, t, i, u int32
	var d, v, j, w int32
	e = 3
	if l2&e == e {
		goto c
	}
	if l2&1 != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if j&65280 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	k = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if n != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn747(m, l0, 8802967, 4, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = l1 + 16
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn747(m, l0, 8392062, 8, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto h
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if i&65280 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	m.StepsLeft = b
	return
}
func Fn21373(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_, _ = r, t
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if e&4 != 0 {
		goto e
	}
	if l0 == 44642384 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
f:
	m.StepsLeft = c
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(f) <= uint32(b) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(g) <= uint32(b) {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(b) < uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = b
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	y = x & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(y)
	goto g
c:
	n = *(*int32)(unsafe.Add(a, _consts[139]))
	if n != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = c - 1
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if k == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn21357(m, d, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = b
	goto a
b:
	m.StepsLeft = c
	return
i:
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = c - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 46129364
	s = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = s - p
	t = 46129400
	u = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = u - 1
	goto j
}
func Fn21401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, l, n, o, p, d, q, f, r, s, g, h, i, e, t, j int32
	var k, u, v, w, x, y, z, A int32
	if l1 != 0 {
		goto d
	}
	c = -336
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	if l != 0 {
		goto f
	}
g:
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	if n != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	if o != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	if p != 0 {
		goto l
	}
m:
	c = c + 48
	goto e
b:
	m.StepsLeft = b
	return A
a:
	A = 0
	goto b
d:
	d = -348
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(f == 0)|base.B2i32(f != r) != 0 {
		j = f
		k = r
		goto c
	}
	s = 1
	g = l1 + s
	h = q + s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	t = 1
	if e == i {
		g = g + t
		h = h + t
		goto o
	}
	j = e
	k = i
c:
	if j-k != 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	if w == 0 {
		goto q
	}
	y = w
r:
	if l2 != 0 {
		goto s
	}
	z = y
t:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))) = z
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = l
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = n
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = o
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = p
	goto m
p:
	u = 12
	v = d + u
	if v != 0 {
		d = v
		goto n
	}
	A = u
	goto b
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))) = x
	y = x
	goto r
s:
	z = l2
	goto t
}
func Fn21453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, c, k, l, u, v, n, w, o, x, y, z, A, p, g int32
	var q, B, C, D, E, r, F, G, H, I, h, d int32
	var s, i, e, j, J int64
	_ = D
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == f {
		d = f
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if 252 < uint32((u-4)&255) {
		d = f
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	v = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	n = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, c+8)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	i = base.I64_extend32_s(s)
	e = i * base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	if n != 0 {
		d = n
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j == e {
		d = 0
		goto a
	}
	if e < j {
		goto c
	}
	if e < i+j {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	g = base.I32_wrap_i64(s)
	if g != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+40))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, q, 5, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int64) int32)(m, r, p, g, J-i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	h = H
g:
	if h != 0 {
		d = h
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int64) int32)(m, o, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = z
	goto g
e:
	base.MemoryFill(m, p, int32(0), g)
	goto f
}
func Fn21495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, f, g, o, h, p, q, i, j, r, s, k, e, t int32
	var u, v, w, x, y, d int32
	var z, A int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+16)) = uint16(n)
	if 2147483390 < uint32(l2) {
		d = 7
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+48)))
	A = int64(*(*uint32)(unsafe.Add(a, uint32(f)+36)))
	if uint64(z*A) < uint64(base.I64_extend_i32_u(l2)+base.I64_extend_i32_u(l1)) {
		goto d
	}
	h = l2 + 8
	p = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if h <= p {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn21415(m, l3, h, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if j != 0 {
		d = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = s
f:
	m.StepsLeft = b - 1
	e = Fn21538(m, l0, l1, l2, k, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if e == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if w&144 == 0 {
		goto h
	}
c:
	m.StepsLeft = b - 1
	Fn21472(m, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = e
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 88161
	*(*int32)(unsafe.Add(a, uint32(c))) = 8571027
	g = 11
	m.StepsLeft = b - 1
	Fn21352(m, g, 8808890, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		d = g
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+16)) = uint16(q)
	i = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	k = i
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(u+l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = l2
	v = 16
	*(*uint16)(unsafe.Add(a, uint32(l3)+16)) = uint16(v)
	d = 0
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if x == 0 {
		d = e
		goto a
	}
	goto c
	goto c
}
func Fn21516(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, l, n, o, p, e, q, f, r, s, h, t, i, u, c, g int32
	var j, k, v, w int32
	_ = v
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	if uint32(l) <= 239 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if e != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if f != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = s + 1
a:
	m.StepsLeft = d - 1
	h = Fn21528(m, b, 240)
	a = m.M
	d = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h != 0 {
		c = h
		goto c
	}
h:
	m.StepsLeft = d
	return 0
c:
	base.MemoryFill(m, c+104, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != 0 {
		goto i
	}
j:
	j = b + 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	k = 0
	m.StepsLeft = d - 1
	v = Fn21529(m, c, 8, k, 1, k)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = d
	return c
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u + 1
	c = i
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if n == 0 {
		goto k
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if p == 0 {
		goto a
	}
	goto h
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o + 1
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = q
	i = e
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = r
	i = f
	goto d
b:
	m.StepsLeft = d
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 8
	goto j
}
func Fn21570(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var h, i, y, z, j, k, l, n, o, p, q, c, A, B, d, e int32
	var r, C, D, s, f, t, u, v, w, g, E, x int32
	h = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if i != 0 {
		goto d
	}
	k = l0 + 444
	l = l0 + 448
e:
	n = 46129756
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == 0 {
		f = n
		goto a
	}
	p = l
	q = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != -1458796171 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))))
	if e == r {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[154]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[154]))))
	if C != D {
		goto b
	}
i:
	d = d + 1
	goto g
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	z = base.I32_rem_u_s(int32(-1458796171), y)
	j = i + z<<3
	k = j
	l = j + 4
	goto e
a:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = 20
	if t != 0 {
		goto j
	}
	v = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != 0 {
		goto l
	}
c:
	m.StepsLeft = b
	return
m:
	f = n
	goto a
b:
	s = q - 1
	if s != 0 {
		p = c
		q = s
		goto f
	}
	goto m
h:
	if e != 0 {
		goto i
	}
	f = c
	goto a
j:
	v = t + h*u - u
	goto k
l:
	g = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+152)) = uint8(E)
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x != 0 {
		g = x
		goto n
	}
	goto c
	goto c
}
func Fn21605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, k, l, c, f, n, o, p, g, q, h, i, j int32
	_ = o
	d = l1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if k != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[156]))
	m.StepsLeft = a - 1
	g = m.T0[p].(func(*base.Module, int32, int32) int32)(m, e, 511)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g < 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(d)
	j = g
d:
	m.StepsLeft = a
	return j
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(d)
	l = m.G0
	c = l - 48
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn23539(m, e, c+44, 62909712, 62909716, 1)
	b = m.M
	a = m.StepsLeft
	if f == -1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	o = Fn23537(m, f, n, 0)
	b = m.M
	a = m.StepsLeft
f:
	m.G0 = c + 48
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, _consts[17])) = 44
	goto f
b:
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[17]))
	switch h - 2 {
	case 0, 4, 8, 18, 25, 44, 71:
		j = 5
		goto d
	default:
	case 61:
		i = 3
		goto g
	}
	i = 3850
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = h
	m.StepsLeft = a
	return i
}
func Fn21684(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bz, r, aC, bA, bB, aD, aE, bC, bD, aF, bE, bF, bG, bH, bI, bJ int32
	var aG, bK, aH, aI, v, H, aJ, I, aK, J, K, aL, w, aM, aN, L int32
	var N, O, aO, aP, c, P, x, g, k, aQ, bL, Q, R, l, h, y int32
	var bM, S, e, z, bN, T, U, V, aR, aS, aT, aU, s, W, aV, bO int32
	var bP, aW, n, aX, A, X, Y, Z, bQ, bR, aa, aY, aZ, ab, a0, a1 int32
	var B, ac, a2, ad, a3, ae, af, a4, C, a5, a6, ag, ah, ai, a7, a8 int32
	var d, aj, D, i, o, a9, bS, ak, al, p, j, E, bT, am, f, F int32
	var bU, an, ao, ap, ba, bb, bc, bd, t, aq, be, bV, bW, bf, q, bg int32
	var G, ar, as, at, bX, bY, au, bh, bi, av, bj, u int32
	var bk, aw, bl, ax, bm, ay, bn, bo, bp, bq, br, az, bs, aA, bt, aB int64
	var bu, bv, bw, bx, bZ, by int64
	bz = m.G0
	r = bz - 16
	m.G0 = r
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if aC&1024 == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(b, uint32(l0)))
	bB = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aD = bA + bB
	if aD <= 0 {
		goto r
	}
	aE = aD
s:
	m.StepsLeft = a - 1
	bC = Fn21415(m, l0, aE, 1)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto e
	}
	if bC != 0 {
		by = 0
		goto t
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aF != 0 {
		goto u
	}
v:
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = bG + bH
	bI = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	bJ = bI & 63999
	*(*uint16)(unsafe.Add(b, uint32(l0)+16)) = uint16(bJ)
d:
	m.StepsLeft = a - 1
	aG = Fn21509(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto e
	}
	aH = aG & 2
	if aG <= 0 {
		goto w
	}
	a1 = 8
	if aH != 0 {
		u = a1
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ac = r + 8
	a2 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	a3 = 0
	br = 0
	ae = 1
	if ad == ae {
		goto x
	}
	af = 3 - ad
	a4 = a2 & -2
	if a4 <= af {
		ah = af
		ai = a3
		goto f
	}
	C = af
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(B+C))))
	a6 = base.B2i32(a5 != 0)
	if a5 != 0 {
		ah = C
		ai = a6
		goto f
	}
	ag = C + 2
	if ag < a4 {
		C = ag
		goto y
	}
	ah = ag
	ai = a6
f:
	a7 = 1
	a8 = ah ^ a7
	d = 2
	aj = ai
	D = B + ad&a7
z:
	i = B + a8
	if uint32(i) <= uint32(D) {
		p = D
		j = ae
		goto g
	}
	o = D
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[157]))))
	if bS&1 != 0 {
		goto B
	}
	switch a9 - 43 {
	case 0:
		goto C
	default:
		al = o
	case 2:
		goto D
	}
h:
	p = al
	j = ae
g:
	if uint32(i) <= uint32(p) {
		f = p
		goto i
	}
	E = p
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bT != 48 {
		f = E
		goto i
	}
	am = E + d
	if uint32(am) < uint32(i) {
		E = am
		goto E
	}
	f = am
i:
	if uint32(i) <= uint32(f) {
		goto F
	}
	F = 0
	az = br
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*int8)(unsafe.Add(b, uint32(F+f))))
	an = bU - 48
	if uint32(an) <= 9 {
		goto H
	}
	ap = F
	aA = az
I:
	ba = base.B2i32(uint32(an) < 10)
	if 0 <= aA {
		bb = ba
		bc = ap
		aB = aA
		goto j
	}
	if j != 0 {
		goto J
	}
	bt = int64(-9223372036854775807 - 1)
K:
	bd = ba
	t = ap
	bv = bt
L:
	*(*int64)(unsafe.Add(b, uint32(ac))) = bv
	if t|base.B2i32(p != f) == 0 {
		goto M
	}
	if bd|aj != 0 {
		q = aj
		goto b
	}
	aq = t + f
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = 1
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(bV)+uint32(_consts[157]))))
	if bW&be == 0 {
		q = be
		goto b
	}
	bf = aq + d
	if uint32(bf) < uint32(i) {
		aq = bf
		goto N
	}
	q = 0
b:
	bg = d * 19
	if uint32(t) < uint32(bg) {
		av = q
		goto k
	}
	if uint32(bg) < uint32(t) {
		goto O
	}
	G = 0
	ar = f
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[158]))))
	bX = base.B2i32(as != at)
	if bX == 0 {
		goto Q
	}
R:
	if as != at {
		goto S
	}
	bY = int32(*(*int8)(unsafe.Add(b, uint32(f+d*18))))
	au = bY - 56
T:
	if au < 0 {
		av = q
		goto k
	}
	if j != 0 {
		goto U
	}
	bw = int64(-9223372036854775807 - 1)
V:
	*(*int64)(unsafe.Add(b, uint32(ac))) = bw
	if j != 0 {
		goto W
	}
	bh = q
X:
	if au != 0 {
		goto Y
	}
	bi = bh
Z:
	av = bi
k:
	bj = av
aa:
	if bj != 0 {
		u = a1
		goto a
	}
ab:
	bZ = *(*int64)(unsafe.Add(b, uint32(r)+8))
	by = bZ
t:
	*(*int64)(unsafe.Add(b, uint32(l0))) = by
	u = 4
a:
	m.G0 = r + 16
	m.StepsLeft = a
	return u
r:
	if aC&16 == 0 {
		goto d
	}
	aE = 1
	goto s
e:
	m.StepsLeft = a
	return 0
u:
	bE = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	base.MemoryFill(m, bE+bF, int32(0), aF)
	goto v
w:
	aI = 8
	if aH != 0 {
		u = aI
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	H = r + 8
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	aK = 0
	bk = 0
	J = 1
	if I == J {
		goto ac
	}
	K = 3 - I
	aL = aJ & -2
	if aL <= K {
		N = K
		O = aK
		goto l
	}
	w = K
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(v+w))))
	aN = base.B2i32(aM != 0)
	if aM != 0 {
		N = w
		O = aN
		goto l
	}
	L = w + 2
	if L < aL {
		w = L
		goto ad
	}
	N = L
	O = aN
l:
	aO = 1
	aP = N ^ aO
	c = 2
	P = O
	x = v + I&aO
ae:
	g = v + aP
	if uint32(g) <= uint32(x) {
		l = x
		h = J
		goto m
	}
	k = x
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aQ)+uint32(_consts[157]))))
	if bL&1 != 0 {
		goto ag
	}
	switch aQ - 43 {
	case 0:
		goto ah
	default:
		R = k
	case 2:
		goto ai
	}
n:
	l = R
	h = J
m:
	if uint32(g) <= uint32(l) {
		e = l
		goto o
	}
	y = l
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bM != 48 {
		e = y
		goto o
	}
	S = y + c
	if uint32(S) < uint32(g) {
		y = S
		goto aj
	}
	e = S
o:
	if uint32(g) <= uint32(e) {
		goto ak
	}
	z = 0
	aw = bk
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(*(*int8)(unsafe.Add(b, uint32(z+e))))
	T = bN - 48
	if uint32(T) <= 9 {
		goto am
	}
	V = z
	ax = aw
an:
	aR = base.B2i32(uint32(T) < 10)
	if 0 <= ax {
		aS = aR
		aT = V
		ay = ax
		goto p
	}
	if h != 0 {
		goto ao
	}
	bm = int64(-9223372036854775807 - 1)
ap:
	aU = aR
	s = V
	bo = bm
aq:
	*(*int64)(unsafe.Add(b, uint32(H))) = bo
	if s|base.B2i32(l != e) == 0 {
		goto ar
	}
	if aU|P != 0 {
		n = P
		goto c
	}
	W = s + e
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = 1
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(bO)+uint32(_consts[157]))))
	if bP&aV == 0 {
		n = aV
		goto c
	}
	aW = W + c
	if uint32(aW) < uint32(g) {
		W = aW
		goto as
	}
	n = 0
c:
	aX = c * 19
	if uint32(s) < uint32(aX) {
		ab = n
		goto q
	}
	if uint32(aX) < uint32(s) {
		goto at
	}
	A = 0
	X = e
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[158]))))
	bQ = base.B2i32(Y != Z)
	if bQ == 0 {
		goto av
	}
aw:
	if Y != Z {
		goto ax
	}
	bR = int32(*(*int8)(unsafe.Add(b, uint32(e+c*18))))
	aa = bR - 56
ay:
	if aa < 0 {
		ab = n
		goto q
	}
	if h != 0 {
		goto az
	}
	bp = int64(-9223372036854775807 - 1)
aA:
	*(*int64)(unsafe.Add(b, uint32(H))) = bp
	if h != 0 {
		goto aB
	}
	aY = n
aC:
	if aa != 0 {
		goto aD
	}
	aZ = aY
aE:
	ab = aZ
q:
	a0 = ab
aF:
	if a0 <= 1 {
		goto ab
	}
	u = aI
	goto a
ac:
	aP = aJ
	c = 1
	P = aK
	x = v
	goto ae
ag:
	Q = k + c
	if uint32(Q) < uint32(g) {
		k = Q
		goto af
	}
	R = Q
	goto n
ah:
	R = k + c
	goto n
ai:
	l = k + c
	h = 0
	goto m
p:
	if h != 0 {
		goto aG
	}
	bn = 0 - ay
aH:
	aU = aS
	s = aT
	bo = bn
	goto aq
ak:
	aS = 1
	aT = 0
	ay = bk
	goto p
am:
	bl = base.I64_extend_i32_u(T) + aw*10
	U = z + c
	if uint32(e+U) < uint32(g) {
		z = U
		aw = bl
		goto al
	}
	V = U
	ax = bl
	goto an
ao:
	bm = 9223372036854775807
	goto ap
aG:
	bn = ay
	goto aH
ar:
	n = -1
	goto c
at:
	if h != 0 {
		goto aI
	}
	bq = int64(-9223372036854775807 - 1)
aJ:
	*(*int64)(unsafe.Add(b, uint32(H))) = bq
	a0 = 2
	goto aF
av:
	if uint32(A) < 17 {
		A = A + 1
		X = X + c
		goto au
	}
	goto aw
ax:
	aa = (base.I32_extend8_s(Y) - base.I32_extend8_s(Z)) * 10
	goto ay
az:
	bp = 9223372036854775807
	goto aA
aB:
	aY = 3
	goto aC
aD:
	aZ = 2
	goto aE
aI:
	bq = 9223372036854775807
	goto aJ
x:
	a8 = a2
	d = 1
	aj = a3
	D = B
	goto z
B:
	ak = o + d
	if uint32(ak) < uint32(i) {
		o = ak
		goto A
	}
	al = ak
	goto h
C:
	al = o + d
	goto h
D:
	p = o + d
	j = 0
	goto g
j:
	if j != 0 {
		goto aK
	}
	bu = 0 - aB
aL:
	bd = bb
	t = bc
	bv = bu
	goto L
F:
	bb = 1
	bc = 0
	aB = br
	goto j
H:
	bs = base.I64_extend_i32_u(an) + az*10
	ao = F + d
	if uint32(f+ao) < uint32(i) {
		F = ao
		az = bs
		goto G
	}
	ap = ao
	aA = bs
	goto I
J:
	bt = 9223372036854775807
	goto K
aK:
	bu = aB
	goto aL
M:
	q = -1
	goto b
O:
	if j != 0 {
		goto aM
	}
	bx = int64(-9223372036854775807 - 1)
aN:
	*(*int64)(unsafe.Add(b, uint32(ac))) = bx
	bj = 2
	goto aa
Q:
	if uint32(G) < 17 {
		G = G + 1
		ar = ar + d
		goto P
	}
	goto R
S:
	au = (base.I32_extend8_s(as) - base.I32_extend8_s(at)) * 10
	goto T
U:
	bw = 9223372036854775807
	goto V
W:
	bh = 3
	goto X
Y:
	bi = 2
	goto Z
aM:
	bx = 9223372036854775807
	goto aN
}
func Fn21782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, g, ao, ap, z, c, k, A, aq, l, ar, B, C, D, E, F int32
	var G, H, n, I, d, o, J, as, p, at, K, L, N, O, P, Q int32
	var R, q, au, h, av, S, r, T, U, s, t, u, V, W, X, v int32
	var Y, i, j, aw, Z, ax, ay, az, aA, aB, aC, aa, w int32
	var ab, x, ac, ad, ae, af, ag, aD, e, ah, y, ai, aj, ak, al, am int64
	var aE, f int64
	an = m.G0
	g = an - 16
	m.G0 = g
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	z = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z & 255
	if z < 0 {
		goto g
	}
h:
	I = int32(*(*int8)(unsafe.Add(a, uint32(l4)+1)))
	if 0 <= I {
		goto i
	}
	d = l4 + 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	J = o & 255
	if 0 <= o {
		goto j
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= p {
		goto k
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ah = base.I64_extend_i32_u(K) & 255
	if 0 <= K {
		f = ah
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	y = 255
	ai = base.I64_extend_i32_u(L)&y ^ (base.I64_extend_i32_u(o)&y<<14 ^ base.I64_extend_i32_u(p)&y<<7 ^ ah<<21) ^ 270548992
	if 0 <= L {
		f = ai
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	aj = base.I64_extend_i32_u(N)&255 ^ ai<<7 ^ 16384
	if 0 <= N {
		f = aj
		goto a
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	ak = base.I64_extend_i32_u(O)&255 ^ aj<<7 ^ 16384
	if 0 <= O {
		f = ak
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	al = base.I64_extend_i32_u(P)&255 ^ ak<<7 ^ 16384
	if 0 <= P {
		f = al
		goto a
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	am = base.I64_extend_i32_u(Q)&255 ^ al<<7 ^ 16384
	if 0 <= Q {
		f = am
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = aE | am<<8 ^ 32768
a:
	if 4294967296 <= uint64(f) {
		goto l
	}
	R = base.I32_wrap_i64(f)
m:
	q = R
c:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = q
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = au
n:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(av)+28))
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r < h {
		goto o
	}
	T = h
p:
	U = base.I32_div_s(T-13, int32(2))
	s = 0
	if U == s {
		i = s
		goto d
	}
	t = l2 + ao
	u = l4 + ap
	V = U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if W == X {
		goto r
	}
	i = W - X
d:
	if i != 0 {
		goto s
	}
	j = r - h
t:
	if j == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC != 0 {
		goto v
	}
	aa = j
w:
	w = aa
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return w
g:
	c = l2 + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	A = k & 255
	if 0 <= k {
		goto x
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= l {
		goto y
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ab = base.I64_extend_i32_u(B) & 255
	if 0 <= B {
		e = ab
		goto b
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	x = 255
	ac = base.I64_extend_i32_u(C)&x ^ (base.I64_extend_i32_u(k)&x<<14 ^ base.I64_extend_i32_u(l)&x<<7 ^ ab<<21) ^ 270548992
	if 0 <= C {
		e = ac
		goto b
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	ad = base.I64_extend_i32_u(D)&255 ^ ac<<7 ^ 16384
	if 0 <= D {
		e = ad
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	ae = base.I64_extend_i32_u(E)&255 ^ ad<<7 ^ 16384
	if 0 <= E {
		e = ae
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	af = base.I64_extend_i32_u(F)&255 ^ ae<<7 ^ 16384
	if 0 <= F {
		e = af
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ag = base.I64_extend_i32_u(G)&255 ^ af<<7 ^ 16384
	if 0 <= G {
		e = ag
		goto b
	}
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = aD | ag<<8 ^ 32768
b:
	if 4294967296 <= uint64(e) {
		goto z
	}
	H = base.I32_wrap_i64(e)
A:
	n = H
f:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = n
	goto h
x:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = aq&127<<7 | A
	goto f
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = l&255 | (A<<7&16256 | ar&127<<14)
	goto f
z:
	H = -1
	goto A
i:
	h = I & 255
	goto n
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = as&127<<7 | J
	goto c
k:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = p&255 | (J<<7&16256 | at&127<<14)
	goto c
l:
	R = -1
	goto m
o:
	T = r
	goto p
r:
	v = 1
	Y = V - v
	if Y != 0 {
		t = t + v
		u = u + v
		V = Y
		goto q
	}
	i = s
	goto d
s:
	j = i
	goto t
u:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	if uint32(aw) < 2 {
		w = 0
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	az = Fn21705(m, l3, l2, Z, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto D
	}
	w = az
	goto e
B:
	m.StepsLeft = b - 1
	Fn21719(m, l5, l4, Z)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		goto C
	}
D:
	m.StepsLeft = b
	return 0
v:
	aa = 0 - j
	goto w
}
func Fn21787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, z, A, k, c, B, C, D, E, d, e, l, n, f, F int32
	var o, p, g, q, r, s, t, G, H, I, J, h int32
	var u, K, v, w, x, i int64
	j = *(*int32)(unsafe.Add(a, _consts[159]))
	if j != 0 {
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if A != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l3
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = u
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = int64(*(*int32)(unsafe.Add(a, uint32(B)+192)))
	if K < u {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D < 3 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = E
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = base.I64_extend_i32_s(e)
	w = base.I64_rem_s(l3, v)
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == l {
		goto h
	}
	p = n
	g = l
i:
	if base.B2i32(w == 0)|g != 0 {
		h = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = base.I32_wrap_i64(w)
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = e - r
	if x < i+base.I64_extend_i32_s(s) {
		goto j
	}
	t = s
k:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int64) int32)(m, q, p+r, t, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = I
c:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b - 1
	y = m.T0[j].(func(*base.Module, int32) int32)(m, 201)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		h = 266
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	goto g
h:
	m.StepsLeft = b - 1
	f = Fn21363(m, v)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = f
	if f != 0 {
		goto l
	}
	o = 7
m:
	p = f
	g = o
	goto i
l:
	o = 0
	goto m
j:
	t = base.I32_wrap_i64(x - i)
	goto k
}
func Fn21808(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g int64
	var h, i, j, k, l, n, e, o, p, c, q, r, s, t, u, v int32
	var w, x, y, z, d, A, B, C, D, E, F, G, H, I, J, f int32
	_, _, _, _, _ = o, u, w, E, G
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	i = Fn21405(m, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 100 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	l = Fn21409(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b - 1
	o = Fn21409(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	f = l
	goto c
d:
	q = *(*int32)(unsafe.Add(a, _consts[139]))
	if q != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
h:
	r = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 46129364
	v = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = v - s
	w = 46129400
	x = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = x - 1
	goto i
f:
	A = *(*int32)(unsafe.Add(a, _consts[139]))
	if A != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
j:
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 46129364
	F = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = F - C
	G = 46129400
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = H - 1
	goto k
}
func Fn21938(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, o, b, f, d, p, q, i, j, k, r, l, s, t, u, n int32
	var g, v, w, x, y, z, e int32
	_ = t
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	if l1 == h {
		e = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & -134254609
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+248))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = p + q
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14183
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if f&524288 != 0 {
		goto b
	}
	k = 14182
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(r)+140))
	if l < i {
		goto d
	}
	m.StepsLeft = c - 1
	t = Fn21515(m, b+4, l1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n | f&134254608
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)+248))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = v - w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x | n&32784
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < y {
		e = 1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e = base.B2i32(0 < z)
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
b:
	k = j
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn21414(m, d, 8976897, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		e = 1
		goto a
	}
e:
	m.StepsLeft = c
	return 0
}
func Fn22072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, x, i, d, o, p, y, e, f, g, z, A, B, j, k, q int32
	var r, l, s, t, C, u, v, w, h, D, E, n int32
	c = 0
	if l1 < c {
		n = l1
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x&32 == 0 {
		n = l1
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 == 0 {
		h = c
		goto b
	}
	if 4 <= uint32(l1) {
		goto c
	}
	q = c
	r = c
d:
	l = r*12 + i + 10
	s = q
	t = l1 & 3
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	u = 1
	v = int32(uint32(C^-1)>>5)&u + s
	w = t - u
	if w != 0 {
		l = l + 12
		s = v
		t = w
		goto e
	}
	h = v
b:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i+l1*12)+10)))
	if D&32 == 0 {
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+36)))
	n = E + (l1 - h)
a:
	m.StepsLeft = a
	return base.I32_extend16_s(n)
c:
	d = i + 46
	o = c
	p = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(d-36))))
	e = -1
	f = 5
	g = 1
	z = int32(*(*uint16)(unsafe.Add(b, uint32(d-24))))
	A = int32(*(*uint16)(unsafe.Add(b, uint32(d-12))))
	B = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	j = int32(uint32(y^e)>>(uint(f)%32))&g + o + int32(uint32(z^e)>>(uint(f)%32))&g + int32(uint32(A^e)>>(uint(f)%32))&g + int32(uint32(B^e)>>(uint(f)%32))&g
	k = p + 4
	if l1&32764 != k {
		d = d + 48
		o = j
		p = k
		goto g
	}
	if l1&3 == 0 {
		h = j
		goto b
	}
	q = j
	r = k
	goto d
f:
	m.StepsLeft = a
	return base.I32_extend16_s(h)
}
func Fn22127(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, t, u, g, c, v, e, k, l, w, f, n, o int32
	var p, x, q, y, r, z, A, B, C, s, D, E int32
	h = 0
	if l0 == h {
		goto a
	}
	d = l0 + 60
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i == 0 {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	t = Fn22115(m, j, i, l1, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = g
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = l1 + 36
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if c|e == 0 {
		goto a
	}
	k = 0
	if base.B2i32(c == k)|base.B2i32(e == k) != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != w {
		goto b
	}
	if l <= 0 {
		goto a
	}
	f = 0
	n = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = c + f
	p = 16
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	q = f + e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	if x != y {
		goto b
	}
	r = 8
	z = *(*int32)(unsafe.Add(a, uint32(o+r)))
	A = *(*int32)(unsafe.Add(a, uint32(q+r)))
	m.StepsLeft = b - 1
	B = Fn22108(m, 0, z, A, -1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		goto b
	}
	s = n + 1
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if s < D {
		f = f + 16
		n = s
		goto g
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	goto d
c:
	m.StepsLeft = b
	return
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E | 33554432
	goto a
}
func Fn22129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, h, t, u, v, w, c, i, x, j, y, k, e, z, l int32
	var A, n, o, f, B, p, C, q, r, D, E, F int32
	var g int64
	d = l2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if d <= s {
		goto a
	}
	g = base.I64_extend_i32_u(d) * 9
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn21363(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	c = v
d:
	if c == 0 {
		goto e
	}
	i = base.I32_wrap_i64(g)
	if i != 0 {
		goto f
	}
g:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	j = x << 2
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	k = 2
	e = c + d<<(uint(k)%32)
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	l = z<<1 + k
	if l != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	n = 1
	o = d << (uint(n) % 32)
	f = e + o
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	p = B << (uint(n) % 32)
	if p != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	q = f + o
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if r != 0 {
		goto n
	}
o:
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = q
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+55)))
	F = E | 16
	*(*uint16)(unsafe.Add(a, uint32(l1)+55)) = uint16(F)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	t = Fn21377(m, h, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto d
	}
c:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 7
f:
	base.MemoryFill(m, c, int32(0), i)
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, c, y, j)
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, e, A, l)
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, f, C, p)
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, q, D, r)
	goto o
}
func Fn22135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, e, c, s, t, u, v, w, x, y, j, z, h, k int32
	var l, n, A int32
	var o, p, i, B, q, r, C int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = o + base.I64_extend_i32_s(g)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	i = p << 2
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(u) <= uint32(c) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(v) <= uint32(c) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(c) < uint32(w) {
		goto a
	}
	B = int64(*(*uint16)(unsafe.Add(a, uint32(e)+318)))
	if uint64(i) <= uint64(B) {
		h = c
		k = g
		goto c
	}
a:
	m.StepsLeft = b - 1
	x = Fn21378(m, e, c, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	j = x
g:
	if j == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	h = j
	k = z
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	if k <= 0 {
		goto b
	}
	l = h + base.I32_wrap_i64(o)<<2
	n = f + 24
	q = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	r = q + 1
	C = int64(*(*int32)(unsafe.Add(a, uint32(f))))
	if r < C {
		l = l + 4
		n = n + 48
		q = r
		goto i
	}
b:
	m.StepsLeft = b
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b
	return 2
d:
	m.StepsLeft = b - 1
	s = Fn21377(m, e, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = s
		goto g
	}
f:
	m.StepsLeft = b
	return 0
e:
	if 129 <= uint64(i) {
		goto a
	}
	h = c
	k = g
	goto c
}
func Fn22198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, e, r, j, s, t, u, k, c, l, v, f, w, x, y int32
	var z, d, A, g, h, n, B, C, o, p, D int32
	_ = x
	if l1 == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 176 {
		goto d
	}
	e = i
e:
	if e != 177 {
		goto f
	}
	j = l1
g:
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 2 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if u&16 != 0 {
		goto h
	}
	if l3 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = A + 8
	h = l2
	n = l3
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn21927(m, l0, B, h)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 1
	p = n - o
	if p != 0 {
		g = g + 16
		h = h + o
		n = p
		goto i
	}
c:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn21927(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	e = q
	goto e
f:
	if e != 139 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = r
	goto g
h:
	k = l3 - 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	l = Fn22099(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if w <= f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = z + f*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 81
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	x = Fn21529(m, c, 81, l, l2, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn22199(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var g, h, s, t, u, i, v, w, b, x, j, k, f, c, l, y int32
	var z, n, A, o, B, C, d, D, p, q int32
	var r, E, F int64
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	if g&4 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto b
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if r&E != 0 {
		goto a
	}
	u = g | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(u)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i < 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b = w + i*48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	j = x - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	if j&255 != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if k&4 != 0 {
		goto a
	}
	f = k
	c = b
	l = b + 10
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if h != 0 {
		goto e
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if F&r != 0 {
		goto a
	}
	if f&1024 != 0 {
		goto g
	}
	n = 4
h:
	A = n | f
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(A)
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	d = C + o*48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	p = D - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(p)
	if p&255 != 0 {
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if q&4 == 0 {
		f = q
		c = d
		l = d + 10
		goto d
	}
a:
	m.StepsLeft = e
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if t&1 == 0 {
		goto a
	}
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if z&1 == 0 {
		goto a
	}
	goto f
g:
	n = 512
	goto h
}
func Fn22216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, p, q, r, s, t, u, v, w, x, y, i, j, e, f, z int32
	var g, k, l, n, h, o, A, B, C, D, c int32
	d = 0
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if p <= q {
		goto e
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+22)))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if !(r <= s) {
		m.StepsLeft = b
		return 0
	}
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if uint32(u) <= uint32(t) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v != w {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if x != 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if y == 0 {
		goto c
	}
b:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if uint32(j) < uint32(i) {
		c = d
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+44)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if f-i <= e-j {
		c = d
		goto a
	}
	if e != 0 {
		goto f
	}
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if C&64 == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if D&64 == 0 {
		c = d
		goto a
	}
c:
	c = 1
a:
	m.StepsLeft = b
	return c
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = g - 1
	l = *(*int32)(unsafe.Add(a, uint32(z+k<<2)))
	if l != 0 {
		goto i
	}
d:
	if 1 < g {
		g = k
		goto h
	}
	goto g
i:
	n = f + 1
	h = f<<2 - 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n - 1
	if o <= 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	B = *(*int32)(unsafe.Add(a, uint32(A+h)))
	if B != l {
		n = o
		h = h - 4
		goto j
	}
	goto d
	goto d
}
func Fn22334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, g, f, r int64
	var k, s, t, u, v, c, d, h, w, x, l, e, y, z, A, B int32
	var n, C, D, E int32
	var i float64
	_, _ = B, D
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(k)+16)))
	if 0 <= s {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = v
e:
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	t = Fn21498(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto e
	}
h:
	m.StepsLeft = b
	return
f:
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if h&36 != 0 {
		goto i
	}
	if h&8 != 0 {
		goto j
	}
	if h&18 == 0 {
		g = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		g = j
		goto b
	}
	x = m.G0
	l = 16
	e = x - l
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	m.StepsLeft = b - 1
	B = Fn21510(m, y, e+8, z, A)
	a = m.M
	b = m.StepsLeft
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + l
	f = q
c:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	if 0 < f {
		goto a
	}
k:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	D = Fn21418(m, C, 8546832, -1, n, -1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto h
	}
a:
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = r + 1
	goto g
i:
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	f = p
	goto c
l:
	f = base.I64_trunc_sat_f64_s(i)
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	goto k
j:
	i = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(i, float64(-9.223372036854775e+18)) != 0 {
		g = int64(-9223372036854775807 - 1)
		goto b
	}
	if base.F64_gt(i, float64(9.223372036854775e+18)) == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 9223372036854775807
	goto a
}
func Fn22369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, W, c, X, C, i, D, E, Y, Z, aa, ab, j, ac, F, n int32
	var ad, G, ae, o, d, af, ag, k, ah, f, g, H, I, t, J, ai int32
	var u, p, K, aj, ak, al, q, v, w, L, N, h, r, O, x, P int32
	var am, y, z, an, Q, ao, ap, R, A, S, T, e, s, aq, ar, as int32
	var at int32
	var U, V, B int64
	l = 0
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	c = Fn22363(m, l0, W, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	C = 1
	if l1 != 2 {
		o = C
		d = l
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i == 0 {
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	E = 514
	if D&E != E {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if Y != 1 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = Z
i:
	if j == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ac != 36 {
		goto j
	}
	F = j + 1
k:
	m.StepsLeft = b - 1
	n = Fn21822(m, c, 0, F, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if uint32(n) < 4294967291 {
		goto l
	}
	G = 0
	if n == -2 {
		o = G
		d = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn21833(m, l0, j, n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	o = G
	d = l
d:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+d))))
	if ag&15 == 11 {
		goto m
	}
	B = 0
n:
	if o == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aq&144 != 0 {
		goto o
	}
	as = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(s))) = B
c:
	m.StepsLeft = b - 1
	Fn21858(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto h
f:
	if D&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aa = Fn21370(m, i, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	j = aa
	goto i
j:
	F = 8894816
	goto k
l:
	o = C
	d = n
	goto d
m:
	k = 0
	ah = m.G0
	f = ah - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g) <= uint32(d) {
		e = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+d))))
	t = int32(uint32(I) >> 4)
	if 192 <= uint32(I) {
		goto p
	}
	u = t
	p = 1
q:
	K = u & 255
	U = base.I64_extend_i32_u(p) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(u)&255)
	if uint64(U) <= uint64(base.I64_extend_i32_u(g)) {
		q = p
		v = K
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(U) <= uint64(base.I64_extend_i32_u(g-aj)) {
		q = p
		v = K
		goto e
	}
	e = k
a:
	m.G0 = f + 16
	B = base.I64_extend_i32_u(e)
	goto n
e:
	if q == 0 {
		e = k
		goto a
	}
	w = d + q
	L = w + v
	if uint32(L) <= uint32(w) {
		e = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	h = w
	r = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h+N))))
	x = int32(uint32(O) >> 4)
	if uint32(O) < 192 {
		goto s
	}
	if x != 12 {
		goto t
	}
	P = h + 1
	if uint32(g) <= uint32(P) {
		e = r
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P+N))))
	y = am
	z = 2
u:
	V = base.I64_extend_i32_u(z) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(y)&255)
	if uint64(base.I64_extend_i32_u(g)) < uint64(V) {
		goto v
	}
w:
	Q = y & 255
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	R = Q
	A = z
x:
	S = r + 1
	if A != 0 {
		goto y
	}
z:
	e = S - 1
	goto a
A:
	m.StepsLeft = b - 1
	ak = Fn21824(m, c, d, f+12, t)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = ak
	v = al
	goto e
p:
	if t != 12 {
		goto A
	}
	J = d + 1
	if uint32(g) <= uint32(J) {
		e = k
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J+H))))
	u = ai
	p = 2
	goto q
t:
	m.StepsLeft = b - 1
	ao = Fn21824(m, c, h, f+12, x)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = ap
	A = ao
	goto x
s:
	y = x
	z = 1
	goto u
v:
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(base.I64_extend_i32_u(g-an)) < uint64(V) {
		e = r
		goto a
	}
	goto w
y:
	T = h + A + R
	if uint32(T) < uint32(L) {
		h = T
		r = S
		goto r
	}
	goto z
o:
	m.StepsLeft = b - 1
	Fn21417(m, s, B)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn22375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, n, b, o, g, p, h, d, i, j, q, r, s, t, e, u int32
	var k, v, w, l, x, y, z int32
	_ = v
	f = 0
	n = m.G0
	b = n - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	g = Fn22363(m, l0, o, f)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto d
	}
e:
	m.G0 = b + 160
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 58
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	if l1 == h {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d == 0 {
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	j = 514
	if i&j != j {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if q != 1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = r
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9018235
	k = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	m.StepsLeft = c - 1
	v = Fn22376(m, b+12, 0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = c - 1
	Fn21852(m, b+32, l, l)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn21858(m, y)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = c - 1
	u = Fn23713(m, e)
	a = m.M
	c = m.StepsLeft
	k = u
	goto h
c:
	if i&1 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	s = Fn21370(m, d, 1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto f
}
func Fn22496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, i, o, p, c, q, f, j, r, s, t, k, u, v, g int32
	var h, w, x, y, l, z, A, B, C, D, E, F, G, H, e int32
	_, _, _ = s, C, G
	n = m.G0
	d = n - 16
	m.G0 = d
	i = l1 + 24
	m.StepsLeft = b - 1
	Fn22650(m, i, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22647(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if c != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if j == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if r != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn3171(m, j, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	k = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = k
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	v = u | k
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(v)
	g = 0
	m.StepsLeft = b - 1
	h = Fn3073(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = h
	if h == 0 {
		goto f
	}
	if c == 0 {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	z = Fn3181(m, h, c+16, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == l {
		e = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 16
	m.StepsLeft = b - 1
	C = Fn4496(m, l2, 0, 9004591, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = b - 1
	G = Fn4610(m, E+36, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = q
	goto e
f:
	m.StepsLeft = b - 1
	x = Fn5039(m, 8699681)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	e = -1
	goto b
}
func Fn22567(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, c, o, p, q, g, r, s, d, t, h, u, v, e, w int32
	var x, i, y, z, A, j, B, C, k, D, l, E int32
	_, _, _ = u, y, B
	f = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	p = Fn728(m, o, 9009303, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = *(*int32)(unsafe.Add(a, uint32(g-s)))
	if d == 0 {
		goto c
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if e&128|base.B2i32(w != 1) == 0 {
		goto d
	}
	if e&32 != 0 {
		goto e
	}
	if e&64 != 0 {
		goto f
	}
	k = 1
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	l = Fn22549(m, d, k, D, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	h = 0
	m.StepsLeft = b - 1
	u = Fn545(m, t, h, 8459427, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, _consts[161]))
	i = 0
	m.StepsLeft = b - 1
	y = Fn545(m, x, i, 8399472, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, _consts[161]))
	j = 0
	m.StepsLeft = b - 1
	B = Fn545(m, A, j, 8587931, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	k = 2
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto b
}
func Fn22781(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, i, s, t, j, u, v, w, k, f, x, g, l int32
	var n, y, h, c, d, z, o, A, B int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if e == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&12582912 == 4194304 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = k + 16
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = x
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto f
	}
	l = g - 1
	n = l + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != 92 {
		g = l
		goto e
	}
	h = n
g:
	if h != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8459948, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[163]))
	if s == t {
		goto i
	}
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
f:
	h = 0
	goto g
h:
	c = h - f
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(A)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, o, f, c)
	goto m
}
func Fn22881(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, c, k, l, g, n, o, w int32
	var f, d, e, x, p, y, z, A int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if h == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	n = g - 1
	o = n + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != 92 {
		g = n
		goto d
	}
	f = o
f:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8459948, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[163]))
	if t == u {
		goto i
	}
	goto k
e:
	f = 0
	goto f
g:
	d = k + l + (f ^ -1)
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(y)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, p, f+1, d)
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn22959(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, w, c, k, l, g, n, o int32
	var x, f, d, e, y, p, z, A, B int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if h == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	n = g - 1
	o = n + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x != 92 {
		g = n
		goto d
	}
	f = o
f:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8459948, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[163]))
	if t == u {
		goto i
	}
	goto k
e:
	f = 0
	goto f
g:
	d = k + l + (f ^ -1)
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(z)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, p, f+1, d)
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn22984(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, c, k, l, g, n, o, w int32
	var f, d, e, x, p, y, z, A int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if h == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+16))
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	n = g - 1
	o = n + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != 92 {
		g = n
		goto d
	}
	f = o
f:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8459948, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[163]))
	if t == u {
		goto i
	}
	goto k
e:
	f = 0
	goto f
g:
	d = f - k ^ -1 + l
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(y)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, p, f+1, d)
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn22996(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, k, l, n, e, g, o, h, p, q, r, s, d, i, t int32
	var j, u, v, w, x, y int32
	f = l0 - 16
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	switch k - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 7:
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	m.StepsLeft = a - 1
	Fn4698(m, l0-32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4411(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	j = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4982(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn22884(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn22727(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	if n&1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if g&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	h = o - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = h
	if h != 0 {
		goto d
	}
	if g&128 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn22726(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn23726(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
j:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn23136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, h, n, f, g, o, i, p, d, q, r, s, j, t int32
	var u, v, k, w int32
	m.StepsLeft = b - 1
	e = Fn23713(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if e != 0 {
		goto d
	}
e:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(n)
	if l5 != 0 {
		goto f
	}
	d = 0
g:
	m.StepsLeft = b - 1
	Fn23135(m, l0, l1, l2, l3, c, d, l6)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, h, l4, e)
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn23713(m, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5030(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	i = g + 16
	if f != 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f+i))) = uint8(p)
	d = g
	goto g
h:
	base.MemoryCopy(m, i, l5, f)
	goto i
}
func Fn23146(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, h, i, j, e, y, k, f, z, l, n, o, p, c int32
	var q, d, A, r, B, C, s, t, g, D, u, E int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = x - 72
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		goto d
	}
e:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8745873, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = e
f:
	m.StepsLeft = b - 1
	f = Fn23127(m, h, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	E = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		k = j
		goto f
	}
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	n = Fn23713(m, l)
	a = m.M
	b = m.StepsLeft
	o = 0
	if o < n {
		goto i
	}
	p = o
j:
	c = p
k:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 2 <= uint32(c) {
		goto l
	}
	if c != 0 {
		goto m
	}
	s = 46099648
n:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto b
	}
	g = t
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D&64 != 0 {
		goto p
	}
	u = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.StepsLeft = b
	return
h:
	c = 0
	goto k
i:
	p = n
	goto j
l:
	m.StepsLeft = b - 1
	d = Fn5044(m, c, 1, 24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if c != 0 {
		goto r
	}
s:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(B)
	g = d
	goto o
r:
	base.MemoryCopy(m, r, q, c)
	goto s
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	s = C<<2 + 46099712
	goto n
p:
	u = 6
	goto q
}
func Fn23207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, c, l, n, A, g, B, C, o, p, D, q, h, E, F int32
	var r, G, H, s, t, u, v, w, x, y, I, d, i, J, K, j int32
	var L, N, O, k, e, P, Q, R, S, T, U, V int32
	f = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn708(m, g, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto e
	}
	s = g
	t = o
	u = 4
j:
	v = 9
	w = u
	x = s
	y = t
k:
	m.StepsLeft = b - 1
	Fn691(m, v, y, 0, w, x)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if J == 8 {
		goto m
	}
	if i != 0 {
		k = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = O
	goto l
h:
	n = 1
	m.StepsLeft = b - 1
	Fn690(m, n, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		v = n
		w = 0
		x = f
		y = f
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	if l == 1 {
		goto c
	}
	h = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto p
	}
	r = 2
	m.StepsLeft = b - 1
	G = Fn715(m, h, c+12, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	s = h
	t = r
	u = 0
	goto j
i:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	q = C
	goto e
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	goto c
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if P&64 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	S = Fn733(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn23208(m, l1, q, U, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
f:
	e = 0
	goto g
r:
	e = k
	goto g
d:
	goto r
m:
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = K
	goto d
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L != 1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N != 0 {
		k = 0
		goto d
	}
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8827042, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, h, t, d, u, v, e, w, x, f int32
	var y, z, g, A, B, i, C, j, D, E, F, k, G, l, H, I int32
	n = m.G0
	c = n - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn23254(m, l1, 0, p, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn23254(m, l2, 0, r, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if t&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	base.MemoryCopy(m, d, v, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if w&64 != 0 {
		f = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	f = d
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = 0
	m.StepsLeft = b - 1
	Fn3256(m, f, y, z, g, 3, c, g, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if B == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4982(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if F == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4982(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn23308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, g, s, f, t, e, d, u, v int32
	var h, w, i, j, x, y int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	n = Fn728(m, l, 8524199, c)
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
	if p == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if g == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	f = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, g, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5044(m, e, 1, 24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if e != 0 {
		goto f
	}
g:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(w)
	i = d
	j = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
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
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	v = *(*int32)(unsafe.Add(a, _consts[162]))
	i = v
	j = 6
	goto h
f:
	base.MemoryCopy(m, h, f, e)
	goto g
}
func Fn23546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, e, h, q, r, c, i, f, j, s, g, k int32
	var l, n, o, t int64
	p = m.G0
	d = p - 16
	m.G0 = d
	m.StepsLeft = b - 1
	e = Fn23539(m, l0, d+12, 62909712, 62909716, 1)
	a = m.M
	b = m.StepsLeft
	h = -1
	if e == h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[155]))
	r = m.G0
	c = r - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn23530(m, e, 1, q, c+32)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto e
	}
	f = 0
	if l1 == f {
		g = f
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn23526(m, e, c+8)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if s == 3 {
		goto g
	}
	l = 2
h:
	if 4 <= uint32(l1) {
		goto i
	}
	n = 0
j:
	o = base.I64_extend_i32_u(l1<<5&64) | n
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if o&t == o {
		g = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 2
a:
	g = -1
b:
	m.G0 = c + 96
	k = g
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
c:
	*(*int32)(unsafe.Add(a, _consts[17])) = 44
	k = h
	goto k
d:
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[17])) = i
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[17])) = j
	goto a
g:
	l = 16384
	goto h
i:
	n = l
	goto j
}
