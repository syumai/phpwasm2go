package p122

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p116"
	"unsafe"
)

func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, g, n, o, p, d, q, r, s, h, t, u, v, e int32
	var w, x, y, i, z, A, B, f, C, D, j, E int32
	var F, G, H int64
	c = 57624728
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
	Fn4698(m, c)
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
	Fn4698(m, c)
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
	Fn4698(m, c)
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
func Fn133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	j = Fn3336(m, l3, l4)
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
	Fn3260(m, g, l0, k, l5, l6, f+-32, l, l)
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
	Fn4521(m, 16, 8519858, c)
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
	i = Fn4555(m, d+44, l3, l4)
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
	Fn4521(m, 16, 8517081, f+-48)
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
func Fn174(m *base.Module, l0 int32, l1 int32) {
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
	Fn4986(m, h)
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
	Fn4986(m, e)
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
	Fn4986(m, c)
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
	Fn175(m, f+8, l1)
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
	Fn24569(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
b:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
i:
	m.StepsLeft = a - 1
	Fn24569(m, h)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn185(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4521(m, 64, 8755893, 0)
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
	Fn4521(m, 64, 8755853, 0)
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
func Fn379(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn5035(m, k, j)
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
	t = Fn5041(m, k, j)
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
	Fn386(m, l0, C)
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
func Fn423(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, a, l int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn597(m, 24)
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
					a = 57623088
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
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d = Fn3248(m, l1)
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
	f = Fn4501(m, 0, l3, l4)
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
	i = 9076941
f:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	if e != 0 {
		goto g
	}
	j = 9076941
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if e != 0 {
		goto i
	}
	k = 9076941
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4525(m, l0, 8839720, c)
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
	Fn4986(m, f)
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
	Fn4986(m, d)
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
	i = 9004447
	goto f
g:
	j = e
	goto h
i:
	k = 9014400
	goto j
k:
	m.StepsLeft = b - 1
	Fn24569(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
l:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1044(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn717(m, g, c+12, 1)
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
	Fn700(m, q, 8972761, 0)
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
	Fn693(m, s, u, v, v, t)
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
	d = Fn1031(m, l1)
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
	N = Fn1032(m, d)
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
	Fn692(m, o, o)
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
	Fn1027(m, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1176(m *base.Module, l0 int32, l1 int32) {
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
	Fn742(m, l0, 8436788, 13, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4563(m, n)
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
	Fn749(m, l0, 8498349, 8, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn742(m, l0, 8436759, 11, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn4563(m, y)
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
	Fn749(m, l0, 8482280, 6, c)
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
	Fn753(m, c, s, t)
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
	Fn753(m, c, D, E)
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
func Fn1301(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn710(m, d, j)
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
	Fn693(m, s, v, 0, t, u)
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
	x = Fn1290(m, l, w, f, w)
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
	Fn692(m, i, 2)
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
	F = Fn717(m, e, c+12, o)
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
func Fn1319(m *base.Module, l0 int32, l1 int32) {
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
	l = 57619820
f:
	m.StepsLeft = a - 1
	Fn4621(m, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	p = Fn5044(m, l0+16, y)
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
	q = 8980946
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
	Fn4986(m, p)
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
	l = 57619684
	goto f
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	A = Fn24563(m, n, q)
	b = m.M
	a = m.StepsLeft
	g = A + n
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	C = Fn24551(m, g, q)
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
	c = Fn4984(m, d&-8+24)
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
	H = Fn4604(m, l, c)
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
	Fn24569(m, c)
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
func Fn1378(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = Fn24556(m, g)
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
	H = Fn24556(m, h)
	b = m.M
	a = m.StepsLeft
	i = h
	j = H
h:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		goto b
	}
	v = 8973692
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
	L = Fn24442(m, q)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	O = Fn24442(m, N)
	b = m.M
	a = m.StepsLeft
	if L-O != 0 {
		goto b
	}
	B = l0 + c + j
	*(*int32)(unsafe.Add(b, uint32(l1))) = B + 10
	m.StepsLeft = a - 1
	r = Fn5034(m, B+11)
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
	d = 8619961
	c = 9
	goto f
g:
	i = 8932494
	j = 5
	goto h
a:
	m.StepsLeft = a
	return u
b:
	E = l0 + c
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	m.StepsLeft = a - 1
	t = Fn5034(m, E+1)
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
	J = Fn24442(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn24442(m, n)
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
func Fn1407(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn4556(m, E, 8720164, 15)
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
	p = Fn4727(m, h)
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
	Fn24281(m, B, 2, 9014838, B)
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
	Fn4986(m, e)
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
	n = 8459999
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
	j = 8455744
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
func Fn1443(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn24556(m, h)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(C+1) {
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn24550(m, c, h)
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
	E = Fn5043(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = E
	m.StepsLeft = b - 1
	G = Fn24556(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = G
	j = l0
d:
	m.StepsLeft = b - 1
	I = Fn1441(m, c+4104, j, 2)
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
	t = Fn5007(m)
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
	n = Fn5007(m)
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
	A = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(A+1) {
		goto n
	}
	m.StepsLeft = b - 1
	B = Fn24550(m, c, f)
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
	o = Fn24552(m, f)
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
	r = Fn24552(m, h)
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
	Fn4986(m, K)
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
	Fn4986(m, v)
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
func Fn1525(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, k, w, l, x, g, y, n, o, z, A, p, q, r, s int32
	var B, C, f, e, c, D, t, h, i, j, E, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	k = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w != k {
		goto c
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 4 {
		goto d
	}
	o = 1
	m.StepsLeft = a - 1
	z = Fn717(m, g, d+12, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	p = o
	q = g
	r = 9
f:
	s = 0
	m.StepsLeft = a - 1
	Fn693(m, r, p, s, s, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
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
	c = Fn5034(m, e&56+24)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	t = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c)+16)) = uint8(t)
	h = f
	i = e + 15
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&j)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(E)
	u = int32(uint32(h) >> (uint(j) % 32))
	if u != 0 {
		h = u
		i = i - j
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	C = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = C
	goto b
c:
	l = 1
	m.StepsLeft = a - 1
	Fn692(m, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		p = 0
		q = 0
		r = k
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = n
	f = n
	goto b
h:
	e = 32 - base.I32_clz(f)
	goto i
}
func Fn1526(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn717(m, g, d+12, n)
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
	Fn693(m, q, o, r, r, p)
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
	c = Fn5034(m, e&120+24)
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
	Fn692(m, k, k)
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
func Fn1527(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn717(m, g, d+12, n)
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
	Fn693(m, q, o, r, r, p)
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
	c = Fn5034(m, e&8+24)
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
	Fn692(m, k, k)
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
func Fn1642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, g, q, r, s, i, t, e, j, u, v, f, h int32
	var w, k, x, y, z, l, A, B, n, C int32
	o = m.G0
	c = o - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		f = l1
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	if g&65280 != 0 {
		goto c
	}
	i = g
d:
	if i&255 == 6 {
		goto e
	}
	e = c + 16
	m.StepsLeft = b - 1
	j = Fn723(m, e, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		f = e
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = e
f:
	m.StepsLeft = b - 1
	Fn4702(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if w == 4 {
		goto h
	}
	m.StepsLeft = b - 1
	x = Fn718(m, l2, c+12, 2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = z
j:
	m.StepsLeft = b - 1
	Fn1641(m, l0, h, l, 1, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
k:
	if f != c+16 {
		goto g
	}
	n = f
	goto f
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	i = s
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = c + 16
	h = t
	goto b
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn698(m, 2, 0, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto k
h:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = k
	goto j
}
func Fn1837(m *base.Module, l0 int32, l1 int32) {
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
	Fn693(m, n, d, f, f, f)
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
	Fn698(m, o, 6, p)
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
	Fn692(m, l, -1)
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
	A = Fn4588(m, e)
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
	Fn4628(m, c, C, 303, 1)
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
func Fn1838(m *base.Module, l0 int32, l1 int32) {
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
	Fn693(m, n, d, f, f, f)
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
	Fn698(m, o, 6, p)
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
	Fn692(m, l, -1)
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
	A = Fn4588(m, e)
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
	D = Fn1834(m, c, C)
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
func Fn1842(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, i, w, j, k, x, l, n, o, p, y, e, z, A, B int32
	var c, f, q, C, r, s, t, D, g, u, E, d, F int32
	var G int64
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto b
	}
	k = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto c
	}
	l = 6
	n = k
	o = 9
	p = 1
d:
	m.StepsLeft = b - 1
	Fn693(m, o, p, 0, l, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = A
	f = B
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	i = 1
	m.StepsLeft = b - 1
	Fn692(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = 0
		l = j
		n = 0
		o = h
		p = j
		goto d
	}
e:
	m.StepsLeft = b
	return
i:
	c = c + (z<<1&8 ^ 24)
	f = f - 1
	goto f
g:
	q = c + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r&65280 == 0 {
		d = c
		goto a
	}
	if r&255 == 10 {
		goto j
	}
	g = c
k:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	d = g
a:
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	goto h
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if D == 0 {
		d = t
		goto a
	}
	g = t
	goto k
}
func Fn2399(m *base.Module, l0 int32) int32 {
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
	E = Fn2382(m, b, g)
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
func Fn2405(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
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
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn2603(m, h)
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
func Fn2653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	j = Fn2651(m, l2, l3, e+1)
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
						y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
						*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(z)
						A = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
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
func Fn2701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn2640(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	q = Fn2647(m, e, l2, l0, l1, e, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[22]))
	s = *(*int32)(unsafe.Add(b, _consts[23]))
	if s == 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn5063(m)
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
	d = Fn2678(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[23]))
	if u == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4702(m, c+16)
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
	Fn4702(m, c+16)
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
	j = 9076941
l:
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if d != 0 {
		goto m
	}
	k = 9076941
n:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	if d != 0 {
		goto o
	}
	l = 9076941
p:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	v = *(*int32)(unsafe.Add(b, _consts[24]))
	m.StepsLeft = a - 1
	n = Fn547(m, v, 0, 8514869, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(n)+16))
	m.StepsLeft = a - 1
	Fn810(m, x, n, 8482280, 6, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
k:
	j = 9004599
	goto l
m:
	k = d
	goto n
o:
	l = 9004447
	goto p
j:
	m.StepsLeft = a - 1
	Fn4702(m, l3)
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
func Fn2894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = Fn5039(m, c, 1, d, 24)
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
	e = Fn5034(m, d&-8+24)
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
func Fn2969(m *base.Module, l0 int32, l1 int32) {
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
	Fn693(m, d, g, 0, f, e)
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
	Fn3104(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn3183(m, p, 1, h, 0)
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
	Fn3107(m, p)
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
	Fn692(m, j, j)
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
	s = Fn714(m, r, q)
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
	x = *(*int32)(unsafe.Add(b, _consts[25]))
	c = *(*int32)(unsafe.Add(b, uint32(k)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == y {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[26]))
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z == A {
		goto d
	}
	m.StepsLeft = a - 1
	Fn699(m, 1, 8734689, 0)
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
func Fn2986(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b int32
	var e, g, f int64
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(d)
	e = 0
	*(*int64)(unsafe.Add(a, _consts[28])) = e
	base.MemoryFill(m, int32(57618876), d, int32(260))
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	*(*int64)(unsafe.Add(a, _consts[30])) = e
	*(*int64)(unsafe.Add(a, _consts[31])) = e
	base.MemoryFill(m, int32(57619144), d, int32(48))
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	*(*int64)(unsafe.Add(a, _consts[33])) = e
	*(*int64)(unsafe.Add(a, _consts[34])) = e
	g = -1
	*(*int64)(unsafe.Add(a, _consts[35])) = g
	*(*int32)(unsafe.Add(a, _consts[36])) = -1
	*(*int64)(unsafe.Add(a, _consts[37])) = g
	m.StepsLeft = c - 1
	Fn4559(m, 57618820, 1, 1149, d)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = b
	f = 0
	*(*int64)(unsafe.Add(a, _consts[39])) = f
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	*(*int64)(unsafe.Add(a, _consts[41])) = f
	*(*int32)(unsafe.Add(a, _consts[42])) = b
	*(*int64)(unsafe.Add(a, _consts[43])) = f
	*(*int32)(unsafe.Add(a, _consts[44])) = b
	*(*int32)(unsafe.Add(a, _consts[45])) = b
	*(*int64)(unsafe.Add(a, _consts[46])) = f
	*(*int32)(unsafe.Add(a, _consts[47])) = b
	m.StepsLeft = c
	return b
}
func Fn3052(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn714(m, s, r)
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
	Fn3048(m, n, o, l)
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
	Fn693(m, j, h, 0, i, g)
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
	Fn692(m, p, 2)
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
	I = Fn24556(m, f+y)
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
	w = Fn710(m, e, v)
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
func Fn3073(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	e = 57531952
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 57536048 <= uint32(e) {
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
	Fn691(m)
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
	n = Fn4560(m)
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
	Fn745(m, c, 8406300, 3, base.F64_convert_i32_u(f))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+28)))
	m.StepsLeft = a - 1
	Fn744(m, c, 8540160, 6, r&1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(d)+26)))
	m.StepsLeft = a - 1
	Fn748(m, c, 8638547, 8, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn742(m, c, 8504114, 7, w)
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
	B = Fn4599(m, y, z, A, c)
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
	Fn742(m, c, 8406300, 3, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3083(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, r, s, k, t, u, v, w, l, x, e, n, o, y, i int32
	var p, z, A, B, j, d, C, D, f, E, F, q, G, g, H, I int32
	_, _ = u, A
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if H&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return g
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if r != s {
		goto i
	}
	m.StepsLeft = b - 1
	Fn24569(m, h-24)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto f
i:
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	goto j
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == -1 {
		goto l
	}
	m.StepsLeft = b - 1
	x = Fn24363(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	e = x
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == 0 {
		g = e
		goto b
	}
	o = 16
	y = m.G0
	i = y - o
	m.G0 = i
	m.StepsLeft = b - 1
	p = Fn24380(m, n+o, i+12, 74432880, 74432884, 1)
	a = m.M
	b = m.StepsLeft
	if p == -1 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	A = Fn24377(m, p, z)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = i + 16
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = 57655288
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	C = Fn24549(m, d+4, B+16)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		j = d
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
p:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	q = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	g = e
	goto b
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	v = Fn24500(m, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = v
	goto c
q:
	u = 74432848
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
m:
	*(*int32)(unsafe.Add(a, _consts[17])) = 44
	goto n
h:
	m.StepsLeft = b - 1
	Fn24569(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return g
}
func Fn3280(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, j, f, d, g, k, l, n, e, o, p, q, r, s, t, b int32
	var i, u int32
	_, _ = l, q
	h = *(*int32)(unsafe.Add(a, _consts[49]))
	j = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	f = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(f-16) <= uint32(l0) {
		goto c
	}
	d = f
d:
	if d == 16384 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o-e != d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[55])) = p
	q = 57624928
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = r - 1
	b = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + d
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	*(*int32)(unsafe.Add(a, _consts[49])) = b
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[50])) = l0 + i
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[53])) = u
	m.StepsLeft = c
	return i
c:
	d = (l0 + f + 15) & (0 - f)
	goto d
a:
	m.StepsLeft = c - 1
	s = Fn5034(m, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	b = s
	goto b
e:
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, _consts[52])) = k
	l = 57624936
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = n - 1
	b = g
	goto b
f:
	m.StepsLeft = c
	return 0
}
func Fn3338(m *base.Module, l0 int32) {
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
func Fn3356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, q, r, e, f, g, j, k, s, t, u, v int32
	var w, x, l int32
	var y, z, A, B, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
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
	v = Fn3352(m, l0, l1, d, c)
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
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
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
	h = y
	i = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(u)
	i = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	h = z
	i = A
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
	var n, c, o, d, p, q, r, e, f, g, j, k, s, t, u, v int32
	var w, x, l int32
	var y, z, A, B, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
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
	v = Fn3358(m, l0, l1, d, c)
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
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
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
	h = y
	i = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(u)
	i = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	h = z
	i = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3364(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn3363(m, l0, l1, d, c)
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
func Fn3365(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn3363(m, l0, l1, d, c)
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
func Fn3435(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3325(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 57623504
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
	t = Fn4764(m, d, i)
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3348(m, l0, p)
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
func Fn3441(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3325(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 57623504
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
	t = Fn4764(m, d, i)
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3348(m, l0, p)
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
func Fn3610(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3607(m, e, f, d+12)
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
	Fn4685(m, o)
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
	Fn4701(m, c)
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
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3319(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 57623504
e:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto f
	}
	c = l3
g:
	m.StepsLeft = b - 1
	d = Fn4758(m, e, c)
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
	Fn4701(m, w)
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
	B = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if B != 1 {
		l = j
		goto c
	}
	n = j
k:
	m.StepsLeft = b - 1
	D = Fn3348(m, l0, n)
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
	Fn3318(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 57623504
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
func Fn3781(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4724(m, d)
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
	Fn4701(m, w)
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
	Fn4615(m, k, j)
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
	Fn4986(m, c)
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
	Fn4701(m, L)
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
	k = 57623672
	goto j
i:
	m.StepsLeft = b - 1
	B = Fn3276(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3797(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4701(m, G)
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
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	f = Fn4724(m, e)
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
	Fn3319(m, l0)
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
func Fn4039(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3344(m, l0+4, p, e+12, q+r)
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
	Fn4701(m, w)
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
	Fn5030(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4246(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4245(m, d, f, l0)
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
	Fn4701(m, y)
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3348(m, l0, o)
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
	s = Fn4244(m, r, f, l0)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	Fn4245(m, d, f, l0)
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
	Fn4701(m, y)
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3348(m, l0, o)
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
	s = Fn4244(m, r, f, l0)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
func Fn4258(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3325(m, g, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 57623504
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
	u = Fn4764(m, f, d)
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if z != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	B = Fn3348(m, l0, p)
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
	A = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
func Fn4627(m *base.Module, l0 int32) int32 {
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
	c = Fn4563(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4569(m, c)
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
func Fn4740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn4741(m, c)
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
	G = Fn4741(m, g)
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
func Fn4819(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[58]))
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[59]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[59]))))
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
	f = Fn24556(m, J)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[59]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[59]))))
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
	O = *(*int32)(unsafe.Add(a, _consts[58]))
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
	g = Fn5034(m, f&-8+24)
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
func Fn4995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, f, k, l, t, g, n, o, p, d, h, u, q int32
	var v, r, s, w, x, y, z, A, B, C int32
	i = 8
	if uint32(l1) <= uint32(i) {
		goto b
	}
	c = l1
c:
	if uint32(l1) <= 3072 {
		goto d
	}
	if uint32(l1) <= 2093056 {
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn4998(m, l0, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return A
b:
	c = i
	goto c
f:
	m.StepsLeft = a - 1
	Fn4983(m, 8762146)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = c - 1
	if uint32(l1) <= 64 {
		goto g
	}
	j = base.I32_clz(e)
	f = int32(uint32(e)>>(uint(29-j)%32)) - j<<2 + 104
h:
	k = f << 2
	l = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[60])))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = l + t
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(g) < uint32(n) {
		goto i
	}
	o = g
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = o
	p = l0 + k + 20
	d = *(*int32)(unsafe.Add(b, uint32(p)))
	if d != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	w = Fn4996(m, l0, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return w
g:
	f = int32(uint32(e) >> 3)
	goto h
i:
	o = n
	goto j
k:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(p))) = h
	m.StepsLeft = a
	return d
l:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = d + l - 4
	v = *(*int32)(unsafe.Add(b, uint32(q)))
	r = u ^ (v ^ q)
	s = 16711935
	if h != base.I32_rotr(r&s, int32(8))|base.I32_rotr(r, int32(24))&s {
		goto f
	}
	goto m
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	y = Fn4997(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return y
}
func Fn5106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn24556(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn24556(m, l1)
	b = m.M
	a = m.StepsLeft
	h = g + f
	if h < 149 {
		c = e
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[61]))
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
	r = Fn5103(m, l0, l1, l3, 0)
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
	A = Fn5103(m, l0, c, l3, 1)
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
	C = *(*int32)(unsafe.Add(b, _consts[62]))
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
	y = Fn5104(m, l0, o, c, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	i = y
	goto j
}
func Fn5209(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = Fn5210(m, l0, f)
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
	aa = Fn5210(m, l0, g)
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
	Y = Fn5210(m, l0, d)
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
	ab = Fn5210(m, l0, e)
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
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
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
	aj = Fn5212(m, h, U)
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
	ah = Fn5077(m, h, U)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
	u = ah
	goto F
}
func Fn5210(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5266(m *base.Module, l0 int32) {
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
func Fn5280(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, p, q, r, s, t, u, c, e, v, i, w, f, x int32
	var g, y, j, k, l, n, z, A, B, C, D int32
	_ = s
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if o&8 != 0 {
		goto e
	}
	h = 10000000
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if p&64 != 0 {
		c = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 1 < q-r {
		c = d
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn6072(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = u
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = v - 45
	if i != 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if w != 62 {
		goto d
	}
	f = 2
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + e
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + f
	j = 9076941
	k = 0
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+80))
	if n == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, A, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	m.StepsLeft = b
	return
e:
	h = 1000000000
	goto f
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	g = Fn5278(m, l0, 10768252, 1, 0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	j = g
	k = g
	goto i
g:
	if i != 17 {
		goto d
	}
	f = 1
	goto h
}
func Fn5316(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[61]))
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
	T = *(*int32)(unsafe.Add(a, _consts[62]))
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
	i = Fn5175(m, 6000)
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
		p = k + 10768288
		goto e
	}
	if l&385 != 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	if A == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	if B <= 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	h = 0
	n = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, _consts[63]))
	f = *(*int32)(unsafe.Add(a, uint32(D+h)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn5084(m, C, E)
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
	I = *(*int32)(unsafe.Add(a, _consts[64]))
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
	Fn5178(m, q)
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
	Fn5297(m, r)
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
	Fn5178(m, t)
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
	R = Fn5175(m, 6000)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = R
	goto v
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn24556(m, l1)
	b = m.M
	a = m.StepsLeft
	if 2147483647 <= uint32(e) {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5310(m, l1, 0)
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
	k = Fn24556(m, d)
	b = m.M
	a = m.StepsLeft
	if 2147483647 <= uint32(k) {
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn5312(m, l0, k, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[62]))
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
	r = Fn5312(m, l0, q, c+16)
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
func Fn5471(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[61]))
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
	A = Fn5078(m, l1)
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
	Fn5447(m, c)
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
	i = Fn24556(m, g)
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
	y = Fn5077(m, g, h)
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
	w = Fn5077(m, g, h-1)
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
	o = Fn5164(m, n, d)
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
	r = Fn5164(m, q, d)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		f = r
		goto e
	}
b:
	m.StepsLeft = b - 1
	D = Fn5228(m, d)
	a = m.M
	b = m.StepsLeft
	f = D
e:
	if f != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[66]))
	if F == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, _consts[67]))
	if G == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, _consts[67]))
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
func Fn5487(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5486(m, l0)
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
	y = Fn5475(m, l1, x)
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
func Fn5507(m *base.Module, l0 int32) int32 {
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
	v = 8739981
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
	if g == 8739221 {
		goto i
	}
	y = 8739221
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
	ac = *(*int32)(unsafe.Add(b, _consts[62]))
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
	T = Fn5493(m, d)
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
	D = 8663938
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
	G = 8449433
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
	aa = *(*int32)(unsafe.Add(b, _consts[62]))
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
	W = Fn5078(m, V)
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
func Fn5720(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, u, g, v, h, d, i, w, j, c, k, l, x, y, n, z int32
	var o, A, B, C, p, D, q, e, r, E, F, G, s, H, I, t int32
	var J, K, L, N int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if p != 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn5721(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn5454(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	d = h
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5722(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto n
	}
	goto i
j:
	c = j
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if n != 0 {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if o != 0 {
		goto t
	}
u:
	B = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto o
	}
	goto k
p:
	x = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn5454(m, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn5720(m, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto u
l:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if 0 < D {
		goto v
	}
	t = p
w:
	J = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
v:
	q = 0
	e = q
	r = q
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(b, uint32(E+e)))
	m.StepsLeft = a - 1
	Fn5723(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = r + 1
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if s < H {
		e = e + 4
		r = s
		goto x
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	t = I
	goto w
}
func Fn5774(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[61]))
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
	x = *(*int32)(unsafe.Add(a, _consts[61]))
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
	Fn5536(m, p, q, B, 19, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn5536(m, k, l, v, 19, 0)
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
func Fn5852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, p, i, j, k, q, r, l, s, n, t, o, u, v, c int32
	var w, x, y, f, g, d int32
	e = -1
	if l0 == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if n != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	m.StepsLeft = b - 1
	c = Fn5776(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = c
	if c == 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if x == 0 {
		goto j
	}
k:
	if c != 0 {
		goto l
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	f = 8
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = g
	d = 0
b:
	m.StepsLeft = b
	return d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if h != 0 {
		goto m
	}
n:
	i = 124
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if k == j {
		f = i
		g = j
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if q == 0 {
		goto o
	}
p:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l
	f = i
	g = l
	goto d
m:
	m.StepsLeft = b - 1
	Fn5720(m, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
		goto n
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn5777(m, k)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto p
f:
	m.StepsLeft = b - 1
	Fn5720(m, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if u == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto i
q:
	m.StepsLeft = b - 1
	Fn5777(m, o)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto r
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if y == 0 {
		goto c
	}
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2978
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	goto c
}
func Fn5886(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, p, q, g, r, h, s, d, t, u, v, w, i int32
	var x, j, y, e, z, A, l, B int32
	var k int64
	n = *(*int32)(unsafe.Add(a, _consts[61]))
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
	q = *(*int32)(unsafe.Add(a, _consts[61]))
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
	w = *(*int32)(unsafe.Add(a, _consts[61]))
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
	Fn5536(m, f, f, f, 16, f)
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
	Fn5536(m, h, h, h, 16, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn5536(m, d, d, d, 16, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn5536(m, j, j, j, 16, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	m.StepsLeft = b - 1
	Fn5536(m, e, e, e, 16, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5868(m, c)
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
func Fn5966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, q, r, c, i, j, k, l, n, s, t, u, v, w, x int32
	var f, y, z, o, e, A, B, C, d, D, p int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if h == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, q, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if i < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.B2i32(j != -1)&base.B2i32(j <= i) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if l&32 != 0 {
		goto f
	}
g:
	n = 3
	m.StepsLeft = b - 1
	s = Fn5940(m, c, n, l1, l2, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn5092(m, u, 8998328)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5092(m, w, 9071009)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z - 1 {
	case 0:
		goto h
	case 1:
		o = 1818
		goto d
	default:
	}
i:
	if f != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if D != 0 {
		goto a
	}
	p = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l & -33
	goto g
d:
	e = 0
	m.StepsLeft = b - 1
	Fn5875(m, c, 2, o, e, e, f, 8582458, e, e, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto i
h:
	o = 3069
	goto d
j:
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, q, r, c, i, j, k, l, n, s, t, u, v, w, x int32
	var f, y, z, o, e, A, B, C, d, D, p int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if h == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, q, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if i < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.B2i32(j != -1)&base.B2i32(j <= i) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if l&32 != 0 {
		goto f
	}
g:
	n = 3
	m.StepsLeft = b - 1
	s = Fn5940(m, c, n, l1, l2, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn5092(m, u, 8998328)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5092(m, w, 9071009)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z - 1 {
	case 0:
		goto h
	case 1:
		o = 1818
		goto d
	default:
	}
i:
	if f != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if D != 0 {
		goto a
	}
	p = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l & -33
	goto g
d:
	e = 0
	m.StepsLeft = b - 1
	Fn5875(m, c, 2, o, e, e, f, 8582458, e, e, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto i
h:
	o = 3069
	goto d
j:
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn5968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, p, q, c, i, j, k, l, r, s, t, u, v, w, f int32
	var x, y, n, e, z, A, B, d, C, o int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, p, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if i < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.B2i32(j != -1)&base.B2i32(j <= i) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if l&32 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	r = Fn5940(m, c, 4, l1, l2, 3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn5092(m, t, 8998328)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5092(m, v, 9071009)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y - 1 {
	case 0:
		goto h
	case 1:
		n = 1818
		goto d
	default:
	}
i:
	if f != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	C = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if C != 0 {
		goto a
	}
	o = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l & -33
	goto g
d:
	e = 0
	m.StepsLeft = b - 1
	Fn5875(m, c, 2, n, e, e, f, 8582458, e, e, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto i
h:
	n = 3069
	goto d
j:
	A = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn5994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[61]))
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
	p = Fn5913(m, o+48, 10, c)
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
	z = Fn5913(m, y+20, 10, c)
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
	Fn5536(m, C, D, E, 16, 0)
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
	Fn5536(m, i, j, k, 16, 0)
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
	Fn5536(m, s, t, u, 16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[62]))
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
func Fn6072(m *base.Module, l0 int32) int32 {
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
	j = Fn5339(m, f, 250)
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
	Fn6066(m, l0, F)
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
		q = 8669706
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
	q = 8718094
p:
	a = q
a:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = 9059818
	*(*int32)(unsafe.Add(b, uint32(h))) = a
	if B != 0 {
		goto bs
	}
	r = 1
bt:
	i = 0
	m.StepsLeft = c - 1
	Fn6067(m, l0, r, 114, 3, 9059818, i, i, i, 9047532, h)
	b = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	e = -1
	goto b
br:
	a = 8619426
	goto a
bq:
	a = 8400753
	goto a
bp:
	a = 8680413
	goto a
bo:
	a = 8680442
	goto a
bn:
	a = 8627982
	goto a
bm:
	a = 8770424
	goto a
bl:
	a = 8765209
	goto a
bk:
	a = 8457584
	goto a
bj:
	a = 8537328
	goto a
bi:
	a = 8620855
	goto a
bh:
	a = 8423480
	goto a
bg:
	a = 8537406
	goto a
bf:
	a = 8537133
	goto a
be:
	a = 8535892
	goto a
bd:
	a = 8391907
	goto a
bc:
	a = 8629105
	goto a
bb:
	a = 8423855
	goto a
ba:
	a = 8478919
	goto a
a9:
	a = 8629738
	goto a
a8:
	a = 8614694
	goto a
a7:
	a = 8714969
	goto a
a6:
	a = 8695901
	goto a
a5:
	a = 8757979
	goto a
a4:
	a = 8478044
	goto a
a3:
	a = 8586634
	goto a
a2:
	a = 8761235
	goto a
a1:
	a = 8390645
	goto a
a0:
	a = 8394728
	goto a
aZ:
	a = 8762665
	goto a
aY:
	a = 8738473
	goto a
aX:
	a = 8739915
	goto a
aW:
	a = 8711671
	goto a
aV:
	a = 8535544
	goto a
aU:
	a = 8394459
	goto a
aT:
	a = 8738497
	goto a
aS:
	a = 8614621
	goto a
aR:
	a = 8646253
	goto a
aQ:
	a = 8637235
	goto a
aP:
	a = 8496209
	goto a
aO:
	a = 8506970
	goto a
aN:
	a = 8394854
	goto a
aM:
	a = 8535181
	goto a
aL:
	a = 8622087
	goto a
aK:
	a = 8477992
	goto a
aJ:
	a = 8715412
	goto a
aI:
	a = 8478165
	goto a
aH:
	a = 8470286
	goto a
aG:
	a = 8536595
	goto a
aF:
	a = 8786819
	goto a
aE:
	a = 8503309
	goto a
aD:
	a = 8781849
	goto a
aC:
	a = 8393506
	goto a
aB:
	a = 8718285
	goto a
aA:
	a = 8529844
	goto a
az:
	a = 8711292
	goto a
ay:
	a = 8783354
	goto a
ax:
	a = 8538449
	goto a
s:
	a = 8545538
	goto a
A:
	a = 8655864
	goto a
av:
	a = 8391938
	goto a
au:
	a = 8510430
	goto a
e:
	a = 8443174
	goto a
at:
	a = 8787084
	goto a
ah:
	a = 8655525
	goto a
as:
	a = 8646352
	goto a
ar:
	a = 8594000
	goto a
am:
	a = 8628701
	goto a
al:
	a = 8787906
	goto a
o:
	a = 8443443
	goto a
n:
	a = 8390665
	goto a
ae:
	a = 9011081
	goto a
af:
	a = 8703555
	goto a
B:
	a = 9025758
	goto a
C:
	a = 9014090
	goto a
ad:
	a = 9013067
	goto a
ac:
	a = 8744515
	goto a
U:
	a = 8765387
	goto a
x:
	a = 9013084
	goto a
ai:
	a = 8696701
	goto a
R:
	a = 8764925
	goto a
Q:
	a = 8773248
	goto a
S:
	a = 8772113
	goto a
aq:
	a = 8764557
	goto a
T:
	a = 8455822
	goto a
aw:
	a = 8455962
	goto a
aj:
	a = 8764850
	goto a
ab:
	a = 9013054
	goto a
w:
	a = 8455901
	goto a
P:
	a = 8765004
	goto a
O:
	a = 8765042
	goto a
Y:
	a = 8764887
	goto a
N:
	a = 8764964
	goto a
M:
	a = 8587094
	goto a
X:
	a = 8587054
	goto a
L:
	a = 8587012
	goto a
ap:
	a = 8755959
	goto a
ak:
	a = 8773132
	goto a
K:
	a = 8587555
	goto a
J:
	a = 8687237
	goto a
W:
	a = 8704110
	goto a
I:
	a = 8702798
	goto a
ag:
	a = 8987370
	goto a
aa:
	a = 8648083
	goto a
Z:
	a = 8648234
	goto a
V:
	a = 8440136
	goto a
H:
	a = 8765107
	goto a
G:
	a = 8765077
	goto a
E:
	a = 8500208
	goto a
F:
	a = 8765183
	goto a
an:
	a = 8455859
	goto a
D:
	a = 8765154
	goto a
ao:
	a = 8561136
	goto a
z:
	a = 9013109
	goto a
y:
	a = 8703213
	goto a
v:
	a = 8644490
	goto a
u:
	a = 8644460
	goto a
t:
	a = 8443388
	goto a
l:
	a = 8536931
	goto a
r:
	a = 8670667
	goto a
q:
	a = 8669741
	goto a
bs:
	r = 5
	goto bt
c:
	m.StepsLeft = c
	return 0
	goto d
}
func Fn6117(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn6118(m, l0, b+12, l1, d, d, b+8, n, d)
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
	Fn6070(m, l0, i, 8646062)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn6065(m, l0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
e:
	r = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn6247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn5327(m, l0, 0, r)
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
	g = *(*int32)(unsafe.Add(b, _consts[68]))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn24556(m, g)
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
	x = *(*int32)(unsafe.Add(b, _consts[69]))
	if x != 0 {
		goto m
	}
	q = f
n:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = q
	m.StepsLeft = a - 1
	y = Fn5351(m, c+12, l1, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = c + 112
	m.StepsLeft = a - 1
	A = Fn5319(m, e)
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
func Fn6402(m *base.Module, l0 int32) int32 {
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
	Fn6403(m, n, k)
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
func Fn6408(m *base.Module, l0 int32) {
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
	Fn11763(m, I, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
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
	Fn11763(m, d, 9076941, 0)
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
	Fn11763(m, e, 9076941, 0)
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
	Fn11763(m, f, 9076941, 0)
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
	Fn11763(m, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6450(m *base.Module, l0 int32) {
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
func Fn6517(m *base.Module, l0 int32) int32 {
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
	c = Fn11760(m, 20, 9076941, 0)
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
	Fn11763(m, k, 9076941, 0)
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
	Fn11763(m, c, 9076941, 0)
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
	q = Fn6516(m, c, d)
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
	Fn6443(m, k, w<<2, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, n, c, o, p, q, h, r, i, f, s, t, u int32
	var g, v, w, x, y, z, A, B, C, D, E, d int32
	_, _, _ = t, A, C
	j = m.G0
	e = j - 80
	m.G0 = e
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	l = Fn6342(m, l0, 8871120, 4)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	m.G0 = e + 80
	m.StepsLeft = a
	return d
e:
	m.StepsLeft = a - 1
	c = Fn6584(m, e, 80, l1, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 80 <= c {
		goto f
	}
	if 0 < c {
		goto g
	}
	m.StepsLeft = a - 1
	g = Fn6342(m, l0, 8924769, 9)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g <= 0 {
		d = g
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	y = Fn6554(m, l0, w, x, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y + g
	goto b
c:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if k != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	A = Fn6584(m, f, i, l1, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn6342(m, l0, f, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, f, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto b
f:
	if c == 2147483647 {
		goto i
	}
	i = c + 1
	m.StepsLeft = a - 1
	f = Fn11759(m, i, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	d = -1
	goto b
i:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8835474)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, 231, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = -1
	goto b
g:
	m.StepsLeft = a - 1
	t = Fn6342(m, l0, e, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn6585(m *base.Module, l0 int32) int32 {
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
	i = Fn6262(m, c+12, 10806416, 1344, 4, 3125, 0)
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
	s = Fn11719(m, 64)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn11774(m, 57626148, 3122)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[70]))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 1 {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8752041)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11757(m, 8, 786703, j, j)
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
	r = *(*int32)(unsafe.Add(a, uint32(q*24)+uint32(_consts[72])))
	d = r
	goto b
f:
	k = *(*int32)(unsafe.Add(a, _consts[73]))
	if k == 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	m.StepsLeft = b - 1
	l = Fn6255(m, k, c+4)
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
func Fn6594(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn11764(m, u, l, h, 9076941, 0)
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
func Fn6766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, n, f, g, c, o, p, q, r, s, d, h, j, k, t int32
	var u, v, w, x, l, y int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(i-e) < uint32(l1) {
		goto d
	}
e:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8415439)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 36, 786691, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(f-e) < uint32(l1) {
		goto b
	}
	g = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(int32(uint32(f)>>1)) {
		goto g
	}
	c = f
h:
	if uint32(c-e) < uint32(l1) {
		g = c
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if o != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	r = Fn11760(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
j:
	if d == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j != 0 {
		goto l
	}
m:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn11765(m, h, k, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	goto e
g:
	c = g << 1
	goto h
i:
	m.StepsLeft = a - 1
	p = Fn6441(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		d = p
		goto j
	}
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a
	return 0
l:
	base.MemoryCopy(m, d, h, j)
	goto m
n:
	m.StepsLeft = a - 1
	Fn6443(m, h, k, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6888(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, b, i, f, e, c, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, g, y, z int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i == 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	e = b + 32
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8475918
	c = b + 12
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 8475818
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 8662443
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = z
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = d - 1
	p = Fn8284(m, n, o, e)
	a = m.M
	d = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = t
a:
	m.G0 = b + 128
	m.StepsLeft = d
	return
b:
	m.StepsLeft = d
	return
}
func Fn6960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, u, v, w, x, j, y, e, k, d, z, A, B, C, D int32
	var l, E, f, F, G, H, n, o, I, J, K, L, N, p, q, r int32
	var s, g, h, i, O, P, Q int32
	c = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn6507(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	v = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn6515(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = 0
	if l4 != 0 {
		e = l4
		k = c
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	j = Fn6444(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		e = j
		k = j
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn6506(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	r = c
	s = c
e:
	g = r
	h = s
	i = 0
b:
	m.StepsLeft = a - 1
	Fn6515(m, g)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6448(m, k)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6507(m, h)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
d:
	m.StepsLeft = a - 1
	A = Fn6508(m, d, l1, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	f = Fn6269(m, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	G = Fn6548(m, f, 57121464, d, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = f
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = d
	n = 0
	m.StepsLeft = a - 1
	o = Fn7052(m, l0, l1, l2, l3, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o != 0 {
		g = n
		h = c
		i = o
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn6507(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	L = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn6515(m, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = 0
	p = n
	q = c
i:
	r = p
	s = q
	goto e
f:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8663560)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 524291, l, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = c
	q = d
	goto i
g:
	g = 0
	h = d
	i = c
	goto b
h:
	g = f
	h = d
	i = c
	goto b
}
func Fn7198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn6349(m, l0, l3, 128)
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
	l = 9076941
e:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	m.StepsLeft = a - 1
	v = Fn6358(m, l0, 8514632, c+16)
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
	p = 8927040
j:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	m.StepsLeft = a - 1
	D = Fn6358(m, l0, 8514632, c)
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
	F = Fn6342(m, l0, 9076890, 1)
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
	l = 8927040
	goto e
g:
	m.StepsLeft = a - 1
	y = Fn6346(m, l0, 9076890)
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
	A = Fn6349(m, l0, l3, 128)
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
	p = 9076941
	goto j
}
func Fn7216(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1126 {
	case 0:
		a = 57164144
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto f
	case 86:
		goto g
	case 87:
		goto h
	case 88:
		goto i
	case 89:
		goto j
	case 90:
		goto k
	case 91:
		goto l
	default:
	}
	switch l0 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
f:
	return 0
a:
	return a
o:
	a = 57164508
	goto a
n:
	return 57164480
m:
	return 57164452
l:
	return 57164424
k:
	return 57164396
j:
	return 57164368
i:
	return 57164340
h:
	return 57164312
g:
	return 57164284
e:
	return 57164256
d:
	return 57164228
c:
	return 57164200
b:
	return 57164172
}
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = int32(*(*uint8)(unsafe.Add(b, _consts[74])))
	if base.B2i32(h == 0)|base.B2i32(h != u) != 0 {
		l = h
		n = u
		goto c
	}
	i = l2 + 1
	j = 8696675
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
	w = int32(*(*uint8)(unsafe.Add(b, _consts[75])))
	if base.B2i32(o == 0)|base.B2i32(o != w) != 0 {
		s = o
		t = w
		goto d
	}
	p = l2 + 1
	q = 8640182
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, D, 8753651)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11757(m, 34, 125, E, E)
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
	H = Fn6436(m, 4)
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
	d = Fn6436(m, 4)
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
	A = Fn6319(m, l2, e+12)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, y, 8880462)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11757(m, 34, 524301, z, z)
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
	Fn6434(m, d)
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
	Y = Fn7465(m, X)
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
	S = Fn6436(m, 4)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
	goto b
}
func Fn7539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, d, q, D, E, e, F, r, f, h, G, H, I, g, s, J int32
	var K, i, j, k, t, u, v, l, w, n, x, L, y, c, N, O int32
	var z, P, A, o, Q, B, R, S, T, U, V, p int32
	C = m.G0
	d = C - 16
	m.G0 = d
	q = 8
	D = l1<<(uint(q)%32) | int32(uint32(l1&65280)>>(uint(q)%32))
	*(*uint16)(unsafe.Add(b, uint32(d)+13)) = uint16(D)
	if l2 != 0 {
		goto f
	}
	e = 2
g:
	if l0 == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = F
i:
	if 0 < r {
		goto j
	}
k:
	m.StepsLeft = a - 1
	c = Fn6604(m, 57169416)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if O == 0 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	if A == 0 {
		goto n
	}
	B = A
o:
	m.StepsLeft = a - 1
	R = Fn6593(m, B, d+13, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	T = Fn6277(m, l0, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		p = c
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn6656(m, c, 57169416)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = 0
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return p
f:
	E = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(E)
	e = 3
	goto g
h:
	r = -1
	goto i
j:
	f = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(f < h) != 0 {
		g = h
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	if G <= f {
		g = 0
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(b, uint32(H+f<<2)))
	g = I
d:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	J = *(*int32)(unsafe.Add(b, uint32(s)))
	if e == J {
		goto q
	}
r:
	x = f + 1
	if l0 == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	y = L
t:
	if x < y {
		f = x
		goto p
	}
	goto k
q:
	K = *(*int32)(unsafe.Add(b, uint32(s)+8))
	i = 0
	if e == i {
		n = i
		goto e
	}
	j = K
	k = d + 13
	t = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if u == v {
		goto v
	}
	n = u - v
e:
	if n == 0 {
		p = g
		goto c
	}
	goto r
v:
	l = 1
	w = t - l
	if w != 0 {
		j = j + l
		k = k + l
		t = w
		goto u
	}
	n = i
	goto e
s:
	y = -1
	goto t
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	z = Fn6604(m, 57169336)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = z
	if z == 0 {
		goto b
	}
	goto m
n:
	m.StepsLeft = a - 1
	o = Fn6436(m, 4)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	if o == 0 {
		goto b
	}
	B = o
	goto o
}
func Fn7565(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn6438(m, p, l)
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
	G = Fn6438(m, o, k)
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
func Fn7578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9076941
	m.StepsLeft = a - 1
	r = Fn6358(m, l2, 9033001, c+16)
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
	u = Fn6864(m, l2, t, i, 8520479)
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9076941
	*(*int32)(unsafe.Add(b, uint32(c))) = l3 << 1
	m.StepsLeft = a - 1
	A = Fn6358(m, l2, 8514627, c)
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
	D = Fn6562(m, l2, C)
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
	F = Fn6346(m, l2, 9034397)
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
	I = Fn7502(m, l2, H)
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
func Fn7584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn6587(m, e+4, 10902592, 68, 12, 3529)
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
	s = Fn11774(m, 57626276, 3530)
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
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	if u == 0 {
		c = d
		goto a
	}
	if l3 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8498466)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11757(m, 8, 786703, n, n)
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
	o = *(*int32)(unsafe.Add(a, _consts[78]))
	if o == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f = Fn6274(m, o, e+4)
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
	h = *(*int32)(unsafe.Add(a, _consts[78]))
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
func Fn7590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6585(m, j)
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
	x = Fn6585(m, o)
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
	P = Fn7937(m, l1, -1, 0)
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
func Fn7788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn7786(m, d)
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
	C = Fn6585(m, q)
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
	K = Fn6677(m, 0, f+12, u, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = K
	goto a
}
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, d, f, q, i, g, r, j, h, s, k, l, n, t, u int32
	var v, w, x, y, z, A, B, C, o, D, E, F, G, H, I, J int32
	var K, e, L, N, O int32
	c = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = c
	m.StepsLeft = a - 1
	f = Fn6269(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	g = Fn6269(m, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	h = Fn6269(m, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(l0 == c)|base.B2i32(f == i)|(base.B2i32(g == j)|base.B2i32(h == 0)) != 0 {
		e = c
		goto b
	}
	k = d + 8
	l = d + 4
	n = d + 12
	if k != 0 {
		goto d
	}
e:
	if l != 0 {
		goto f
	}
g:
	if n != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn8715(m, l0, f, g, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	y = Fn7085(m, l1, l2, 8608401, x)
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
	A = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	B = Fn7085(m, l1, l2, 8741032, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		e = c
		goto b
	}
	if l3 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn7085(m, l1, l2, 8801584, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn7086(m, l1, l2, 57180672, f)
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
	m.StepsLeft = a - 1
	H = Fn7086(m, l1, l2, 57180720, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	J = Fn7086(m, l1, l2, 57180768, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		e = c
		goto b
	}
c:
	e = 1
b:
	m.StepsLeft = a - 1
	Fn6265(m, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6265(m, g)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6265(m, h)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.G0 = d + 16
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
d:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(k))) = t
	goto e
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l))) = u
	goto g
h:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(n))) = v
	goto i
}
func Fn8066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn11760(m, 112, 9076941, 0)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8412288)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 108, d, d)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8412288)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 786689, e, e)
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
	Fn6515(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6515(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn11763(m, C, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	f = Fn6311(m, l1)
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
	g = Fn6269(m, 1)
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
	h = Fn6269(m, 1)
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
func Fn8107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	g = Fn24556(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn24556(m, l5)
	b = m.M
	a = m.StepsLeft
	f = l7 + g + h + 9
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = f
	m.StepsLeft = a - 1
	d = Fn11759(m, f, 9076941, e)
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
	r = Fn6709(m, c, d, f)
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
	t = Fn6716(m, c, 10903712, 7)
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
	v = Fn6716(m, c, l3, g)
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
	x = Fn6716(m, c, l4, 2)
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
	z = Fn6716(m, c, l5, h)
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
	B = Fn6716(m, c, l6, l7)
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
	E = Fn6713(m, c)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8463876)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 106, k, k)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = e
h:
	m.StepsLeft = a - 1
	Fn6718(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn6424(m, d, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, d, 9076941, 0)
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
	K = Fn8106(m, l0, l1, l2, 1, d, J, l, l)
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
func Fn8192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, S, C, D, E, F, G, T, H, U, I, J, K, c, h, L int32
	var i, j, k, d, N, l, n, o, O, p, q, r, e, P, s, t int32
	var u, Q, v, w, x, f, R, y, z, A, V, g int32
	m.StepsLeft = a - 1
	B = Fn8175(m, l0, l1)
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
	H = Fn8174(m, l0, l1, l2)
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
	L = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	if base.B2i32(h == K)|base.B2i32(h != L) != 0 {
		l = h
		n = L
		goto c
	}
	i = c + 1
	j = 8895500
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
	O = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if base.B2i32(o == 0)|base.B2i32(o != O) != 0 {
		s = o
		t = O
		goto e
	}
	p = c + 1
	q = 8822339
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
	Q = int32(*(*uint8)(unsafe.Add(b, _consts[81])))
	if base.B2i32(u == 0)|base.B2i32(u != Q) != 0 {
		y = u
		z = Q
		goto f
	}
	v = c + 1
	w = 8822427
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
		G = *(*int32)(unsafe.Add(b, uint32(F<<3)+uint32(_consts[82])))
		*(*int32)(unsafe.Add(b, uint32(l2)+24)) = G
		m.StepsLeft = a - 1
		T = Fn24556(m, G)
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
	V = *(*int32)(unsafe.Add(b, uint32(A<<3)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = V
	goto p
}
func Fn8308(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn8695(m, 0)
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
	i = Fn7886(m, c, B, C, D, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6551(m, h)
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
	Fn8696(m, c)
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
	Fn8696(m, c)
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
	f = Fn6269(m, 1)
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
	w = Fn6522(m, f, 65537)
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
	g = Fn6550(m)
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
	Fn6553(m, g, 3222, l0)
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
	t = Fn8736(m, p, r, s)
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
	K = Fn8250(m, l1, l, c)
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
func Fn8325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8630635)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 147, h, h)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8612139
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
	j = Fn8437(m, l0, d)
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
	Fn11763(m, l1, 9076941, 0)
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8612110)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 147, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = -2
	goto b
}
func Fn8406(m *base.Module, l0 int32) int32 {
	return 114
}
func Fn8429(m *base.Module, l0 int32) {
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
	Fn7600(m, i)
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
	Fn7600(m, e)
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
	Fn7600(m, g)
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
func Fn8443(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8747901)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 147, j, j)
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
	f = 9076941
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8429822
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
	H = Fn8434(m, l0, d)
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
	t = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn8442(m, l0, -1, 49648, 1, l1, 0)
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
	y = Fn6329(m)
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
	B = Fn8440(m, l0, -1, 49648, 1, 0, l1)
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
	w = Fn6327(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
g:
	m.StepsLeft = b - 1
	D = Fn8596(m, l1)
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
	F = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	k = F
	goto j
}
func Fn8514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	o = Fn6868(m, d+12, l0)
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
	t = Fn6312(m, B, C)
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
	Fn11763(m, L, 9076941, 0)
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
	w = Fn6312(m, H, o)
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
	Fn11763(m, J, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8427335)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, s, t, t)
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
	j = Fn24548(m, c, l1)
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
	y = Fn24556(m, c)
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
func Fn8856(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, s, b, j, t, k, e, g, l, n, h, u, o, v, p, w int32
	var q, x, r, y, z, i int32
	var d int64
	f = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	if l0 == f {
		goto d
	}
	k = l0
e:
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
f:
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
		goto f
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = c - 1
	r = Fn6412(m, x, b+8)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if r == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	i = z
c:
	m.G0 = b + 80
	m.StepsLeft = c
	return i
d:
	m.StepsLeft = c - 1
	j = Fn8857(m, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j == 0 {
		i = f
		goto c
	}
	k = j
	goto e
b:
	m.StepsLeft = c
	return 0
g:
	i = 0
	goto c
}
func Fn9185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	g = 10915600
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
func Fn9737(m *base.Module, l0 int32) int32 {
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
	c = Fn11760(m, 80, 9076941, 0)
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
	o = Fn8906(m, l, n, c+16, c+20)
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
	s = Fn8906(m, q, r, c+24, c+28)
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
	w = Fn8906(m, u, v, c+32, c+48)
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
	A = Fn8906(m, y, z, c+36, c+52)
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
	E = Fn8906(m, C, D, c+40, c+56)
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
	I = Fn8906(m, G, H, c+44, c+60)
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
	Fn9738(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, c, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	K = Fn8456(m, g)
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
func Fn9871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn10016(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn24549(m, 8559888, p)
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
		s = 8927678
		goto f
	case 1:
		goto m
	default:
	}
g:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8494145)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524550, w, w)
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
	S = Fn24549(m, 8508471, y)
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
	Y = Fn24549(m, 8612184, D)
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
	Fn11763(m, ab, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = G
	m.StepsLeft = a - 1
	ad = Fn6741(m, d, l0+16, G, l0+20)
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
	k = Fn6298(m, L)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	t = Fn6298(m, N)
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
	s = 8930686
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
	Fn11763(m, U, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	B = Fn6311(m, W)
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
func Fn10099(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn24549(m, 8417768, l)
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
	G = Fn24549(m, 8508471, t)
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
	P = Fn8898(m, l0+16, l1, O)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8811459)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524550, y, y)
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
	Fn6443(m, B, C, 9076941, 0)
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
	f = Fn6440(m, r, 9076941, 0)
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
	Fn11763(m, I, 9076941, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	x = Fn6311(m, K)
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
func Fn10176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	E = Fn10196(m, y, z, 8808388, l0, 0, l1, B, D)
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
	N = Fn10196(m, G, H, 8808388, l0, c, l1, J, L)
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
	Fn8248(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn8248(m, R)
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
	o = Fn10196(m, h, i, 8417768, l0, 0, l3, k, n)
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
	w = Fn10196(m, q, r, 8417768, l0, 1, l3, t, v)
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
func Fn10326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, B, c, C, o, g, p, D, q, r, h, E, F, s, i, t int32
	var G, u, v, j, k, w, x, l, y, H, z, A, n, I, J, K int32
	var L, N, O, e int32
	var f int64
	d = 0
	B = m.G0
	c = B - 352
	m.G0 = c
	if l0 == d {
		e = d
		goto a
	}
	if l1 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if C == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	g = l1
	p = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	D = Fn24549(m, 8688840, p)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		goto i
	}
	q = g + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		g = q
		p = r
		goto h
	}
d:
	h = 0
j:
	if h != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto e
	}
	i = l1
	t = s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn24549(m, 8429822, t)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto n
	}
	u = i + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		i = u
		t = v
		goto m
	}
e:
	j = 0
o:
	if j == 0 {
		goto b
	}
	k = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+336)) = uint16(k)
	f = 0
	*(*int64)(unsafe.Add(b, uint32(c)+328)) = f
	*(*int64)(unsafe.Add(b, uint32(c)+320)) = f
	*(*int64)(unsafe.Add(b, uint32(c)+312)) = f
	*(*int64)(unsafe.Add(b, uint32(c)+304)) = f
	*(*int64)(unsafe.Add(b, uint32(c)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(c)+288)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+284)) = c + 288
	w = c + 16
	base.MemoryFill(m, w, k, int32(256))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	if base.B2i32(l1 == k)|0 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if x == 0 {
		goto f
	}
	l = l1
	y = x
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn24549(m, 8508471, y)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto q
	}
	z = l + 20
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A != 0 {
		l = z
		y = A
		goto p
	}
f:
	n = 0
r:
	m.StepsLeft = a - 1
	I = Fn6739(m, j, c+284, 50)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I == 0 {
		e = d
		goto a
	}
	if n != 0 {
		goto s
	}
g:
	m.StepsLeft = a - 1
	N = Fn10344(m, l0, c+288, c+16)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N != 0 {
		goto b
	}
	e = d
a:
	m.G0 = c + 352
	m.StepsLeft = a
	return e
b:
	e = 1
	goto a
i:
	h = g
	goto j
k:
	m.StepsLeft = a - 1
	E = Fn6726(m, h, l0+20)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		e = d
		goto a
	}
	goto l
c:
	m.StepsLeft = a
	return 0
n:
	j = i
	goto o
q:
	n = l
	goto r
s:
	m.StepsLeft = a - 1
	K = Fn6739(m, n, c+12, 256)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K == 0 {
		e = d
		goto a
	}
	goto g
	goto g
}
func Fn10684(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, f, g, d, l, n, e, o, p, h, q, i, r, s int32
	var t, u, v, w, x, y, z, A int32
	var B, C, D, E, F int64
	m.StepsLeft = b - 1
	c = Fn11760(m, 44, 9076941, 0)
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
	i = Fn6314(m, h, q)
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
	Fn8696(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn8447(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn8447(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11763(m, y, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn11763(m, c, 9076941, 0)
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
func Fn11293(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bh)
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bj)
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bl)
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bn)
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bp)
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
		br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(br)
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(bt)
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[84]))))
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
			av = 10924176
			bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>5)&12+av+int32(uint32(h)>>6)&240)+1280))
			bx = *(*int32)(unsafe.Add(a, uint32(h&63<<2)+uint32(_consts[85])))
			by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>13)&252)+uint32(_consts[86])))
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
			G = 10924176
			bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(F)%32))&aA+G+int32(uint32(f)>>5)&240)+256))
			bB = *(*int32)(unsafe.Add(a, uint32(f&63<<(uint(E)%32))+uint32(_consts[87])))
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
		Fn9293(m, e+136, e, 1)
		a = m.M
		b = m.StepsLeft
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bF)
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bH)
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bJ)
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bL)
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bN)
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bP)
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bR)
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[84]))))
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
			aZ = 10924176
			bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>5)&12+aZ+int32(uint32(i)>>6)&240)+1280))
			bV = *(*int32)(unsafe.Add(a, uint32(i&63<<2)+uint32(_consts[85])))
			bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>13)&252)+uint32(_consts[86])))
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
			V = 10924176
			bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(U)%32))&a4+V+int32(uint32(g)>>5)&240)+256))
			bZ = *(*int32)(unsafe.Add(a, uint32(g&63<<(uint(T)%32))+uint32(_consts[87])))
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
		Fn9293(m, e+128, e, 1)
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
func Fn11524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn11525(m, l0, f, l1)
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
	d = Fn11569(m, t, 1)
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
	i = Fn11569(m, B, 0)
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
	k = Fn11569(m, F, 10)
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
	n = Fn11569(m, J, 11)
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
	p = Fn11569(m, O, 15)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8686717)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11757(m, 15, 786691, h, h)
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
	D = Fn6402(m, i)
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
	H = Fn6402(m, k)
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
	L = Fn6402(m, n)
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
	Q = Fn6402(m, p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = Q
	goto o
}
func Fn11646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	F = Fn8591(m, l0)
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
	Fn8953(m, l2, l1, l3, d, l0+32, H, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8592(m, l0, K)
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
	y = Fn8591(m, l0)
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
	Fn8953(m, o, n, i<<3, d, l0+32, A, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn8592(m, l0, D)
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
	r = Fn8591(m, l0)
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
	Fn8953(m, f, e, -2147483648, d, l0+32, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8592(m, l0, w)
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
func Fn11685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	F = Fn8591(m, l0)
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
	Fn8953(m, l2, l1, l3, d, l0+32, H, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8592(m, l0, K)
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
	y = Fn8591(m, l0)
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
	Fn8953(m, o, n, i<<3, d, l0+32, A, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn8592(m, l0, D)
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
	r = Fn8591(m, l0)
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
	Fn8953(m, f, e, -2147483648, d, l0+32, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8592(m, l0, w)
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
func Fn11836(m *base.Module, l0 int32) int32 {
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
	d = Fn6269(m, f)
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
	k = Fn11831(m, l0, c+15, 5, 0, 8470625)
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
	G = Fn6277(m, d, l)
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
	Fn7823(m, q)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11835(m, d)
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
	Fn12044(m)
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
	i = Fn11831(m, e, c+15, 5, 1, 8470625)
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
	B = Fn6277(m, d, j)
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
	o = Fn7824(m, i)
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
	p = Fn7824(m, k)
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
func Fn12078(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	m.StepsLeft = b - 1
	j = Fn730(m, h, 8861154, c)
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
	q = Fn8257(m, e)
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
	d = Fn8244(m)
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
	v = Fn8237(m, d, e)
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
	x = Fn8266(m, d, s, t)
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
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
g:
	m.StepsLeft = b - 1
	Fn8248(m, d)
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
	Fn700(m, 1, 8645436, 0)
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
	A = Fn11842(m, e, d, 0)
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
func Fn12153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn12247(m *base.Module, l0 int32) {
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
	if l0 == 11114608 {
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
	n = *(*int32)(unsafe.Add(a, _consts[89]))
	if n != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[93]))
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
	Fn12231(m, d, b)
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
	o = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = c - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 57636660
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = s - p
	t = 57636696
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = u - 1
	goto j
}
func Fn12275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if l != 0 {
		goto f
	}
g:
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	if n != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	if o != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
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
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))) = z
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = l
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = n
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = o
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = p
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
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))) = x
	y = x
	goto r
s:
	z = l2
	goto t
}
func Fn12280(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, t, d int64
	var i, j, u, k, l, v, c, f, w, x, n, e, y, z, A, B int32
	var o, p, q, C, D, E, r int32
	var g float64
	_ = B
	h = 0
	i = 11117040
	if l0 == 0 {
		c = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j == 0 {
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(u) <= uint32(l1) {
		goto c
	}
	c = j + l1*40
b:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&36 != 0 {
		goto e
	}
	if f&8 != 0 {
		goto f
	}
	if f&18 == 0 {
		d = h
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == 0 {
		d = h
		goto a
	}
	x = m.G0
	n = 16
	e = x - n
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	B = Fn12410(m, y, e+8, z, A)
	a = m.M
	b = m.StepsLeft
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + n
	d = t
a:
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 25
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = l
	m.StepsLeft = b - 1
	Fn12298(m, k, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = i
		goto b
	}
i:
	m.StepsLeft = b
	return 0
e:
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	d = s
	goto a
f:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(g, float64(-9.223372036854775e+18)) != 0 {
		goto j
	}
	if base.F64_gt(g, float64(9.223372036854775e+18)) != 0 {
		goto k
	}
	d = base.I64_trunc_sat_f64_s(g)
	goto a
j:
	d = int64(-9223372036854775807 - 1)
	goto a
k:
	d = 9223372036854775807
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto l
	}
d:
	m.StepsLeft = b - 1
	D = Fn12289(m, o, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	r = D
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	goto h
l:
	q = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+83)))
	if C == q {
		r = q
		goto m
	}
	goto d
	goto d
}
func Fn12331(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn12291(m, l3, h, 0)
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
	e = Fn12439(m, l0, l1, l2, k, 0)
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
	Fn12351(m, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 88161
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575412
	g = 11
	m.StepsLeft = b - 1
	Fn12226(m, g, 8820247, c)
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
func Fn12417(m *base.Module, l0 int32) int32 {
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
	h = Fn12429(m, b, 240)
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
	v = Fn12430(m, c, 8, k, 1, k)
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
func Fn12442(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, g, o, p, q, h, r, f, s, t, u, v int32
	var w, x, y, z, A, B, e, i, C, D, E, c int32
	var F int64
	_, _ = w, y
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 4 {
		goto c
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	if g != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	h = Fn12645(m, l0, q, F, 0, d+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h != 0 {
		c = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto f
	}
g:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C == 0 {
		c = e
		goto a
	}
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 0 {
		c = e
		goto a
	}
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
	c = e
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = l
	goto a
d:
	m.StepsLeft = b - 1
	o = m.T0[g].(func(*base.Module, int32) int32)(m, 410)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		c = 10
		goto a
	}
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	if s != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto g
j:
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = 57636660
	x = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = x - u
	y = 57636696
	z = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = z - 1
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto i
}
func Fn12476(m *base.Module, l0 int32, l1 int32) {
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
	n = 57637052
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))))
	if e == r {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[105]))))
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
func Fn12514(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(b, _consts[106]))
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
	f = Fn24380(m, e, c+44, 74432880, 74432884, 1)
	b = m.M
	a = m.StepsLeft
	if f == -1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, _consts[48]))
	m.StepsLeft = a - 1
	o = Fn24376(m, f, n, 0)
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
func Fn12593(m *base.Module, l0 int32) int32 {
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
	bC = Fn12291(m, l0, aE, 1)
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
	aG = Fn12409(m, l0, l0)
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
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[107]))))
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
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(bV)+uint32(_consts[107]))))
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
	at = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[108]))))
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
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aQ)+uint32(_consts[107]))))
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
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(bO)+uint32(_consts[107]))))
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
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[108]))))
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
func Fn12691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	az = Fn12614(m, l3, l2, Z, 1)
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
	Fn12628(m, l5, l4, Z)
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
func Fn12717(m *base.Module, l0 int32) int32 {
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
	i = Fn12279(m, h)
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
	l = Fn12284(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b - 1
	o = Fn12284(m, e)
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
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	if q != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, _consts[93]))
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
	r = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 57636660
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = v - s
	w = 57636696
	x = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = x - 1
	goto i
f:
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	if A != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, _consts[93]))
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
	B = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 57636660
	F = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = F - C
	G = 57636696
	H = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = H - 1
	goto k
}
func Fn12847(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7876
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if f&524288 != 0 {
		goto b
	}
	k = 7875
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(r)+140))
	if l < i {
		goto d
	}
	m.StepsLeft = c - 1
	t = Fn12416(m, b+4, l1)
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
	Fn12290(m, d, 8991591, b)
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
func Fn12981(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13036(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn13024(m, j, i, l1, j)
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
	B = Fn13017(m, 0, z, A, -1)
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
func Fn13038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn12237(m, g)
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
	t = Fn12251(m, h, g)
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
func Fn13044(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn12252(m, e, c, i)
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
	s = Fn12251(m, e, i)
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
func Fn13063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, g, e, f, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, h int32
	_, _ = p, w
	i = m.G0
	c = i - 32
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	d = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&k != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g != 44 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn13063(m, l0, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		d = h
		goto d
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	if g != 54 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 168 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7825
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7826
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(o)
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn13095(m, l0, f, e, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 168 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7825
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7826
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(v)
	m.StepsLeft = b - 1
	w = Fn12416(m, c+4, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13095(m, l0, e, f, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	p = Fn12416(m, c+4, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if r == 0 {
		goto c
	}
	goto g
b:
	m.StepsLeft = b
	return
}
func Fn13107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn12836(m, l0, B, h)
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
	Fn12836(m, l0, l1, l2)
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
	l = Fn13008(m, l0, l1)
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
	x = Fn12430(m, c, 81, l, l2, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn13243(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = Fn12387(m, l0, 24)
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
	B = Fn12410(m, y, e+8, z, A)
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
	D = Fn12294(m, C, 8550761, -1, n, -1)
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
func Fn13284(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn13272(m, l0, o, f)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9035005
	k = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	m.StepsLeft = c - 1
	v = Fn13285(m, b+12, 0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = c - 1
	Fn12761(m, b+32, l, l)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn12767(m, y)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = c - 1
	u = Fn24556(m, e)
	a = m.M
	c = m.StepsLeft
	k = u
	goto h
c:
	if i&1 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	s = Fn12244(m, d, 1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto f
}
func Fn13472(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn13430(m)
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
	y = Fn13432(m, j, l1)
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
	c = *(*int32)(unsafe.Add(a, _consts[109]))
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	if G == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	if q != 15 {
		goto p
	}
	s = 1
	m.StepsLeft = b - 1
	J = Fn1383(m, 8675952, 25, s, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	L = Fn1383(m, 8656384, 21, 1, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	d = *(*int32)(unsafe.Add(a, _consts[109]))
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
	w = Fn1383(m, 8656384, 21, 1, 0)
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
	T = Fn13394(m, j)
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
	H = Fn1383(m, 8562099, 22, r, r)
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
func Fn13551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = *(*int32)(unsafe.Add(b, _consts[113]))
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
	y = Fn13534(m, l0, l3, l1)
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
	j = Fn13477(m, f, 0)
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
	h = Fn13477(m, 10, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+8))
	o = 8930660
	c = B
	d = 8930650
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
func Fn13647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, j, l, ao, g, u, ap, v, w, T, aq, U, V, W, x, y int32
	var ar, z, X, A, B, Y, as, C, n, d, at, au, e, D, av, aw int32
	var E, F, Z, ax, aa, ab, ac, G, H, ay, I, ad, o, f, c, az int32
	var p, aA, k, aB, aC, aD, ae, af, h, aE, aF, aG, aH, ag, aI, q int32
	var aJ, i, J, aK, K, L, ah, aL, ai, aj, ak, N, O, aM, P, al int32
	var Q, R, am, aN, S int32
	var r, s, t int64
	_ = aE
	an = m.G0
	j = an - 16
	m.G0 = j
	l = *(*int32)(unsafe.Add(a, _consts[114]))
	ao = m.G0
	g = ao - 32
	r = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == 0 {
		goto h
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ap != 0 {
		goto i
	}
	B = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = B + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	if as == u {
		B = Y
		goto j
	}
	C = Y - 1
c:
	n = l
	d = C + l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at != 0 {
		goto l
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return
h:
	C = 0
	goto c
i:
	v = l + 1
	w = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = g + int32(uint32(w)>>3)&28
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = int32(int64(aq) | int64(U<<(uint(w)%32)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V != 0 {
		v = v + U
		w = V
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if W == 0 {
		A = l1
		goto d
	}
	x = l1
	y = W
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(y)>>3)&28)))
	if int32(uint32(ar)>>(uint(y)%32))&1 == 0 {
		A = x
		goto d
	}
	z = x + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if X != 0 {
		x = z
		y = X
		goto n
	}
	A = z
d:
	C = A - l1
	goto c
l:
	au = m.G0
	e = au - 32
	m.G0 = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	aw = Fn24548(m, d, base.I32_extend8_s(D))
	a = m.M
	b = m.StepsLeft
	o = aw
a:
	m.G0 = e + 32
	f = o - d
	m.StepsLeft = b - 1
	c = Fn5034(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = c + 16
	if f != 0 {
		goto q
	}
r:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(aA)
	if l2 != 0 {
		goto s
	}
	af = 262
t:
	h = f + d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	m.StepsLeft = b - 1
	aE = Fn4591(m, l0, c, j)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = aH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
e:
	q = *(*int32)(unsafe.Add(a, _consts[114]))
	aJ = m.G0
	i = aJ - 32
	t = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(i))) = t
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if J == 0 {
		goto u
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aK != 0 {
		goto v
	}
	R = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = R + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h+R))))
	if aN == J {
		R = am
		goto w
	}
	S = am - 1
f:
	n = q
	d = S + h
	goto k
x:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	E = n + 1
	F = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = e + int32(uint32(F)>>3)&28
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(int64(ax) | int64(aa<<(uint(F)%32)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ab != 0 {
		E = E + aa
		F = ab
		goto y
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ac == 0 {
		o = d
		goto a
	}
	G = d
	H = ac
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(H)>>3)&28)))
	if int32(uint32(ay)>>(uint(H)%32))&1 != 0 {
		o = G
		goto a
	}
	I = G + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ad != 0 {
		G = I
		H = ad
		goto z
	}
	o = I
	goto a
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if av != 0 {
		goto x
	}
	goto p
b:
	m.StepsLeft = b
	return
q:
	base.MemoryCopy(m, p, d, f)
	goto r
s:
	k = p
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(p+f) {
		goto B
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		goto C
	}
	ae = 262
D:
	af = ae
	goto t
B:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aC)
	k = k + 1
	goto A
C:
	ae = 6
	goto D
u:
	S = 0
	goto f
v:
	K = q + 1
	L = J
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = i + int32(uint32(L)>>3)&28
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = int32(int64(aL) | int64(ai<<(uint(L)%32)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aj != 0 {
		K = K + ai
		L = aj
		goto E
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 0 {
		Q = h
		goto g
	}
	N = h
	O = ak
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(O)>>3)&28)))
	if int32(uint32(aM)>>(uint(O)%32))&1 == 0 {
		Q = N
		goto g
	}
	P = N + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if al != 0 {
		N = P
		O = al
		goto F
	}
	Q = P
g:
	S = Q - h
	goto f
}
func Fn13688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, g, h, f, i, r, c, s, j, k, t, l, n, u, d int32
	var v, o, p, w, x, y, z, A int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, 4))
	if l == 0 {
		goto c
	}
	n = l
f:
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = v - 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	p = d + 16
	if o == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4685(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e - 16
	m.StepsLeft = b
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4685(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(i != r)|base.B2i32(i == -1) != 0 {
		n = f
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	k = c + 16
	if j != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4424(m, k)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto b
	}
d:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn4424(m, p)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn13942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, d, e, f, p, g, q, r, s, t, u, v int32
	var w, x, y, h, i, j, z, A, B, C, D, E, F int32
	_, _ = t, B
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch c - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if c == 161 {
		goto f
	}
	if c != 173 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	l = Fn2393(m, k)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(o)+136))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f
	if f != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+144)) = 3
	m.StepsLeft = b
	return 1
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	B = Fn2393(m, A)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	w = Fn2393(m, v)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, w)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j
	if j != 0 {
		goto c
	}
	goto a
d:
	m.StepsLeft = b - 1
	Fn13980(m, l0, l1, 28)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = Fn2393(m, s)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = u
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	g = Fn13989(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	if g == 0 {
		goto a
	}
	goto c
b:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto i
}
func Fn13988(m *base.Module, l0 int32) int32 {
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
	f = e*40 + 11150464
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
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	if g != A {
		goto c
	}
	if 17 <= uint32(g) {
		goto i
	}
	q = f
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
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
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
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
	v = Fn13738(m, o, r, g)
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
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	m.StepsLeft = b - 1
	x = Fn13741(m, o, E, g+(w^-1))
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
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	m.StepsLeft = b - 1
	y = Fn13736(m, z, H, w)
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
func Fn14058(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8692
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
	e = Fn2399(m, B)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8692
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8692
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
	x = Fn14060(m, l0, w)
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
func Fn14097(m *base.Module, l0 int32, l1 int32) {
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
			s = r + 11319536
		} else {
			s = r + 11320240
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
func Fn14098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 11320276
	m.StepsLeft = c - 1
	ac = Fn14066(m, ab, 8580814, e+16)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 11320276
	m.StepsLeft = c - 1
	am = Fn14066(m, al, 9003125, e)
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
	Fn14114(m, d)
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
	G = F + 11320240
J:
	aj = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = aj
	goto x
I:
	G = F + 11319536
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
	W = V + 11320240
N:
	aF = *(*int32)(unsafe.Add(a, uint32(W)+16))
	X = aF
	goto p
M:
	W = V + 11319536
	goto N
}
func Fn14136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		f = 8746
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
	i = Fn14184(m, l0, d)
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
	f = 8749
	goto c
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = i
	m.StepsLeft = b
	return 0
}
func Fn14194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn14195(m, c+24, c, l2, l1)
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
	Fn14197(m, c+24, c, h)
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
	i = Fn14033(m, c, t)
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
	Fn14032(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = d + 48
	m.StepsLeft = a - 1
	z = Fn14196(m, o)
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
	j = Fn14034(m, c, e)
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
func Fn14211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = 8491487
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
	aq = Fn14729(m, l1, l2, l3)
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
	ao = Fn5521(m, l1, l2, 0)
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
	C = 8926185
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
	v = Fn5077(m, l2, D)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	U = Fn5517(m, l1, v)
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
	ak = Fn5521(m, l1, c, aj)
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
	ah = *(*int32)(unsafe.Add(b, _consts[62]))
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
func Fn14671(m *base.Module, l0 int32) int32 {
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
	n = Fn14693(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[121]))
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
	f = *(*int32)(unsafe.Add(b, _consts[122]))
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
	L = Fn14694(m, K, d, ab, 1)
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
	Fn4419(m, N, l0)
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
	Y = Fn13614(m)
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
	Fn14695(m, I, d, n, L)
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
	Fn13617(m, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, e, p, h, q, i, j, r, k, f, s, t, u, l int32
	var g int32
	var c float64
	n = m.G0
	d = n - 16
	m.G0 = d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch o - 4 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4715(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = t
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	g = 0
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = s
	goto g
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 58 <= p {
		goto h
	}
	h = 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = 0
	m.StepsLeft = b - 1
	j = Fn4708(m, e+16, q, l1, d+8, h, i, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == 5 {
		goto i
	}
	if j != 0 {
		goto b
	}
	g = h
	goto c
h:
	g = 1
	goto c
a:
	m.StepsLeft = b
	return 0
i:
	c = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		f = 0
		goto d
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_s(c)
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto k
	}
	k = -2147483648
l:
	f = k
	goto d
k:
	k = 2147483647
	goto l
}
func Fn14803(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, e, q, f, r, s, l, g, t, u, v, c, d, h, w int32
	var x, i, y, z, n, A, B, C, o, D, E, j int32
	k = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if p&1 != 0 {
		j = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if q&1 != 0 {
		goto c
	}
	if e == 0 {
		j = k
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn24556(m, e)
	a = m.M
	b = m.StepsLeft
	if 1073741824 <= uint32(f) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = f<<2 | 1
	m.StepsLeft = b - 1
	g = Fn5035(m, s, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = g
	d = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != 0 {
		goto g
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = E
a:
	m.StepsLeft = b
	return j
c:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn14798(m, l0, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn14798(m, l0, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
g:
	if uint32((h-32)&255) <= 94 {
		goto h
	}
	w = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = 48
	y = int32(uint32(x)>>6) | i
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = 7
	A = int32(uint32(z)>>3)&n | i
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = B&n | i
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(C)
	o = c + 4
i:
	c = o
	d = d + 1
	goto f
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
	o = c + 1
	goto i
}
func Fn14879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, b, h, i, d, e, j, l, f, s, n, o, p, k, q, r int32
	var t int32
	c = l0 + l1
	b = l0
	h = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(b) {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if uint32((i-58)&255) < 246 {
		goto b
	}
	d = 0
	e = (i - 48) & 255
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = b + d
	if d == c-1-b {
		goto e
	}
	l = 1
	f = d + l
	s = int32(*(*uint8)(unsafe.Add(g, uint32(j+l))))
	n = (s - 48) & 255
	if uint32(n) <= 9 {
		goto f
	}
	p = f
	k = b + f
g:
	if e|base.B2i32(1 < uint32(p)) != 0 {
		goto h
	}
	q = 0
i:
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(g, uint32(l2+h<<2))) = e
	r = h + 1
	if r == 4 {
		goto j
	}
	if uint32(c) <= uint32(j+1) {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(g, uint32(k))))
	if t == 46 {
		b = j + 2
		h = r
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
e:
	p = c - b
	k = c
	goto g
f:
	o = e*10 + n
	if 255 < uint32(o) {
		goto a
	}
	if uint32(f) <= 2 {
		d = f
		e = o
		goto d
	}
	goto a
h:
	q = base.B2i32(i == 48)
	goto i
j:
	m.StepsLeft = a
	return base.B2i32(c == k)
}
func Fn14913(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, k, l, f, n, o, g, p, q, h, r, s, i, t, u int32
	var d, v, w int32
	var j, x, y, z, A int64
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i != 0 {
		goto m
	}
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = j
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, c, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, c, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, c, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e int32
	var f, g, h, b, c, d, i, j, k, l, n, o, p, q, r, s int64
	var t, u, v int64
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		f = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
		g = int64(*(*int32)(unsafe.Add(a, uint32(l1)+12)))
		h = f * g
		b = 63
		c = 32768
		d = 16
		i = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
		j = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
		k = i * j
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = base.I32_wrap_i64(int64(uint64(h+h>>(uint(b)%64)+c)>>(uint(d)%64))) + base.I32_wrap_i64(int64(uint64(k+k>>(uint(b)%64)+c)>>(uint(d)%64)))
		l = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
		n = f * l
		o = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
		p = i * o
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.I32_wrap_i64(int64(uint64(n+n>>(uint(b)%64)+c)>>(uint(d)%64))) + base.I32_wrap_i64(int64(uint64(p+p>>(uint(b)%64)+c)>>(uint(d)%64)))
		q = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
		r = g * q
		s = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
		t = j * s
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_wrap_i64(int64(uint64(r+r>>(uint(b)%64)+c)>>(uint(d)%64))) + base.I32_wrap_i64(int64(uint64(t+t>>(uint(b)%64)+c)>>(uint(d)%64)))
		u = q * l
		v = o * s
		*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_wrap_i64(int64(uint64(u+u>>(uint(b)%64)+c)>>(uint(d)%64))) + base.I32_wrap_i64(int64(uint64(v+v>>(uint(b)%64)+c)>>(uint(d)%64)))
	} else {
	}
	return
}
func Fn15070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var k, l, G, n, o, d, v, p, e, c, w, g, h, x, y, z int32
	var q, r, s, H, t, A, i, f, u, B int32
	var C, j, D, E, I, F int64
	_ = G
	if uint32(l1) < uint32(l0) {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		l = *(*int32)(unsafe.Add(a, uint32(l3)+28))
		G = base.B2i32(l < k)
		if l < k {
			n = l2
		} else {
			n = l3
		}
		o = *(*int32)(unsafe.Add(a, uint32(n)+24))
		d = *(*int32)(unsafe.Add(a, uint32(n)+28))
		v = o - d
		if l < k {
			p = l3
		} else {
			p = l2
		}
		e = *(*int32)(unsafe.Add(a, uint32(p)+24))
		c = *(*int32)(unsafe.Add(a, uint32(p)+28))
		w = e - c
		if base.B2i32(e != o)&base.B2i32(c != d) == 0 {
			g = l0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = *(*int32)(unsafe.Add(a, uint32(g+28)))
				if h < d {
					x = e
				} else {
					x = h + v
				}
				if c < h {
					y = x
				} else {
					y = h + w
				}
				*(*int32)(unsafe.Add(a, uint32(g+24))) = y
				z = g + 40
				if uint32(z) <= uint32(l1) {
					g = z
					continue
				}
				break
				break
			}
		} else {
			q = o - e
			r = d - c
			s = 0
			C = base.I64_extend_i32_s(r)
			H = base.B2i32(r < s)
			if r < s {
				j = 0 - C
			} else {
				j = C
			}
			if j == 0 {
				t = 2147483647
			} else {
				D = base.I64_extend_i32_s(q)
				if q < 0 {
					E = 0 - D
				} else {
					E = D
				}
				I = base.I64_div_u_s(E<<16+int64(uint64(j)>>1), j)
				t = base.I32_wrap_i64(I)
			}
			if base.B2i32(q < 0)^H != 0 {
				A = s - t
			} else {
				A = t
			}
			i = l0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = *(*int32)(unsafe.Add(a, uint32(i+28)))
				if f <= c {
					u = f + w
				} else {
					if d <= f {
						u = f + v
					} else {
						F = base.I64_extend_i32_s(f-c) * base.I64_extend_i32_s(A)
						u = e + base.I32_wrap_i64(int64(uint64(F+F>>63+32768)>>16))
					}
				}
				*(*int32)(unsafe.Add(a, uint32(i+24))) = u
				B = i + 40
				if uint32(B) <= uint32(l1) {
					i = B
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
func Fn15123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, g, f, s, t, h, u, i, v, j, k, w, x, y int32
	var l, z, A, B, C, D, E, n, F, G, H, I, J, K, o, p int32
	var q, L, d int32
	r = m.G0
	c = r - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if g == 0 {
		goto c
	}
	h = g
d:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(u) < uint32(l1) {
		d = 6
		goto b
	}
	if l1 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn14912(m, e, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	m.StepsLeft = b - 1
	J = Fn15014(m, e, I, c+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		d = o
		goto b
	}
	p = 0
	m.StepsLeft = b - 1
	q = Fn15121(m, l0, p, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if uint32(q) < 4294967294 {
		d = q
		goto b
	}
f:
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	f = Fn15118(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if f != 0 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	h = t
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = v + l1*12
	k = 8
	w = int32(*(*uint16)(unsafe.Add(a, uint32(j-k))))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	y = *(*int32)(unsafe.Add(a, uint32(x)+172))
	m.StepsLeft = b - 1
	l = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, w, c+k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn14912(m, e, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(j-12)))
	m.StepsLeft = b - 1
	n = Fn15121(m, l0, D, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 4294967293 < uint32(n) {
		goto f
	}
	d = n
	goto b
}
func Fn15128(m *base.Module, l0 int32, l1 int32) {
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
	Fn14912(m, c, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn14912(m, c, J)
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
	Fn14912(m, c, o)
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
	Fn14912(m, c, v)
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
	Fn14912(m, c, y)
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
	Fn14912(m, c, t)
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
	Fn14912(m, c, D)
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
func Fn15378(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123]))) = h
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
	o = Fn2147(m, l0+12, 0)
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = z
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = p
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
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
func Fn15440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = Fn15437(m, c+12, d, 0)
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
func Fn15454(m *base.Module, l0 int32) {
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
func Fn15495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn14916(m, e, 0, 1)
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
	l = Fn14916(m, f, 1, 0)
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
func Fn15512(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn14968(m, t, 1, u, j, v, c+12)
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
func Fn15678(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, i, j, g, b, k, r, l, s, t, u, v, w, x, y, n int32
	var h, d, o, z, p, A, B, q, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if i == 0 {
		goto c
	}
	j = f + i<<2 - 4
	g = j
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = r
g:
	s = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if s&-2 == 14 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != 1970170211 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	switch u {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
a:
	n = g - 4
	if uint32(f) <= uint32(n) {
		g = n
		goto e
	}
	h = j
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = z
l:
	A = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if A&-2 == 14 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B == 1970170211 {
		e = d
		goto b
	}
d:
	q = h - 4
	if uint32(f) <= uint32(q) {
		h = q
		goto j
	}
c:
	e = 0
b:
	m.StepsLeft = c
	return e
f:
	l = k
	goto g
h:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	switch w - 4 {
	case 0:
		e = b
		goto b
	default:
		goto a
	case 2:
		goto m
	}
i:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if v != 10 {
		goto a
	}
	e = b
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if y == 13 {
		e = b
		goto b
	}
	goto a
k:
	p = o
	goto l
}
func Fn15705(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, k, l, n, o, p, q, r, f, s, g, h, t int32
	var u, d int32
	var v, w, x, y, z, A int64
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 1398163232 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	v = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = x
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+60)) = uint16(p)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+62)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+62)) = uint16(q)
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+64)) = uint16(r)
	y = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(l1)+68)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(l1)+76)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(l1)+84)) = A
	m.StepsLeft = b - 1
	f = Fn14957(m, l, e, c+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	d = 18
	goto a
c:
	d = 37
	goto a
d:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, f, t, h)
	goto f
}
func Fn16149(m *base.Module, l0 int32, l1 int32) {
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
func Fn16160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn16123(m, l0, 8610708)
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
	Fn16135(m, l0, c+4, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = e
	g = 0
	m.StepsLeft = b - 1
	B = Fn2142(m, g, g, g)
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
	E = Fn2142(m, D, c+8, 4)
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
	Fn16135(m, l0, c+12, 4)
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
	Fn16135(m, l0, l2, d)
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
	I = Fn2142(m, H, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
b:
	goto j
k:
	q = base.B2i32(o&p != p)
	goto l
}
func Fn16165(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn16135(m, l0, c+4, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1700284774
	e = 0
	m.StepsLeft = b - 1
	z = Fn2142(m, e, e, e)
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
	C = Fn2142(m, B, c+8, 4)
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
	Fn16135(m, l0, l, 1)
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
	H = Fn2142(m, G, l, 1)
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
	Fn16135(m, l0, c+12, 4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16176(m *base.Module, l0 int32) int32 {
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
	Fn16171(m, l0, c+f, f)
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
	Fn16123(m, l0, 8716285)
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
	Fn16129(m, l0, 8988941)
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
	Fn16129(m, l0, 8987938)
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
	v = Fn2142(m, e, e, e)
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
	y = Fn2142(m, x, c+12, 4)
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
func Fn16185(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn16187(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn16299(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn16503(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[125]))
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
	Fn693(m, n, i, l, j, k)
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
	T = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126])))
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
	Fn692(m, s, s)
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
	D = Fn714(m, C, B)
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
	N = *(*int32)(unsafe.Add(a, _consts[125]))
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
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[127]))) = r
	goto k
}
func Fn16539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn16657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, G, k, l, n, o, c, f, g, h, H, p, q, r, s, t int32
	var i, u, v, d, w, x, y, z, e, A, j, B, C, D, E, F int32
	a = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(a)>>23))+uint32(_consts[128]))))
	k = G | 256
	l = 8
	n = k * int32(uint32(a)>>(uint(l)%32))
	o = int32(uint32(n) >> 13)
	c = int32(uint32((a<<6-o*o+-1048576)>>(uint(l)%32)*k>>7+n) >> 16)
	f = 1
	g = c << (uint(f) % 32)
	h = c * c
	H = base.B2i32(uint32(g+h) <= uint32(a-f))
	if uint32(g+h) <= uint32(a-f) {
		p = g ^ -1
	} else {
		p = 0
	}
	q = 15
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	s = 17
	t = (p+(a-h))<<(uint(q)%32) | int32(uint32(r)>>(uint(s)%32))
	i = H + c
	u = base.I32_div_u_s(t, i)
	v = 16
	d = u - int32(uint32(u)>>(uint(v)%32))
	w = t - i*d
	x = w<<(uint(s)%32) | r&131071
	y = d * d
	z = x - y
	e = i<<(uint(v)%32) | d
	A = int32(uint32(w)>>(uint(q)%32)) - base.B2i32(uint32(x) < uint32(y))
	if 0 <= A {
		D = z
		E = A
		F = e
	} else {
		j = z + e
		B = e - 1
		C = j + B
		D = C
		E = base.B2i32(uint32(C) < uint32(j)) - base.B2i32(uint32(e) <= uint32(j))
		F = B
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	*(*int32)(unsafe.Add(b, uint32(l0))) = F
	return E
}
func Fn16752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(N)%32)))+uint32(_consts[129]))))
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
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(C)%32)))+uint32(_consts[129]))))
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
	Fn16762(m, l1, l0-16, 10)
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
func Fn16808(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn16774(m, d, c+28, j)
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
	O = Fn16774(m, e, c+24, l)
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
		x = 8620815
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
	V = Fn688(m, n)
	a = m.M
	b = m.StepsLeft
	i = V
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, c)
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
	Fn693(m, 1, g, y, y, f)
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
	Fn16763(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	af = Fn16703(m, ad, ae, z)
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
	Fn4702(m, l1)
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
	Fn692(m, p, p)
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
		t = 8620815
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
	L = Fn688(m, k)
	a = m.M
	b = m.StepsLeft
	h = L
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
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
	t = 8667609
	goto g
s:
	h = 8681756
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
	x = 8667609
	goto f
m:
	i = 8681756
	goto d
o:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i = U + 16
	goto d
p:
	Z = *(*int32)(unsafe.Add(a, _consts[130]))
	A = 0
	m.StepsLeft = b - 1
	aa = Fn547(m, Z, A, 8565765, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16814(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, p, q, i, r, s, t, j, d, e, u, v, w int32
	var x, g, y, z, A, f, h, B, k int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	o = Fn730(m, n, 8627461, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+28))
	i = -134217728
	if uint32(q+i) <= uint32(i) {
		goto c
	}
	m.StepsLeft = a - 1
	Fn16763(m, l1, c+24)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16813(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+28))
	d = int32(uint32(j+31) >> 5)
	e = *(*int32)(unsafe.Add(b, uint32(c)+24))
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	if u < d {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)+8))
	g = x
e:
	y = *(*int32)(unsafe.Add(b, _consts[131]))
	z = *(*int32)(unsafe.Add(b, uint32(y)+4))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, 57643816, g, j)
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
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 134217727
	m.StepsLeft = a - 1
	Fn700(m, 1, 8800258, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	v = Fn16525(m, e, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto e
f:
	f = d
	h = d<<2 + g - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)))
	if B != 0 {
		goto i
	}
	k = 1
	if k < f {
		f = f - k
		h = h - 4
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = f
	goto b
}
func Fn16818(m *base.Module, l0 int32, l1 int32) {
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
	J = Fn16774(m, d, c+24, r)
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
	U = Fn717(m, j, c+28, x)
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
	Fn693(m, p, n, F, F, o)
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
	Fn692(m, q, q)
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
		v = 8620815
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
	R = Fn688(m, i)
	a = m.M
	b = m.StepsLeft
	e = R
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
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
	v = 8667609
	goto g
u:
	e = 8681756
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
	Fn700(m, 2, 8801477, c)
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
func Fn16856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn16864(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, X, aM, aN, Y, aO, x, aP, y, z, aQ, A, aR, aS, Z, aT int32
	var aU, aa, aV, B, aW, C, c, e, f, D, E, i, l, ab, n, o int32
	var F, p, G, ac, ad, q, g, ae, af, ag, ah, ai, aj, H, ak, al int32
	var am, I, J, an, ao, ap, aq, ar, K, L, as, j, at, d, au, r int32
	var s, N, t, O, av, aw, u, h, ax, ay, az, aA, aB, aC, P, aD int32
	var aE, aF, Q, R, aG, aH, aI, aJ, aK, S, T, U, V, k, W, aL int32
	var v, aX int32
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+216)))
	X = 1
	if w == 0 {
		z = X
	} else {
		aM = *(*int32)(unsafe.Add(b, uint32(l1)+208))
		if aM != 0 {
			z = X
		} else {
			aN = *(*int32)(unsafe.Add(b, uint32(l1)+200))
			Y = int32(uint32(aN) >> 3)
			aO = *(*int32)(unsafe.Add(b, uint32(l1)+204))
			m.StepsLeft = a - 1
			Fn16853(m, l1, w, aO)
			b = m.M
			a = m.StepsLeft
			if 0 <= base.I32_extend8_s(w) {
				y = Y - 1
			} else {
				x = Y - 1
				aP = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				if x != aP {
					y = x
				} else {
					m.StepsLeft = a - 1
					Fn16858(m, l1)
					b = m.M
					a = m.StepsLeft
					y = x
				}
			}
			m.StepsLeft = a - 1
			Fn16853(m, l1, 128, y)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn16858(m, l1)
			b = m.M
			a = m.StepsLeft
			*(*int64)(unsafe.Add(b, uint32(l1)+204)) = 4294967296
			z = 0
		}
	}
	if z != 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(b, uint32(l1)+212))
		A = int32(uint32(aQ) >> 3)
		aR = *(*int32)(unsafe.Add(b, uint32(l1)+200))
		aS = *(*int32)(unsafe.Add(b, uint32(l1)+208))
		if aS == 0 {
			Z = 1
			aT = *(*int32)(unsafe.Add(b, uint32(l1)+208))
			if aT != 0 {
			} else {
				aU = *(*int32)(unsafe.Add(b, uint32(l1)+200))
				aa = int32(uint32(aU) >> 3)
				aV = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				m.StepsLeft = a - 1
				Fn16853(m, l1, Z, aV)
				b = m.M
				a = m.StepsLeft
				if 0 <= base.I32_extend8_s(Z) {
					C = aa - 1
				} else {
					B = aa - 1
					aW = *(*int32)(unsafe.Add(b, uint32(l1)+204))
					if B != aW {
						C = B
					} else {
						m.StepsLeft = a - 1
						Fn16858(m, l1)
						b = m.M
						a = m.StepsLeft
						C = B
					}
				}
				m.StepsLeft = a - 1
				Fn16853(m, l1, 128, C)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn16858(m, l1)
				b = m.M
				a = m.StepsLeft
				*(*int64)(unsafe.Add(b, uint32(l1)+204)) = 4294967296
			}
		} else {
		}
		c = int32(uint32(aR) >> 3)
		e = l0
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) < uint32(A) {
				D = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				E = A - f
				if base.B2i32(c != D)|base.B2i32(uint32(E) < uint32(c)) == 0 {
					i = e
					l = 0 - f
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if uint32(c) <= uint32(l+A) {
							m.StepsLeft = a - 1
							Fn16858(m, l1)
							b = m.M
							a = m.StepsLeft
							ab = int32(uint32(c) >> 3)
							n = l1
							o = i
							F = ab - 1
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if 0 <= F {
									p = 4
									G = *(*int32)(unsafe.Add(b, uint32(n)))
									ac = 16
									ad = int32(uint32(G) >> (uint(ac) % 32))
									q = *(*int32)(unsafe.Add(b, uint32(n+p)))
									g = 8
									ae = 65280
									af = (ad ^ int32(uint32(q)>>(uint(g)%32))) & ae
									ag = af<<(uint(g)%32) ^ (q&-65536 | ad)
									ah = ag ^ af
									ai = 15728880
									aj = 17
									H = (int32(uint32(ah)>>(uint(p)%32))^ag)&ai*aj ^ ah
									ak = 2
									al = 202116108
									am = 5
									I = (int32(uint32(H)>>(uint(ak)%32))^H)&al*am ^ H
									J = 1
									an = 572662306
									ao = 3
									*(*int32)(unsafe.Add(b, uint32(o+p))) = (int32(uint32(I)>>(uint(J)%32))^I)&an*ao ^ I
									ap = (G ^ q<<(uint(g)%32)) & ae
									aq = G&65535 | q<<(uint(ac)%32) ^ ap<<(uint(g)%32)
									ar = aq ^ ap
									K = (int32(uint32(ar)>>(uint(p)%32))^aq)&ai*aj ^ ar
									L = (int32(uint32(K)>>(uint(ak)%32))^K)&al*am ^ K
									*(*int32)(unsafe.Add(b, uint32(o))) = (int32(uint32(L)>>(uint(J)%32))^L)&an*ao ^ L
									n = n + g
									o = o + g
									F = F - J
									continue
								}
								break
								break
							}
							m.StepsLeft = a - 1
							Fn16856(m, l1, ab, i+c&-8, 0, c&7)
							b = m.M
							a = m.StepsLeft
							i = i + c
							l = l - c
							continue
						}
						break
						break
					}
					e = i
					f = 0 - l
					continue
				}
				if D == c {
					m.StepsLeft = a - 1
					Fn16858(m, l1)
					b = m.M
					a = m.StepsLeft
					as = 0
					*(*int32)(unsafe.Add(b, uint32(l1)+204)) = as
					j = as
				} else {
					j = D
				}
				at = c - j
				if uint32(E) < uint32(at) {
					d = E
				} else {
					d = at
				}
				if j == 0 {
					au = int32(uint32(d) >> 3)
					r = l1
					s = e
					N = au - 1
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if 0 <= N {
							t = 4
							O = *(*int32)(unsafe.Add(b, uint32(r)))
							av = 16
							aw = int32(uint32(O) >> (uint(av) % 32))
							u = *(*int32)(unsafe.Add(b, uint32(r+t)))
							h = 8
							ax = 65280
							ay = (aw ^ int32(uint32(u)>>(uint(h)%32))) & ax
							az = ay<<(uint(h)%32) ^ (u&-65536 | aw)
							aA = az ^ ay
							aB = 15728880
							aC = 17
							P = (int32(uint32(aA)>>(uint(t)%32))^az)&aB*aC ^ aA
							aD = 2
							aE = 202116108
							aF = 5
							Q = (int32(uint32(P)>>(uint(aD)%32))^P)&aE*aF ^ P
							R = 1
							aG = 572662306
							aH = 3
							*(*int32)(unsafe.Add(b, uint32(s+t))) = (int32(uint32(Q)>>(uint(R)%32))^Q)&aG*aH ^ Q
							aI = (O ^ u<<(uint(h)%32)) & ax
							aJ = O&65535 | u<<(uint(av)%32) ^ aI<<(uint(h)%32)
							aK = aJ ^ aI
							S = (int32(uint32(aK)>>(uint(t)%32))^aJ)&aB*aC ^ aK
							T = (int32(uint32(S)>>(uint(aD)%32))^S)&aE*aF ^ S
							*(*int32)(unsafe.Add(b, uint32(s))) = (int32(uint32(T)>>(uint(R)%32))^T)&aG*aH ^ T
							r = r + h
							s = s + h
							N = N - R
							continue
						}
						break
						break
					}
					m.StepsLeft = a - 1
					Fn16856(m, l1, au, e+d&-8, 0, d&7)
					b = m.M
					a = m.StepsLeft
				} else {
					U = e
					V = int32(uint32(j) >> 3)
					k = d
					W = j & 7
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if k == 0 {
							break
						}
						aL = 8 - W
						if uint32(aL) < uint32(k) {
							v = aL
						} else {
							v = k
						}
						m.StepsLeft = a - 1
						Fn16856(m, l1, V, U, W, v)
						b = m.M
						a = m.StepsLeft
						U = U + v
						V = V + 1
						k = k - v
						W = 0
						continue
						break
					}
				}
				aX = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				*(*int32)(unsafe.Add(b, uint32(l1)+204)) = aX + d
				e = e + d
				f = f + d
				continue
				continue
			}
			break
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn17008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn17084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn17085(m, l1, 57523532, 57523544, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8908468
	*(*int32)(unsafe.Add(a, uint32(b))) = 8560858
	m.StepsLeft = c - 1
	Fn40(m, 8525665, b)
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
func Fn17208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn17301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn17082(m, c)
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
	c = Fn17080(m, 52)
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
	f = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	i = f * 12
	m.StepsLeft = b - 1
	d = Fn17080(m, i)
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
func Fn17372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, g, h, i, j, k, l, n, o, p int32
	e = 0
	f = m.G0
	d = f - 224
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn17365(m, d, l1, l0, l3, l2, e, l9)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn17366(m, c, l9)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l9)))
	if j <= 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	k = Fn17366(m, c, l9)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn17562(m, c+136)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17562(m, c+80)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17562(m, c+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.G0 = d + 224
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn17360(m, d+196)
	b = m.M
	a = m.StepsLeft
	goto e
}
func Fn17379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				i = 55052832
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
func Fn17390(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, k, h, l, n, o, p, i, q, r, d, j, s int32
	var t, u, v, w, x, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = e & 268435455
	if f == b {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= 268435455 {
		goto b
	}
	if e&-268435456 != 1610612736 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if f < i {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = r + (f-i)<<1
d:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if j != 56323 {
		goto e
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if v != 8709 {
		c = b
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if w != 8709 {
		c = b
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	c = base.B2i32(x == 8709)
a:
	return c
b:
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = k + e<<2
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l != 3 {
		c = b
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if n != 8709 {
		c = b
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if o != 8709 {
		c = b
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	return base.B2i32(p == 8709)
c:
	q = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d = q + f<<1
	goto d
e:
	if j != 8709 {
		c = b
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if s != 8709 {
		c = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if t != 8709 {
		c = b
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	return base.B2i32(u == 0)
}
func Fn17420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ag, r, ah, ai, c, aj, s, F, u, G, ak, al, e, o, am int32
	var an, ao, ap, aq, v, ar, j, k, as, d, l, i, p, H, I, w int32
	var J, x, K, y, at, L, au, av, N, O, P, Q, z, aw, ax, R int32
	var S, A, T, ay, U, V, W, X, Y, B, az, Z, aa, aA, h, C int32
	var aB, aC, aD, t, q, D, aE, ab, aF, aG, aH, ac, aI, E, ad, aJ int32
	var ae, n, af, aK, aL, aM, aN, f int32
	g = 0
	ag = m.G0
	r = ag - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	if l3 == g {
		f = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ah {
		f = g
		goto a
	}
	if l0 == 0 {
		goto h
	}
	if l1 < 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ai <= l1 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch int32(uint32(c) >> 28) {
	case 0, 6:
		goto i
	case 1, 7, 14:
		goto j
	case 2, 4, 5:
		goto k
	case 3:
		goto l
	case 8, 9:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	f = g
a:
	m.G0 = r + 16
	m.StepsLeft = b
	return f
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	f = g
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	f = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	f = g
	goto a
l:
	m.StepsLeft = b - 1
	aM = Fn17416(m, l0, c, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	f = aM
	goto a
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = aD + 20
	q = -1
	if l1 < 0 {
		n = q
		goto c
	}
	D = c & 268435455
	switch int32(uint32(c)>>28) - 8 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		n = q
	}
c:
	af = n
p:
	m.StepsLeft = b - 1
	aK = Fn17416(m, l0, af, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	f = aK
	goto a
k:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = as + 20
	l = r + 12
	i = -1
	if l1 < 0 {
		h = i
		goto b
	}
	p = c & 268435455
	switch int32(uint32(c)>>28) - 2 {
	case 0:
		goto q
	default:
		h = i
	case 2:
		goto r
	case 3:
		goto s
	}
b:
	C = h
g:
	m.StepsLeft = b - 1
	aB = Fn17416(m, l0, C, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	f = aB
	goto a
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = aj + 20
	F = 0
	if c&-268435456 == 1610612736 {
		goto t
	}
	if 268435455 < uint32(c) {
		j = F
		k = F
		goto d
	}
	if c != 0 {
		goto u
	}
	v = 55052832
v:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	j = v + 4
	k = ar
d:
	if l2 != 0 {
		goto w
	}
x:
	f = j
	goto a
t:
	u = c & 268435455
	G = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if u < G {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e = al + (u-G)<<1
z:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if o&64512 != 56320 {
		goto A
	}
	if uint32(o) <= 57326 {
		goto B
	}
	if uint32(o) <= 57342 {
		goto C
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	j = e + 6
	k = ao | ap<<16
	goto d
y:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+24))
	e = ak + u<<1
	goto z
A:
	m.StepsLeft = b - 1
	am = Fn17121(m, e)
	a = m.M
	b = m.StepsLeft
	j = e
	k = am
	goto d
B:
	j = e + 2
	k = o & 1023
	goto d
C:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	j = e + 4
	k = an | o<<16 + 537985024
	goto d
u:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	v = aq + c<<2
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	goto x
r:
	if p == 0 {
		h = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = V + p<<2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X <= l1 {
		h = i
		goto b
	}
	Y = W + 4
	if l != 0 {
		goto D
	}
E:
	aa = 2
	aA = *(*int32)(unsafe.Add(a, uint32(Y+X<<(uint(aa)%32)+l1<<(uint(aa)%32))))
	h = aA
	goto b
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = av + p<<1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32(O) <= uint32(l1) {
		h = i
		goto b
	}
	P = N + 2
	if l != 0 {
		goto F
	}
G:
	S = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(P+l1<<(uint(S)%32)+O<<(uint(S)%32)))))
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if T <= A {
		goto H
	}
	U = A
I:
	C = U | 1610612736
	goto g
q:
	if p == 0 {
		h = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = H + p<<2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(w) <= uint32(l1) {
		h = i
		goto b
	}
	J = I + 2
	x = 1
	if l != 0 {
		goto J
	}
K:
	au = *(*int32)(unsafe.Add(a, uint32(J+w<<(uint(x)%32)+(w^-1)&x<<(uint(x)%32)+l1<<2)))
	C = au
	goto g
J:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(J+l1<<1))))
	if y < K {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = at + y - K
M:
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	goto K
L:
	L = y + H
	goto M
F:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(P+l1<<1))))
	if z < Q {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = ax + z - Q
O:
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	goto G
N:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = aw + z
	goto O
H:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+28))
	U = ay + (A - T)
	goto I
D:
	B = *(*int32)(unsafe.Add(a, uint32(Y+l1<<2)))
	if 0 <= B {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = az + B&2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	goto E
P:
	Z = B + V
	goto Q
e:
	m.StepsLeft = b
	return 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ac = aH + D<<1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if uint32(aI) <= uint32(l1) {
		n = q
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ac+l1<<1)+2)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if ad <= E {
		goto R
	}
	ae = E
S:
	n = ae | 1610612736
	goto c
n:
	if D == 0 {
		n = q
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ab = aE + D<<2
	aF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aF <= l1 {
		n = q
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ab+l1<<2)+4))
	af = aG
	goto p
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ae = aJ + (E - ad)
	goto S
}
func Fn17492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	d = *(*int32)(unsafe.Add(a, uint32(l11)))
	if 0 < d {
		goto b
	}
	c = 0
	if base.B2i32(base.B2i32(11 < l1)|base.B2i32(5 < l3) == c)&base.B2i32(l5 < 4) == c {
		goto d
	}
	if 0 < l1 {
		goto e
	}
f:
	if 0 < l3 {
		goto g
	}
h:
	if 0 < l5 {
		goto i
	}
j:
	if 0 < l7 {
		goto k
	}
l:
	if l9 <= 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l10)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, l10, l8, l9)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l11))) = 1
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l10)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, l10, l0, l1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(l10)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, l10, 8820243, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l10)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l10, l2, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l10)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, l10, 8820243, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l10)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, l10, l4, l5)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto j
k:
	if l5 == 0 {
		goto m
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l10)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, l10, 8820243, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l10)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, l10, l6, l7)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto l
m:
	u = *(*int32)(unsafe.Add(a, uint32(l10)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, l10, 8820243, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17635(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, j, b, k, d, l, n, o, g, p, q, h, r, s, e, t int32
	var u, v, w, x, y, z int32
	var i int64
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f < j {
		e = f
		goto b
	}
	m.StepsLeft = c - 1
	b = Fn17080(m, 69684)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h < r {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	m.StepsLeft = c
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn17082(m, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn17082(m, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn17082(m, x)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17095(m, b)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c
	return e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16384
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4096
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < s {
		goto c
	}
	e = b
	goto b
a:
	m.StepsLeft = c
	return 0
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < l {
		goto c
	}
	m.StepsLeft = c - 1
	n = Fn17080(m, 16384)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.StepsLeft = c - 1
	g = Fn17080(m, 65536)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		goto f
	}
	goto d
	goto d
}
func Fn17693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn17082(m, r)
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
	Fn17082(m, i)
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
	Fn17335(m, j)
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
	Fn17694(m, l0, c+4, 2)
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
func Fn17743(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	T = Fn17659(m, l2, c)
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
	Fn17743(m, l0, B+R&31<<1+2, l2)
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
func Fn17877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, B, b, C, q, r, l, D, E, F, s, G, H, I, J, t int32
	var u, K, L, N, v, w, d, O, h, i, P, x, e, Q, f, j int32
	var R, n, o, y, k, z, S, T, U, p int32
	var A int64
	_ = T
	g = 0
	B = m.G0
	b = B - 112
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < C {
		p = g
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&17 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	p = g
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return p
c:
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 23198628
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = A
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	s = b + 12
	m.StepsLeft = c - 1
	G = Fn17720(m, s, 5, l2)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	v = g
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w != 0 {
		goto j
	}
k:
	m.StepsLeft = c - 1
	T = Fn17194(m, b+48)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = v
	goto b
f:
	if q&2 != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r != 0 {
		l = r
		goto c
	}
	goto g
l:
	l = l1 + 6
	goto c
a:
	m.StepsLeft = c
	return 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < 0 {
		goto m
	}
	u = t >> 5
n:
	K = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = c - 1
	L = Fn17745(m, I, l, l+u<<1, K, 0, s, l2)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = L
	goto i
m:
	u = J
	goto n
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = (O - w) >> 1
	if h < -1 {
		goto d
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if i&16 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = i & 2
	if x != 0 {
		goto o
	}
	e = P
p:
	if h == -1 {
		goto q
	}
	if h < e {
		goto r
	}
	y = e
s:
	k = y
t:
	if k <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	z = i | -32
v:
	S = z & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(S)
d:
	goto k
o:
	e = 29
	goto p
q:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x != 0 {
		goto w
	}
	f = Q
x:
	if e <= 0 {
		o = f
		goto e
	}
	j = f
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		o = j
		goto e
	}
	n = j + 2
	if uint32(n) < uint32(f+e<<1) {
		j = n
		goto y
	}
	o = n
e:
	k = (o - f) >> 1
	goto t
w:
	f = d + 6
	goto x
r:
	y = h
	goto s
u:
	z = i&31 | k<<5
	goto v
}
func Fn17959(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, L, o, c, N, O, y, P, p, d, h, z, f, Q, i, q int32
	var R, A, j, r, s, B, S, T, t, u, U, k, v, C, D, E int32
	var F, G, H, I, l, V, w, x, W, J, n, X, K, Y, e, Z int32
	var aa int32
	_ = Z
	g = 0
	L = m.G0
	o = L + -64
	m.G0 = o
	m.StepsLeft = b - 1
	c = Fn17188(m, o, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17789(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+76)))
	if y&1 != 0 {
		e = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p = base.I32_extend16_s(y)
	if p < 0 {
		goto d
	}
	d = p >> 5
e:
	if d < 0 {
		e = g
		goto a
	}
	h = d >> 31 & d
	z = d - h
	if uint32(d) < uint32(z) {
		goto f
	}
	f = z
g:
	if f == 0 {
		e = g
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if p&2 != 0 {
		goto h
	}
	i = Q
i:
	q = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if A < q {
		goto j
	}
	j = A >> 5
k:
	r = 0
	s = -1
	if base.B2i32(i == r)|(base.B2i32(f == r)|base.B2i32(h < r)) != 0 {
		l = s
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if B&1 != 0 {
		l = s
		goto b
	}
	if f < 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = base.I32_extend16_s(B)
	if t&2 != 0 {
		goto n
	}
	u = T
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < 0 {
		goto p
	}
	k = t >> 5
q:
	if q < k {
		goto r
	}
	v = k
s:
	C = k - v
	if j < C {
		goto t
	}
	D = C
u:
	E = 0
	if E <= j {
		goto v
	}
	F = E
w:
	G = 1
	m.StepsLeft = b - 1
	H = Fn17119(m, u+v<<1, F, i+h<<(uint(G)%32), f)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto x
	}
	I = -1
y:
	l = I
b:
	if l != 0 {
		e = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if w < 0 {
		goto z
	}
	x = w >> 5
A:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+76)))
	if J < 0 {
		goto B
	}
	n = J >> 5
C:
	if x == n {
		e = 1
		goto a
	}
	if uint32(x) <= uint32(n) {
		e = 0
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w&2 != 0 {
		goto D
	}
	K = X
E:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+K))))
	e = base.B2i32(Y == 95)
a:
	m.StepsLeft = b - 1
	Z = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = o - -64
		m.StepsLeft = b
		return e
	}
c:
	m.StepsLeft = b
	return 0
d:
	d = P
	goto e
f:
	f = d
	goto g
h:
	i = l0 + 78
	goto i
j:
	j = R
	goto k
l:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(i+h<<1))))
	if S == 0 {
		l = s
		goto b
	}
	goto m
n:
	u = c + 6
	goto o
p:
	k = U
	goto q
r:
	v = q
	goto s
t:
	D = j
	goto u
v:
	F = D
	goto w
x:
	I = (H - u) >> (uint(G) % 32)
	goto y
z:
	x = V
	goto A
B:
	n = W
	goto C
D:
	K = c + 6
	goto E
}
func Fn17975(m *base.Module, l0 int32) int32 {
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
	c = Fn17080(m, 144)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 55116764
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(c))) = 55171520
	K = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = K
	m.StepsLeft = b - 1
	t = Fn17333(m, c+116, 10741, 0, d)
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
	Fn17340(m, t, o, d)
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
func Fn18057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, g, i, c, t, h, u, v, e, j, w, k, l, x, y, z int32
	var A, n, d, o, p, B, C, D, f, q, E, F, r, G, H int32
	_, _, _ = u, x, G
	s = m.G0
	g = s + -64
	m.G0 = g
	if l3 != 0 {
		goto c
	}
d:
	m.G0 = g - -64
	m.StepsLeft = a
	return
c:
	if l1 < l2 {
		goto e
	}
	i = l1
f:
	m.StepsLeft = a - 1
	c = Fn17188(m, g, l0+324)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn17205(m, c, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+388))
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn17698(m, l3, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	n = int32(*(*int16)(unsafe.Add(b, uint32(l0)+328)))
	if n < 0 {
		goto j
	}
	d = n >> 5
k:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	p = 0
	if d|base.B2i32(o&1 == p) == p {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = base.I32_extend16_s(o)
	if f < 0 {
		goto m
	}
	q = f >> 5
n:
	if uint32(q) <= uint32(d) {
		goto b
	}
	if d <= 1023 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	F = f | 65504
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(F)
b:
	r = h + 1
	if i+1 != r {
		h = r
		goto g
	}
	m.StepsLeft = a - 1
	G = Fn17194(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
e:
	i = l2
	goto f
a:
	m.StepsLeft = a
	return
h:
	j = 0
	w = *(*int32)(unsafe.Add(b, uint32(e)+8))
	k = int32(*(*int16)(unsafe.Add(b, uint32(e)+4)))
	if k < j {
		goto p
	}
	l = k >> 5
q:
	m.StepsLeft = a - 1
	x = Fn17232(m, c, e, j, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
p:
	l = w
	goto q
j:
	d = A
	goto k
l:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if B&1 != 0 {
		goto r
	}
s:
	goto b
r:
	C = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(C)
	goto s
m:
	q = D
	goto n
o:
	E = f&31 | d<<5
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(E)
	goto b
}
func Fn18151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, k, l, n, e, o, p, q, f, r, s, d int32
	var t int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	h = Fn17679(m, g, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if h != 0 {
		m.StepsLeft = b
		return 1
	}
	if l2 == 0 {
		m.StepsLeft = b
		return 0
	}
	if l1 <= 1631 {
		m.StepsLeft = b
		return base.B2i32(uint32(l1-48) < 10)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 55295 {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		l = int32(*(*uint16)(unsafe.Add(a, uint32(k+int32(uint32(l1)>>4)&268435454))))
		d = l1&31 + l<<2
	} else {
		if uint32(l1) <= 65535 {
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			if uint32(l1) < 56320 {
				e = 640
			} else {
				e = 0
			}
			o = int32(*(*uint16)(unsafe.Add(a, uint32(n+e+int32(uint32(l1)>>4)&268435454))))
			d = l1&31 + o<<2
		} else {
			if 1114111 < uint32(l1) {
				d = 128
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if p <= l1 {
					q = *(*int32)(unsafe.Add(a, uint32(c)+36))
					d = q
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(c)))
					r = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(l1)>>10)&4194302)+uint32(_consts[133]))))
					s = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(l1)>>4)&126+r<<1))))
					d = l1&31 + s<<2
				}
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(j+d<<2)))
	m.StepsLeft = b
	return base.B2i32(t&207 == 202)
}
func Fn18164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 55173712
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
	Fn18165(m, l0, l1, l2, b+8, l4)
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
func Fn18245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, q, d, r, h, s, i, t, g, u, j, v, k, w, x int32
	var y, l, z, n, A, o, B, p, C, e int32
	f = -1
	m.StepsLeft = a - 1
	c = Fn18240(m, l1)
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
	d = Fn18240(m, l2)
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
	u = *(*int32)(unsafe.Add(b, _consts[134]))
	j = 16
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = 1
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	x = Fn18003(m, u, c+j, int32(uint32(v)>>(uint(k)%32)), d+j, int32(uint32(w)>>(uint(k)%32)))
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
	Fn4986(m, c)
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
	Fn4986(m, d)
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
	Fn4986(m, c)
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
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	goto c
f:
	m.StepsLeft = a - 1
	Fn24569(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn18252(m *base.Module, l0 int32, l1 int32) {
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
	Fn18197(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if o == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	q = Fn731(m, n, h, 8627353, c)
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
	Fn18197(m, e)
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
	y = Fn18187(m, i, x, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[136])) = A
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
	*(*int32)(unsafe.Add(a, _consts[136])) = u
	m.StepsLeft = b - 1
	Fn18205(m, e, 8754959)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn4525(m, j, 8754959, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn18205(m, e, 8670218)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn18253(m *base.Module, l0 int32, l1 int32) {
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
	Fn18197(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[135]))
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
	q = Fn731(m, n, h, 8622534, c)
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
	Fn18197(m, e)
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
	Fn18186(m, i, x, y, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[136])) = A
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
	*(*int32)(unsafe.Add(a, _consts[136])) = u
	m.StepsLeft = b - 1
	Fn18205(m, e, 8754959)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn4525(m, j, 8754959, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn18205(m, e, 8670188)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn18500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn18507(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn17082(m, l)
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
	f = Fn17080(m, c)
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
func Fn18586(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, e, r, s, t, u, v, w, b, x, d, j, k, y, g, l int32
	var n, z, f, o, h, A, i, p, B, C int32
	var D, E int64
	q = m.G0
	e = q - 16
	m.G0 = e
	r = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(r)
	s = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55391088
	t = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	m.StepsLeft = c - 1
	v = Fn18587(m, e, l0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
e:
	m.G0 = e + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	b = Fn17080(m, 108)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto e
f:
	d = l1 + 52
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	g = l1 + 20
	if j == g {
		goto h
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	f = b + 52
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(A)
	i = l1 + 61
	if o == i {
		goto i
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = i
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto g
h:
	l = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = k << 2
	if n == 0 {
		goto b
	}
	base.MemoryCopy(m, l, g, n)
	goto b
i:
	p = b + 61
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, p, i, h)
	goto c
}
func Fn18671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	O = Fn17679(m, l0+284, y)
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
	Q = Fn18639(m, l1, l2, l0+436, 0, l4)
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
	Z = Fn17679(m, l0+500, F)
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
	ab = Fn18639(m, l1, l3+g, l0+652, 0, l4)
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
	l = Fn18642(m, l1, l2, l0+4, l4)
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
	ak = Fn18642(m, l1, r+G, l0+136, l4)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	q = 0
	m.StepsLeft = b - 1
	ag = Fn18641(m, l1, l2+l, l+G, e, q, q, q, l4)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = ag + l
	goto s
}
func Fn18892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[137]))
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
func Fn18937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = Fn17080(m, c<<3)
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
	Fn17082(m, o)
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
	Fn18541(m, l1, C)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = f
	goto c
}
func Fn19088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn19394(m *base.Module, l0 int32, l1 int32) int32 {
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
	cF = Fn18696(m, l1, aX)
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
	cI = Fn18696(m, l1, cH)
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
	cN = Fn17211(m, p, K)
	a = m.M
	b = m.StepsLeft
	a1 = cN
C:
	m.StepsLeft = b - 1
	cO = Fn24738(m, a1, 9)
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
	cS = Fn17211(m, r, q)
	a = m.M
	b = m.StepsLeft
	O = cS
K:
	m.StepsLeft = b - 1
	ad = Fn17211(m, N, 0)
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
	cU = Fn18289(m, O, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cV = Fn18289(m, ad, bb)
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
	c0 = Fn17211(m, t, s)
	a = m.M
	b = m.StepsLeft
	P = c0
R:
	m.StepsLeft = b - 1
	ai = Fn17211(m, ae, 0)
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
	c2 = Fn18289(m, P, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c3 = Fn18289(m, ai, bl)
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
	c8 = Fn17211(m, v, u)
	a = m.M
	b = m.StepsLeft
	Q = c8
Y:
	m.StepsLeft = b - 1
	an = Fn17211(m, aj, 0)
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
	da = Fn18289(m, Q, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	db = Fn18289(m, an, bv)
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
	dg = Fn17211(m, x, w)
	a = m.M
	b = m.StepsLeft
	R = dg
af:
	m.StepsLeft = b - 1
	as = Fn17211(m, ao, 0)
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
	di = Fn18289(m, R, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn18289(m, as, bF)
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
	do = Fn17211(m, z, y)
	a = m.M
	b = m.StepsLeft
	S = do
am:
	m.StepsLeft = b - 1
	ax = Fn17211(m, at, 0)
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
	dq = Fn18289(m, S, bP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dr = Fn18289(m, ax, bP)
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
	dw = Fn17211(m, B, A)
	a = m.M
	b = m.StepsLeft
	T = dw
at:
	m.StepsLeft = b - 1
	aC = Fn17211(m, ay, 0)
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
	dy = Fn18289(m, T, bZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dz = Fn18289(m, aC, bZ)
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
	dE = Fn17211(m, D, C)
	a = m.M
	b = m.StepsLeft
	U = dE
aA:
	m.StepsLeft = b - 1
	aH = Fn17211(m, aD, 0)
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
	dG = Fn18289(m, U, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dH = Fn18289(m, aH, b9)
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
	dM = Fn17211(m, F, E)
	a = m.M
	b = m.StepsLeft
	V = dM
aH:
	m.StepsLeft = b - 1
	aM = Fn17211(m, aI, 0)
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
	dO = Fn18289(m, V, cj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dP = Fn18289(m, aM, cj)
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
	dU = Fn17211(m, H, G)
	a = m.M
	b = m.StepsLeft
	W = dU
aO:
	m.StepsLeft = b - 1
	aR = Fn17211(m, aN, 0)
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
	dW = Fn18289(m, W, ct)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dX = Fn18289(m, aR, ct)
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
	d2 = Fn17211(m, J, I)
	a = m.M
	b = m.StepsLeft
	X = d2
aV:
	m.StepsLeft = b - 1
	aW = Fn17211(m, aS, 0)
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
	d4 = Fn18289(m, X, cD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d5 = Fn18289(m, aW, cD)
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
func Fn19444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 55394524
	m.StepsLeft = b - 1
	t = Fn18630(m, d+12)
	a = m.M
	b = m.StepsLeft
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d + 160
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 55394668
	e = d + 296
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e))) = 55390548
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 55391088
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9076941
	m.StepsLeft = b - 1
	v = Fn18507(m, e, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = b - 1
	Fn19057(m, x+752, c, l4)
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
	j = Fn19316(m, d+376, l3, l4)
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
	Fn18729(m, c, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn19317(m, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = 23198680
	m.StepsLeft = b - 1
	F = Fn18725(m, c, d+376, l4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn18737(m, c)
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
	Fn17177(m, l2)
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
func Fn19445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 55394524
	m.StepsLeft = c - 1
	v = Fn18630(m, b+4)
	a = m.M
	c = m.StepsLeft
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 55394668
	d = b + 288
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = 55390548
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 55391088
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9076941
	m.StepsLeft = c - 1
	x = Fn18507(m, d, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = c - 1
	Fn19057(m, z+752, b, l4)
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
	D = Fn18728(m, b, l3, l4)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 55420876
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
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 23198680
	m.StepsLeft = c - 1
	H = Fn18725(m, b, b+368, l4)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	J = Fn18737(m, b)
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
	Fn17177(m, l2)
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
func Fn19468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, e, p, g, C, q, D, j, E, k, r, F, s, G, H int32
	var t, I, J, i, K, u, v, w, L, l, n, N, o, d, x, h int32
	var f, O, P, y, z, A, Q, R, S, T, U, V, W, X int32
	_, _ = R, T
	B = m.G0
	c = B + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if e == 0 {
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	g = base.I32_extend16_s(p)
	if p&1 != 0 {
		goto e
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e)+384)))
	if q&1 != 0 {
		i = g
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 0 {
		goto f
	}
	j = g >> 5
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)+388))
	k = base.I32_extend16_s(q)
	if k < 0 {
		goto h
	}
	r = k >> 5
i:
	if j != r {
		i = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+396))
	if k&2 != 0 {
		goto j
	}
	s = F
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if H&2 != 0 {
		goto l
	}
	t = G
m:
	m.StepsLeft = b - 1
	I = Fn24543(m, t, s, j<<1)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto c
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	i = J
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_extend16_s(i)
	if u < 0 {
		goto n
	}
	v = u >> 5
o:
	if 0 < v {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = b - 1
	Fn17177(m, V+380)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn19416(m, l0, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	if C&1 == 0 {
		i = g
		goto d
	}
	goto c
f:
	j = D
	goto g
h:
	r = E
	goto i
j:
	s = e + 386
	goto k
l:
	t = l1 + 6
	goto m
n:
	v = K
	goto o
p:
	w = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < w {
		goto r
	}
	n = l >> 5
s:
	if uint32(n) <= uint32(w) {
		h = 65535
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l&2 != 0 {
		goto t
	}
	o = N
u:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(o+0))))
	if d&63488 != 55296 {
		h = d
		goto b
	}
	if d&1024 == 0 {
		goto v
	}
	h = d
b:
	f = h
w:
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	if uint32(f) <= 65535 {
		goto x
	}
	if 1114111 < uint32(f) {
		goto y
	}
	P = int32(uint32(f)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(P)
	y = f&1023 | -9216
	z = 8
	A = 66
z:
	*(*uint16)(unsafe.Add(a, uint32(c+z))) = uint16(y)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(A)
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = b - 1
	R = Fn17202(m, Q+380, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
r:
	n = L
	goto s
t:
	o = l1 + 6
	goto u
v:
	if 1 == n {
		h = d
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if x&64512 != 56320 {
		h = d
		goto b
	}
	f = d<<10 + x - 56613888
	goto w
x:
	y = f
	z = 6
	A = 34
	goto z
a:
	m.StepsLeft = b
	return
}
func Fn19554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	Fn18571(m, l8, g)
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
	Fn19661(m, f, l1, l2, I, l6, l7, l8)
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
	d = Fn19514(m, c+12)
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
	J = Fn18568(m, l8, c+8)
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
	Fn18570(m, l8, K)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 1
	goto e
}
func Fn19641(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn24543(m, r, q, e<<1)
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
func Fn19650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, c, x, y, l, i, d, j, n, e, z, A, o, B, p int32
	var q, C, D, r, E, F, s, t, u, G, v, k, f, g, H, I int32
	_, _ = C, H
	h = 0
	w = m.G0
	c = w - 80
	m.G0 = c
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < h {
		goto c
	}
	i = l >> 5
d:
	if i <= l3 {
		f = -1
		g = h
		goto a
	}
	d = l3
	j = 0 - l3
	n = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + 16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&1 != 0 {
		goto f
	}
g:
	o = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if p < o {
		goto h
	}
	q = p >> 5
i:
	m.StepsLeft = b - 1
	C = Fn17230(m, e, o, q, l1, d, j+n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn19647(m, l0, e, l2, c+12)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < F {
		goto j
	}
	if r != 0 {
		goto k
	}
	s = 0
	t = 1
	u = d + t
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if v < s {
		goto l
	}
	k = v >> 5
m:
	if u < k {
		d = u
		j = j - t
		n = k
		goto e
	}
	f = -1
	g = s
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	m.StepsLeft = b - 1
	H = Fn17194(m, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return f
c:
	i = y
	goto d
f:
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(A)
	goto g
h:
	q = B
	goto i
b:
	m.StepsLeft = b
	return 0
j:
	f = -1
	g = 0
	goto a
k:
	f = d
	g = r
	goto a
l:
	k = G
	goto m
}
func Fn19663(m *base.Module, l0 int64, l1 int32) int32 {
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(p-q*B))+uint32(_consts[138]))))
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
func Fn19732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, l, h, n, o, d, p, q, r, b, s, t, g, i, u, v int32
	var w, x, y, e int32
	var j, z, A, B, k int64
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < l {
		e = f
		goto b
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
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < q {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < r {
		goto d
	}
	m.StepsLeft = c - 1
	b = Fn19707(m, l0, 64, l3)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 55427616
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	j = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	z = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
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
	B = m.T0[w].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = B
f:
	m.StepsLeft = c - 1
	Fn19700(m, b, k)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	e = b
b:
	m.StepsLeft = c
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	m.StepsLeft = c
	return 0
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	k = A + base.I64_extend_i32_s(i)
	goto f
}
func Fn19982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, n, o, p, q, r, s, c, t, i, u, d, j, e, v int32
	var w, x, y, k, z, A int32
	var f, g int64
	h = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55434028
	m.StepsLeft = b - 1
	l = Fn17854(m, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	m.StepsLeft = b - 1
	o = Fn17596(m, l0+20, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18108(m, l0+40, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn17330(m, l0+60, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = l0 + 84
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(c))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 136
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = i
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 23198628
	d = l0 + 304
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(d))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 356
	*(*int64)(unsafe.Add(a, uint32(l0)+460)) = 0
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+458)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0)+457)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+456)) = uint8(j)
	if h != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if -1 <= e {
		goto d
	}
c:
	m.StepsLeft = b - 1
	w = Fn17604(m, o, e+1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(z+k<<2))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A + 1
b:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 12401
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e < v {
		k = e
		goto e
	}
	goto c
	goto c
}
func Fn20038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, k, l, e, d, f, g, h, s, i, t, j, u, v int32
	var w, x, y, z, A, n, B, o, p, C, D, E, F, G, H int32
	_ = C
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(b, uint32(l5)))
	if 0 < r {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn24556(m, l2)
	b = m.M
	a = m.StepsLeft
	if 16 <= k {
		goto e
	}
	l = k + 1
	if l != 0 {
		goto f
	}
g:
	e = c + 16
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	h = Fn17422(m, 8621050, l1, l5)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17430(m, h, 55171044, 0, l5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn17424(m, i, e, 0, l5)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn17432(m, j, 8735648, c+12, l5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l5)))
	if 0 < x {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+4)))
	if z&1 != 0 {
		goto j
	}
k:
	n = 0
	B = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	o = int32(*(*int16)(unsafe.Add(b, uint32(l3)+4)))
	if o < n {
		goto l
	}
	p = o >> 5
m:
	m.StepsLeft = a - 1
	C = Fn17191(m, l3, n, p, v, 0, y)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+4)))
	if E&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = 7
c:
	if j != 0 {
		goto n
	}
o:
	if i != 0 {
		goto p
	}
d:
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn17405(m, h)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	goto b
f:
	base.MemoryCopy(m, c+16, l2, l)
	goto g
h:
	d = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((f-65)&255) < 26 {
		goto r
	}
	g = f
s:
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(g)
	if g&255 != 0 {
		d = d + 1
		goto q
	}
	goto i
r:
	g = f | 32
	goto s
a:
	m.StepsLeft = a
	return
j:
	A = 2
	*(*uint16)(unsafe.Add(b, uint32(l3)+4)) = uint16(A)
	goto k
l:
	p = B
	goto m
n:
	m.StepsLeft = a - 1
	Fn17405(m, j)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn17405(m, i)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20060(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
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
	Fn19655(m, l2, l1, l3, i, 0, l4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20061(m, l0, i, l3, l4)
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
	e = Fn19516(m, l0+368, 1, l4)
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
	g = Fn18557(m, d+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d))) = 55388512
	m.StepsLeft = b - 1
	c = Fn17080(m, 64)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(h)
	m.StepsLeft = b - 1
	Fn18520(m, c, int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18578(m, g, c)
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
	z = Fn18564(m, g)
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
func Fn20589(m *base.Module, l0 float64, l1 int32, l2 int32) {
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
	ai = Fn24456(m, c, l)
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
	S = Fn24455(m, r, q)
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
	ak = Fn24456(m, c, n)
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
	X = Fn24457(m, t, s, 1)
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
	am = Fn24456(m, k, o)
	b = m.M
	a = m.StepsLeft
	ac = *(*float64)(unsafe.Add(b, uint32(o)))
	ad = *(*float64)(unsafe.Add(b, uint32(o)+8))
	m.StepsLeft = a - 1
	ae = Fn24481(m, ac, ad, am&1)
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
	af = *(*float64)(unsafe.Add(b, uint32(P)+uint32(_consts[139])))
	ag = *(*float64)(unsafe.Add(b, uint32(P)+uint32(_consts[140])))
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
	R = Fn24455(m, c, float64(0))
	b = m.M
	a = m.StepsLeft
	h = R
	goto a
k:
	m.StepsLeft = a - 1
	V = Fn24457(m, r, q, 1)
	b = m.M
	a = m.StepsLeft
	h = V
	goto a
j:
	m.StepsLeft = a - 1
	U = Fn24455(m, r, q)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(U)
	goto a
i:
	m.StepsLeft = a - 1
	T = Fn24457(m, r, q, 1)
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
	W = Fn24457(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	i = W
	goto b
m:
	i = base.F64_sub(c, c)
	goto b
p:
	m.StepsLeft = a - 1
	aa = Fn24455(m, t, s)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(aa)
	goto b
o:
	m.StepsLeft = a - 1
	Z = Fn24457(m, t, s, 1)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(Z)
	goto b
n:
	m.StepsLeft = a - 1
	Y = Fn24455(m, t, s)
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
	ab = Fn24481(m, k, float64(0), 0)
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
func Fn21066(m *base.Module, l0 int32, l1 int32) int32 {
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
	aA = Fn17206(m, l0+532, E, n)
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
	aQ = Fn24549(m, aO, aP)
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
	al = Fn17310(m, aZ, ak)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	a3 = Fn17310(m, a1, a2)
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
func Fn21173(m *base.Module, l0 int32, l1 int32) {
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
	Fn18197(m, f)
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
	Fn18197(m, t)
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
	w = Fn21156(m, d, e, t, 1)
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
	Fn20777(m, I, w)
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
	Fn693(m, n, p, 0, q, o)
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
	Fn692(m, i, i)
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
	l = Fn710(m, c, k)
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
	Fn4525(m, v, 8558016, v)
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
func Fn21240(m *base.Module, l0 int32, l1 int32) {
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
	Fn18197(m, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if p == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	r = Fn731(m, o, h, 8862327, c)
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
	Fn18197(m, f-32)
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
	Fn4525(m, i, 8542427, i)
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
	e = Fn5034(m, d&-8+24)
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
func Fn21419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn17339(m, l0+140, 0, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17228(m, l, i, d)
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
	v = Fn17175(m, l, c+14, 0, 1)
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
func Fn21456(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, t, c, u, f, g, v, h, e, i, j, k, w, l, n, o int32
	var p, x, q, y, z, r, s, A, B, C, D, E, F, G, H, I int32
	_ = D
	d = 0
	t = m.G0
	c = t - 208
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+204)) = d
	m.StepsLeft = a - 1
	Fn18197(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if 2 <= uint32(f) {
		goto f
	}
	if f == 0 {
		goto b
	}
	e = l1 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+56)))
	if i == 6 {
		goto g
	}
	j = 1
	if i == j {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn710(m, e, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		r = k
		goto c
	}
	l = 9
	n = j
	o = e
	p = 5
h:
	m.StepsLeft = a - 1
	Fn693(m, l, n, 0, p, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	m.G0 = c + 208
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn17544(m, c, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, c, c+204)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn17525(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+204))
	*(*int32)(unsafe.Add(b, _consts[136])) = F
	G = *(*int32)(unsafe.Add(b, uint32(c)+204))
	if 0 < G {
		goto i
	}
	m.StepsLeft = a - 1
	Fn21686(m, l2, B, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
c:
	s = r + 16
	goto e
b:
	m.StepsLeft = a - 1
	y = Fn21859(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = y
	goto e
g:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	if q != 0 {
		r = q
		goto c
	}
	goto b
f:
	g = 1
	m.StepsLeft = a - 1
	Fn692(m, 0, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	l = g
	n = h
	o = d
	p = h
	goto h
i:
	m.StepsLeft = a - 1
	Fn18199(m, 0, 8532829)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 1
	goto d
}
func Fn21709(m *base.Module, l0 int32, l1 int32) {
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
	Fn18207(m, k-16)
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
	g = Fn5034(m, f&-8+24)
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
	Fn691(m)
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
	o = 8820663
w:
	e = o
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	m.StepsLeft = d - 1
	Fn21694(m, l, b, 8525688, c)
	a = m.M
	d = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[142])))
	e = A
	goto a
p:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[143])))
	e = B
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[144])))
	e = C
	goto a
r:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[145])))
	e = D
	goto a
s:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[146])))
	e = E
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[147])))
	e = F
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[148])))
	e = G
	goto a
v:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[149])))
	o = H
	goto w
i:
	base.MemoryCopy(m, p, c+16, f)
	goto j
}
func Fn21932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	p = Fn21898(m, l2, b+12, b+8, i)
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
	Fn22145(m, -1, 14006, l2)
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
	v = Fn21898(m, l2, b+12, b+8, f)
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
func Fn22282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = Fn1590(m, n, 3)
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
	I = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	p = Fn12141(m, o, h, 8, c+152, c+156, I)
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
	r = 11110853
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
	L = Fn24556(m, j)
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
	Fn24281(m, 0, 2, 8526025, c)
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
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = D
	goto b
c:
	B = *(*int32)(unsafe.Add(a, _consts[151]))
	if B != 0 {
		goto q
	}
e:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = A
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
	t = 11103792
	goto m
i:
	q = i - e
	goto j
k:
	r = 11108336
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
	Fn12137(m, B)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn22452(m *base.Module, l0 int32, l1 int32) {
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
	V = Fn730(m, U, 8851131, d+16)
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
	Fn4525(m, A, 8777378, A)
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
	ac = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	ad = Fn547(m, ac, 0, 8983937, d)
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
	av = Fn24543(m, p+16, c+16, N)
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
	aq = Fn4540(m, c)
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
func Fn22454(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn730(m, s, 8627461, d)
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
	Fn4621(m, E)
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
	Fn4525(m, i, 8777378, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn700(m, 1, 8856932, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	z = Fn526(m, y, 8709634, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	C = Fn526(m, B, 8709584, 0)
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
func Fn22635(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn22625(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, d)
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
	Fn4685(m, c)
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
	Fn4424(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, n, o, p, c, e, q, d, r, j, s, t, u, f, v int32
	var g, w, x, y, z, h, A, B, k, C, D, E int32
	var F int64
	i = 57624728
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
	D = Fn4440(m, l0)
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
	Fn4698(m, i)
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
	Fn4698(m, i)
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
func Fn22775(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn4560(m)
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
	Fn749(m, l0, 8814324, 4, l1)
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
	Fn749(m, l0, 8392164, 8, g)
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
func Fn23095(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn730(m, o, 9025901, c)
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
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
	l = Fn23077(m, d, k, D, 0)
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
	t = *(*int32)(unsafe.Add(a, _consts[152]))
	h = 0
	m.StepsLeft = b - 1
	u = Fn547(m, t, h, 8461540, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, _consts[155]))
	i = 0
	m.StepsLeft = b - 1
	y = Fn547(m, x, i, 8399773, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, _consts[155]))
	j = 0
	m.StepsLeft = b - 1
	B = Fn547(m, A, j, 8592512, j)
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
func Fn23309(m *base.Module, l0 int32, l1 int32) {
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
	B = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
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
	Fn4525(m, j, 8462118, j)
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
	t = *(*int32)(unsafe.Add(a, _consts[157]))
	if s == t {
		goto i
	}
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
f:
	h = 0
	goto g
h:
	c = h - f
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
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
func Fn23409(m *base.Module, l0 int32, l1 int32) {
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
	Fn691(m)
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
	Fn4525(m, j, 8462118, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[157]))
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
	e = Fn5034(m, d&-8+24)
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
func Fn23487(m *base.Module, l0 int32, l1 int32) {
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
	Fn691(m)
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
	Fn4525(m, j, 8462118, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[157]))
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
	e = Fn5034(m, d&-8+24)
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
func Fn23490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, g, q, r, h, s, t, u, v, w, e int32
	var f, i, x, y, z, A, j, B, k, C, D, E, F int32
	_, _ = C, E
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	e = 0
	f = 32
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(x) <= uint32(e) {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	z = Fn253(m, c, i, e, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(B+f)))
	if k != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = Fn4606(m, j, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
c:
	e = e + 1
	f = f + 24
	goto g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn691(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4525(m, h, 8462118, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[157]))
	if q == r {
		goto a
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10715036
	goto a
h:
	m.StepsLeft = b - 1
	C = Fn4594(m, j, k, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23512(m *base.Module, l0 int32, l1 int32) {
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
	Fn691(m)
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
	Fn4525(m, j, 8462118, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[157]))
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
	e = Fn5034(m, d&-8+24)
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
func Fn23524(m *base.Module, l0 int32) {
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
	Fn4702(m, l0-32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4415(m, l0)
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
	Fn4986(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4986(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn23412(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn23255(m, c)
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
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn23254(m, c)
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
	Fn24569(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
j:
	m.StepsLeft = a - 1
	Fn24569(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn23664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, h, n, f, g, o, i, p, d, q, r, s, j, t int32
	var u, v, k, w int32
	m.StepsLeft = b - 1
	e = Fn24556(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn5034(m, e&-8+24)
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
	Fn23663(m, l0, l1, l2, l3, c, d, l6)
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
	Fn4986(m, c)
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
	Fn4986(m, d)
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
	f = Fn24556(m, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5034(m, f&-8+24)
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
func Fn23674(m *base.Module, l0 int32, l1 int32) {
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
	Fn4525(m, e, 8754723, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = e
f:
	m.StepsLeft = b - 1
	f = Fn23655(m, h, k)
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
	E = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m)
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
	n = Fn24556(m, l)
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
	s = 57621664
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
	d = Fn5048(m, c, 1, 24)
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
	s = C<<2 + 57621728
	goto n
p:
	u = 6
	goto q
}
func Fn23783(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn23782(m, l1, 0, p, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn23782(m, l2, 0, r, c+32)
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
	d = Fn5019(m)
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
	Fn3260(m, f, y, z, g, 3, c, g, g)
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
	Fn4986(m, D)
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
	Fn4986(m, H)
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
func Fn23836(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	n = Fn730(m, l, 8527735, c)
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
	e = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5048(m, e, 1, 24)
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
	x = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn705(m, 1)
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
	v = *(*int32)(unsafe.Add(a, _consts[156]))
	i = v
	j = 6
	goto h
f:
	base.MemoryCopy(m, h, f, e)
	goto g
}
func Fn24247(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, r, s, t, u, v, w, x, y, z, j, k, d, A, B int32
	var C, l, D, n, E, F, h, o, G, i, g, H, f, p int32
	var q, I int64
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e + -12
	m.StepsLeft = b - 1
	s = Fn730(m, r, 8617517, e+-32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if u < 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if v <= -2 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if 65536 <= uint32(x) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = z - 32
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn4529(m, 8461934, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn700(m, 2, 8800232, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 65535
	m.StepsLeft = b - 1
	Fn700(m, 3, 8420277, e+-48)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	B = Fn24206(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto a
	}
	q = int64(*(*int32)(unsafe.Add(a, uint32(c)+60)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	D = *(*int32)(unsafe.Add(a, uint32(c)+52))
	I = *(*int64)(unsafe.Add(a, uint32(d)+48))
	if uint64(I) <= uint64(q) {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n&2 != 0 {
		goto l
	}
	if n&8 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	E = Fn24097(m, l)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+64))
	h = F + base.I32_wrap_i64(q)<<4
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o != 0 {
		g = o
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	i = Fn24048(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	if i != 0 {
		g = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
c:
	if f != 0 {
		goto o
	}
	p = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto a
h:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto j
	}
	goto i
k:
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 18, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
l:
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 25, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
m:
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 34, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
n:
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 16, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = D & 65535
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H | 1
	f = 0
	goto c
o:
	p = 2
	goto p
}
func Fn24387(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn24380(m, l0, d+12, 74432880, 74432884, 1)
	a = m.M
	b = m.StepsLeft
	h = -1
	if e == h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	r = m.G0
	c = r - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn24369(m, e, 1, q, c+32)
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
	j = Fn24365(m, e, c+8)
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
