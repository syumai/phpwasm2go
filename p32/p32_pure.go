package p32

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p26"
	"math"
	"unsafe"
)

func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	j = Fn3182(m, l3, l4)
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
	Fn3107(m, g, l0, k, l5, l6, f+-32, l, l)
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
	Fn4367(m, 16, 8430506, c)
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
	i = Fn4401(m, d+44, l3, l4)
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
	Fn4367(m, 16, 8429205, f+-48)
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
func Fn132(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = 8418044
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
	Fn4367(m, k, 8529072, c)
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
	d = 8407547
	goto a
f:
	d = 8496289
	goto a
g:
	d = 8460057
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn151(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, f, l, n, g, o, p, d, q, r, h, s, t, u int32
	var e, v, w, i, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 2 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn153(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4463(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e != 0 {
		goto h
	}
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if x&2 == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn152(m, c)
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
g:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn164(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4367(m, 64, 8500919, 0)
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
	Fn4367(m, 64, 8500879, 0)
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
func Fn175(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, x, o, y, z, p, q, r, A, s, c, t, u, v int32
	var w, B, d, e, f, g, C, D, E, h, i, j, F int32
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, _consts[6]))
	z = *(*int32)(unsafe.Add(b, uint32(y)+84))
	p = l0 + 48
	q = 9
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r != 8 {
		goto f
	}
	A = *(*int32)(unsafe.Add(b, uint32(p)))
	s = A
g:
	if l == 1 {
		h = z
		goto a
	}
	c = l0 - -64
	t = 0
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch u - 6 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if u == 1 {
		h = t
		goto a
	}
i:
	v = 2
	m.StepsLeft = a - 1
	w = Fn678(m, c, v)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if w != 0 {
		i = 0
		j = w
		goto c
	}
	d = v
	e = c
	f = q
	g = 35
d:
	m.StepsLeft = a - 1
	Fn661(m, f, d, 0, g, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn174(m, l1, l0+16, s, i, j)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	i = 0
	j = h
	goto c
h:
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	h = E
	goto a
j:
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	i = D
	j = t
	goto c
e:
	n = 1
	m.StepsLeft = a - 1
	Fn660(m, n, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = 0
		d = o
		e = k
		f = n
		g = o
		goto d
	}
b:
	m.StepsLeft = a
	return
f:
	if r == 1 {
		s = k
		goto g
	}
	d = 1
	e = p
	f = q
	g = 19
	goto d
}
func Fn201(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, g, l, n, o, p, e, q, f, r, h, s, t, i int32
	var u, v, w, j, x, y int32
	_, _ = s, u
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if d == 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch o {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	i = p
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	u = Fn4450(m, i, l0, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	j = w + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = j
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	y = x | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(y)
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	e = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4405(m, e, f, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	s = Fn4450(m, e, h, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = e
	i = e
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = l0
	j = 1
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, q, r, s, h, t, i, j, u, v, e, w, x int32
	var f, g, y, c, z, A, B, C, D, k, E, F, G, H, l int32
	_ = G
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	q = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if s&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(t+h)))
	if i != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	u = Fn700(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = x
	g = w * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if y == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if z&64 == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A == 11 {
		goto k
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	G = Fn4452(m, F, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	l = 24
	f = f + l
	g = g - l
	goto j
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	e = d + 132
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		e = j
		goto d
	}
	goto i
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	C = Fn3103(m, c, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	goto f
	goto f
}
func Fn262(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+196))
	s = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	m.StepsLeft = c - 1
	l = Fn755(m, l0, k, d+-16, 129, g, d+-48)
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
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	m.StepsLeft = c - 1
	q = Fn755(m, l0, p, d+-32, 129, 0, d+-56)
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
func Fn279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, d, r, i, g, j, k, l, s, h, n, t, e int32
	var u, f, v, w int32
	var x int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch r {
	case 0:
		f = 8502801
		goto a
	default:
	case 3:
		goto e
	}
	f = 8508084
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn4371(m, v, 8431676, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if i&1 != 0 {
		goto g
	}
	if i&2 != 0 {
		goto h
	}
	g = d + 192
	j = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if j&65280 == 0 {
		e = g
		goto c
	}
	if j&255 == 10 {
		goto i
	}
	h = g
j:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	e = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	f = 8449563
	goto a
h:
	f = 8436756
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		e = l
		goto c
	}
	h = l
	goto j
}
func Fn298(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn355(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn4874(m, k, j)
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
	t = Fn4879(m, k, j)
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
	Fn362(m, l0, C)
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
func Fn399(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[10]))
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
	i = *(*int32)(unsafe.Add(a, _consts[11]))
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
	n = *(*int32)(unsafe.Add(a, _consts[12]))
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
func Fn436(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, u, v, w, g, x, y, c, h, j, e, z, A, B, k int32
	var f, l, n, o, C, d, p, D, E, F, G, q, r, H, I, s int32
	var J int32
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	v = Fn4409(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = y
	h = x
	j = i
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z&4 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = B
	f = A
	l = e
	n = c + 24
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto a
	}
	if o == 10 {
		goto g
	}
	d = c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn4450(m, p, k, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	q = F
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 7 {
		goto k
	}
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
a:
	c = n
	h = h - 1
	j = f
	e = l
	goto c
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	k = e
	f = j
	l = e + 1
	n = c + 16
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	d = C + 8
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn4439(m, p, f, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	q = D
	goto j
k:
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn436(m, q, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn438(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, i, j, f, g, k, r, h, s, t, d, u int32
	var v, l, w, x, y, e, z, A int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn698(m, o, 8445951, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	j = 11295648
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto h
	}
i:
	j = f + 32
	goto f
j:
	if h != 0 {
		goto k
	}
	l = 0
	m.StepsLeft = b - 1
	Fn4371(m, l, 8417710, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
c:
	goto j
g:
	h = 0
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k|base.B2i32(r != 1) != 0 {
		h = k
		goto c
	}
	goto i
k:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8504609, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn440(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, y, c, q, r, s, z, A, t, B, e, f, g, h int32
	var C, D, u, E, F, v, i, j, w, G, k, l, x, d, H, I int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(o) {
		goto h
	}
	if o == 0 {
		goto c
	}
	c = l0 + 48
	q = 32
	r = 9
	s = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 6 {
	case 0:
		goto i
	default:
		e = c
		f = r
		g = q
		h = s
	case 2:
		goto j
	}
d:
	m.StepsLeft = b - 1
	Fn661(m, f, h, 0, g, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8504550, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	if F != 0 {
		goto e
	}
	v = 11295648
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if i == 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 0 {
		goto n
	}
o:
	v = i + 32
	goto l
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if u != 0 {
		l = u
		goto b
	}
	goto c
h:
	p = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = 0
		f = p
		g = n
		h = n
		goto d
	}
a:
	m.StepsLeft = b
	return
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn3112(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if t != 0 {
		l = t
		goto b
	}
	e = c
	f = r
	g = q
	h = s
	goto d
p:
	if k == 0 {
		goto f
	}
	l = k
	goto b
g:
	goto p
m:
	k = 0
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w|base.B2i32(G != 1) != 0 {
		k = w
		goto g
	}
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, e, k, l, n, o, p, q, r, s, t, u int32
	var f, v, w, x, y, z, A, B, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	if l3 != 0 {
		goto h
	}
c:
	g = 0
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	g = -1
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i&64 != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	d = 262
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+112))
	m.StepsLeft = b - 1
	Fn501(m, e, k, e, n, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	if p != 0 {
		goto a
	}
	goto e
j:
	d = 6
	goto k
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+108))
	m.StepsLeft = b - 1
	Fn501(m, 0, q, 2, s, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	if u != 0 {
		goto a
	}
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+104))
	m.StepsLeft = b - 1
	Fn501(m, w, x, 6, z, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn503(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, j, d, H, k, I, l, J, K, L, n, N int32
	var o, O, P, e, Q, p, f, R, q, S, r, T, U, s, V, W int32
	var X, t, g, Y, u, Z, v, aa, ab, ac, w, ad, x, ae, af, h int32
	var y, ag, z, i, ah, A, ai, B, aj, ak, C, al, am int32
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	if j != d {
		goto d
	}
	l = d
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+112))
	m.StepsLeft = b - 1
	n = Fn777(m, l, J, L, 1, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 10 {
		goto f
	}
	e = o
g:
	if base.B2i32(e == 1)|base.B2i32(e == 6) == 0 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(X)+16))
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	if t != g {
		goto j
	}
	v = g
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	m.StepsLeft = b - 1
	w = Fn777(m, v, aa, ac, 1, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x == 10 {
		goto l
	}
	h = x
m:
	y = 1
	if y<<(uint(h)%32)&80|base.B2i32(h == y) != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	if z != i {
		goto n
	}
	B = i
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+108))
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	Fn771(m, B, aj, C+16, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	H = Fn4616(m, j, d)
	a = m.M
	b = m.StepsLeft
	if H&1 != 0 {
		goto p
	}
	k = 11201300
q:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = I
	goto e
p:
	k = 11201176
	goto q
f:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	e = P
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	if p != f {
		goto r
	}
	r = f
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(U)+112))
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn771(m, r, T, s+16, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
r:
	m.StepsLeft = b - 1
	R = Fn4616(m, p, f)
	a = m.M
	b = m.StepsLeft
	if R&1 != 0 {
		goto t
	}
	q = 11201300
u:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S
	goto s
t:
	q = 11201176
	goto u
j:
	m.StepsLeft = b - 1
	Y = Fn4616(m, t, g)
	a = m.M
	b = m.StepsLeft
	if Y&1 != 0 {
		goto v
	}
	u = 11201300
w:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z
	goto k
v:
	u = 11201176
	goto w
l:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	h = af
	goto m
n:
	m.StepsLeft = b - 1
	ah = Fn4616(m, z, i)
	a = m.M
	b = m.StepsLeft
	if ah&1 != 0 {
		goto x
	}
	A = 11201300
y:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai
	goto o
x:
	A = 11201176
	goto y
}
func Fn547(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, f, g, p, d, q, r, h, s, i, t, c, j int32
	var u, k, v int32
	_ = n
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	switch l - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn6345(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto k
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, a, l int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn566(m, 24)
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
					a = 11294912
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
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, q, e, r, s, t, f, u, g, v, h, w, x, y, o int32
	var i, z, A, B, j, C, k, D, l, E, F, G, n, p, H, I int32
	_, _ = w, E
	c = l2 + 12
	d = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if !(uint32(d) < uint32(q)) {
		m.StepsLeft = b
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r == 64 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(v) {
		o = f
		i = g
		goto e
	}
	h = g
f:
	m.StepsLeft = b - 1
	w = Fn4905(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = y
	i = h
e:
	z = 123
	*(*uint8)(unsafe.Add(a, uint32(o+i+15))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	m.StepsLeft = b - 1
	Fn596(m, l0, e, 0, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(D) {
		n = k
		p = j
		goto h
	}
	l = k
i:
	m.StepsLeft = b - 1
	E = Fn4905(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = l
	p = G
h:
	H = 125
	*(*uint8)(unsafe.Add(a, uint32(n+p+15))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
j:
	c = c + 4
	d = d + 1
	goto b
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn610(m, l0, l1, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	h = 1
	goto f
g:
	l = 1
	goto i
}
func Fn618(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, c, g, r, h, s, i, t, u, v, p, j, w, x, k int32
	var y, l, z, A, n, B, e, C, D, E, o, f, F int32
	_, _ = t, C
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) < uint32(q) {
		goto f
	}
	m.StepsLeft = b
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(o+f+15))) = uint8(g)
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	d = d + 1
	goto e
b:
	m.StepsLeft = b - 1
	C = Fn4905(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = E
	f = e
	goto a
d:
	e = 1
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l1+16)))))
	if base.B2i32(g != 92)&base.B2i32(g != 39) == 0 {
		goto g
	}
	if c == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(B) {
		o = c
		f = n
		goto a
	}
	e = n
	goto b
g:
	if c == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(s) {
		p = c
		j = h
		goto i
	}
	i = h
j:
	m.StepsLeft = b - 1
	t = Fn4905(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = v
	j = i
i:
	w = 92
	*(*uint8)(unsafe.Add(a, uint32(p+j+15))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) <= uint32(l) {
		e = l
		goto b
	}
	o = k
	f = l
	goto a
h:
	i = 1
	goto j
c:
	m.StepsLeft = b
	return
}
func Fn650(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, r, s, t, d, e, u, f, j, k, g, v, l, w int32
	var x, y, z, A, h, n, o, i int32
	var B, C int64
	_ = v
	m.StepsLeft = b - 1
	c = Fn4849(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	s = Fn4882(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if d < e {
		goto b
	}
	f = e - -64
	j = d + 1
	if j < f {
		goto c
	}
	k = j
d:
	g = f + (e^-1+k)&-64
	*(*int32)(unsafe.Add(a, _consts[16])) = g
	v = 11202052
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if w == 1 {
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn4877(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
f:
	*(*int32)(unsafe.Add(a, _consts[17])) = h
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	o = n
	i = h + n<<2
g:
	*(*int32)(unsafe.Add(a, _consts[19])) = i + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = o + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	o = d
	i = u
	goto g
c:
	k = f
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn4878(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
	goto f
}
func Fn669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn3095(m, l1)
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
	f = Fn4347(m, 0, l3, l4)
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
	i = 8593637
f:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	if e != 0 {
		goto g
	}
	j = 8593637
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if e != 0 {
		goto i
	}
	k = 8593637
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4371(m, l0, 8528873, c)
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
	Fn4827(m, f)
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
	Fn4827(m, d)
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
	i = 8573162
	goto f
g:
	j = e
	goto h
i:
	k = 8574352
	goto j
k:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
l:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, N, O, P, Q, R, d, i, S, e, T, u, v, j, k int32
	var w, x, U, V, y, f, z, g, A, W, X, Y, l, n, B, Z int32
	var o, aa, C, D, E, ab, p, F, ac, q, r, G, ad, s, ae, H int32
	var I, J, af, t, K, ag, h, ah, ai int32
	L = m.G0
	c = L - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q == 8 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	h = l2
a:
	m.StepsLeft = b - 1
	ah = Fn694(m, l0, h, c+28, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return ah
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3 + 4
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3 + 8
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(R))) = l1
	i = l2 + 1
	if d == 0 {
		h = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == d {
		h = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if T&1 != 0 {
		goto j
	}
	y = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(f == d)
	if f == d {
		g = z
		goto b
	}
	if f != 0 {
		y = f
		goto k
	}
	g = z
b:
	A = g
l:
	if A != 0 {
		h = i
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	if n == l {
		p = l
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Z == 1 {
		E = B
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn3091(m, n)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch aa - 1 {
	case 0:
		E = o
		goto f
	case 1:
		goto m
	default:
		p = l
	}
e:
	F = p
n:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	if r == q {
		t = q
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ad == 1 {
		J = G
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn3091(m, r)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch ae - 1 {
	case 0:
		J = s
		goto h
	case 1:
		goto o
	default:
		t = q
	}
g:
	K = t
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	m.StepsLeft = b - 1
	Fn4367(m, 16, 8572219, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if u == 0 {
		goto q
	}
	v = u + 1
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = v - 1
	w = 0
	x = base.B2i32(k != w)
	if k == w {
		g = x
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+288))
	V = *(*int32)(unsafe.Add(a, uint32(U+j)))
	if V != d {
		v = k
		j = j + 4
		goto r
	}
	g = x
	goto b
q:
	A = 0
	goto l
f:
	ab = *(*int32)(unsafe.Add(a, uint32(E)+8))
	p = ab + 16
	goto e
m:
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if C != 0 {
		goto s
	}
	D = 8455274
t:
	F = D
	goto n
s:
	D = C + 16
	goto t
h:
	af = *(*int32)(unsafe.Add(a, uint32(J)+8))
	t = af + 16
	goto g
o:
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if H != 0 {
		goto u
	}
	I = 8455274
v:
	K = I
	goto p
u:
	I = H + 16
	goto v
d:
	m.StepsLeft = b
	return 0
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, e, h, j, k, l, n, f, g, o, p, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 == i {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4365(m, l3, 8414796, d+-48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = e + 2
	if l0<<1+2 == h {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if int32(uint32(j)>>(uint(e)%32))&768 == 0 {
		e = h
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn4365(m, l3, 8494470, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	m.StepsLeft = b - 1
	Fn4365(m, l3, 8405068, d+-16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	Fn4365(m, l3, 8415130, d+-32)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, e, f, k, d, g, h, i, l, n, o, p, q, r, s int32
	var t int32
	var u int64
	j = m.G0
	b = j - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e&536870912 != 0 {
		goto c
	}
	f = 0
d:
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	m.StepsLeft = c - 1
	Fn4367(m, l2, 8522792, b+32)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = base.B2i32(l3 == 16384)
	goto d
e:
	if e&8192 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = *(*int32)(unsafe.Add(a, uint32(k-12)))
	if d&131072 != 0 {
		goto b
	}
	g = 0
	if base.B2i32(l3 != 256)&base.B2i32(d&29392896 != g) == g {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	m.StepsLeft = c - 1
	o = Fn4662(m, b+24)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn4365(m, l2, 8507917, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
f:
	h = (l3 ^ 131071) & d
	if d&32768 != 0 {
		goto h
	}
	i = h
i:
	if i == 0 {
		goto b
	}
	goto g
h:
	i = h & 98303
	goto i
a:
	m.StepsLeft = c
	return
}
func Fn850(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, B, p, q, r, C, s, D, E, h, t, i, u, j int32
	var c, d, k, F, G, v, w, x, e, f, H, I, J, l, K, L int32
	var N, y, O, z, P, Q, R, S, T, U, A, V int32
	_ = T
	g = *(*int32)(unsafe.Add(a, _consts[21]))
	if g == 0 {
		goto a
	}
	n = 80
	m.StepsLeft = b - 1
	o = Fn6385(m, g, n)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == n {
		goto f
	}
	p = 0
g:
	if p == 0 {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if E != 0 {
		goto a
	}
i:
	h = *(*int32)(unsafe.Add(a, _consts[23]))
	if h == 0 {
		goto a
	}
	t = 8523945
	i = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u == i {
		e = t
		f = i
		goto c
	}
	j = h + 1
	c = t
	d = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 0 {
		goto k
	}
	if d == k {
		goto d
	}
	m.StepsLeft = b - 1
	F = Fn6299(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn6299(m, k)
	a = m.M
	b = m.StepsLeft
	if F == G {
		goto d
	}
	e = c
	f = d
c:
	m.StepsLeft = b - 1
	H = Fn6299(m, f)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	J = Fn6299(m, I)
	a = m.M
	b = m.StepsLeft
	if H-J != 0 {
		goto a
	}
	l = 0
	K = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32, int32))(m, l, l, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
l:
	m.StepsLeft = b - 1
	T = Fn4437(m, 11295496, l0, 11299048)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	m.StepsLeft = b
	return 0
a:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if N == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	z = O - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn4546(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
e:
	m.StepsLeft = b - 1
	R = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 775
	*(*int32)(unsafe.Add(a, _consts[25])) = R
	goto l
f:
	p = o
	goto g
h:
	q = 112
	m.StepsLeft = b - 1
	r = Fn6385(m, g, q)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C == q {
		goto m
	}
	s = 0
n:
	if s == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if D&1 == 0 {
		goto i
	}
	goto a
m:
	s = r
	goto n
o:
	e = w
	f = i
	goto c
k:
	e = c
	f = d
	goto c
d:
	v = 1
	w = c + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x != 0 {
		j = j + v
		c = w
		d = x
		goto j
	}
	goto o
b:
	m.StepsLeft = b
	return 0
}
func Fn854(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var q, x, i, r, y, s, z, t, b, k, c, d, j, A, B, u int32
	var v, w, l, n, o, p, C, D, f, g, h int32
	_ = A
	q = 0
	x = m.G0
	i = x - 16
	m.G0 = i
	m.StepsLeft = a - 1
	r = Fn4406(m)
	e = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(e, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(e, uint32(i))) = r
	s = *(*int32)(unsafe.Add(e, _consts[28]))
	z = *(*int32)(unsafe.Add(e, _consts[21]))
	if s != 0 {
		goto g
	}
	t = z
h:
	b = 0
	k = t
	c = q
	d = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 0 {
		goto j
	}
d:
	m.StepsLeft = a - 1
	A = Fn4437(m, 11295496, l0, i)
	e = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = i + 16
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 0
g:
	t = s
	goto h
a:
	b = f
	k = k + 1
	c = g
	d = h
	goto i
b:
	C = *(*int32)(unsafe.Add(e, uint32(n)))
	m.StepsLeft = a - 1
	Fn857(m, r, C)
	e = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = l
	g = o
	h = p
	goto a
e:
	w = 1
	if d != 0 {
		f = b
		g = c
		h = w
		goto a
	}
	l = b
	n = 11299080
	o = c
	p = w
	goto b
k:
	v = 1
	if c == 0 {
		l = b
		n = 11299048
		o = v
		p = d
		goto b
	}
	f = b
	g = v
	h = d
	goto a
f:
	u = 1
	if b == 0 {
		l = u
		n = 11299064
		o = c
		p = d
		goto b
	}
	f = u
	g = c
	h = d
	goto a
j:
	j = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	switch j - 67 {
	case 0:
		goto e
	case 1, 2, 3:
		f = b
		g = c
		h = d
		goto a
	case 4:
		goto f
	default:
	}
	switch j - 99 {
	case 0:
		goto e
	case 1, 2, 3:
		f = b
		g = c
		h = d
		goto a
	case 4:
		goto f
	default:
	}
	if base.B2i32(j == 80)|base.B2i32(j == 112) != 0 {
		goto k
	}
	if j != 0 {
		f = b
		g = c
		h = d
		goto a
	}
	goto d
	goto d
}
func Fn872(m *base.Module, l0 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if o != 0 {
		goto e
	}
	k = 300
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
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
	t = *(*int32)(unsafe.Add(a, _consts[31]))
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
	w = 11203416
	y = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, _consts[32])) = y + base.I64_extend_i32_u(c)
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
	x = *(*int64)(unsafe.Add(a, _consts[32]))
	if base.I64_extend_i32_u(l) < x {
		i = 0
		goto a
	}
	goto h
j:
	m.StepsLeft = b
	return 0
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn6379(m, q, F, r)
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
	G = Fn6380(m, k, c, s)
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
	C = Fn872(m, l0)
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
	i = Fn6379(m, u, H, v)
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
	I = Fn6380(m, k, i, w)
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
func Fn895(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, v, c, w, x, o, p, y, d, q, z, A, r, s int32
	var t, B, e, f, g, h, C, i, j, D, E, u int32
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto f
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn678(m, c, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto c
	}
	e = 9
	f = c
	g = 4
	h = o
d:
	m.StepsLeft = a - 1
	Fn661(m, e, h, 0, g, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	j = Fn893(m, d+16, z, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
i:
	i = base.B2i32(t != 0)
	goto b
e:
	i = 0
	goto b
f:
	n = 1
	m.StepsLeft = a - 1
	Fn660(m, n, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = n
		f = k
		g = 0
		h = k
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	q = 1
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if l == q {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch A - 2 {
	case 0:
		goto e
	case 1:
		i = q
		goto b
	default:
	}
	r = 2
	s = l0 - -64
	m.StepsLeft = a - 1
	t = Fn682(m, s, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if t != 2 {
		goto i
	}
	e = 9
	f = s
	g = r
	h = 2
	goto d
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	d = x
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if E&64 != 0 {
		goto j
	}
	u = 262
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	m.StepsLeft = a
	return
j:
	u = 6
	goto k
}
func Fn931(m *base.Module, l0 int64, l1 int32) int32 {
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
	d = Fn963(m)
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
	C = 8524828
m:
	m.StepsLeft = b - 1
	ad = Fn4881(m, C)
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
	K = Fn923(m, l1, l0, 0)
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
	O = Fn923(m, l1, l0, f)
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
func Fn1002(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn685(m, g, c+12, 1)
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
	Fn668(m, q, 8564229, 0)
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
	Fn661(m, s, u, v, v, t)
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
	d = Fn989(m, l1)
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
	N = Fn990(m, d)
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
	Fn660(m, o, o)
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
	Fn985(m, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1023(m *base.Module, l0 int32, l1 int32) int64 {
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
	e = Fn4880(m, 1, d)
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
	f = 9044384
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
	Fn4827(m, e)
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
	i = Fn6393(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn6393(m, h)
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
	v = int32(*(*uint8)(unsafe.Add(b, uint32(D)+uint32(_consts[33]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[33]))))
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
func Fn1056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, K, L, d, N, O, P, Q, R, S, T, U, t, u int32
	var V, W, X, v, w, x, y, g, z, A, h, i, j, e, B, k int32
	var l, C, Y, D, Z, E, n, F, G, o, p, q, f, H, r, s int32
	var aa, ab int64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I != 8 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if L == O {
		goto e
	}
a:
	m.StepsLeft = b - 1
	P = Fn4335(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b
	return P
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if R == 1 {
		goto f
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Fn4371(m, T, 8416695, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.StepsLeft = b
		return 1
	}
b:
	m.StepsLeft = b
	return 0
h:
	t = 20
	u = *(*int32)(unsafe.Add(a, uint32(c-t)))
	V = *(*int32)(unsafe.Add(a, uint32(d-t)))
	if u != V {
		goto i
	}
	switch u - 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	v = 16
	aa = *(*int64)(unsafe.Add(a, uint32(c-v)))
	ab = *(*int64)(unsafe.Add(a, uint32(d-v)))
	m.StepsLeft = b
	return base.B2i32(aa != ab)
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if S != 0 {
		goto h
	}
	goto g
i:
	W = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn4371(m, W, 8416636, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
k:
	C = 16
	Y = *(*int32)(unsafe.Add(a, uint32(c-C)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d-C)))
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(n == 0)|base.B2i32(n != F) != 0 {
		r = n
		s = F
		goto c
	}
	G = 1
	o = D + G
	p = E + G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if f == 0 {
		r = f
		s = q
		goto c
	}
	H = 1
	if f == q {
		o = o + H
		p = p + H
		goto l
	}
	r = f
	s = q
c:
	m.StepsLeft = b
	return base.B2i32(r-s != 0)
j:
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(c-w)))
	y = *(*int32)(unsafe.Add(a, uint32(d-w)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(g == 0)|base.B2i32(g != z) != 0 {
		k = g
		l = z
		goto d
	}
	A = 1
	h = x + A
	i = y + A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e == 0 {
		k = e
		l = j
		goto d
	}
	B = 1
	if e == j {
		h = h + B
		i = i + B
		goto m
	}
	k = e
	l = j
d:
	m.StepsLeft = b
	return base.B2i32(k-l != 0)
}
func Fn1136(m *base.Module, l0 int32, l1 int32) {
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
	Fn710(m, l0, 8403688, 13, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4409(m, n)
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
	Fn717(m, l0, 8423284, 8, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn710(m, l0, 8403659, 11, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn4409(m, y)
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
	Fn717(m, l0, 8418480, 6, c)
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
	Fn719(m, c, s, t)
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
	Fn719(m, c, D, E)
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
func Fn1139(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, P, g, Q, v, R, r, S, T, w, x, U, y, h, V, z int32
	var A, W, X, c, B, Y, e, Z, i, aa, j, ab, k, ac, s, d int32
	var C, D, E, F, t, G, H, I, u, J, K, ad, f, L, l, n int32
	var o, p, ae, N, O, af, ag, ah, ai int32
	q = 0
	P = m.G0
	g = P - 16
	m.G0 = g
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Q != 2 {
		goto f
	}
	r = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if S == 6 {
		goto g
	}
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, r, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		y = x
		goto e
	}
	l = r
	n = w
	o = 4
	p = 9
d:
	m.StepsLeft = a - 1
	Fn661(m, p, n, 0, o, l)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	m.G0 = g + 16
	m.StepsLeft = a
	return
i:
	N = *(*int32)(unsafe.Add(b, _consts[36]))
	if N != 0 {
		goto j
	}
	O = 9024116
k:
	m.StepsLeft = a - 1
	af = Fn1031(m, y+16, e, g+12, O)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	Fn1138(m, l1, af, ah)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
f:
	v = 2
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		l = q
		n = q
		o = q
		p = 1
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	h = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if V != 6 {
		goto l
	}
	X = *(*int32)(unsafe.Add(b, uint32(h)))
	c = X
m:
	B = 16
	Y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = c + B
	if e&3 == 0 {
		d = e
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if Z == 0 {
		goto n
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aa == 0 {
		f = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ab == 0 {
		f = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ac == 0 {
		f = k
		goto c
	}
	s = c + 20
	if s&3 != 0 {
		f = s
		goto c
	}
	d = s
b:
	C = d - 5
	D = d - 4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 4
	F = C + E
	t = D + E
	G = *(*int32)(unsafe.Add(b, uint32(t)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = t
		goto o
	}
	I = F
	u = t
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 1
	K = I + J
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ad != 0 {
		I = K
		u = u + J
		goto p
	}
	f = K
c:
	L = f - e
q:
	if Y == L {
		goto i
	}
	l = h
	n = 2
	o = B
	p = 9
	goto d
g:
	T = *(*int32)(unsafe.Add(b, uint32(r)))
	y = T
	goto e
l:
	z = 2
	m.StepsLeft = a - 1
	A = Fn678(m, h, z)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if A != 0 {
		c = A
		goto m
	}
	l = h
	n = z
	o = 16
	p = 9
	goto d
n:
	L = 0
	goto q
j:
	O = N
	goto k
}
func Fn1147(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[37]))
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
	Fn661(m, o, n, q, r, p)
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
	D = Fn1049(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1146(m, d, e)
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
	Fn660(m, t, t)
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
	N = *(*int32)(unsafe.Add(b, _consts[37]))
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
func Fn1151(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[37]))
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
	Fn661(m, o, n, q, r, p)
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
	D = Fn1049(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1149(m, d, e, 1)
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
	Fn660(m, t, t)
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
	N = *(*int32)(unsafe.Add(b, _consts[37]))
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
func Fn1155(m *base.Module, l0 int32, l1 int32) {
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
	Fn937(m, j, C)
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
	Fn1116(m, l)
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
	Fn939(m, c, v)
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
	s = Fn4881(m, r)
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
	Fn938(m, c, y)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1156(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(b, _consts[38]))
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
	Fn661(m, o, n, q, r, p)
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
	D = Fn1049(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1155(m, d, e)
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
	Fn660(m, t, t)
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
	N = *(*int32)(unsafe.Add(b, _consts[38]))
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
func Fn1170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, c, h, s, i, t, d, u, j, k, v, w, l, n, o int32
	var p, x, y, e, z, A, f, B, C, D, q, E, F int32
	var G int64
	g = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	h = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != h {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	v = Fn685(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	l = d
	n = 9
	o = k
g:
	p = 0
	m.StepsLeft = b - 1
	Fn661(m, n, o, p, p, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if 1000000 <= uint32(e) {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if B == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn1049(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(q-8)))
	G = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = y
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn660(m, i, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		l = g
		n = h
		o = g
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = j
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn671(m, z, 1, 8458040, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1116(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1171(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, c, h, t, i, u, e, v, j, k, w, x, l, n, o int32
	var p, y, z, d, A, B, q, r, C, D, f, E int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto d
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	w = Fn685(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	l = e
	n = 9
	o = k
g:
	p = 0
	m.StepsLeft = b - 1
	Fn661(m, n, o, p, p, l)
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
c:
	if 1000000 <= uint32(d) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if r == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = base.I64_extend_i32_u(d)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = z
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn660(m, i, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		l = g
		n = h
		o = g
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	d = j
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn671(m, A, 1, 8458040, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn1116(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1175(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, L, d, u, N, v, O, g, P, w, x, Q, y, c, z, R int32
	var h, S, i, T, j, U, k, V, n, e, A, B, C, D, o, E int32
	var F, G, p, H, I, W, f, J, q, r, s, t, X, K, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	_ = Z
	l = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	u = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != u {
		goto g
	}
	g = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P != 6 {
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	if y != 0 {
		c = y
		goto e
	}
	K = 0
i:
	Y = *(*int32)(unsafe.Add(b, _consts[38]))
	m.StepsLeft = a - 1
	Z = Fn707(m, l1, Y)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	ac = Fn1176(m, ab-24, K, d+12)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = ae
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8432873, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn4827(m, ag)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4547(m, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn661(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
g:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		q = u
		r = l
		s = l
		t = l
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	z = 16
	R = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + z
	if h&3 == 0 {
		e = h
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if S == 0 {
		goto j
	}
	i = c + 17
	if i&3 == 0 {
		e = i
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T == 0 {
		f = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if U == 0 {
		f = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if V == 0 {
		f = k
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		f = n
		goto c
	}
	e = n
b:
	A = e - 5
	B = e - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	o = B + C
	E = *(*int32)(unsafe.Add(b, uint32(o)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = o
		goto k
	}
	G = D
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if W != 0 {
		G = I
		p = p + H
		goto l
	}
	f = I
c:
	J = f - h
m:
	if R == J {
		K = c
		goto i
	}
	q = 9
	r = g
	s = 1
	t = z
	goto d
h:
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, g, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto e
	}
	q = 9
	r = g
	s = w
	t = 16
	goto d
j:
	J = 0
	goto m
}
func Fn1183(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, c, Z, n, aa, o, ab, A, p, ac, t, e, B, C, D int32
	var E, u, F, G, H, v, I, J, ad, i, f, j, ae, K, af, ag int32
	var ah, d, ai, q, aj, r, ak, L, s, al, w, g, N, O, P, Q int32
	var x, R, S, T, y, U, V, am, k, h, l, an, W, ao, z int32
	var ap int64
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch X - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
j:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d&3 == 0 {
		g = d
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai == 0 {
		goto k
	}
	q = d + 1
	if q&3 == 0 {
		g = q
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aj == 0 {
		k = q
		goto b
	}
	r = d + 2
	if r&3 == 0 {
		g = r
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ak == 0 {
		k = r
		goto b
	}
	L = 3
	s = d + L
	if s&L == 0 {
		g = s
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if al == 0 {
		k = s
		goto b
	}
	w = d + 4
	if w&3 != 0 {
		k = w
		goto b
	}
	g = w
a:
	N = g - 5
	O = g - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	Q = N + P
	x = O + P
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = x
		goto l
	}
	T = Q
	y = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = T + U
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if am != 0 {
		T = V
		y = y + U
		goto m
	}
	k = V
b:
	h = k - d
n:
	m.StepsLeft = b - 1
	l = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	W = l + 16
	if h != 0 {
		goto o
	}
p:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(h+W))) = uint8(ao)
	z = l
	goto e
g:
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ag = Fn1128(m, ap)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	z = ag
	goto e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(Y)))
	if c&3 == 0 {
		e = c
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z == 0 {
		goto q
	}
	n = c + 1
	if n&3 == 0 {
		e = n
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa == 0 {
		i = n
		goto d
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		i = o
		goto d
	}
	A = 3
	p = c + A
	if p&A == 0 {
		e = p
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac == 0 {
		i = p
		goto d
	}
	t = c + 4
	if t&3 != 0 {
		i = t
		goto d
	}
	e = t
c:
	B = e - 5
	C = e - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	u = C + D
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = u
		goto r
	}
	H = E
	v = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ad != 0 {
		H = J
		v = v + I
		goto s
	}
	i = J
d:
	f = i - c
t:
	m.StepsLeft = b - 1
	j = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	K = j + 16
	if f != 0 {
		goto u
	}
v:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(f+K))) = uint8(af)
	z = j
	goto e
q:
	f = 0
	goto t
f:
	m.StepsLeft = b
	return
u:
	base.MemoryCopy(m, K, c, f)
	goto v
k:
	h = 0
	goto n
o:
	base.MemoryCopy(m, W, d, h)
	goto p
}
func Fn1189(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, i, j, k, g, l, n, o, d, p, q, r, s, t int32
	var u, e, v, w, x, y, z, A, B, C, D int32
	var E, F float64
	h = m.G0
	f = 16
	c = h - f
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	l = Fn699(m, i, g, 8535708, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-20)))
	if s != 3 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = d - 16
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn715(m, l1, 8492868, 12, v+104)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*float64)(unsafe.Add(a, uint32(x)+112))
	m.StepsLeft = b - 1
	Fn713(m, l1, 8491845, 8, E)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*float64)(unsafe.Add(a, uint32(z)+120))
	m.StepsLeft = b - 1
	Fn713(m, l1, 8491867, 9, F)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+128))
	m.StepsLeft = b - 1
	Fn715(m, l1, 8415409, 8, C)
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
c:
	g = l0 + f
	goto d
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1116(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1213(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, v, c, i, w, j, x, d, y, z, k, l, A, n, o, p int32
	var q, B, e, C, f, r, s, D, t, g, E, F, u, G, H, I int32
	h = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	i = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w != i {
		goto d
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn678(m, d, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = 9
	o = d
	p = k
	q = 4
f:
	m.StepsLeft = a - 1
	Fn661(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	C = *(*int32)(unsafe.Add(b, uint32(e)+12))
	f = e + 16
	r = *(*int32)(unsafe.Add(b, _consts[36]))
	if r != 0 {
		goto g
	}
	s = 9024116
h:
	D = m.G0
	t = 16
	g = D - t
	m.G0 = g
	m.StepsLeft = a - 1
	E = Fn925(m, g+12, f, s)
	b = m.M
	a = m.StepsLeft
	m.G0 = g + t
	if E == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, _consts[40]))
	if u != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	H = Fn4882(m, f, C)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(b, _consts[40])) = H
	goto c
d:
	j = 1
	m.StepsLeft = a - 1
	Fn660(m, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = i
		o = h
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	e = z
	goto b
g:
	s = r
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn6150(m, 0, 8, 8499810, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
j:
	m.StepsLeft = a - 1
	Fn4827(m, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[40])) = 0
	goto k
}
func Fn1222(m *base.Module, l0 int32, l1 int32) {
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
	Fn1223(m, g, h, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4444(m, l1, 8402511, 5, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1223(m, l, n, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4444(m, l1, 8404445, 7, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn1223(m, r, s, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn4444(m, l1, 8499161, 3, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn1224(m, w, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn4444(m, l1, 8464362, 8, c)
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
	B = Fn4444(m, l1, 8427098, 11, c)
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
	E = Fn4444(m, l1, 8480755, 18, c)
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
	H = Fn4444(m, l1, 8480774, 16, c)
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
func Fn1260(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn678(m, d, j)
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
	Fn661(m, s, v, 0, t, u)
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
	x = Fn1249(m, l, w, f, w)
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
	Fn660(m, i, 2)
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
	F = Fn685(m, e, c+12, o)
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
func Fn1275(m *base.Module, l0 int32, l1 int32) {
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
	l = 11291644
f:
	m.StepsLeft = a - 1
	Fn4466(m, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	p = Fn4882(m, l0+16, y)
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
	q = 8566907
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
	Fn4827(m, p)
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
	l = 11291508
	goto f
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	A = Fn6400(m, n, q)
	b = m.M
	a = m.StepsLeft
	g = A + n
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	C = Fn6388(m, g, q)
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
	c = Fn4825(m, d&-8+24)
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
	H = Fn4449(m, l, c)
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
	Fn6405(m, c)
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
func Fn1298(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, A, e, g, U, V, W, X, c, B, Y, Z, n, o, aa, C int32
	var p, D, h, i, ab, E, ac, ad, F, q, G, r, s, H, ae, af int32
	var ag, ah, ai, d, I, aj, ak, t, u, al, J, v, K, j, k, am int32
	var L, an, ao, N, w, O, x, y, P, ap, aq, l, z, ar, Q, as int32
	var at, au, av, R, aw, ax, S, f int32
	_, _, _, _ = X, Y, ai, aj
	T = m.G0
	A = 16
	e = T - A
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	g = -1
	U = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if U&A == 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn1285(m, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V|base.B2i32(l0 == 0) != 0 {
		f = g
		goto a
	}
	X = 11203052
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		goto k
	}
	n = B
l:
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	aa = *(*int32)(unsafe.Add(a, _consts[43]))
	C = *(*int32)(unsafe.Add(a, uint32(o+(aa|n)<<2)))
	if C == -1 {
		goto c
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == c {
		r = p
		goto d
	}
	h = p
	i = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ab != n) != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != ac {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn6380(m, i+16, c+16, E)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		r = h
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == -1 {
		goto c
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != c {
		h = q
		i = G
		goto m
	}
	r = q
d:
	s = r
n:
	if s != 0 {
		goto o
	}
p:
	ai = 11203096
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == 0 {
		goto q
	}
	t = I
r:
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	al = *(*int32)(unsafe.Add(a, _consts[45]))
	J = *(*int32)(unsafe.Add(a, uint32(u+(al|t)<<2)))
	if J == -1 {
		goto f
	}
	v = J + u
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == d {
		x = v
		goto g
	}
	j = v
	k = K
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(am != t) != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != an {
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn6380(m, k+16, d+16, L)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		x = j
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto f
	}
	w = N + u
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O != d {
		j = w
		k = O
		goto s
	}
	x = w
g:
	y = x
t:
	if y == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(P)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(P)+16))
	l = aq
	z = ap << 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if ar != 0 {
		goto v
	}
j:
	R = 16
	l = l + R
	z = z - R
	goto u
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Y = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = Z
	goto l
c:
	s = 0
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, H+16, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 0 {
		f = g
		goto a
	}
	goto p
i:
	m.StepsLeft = b - 1
	aw = Fn408(m, 11202972, e+12)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aw
	*(*int32)(unsafe.Add(a, _consts[46])) = S
	f = 0
	goto a
q:
	m.StepsLeft = b - 1
	aj = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = ak
	goto r
f:
	y = 0
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, Q+16, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		f = g
		goto a
	}
	goto j
	goto j
}
func Fn1306(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, p, q, c, h, f, r, i, s, t, u, g int32
	var j, v, w, x int32
	var e int64
	_ = s
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	if o == 0 {
		goto e
	}
	q = m.G0
	c = q - 48
	m.G0 = c
	h = -1
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f == 0 {
		g = h
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if r&16 == 0 {
		g = h
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	i = c + 12
	m.StepsLeft = b - 1
	s = Fn1287(m, f, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1288(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = c + 48
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn6150(m, 8462320, 8, 8479947, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 16
	m.StepsLeft = b - 1
	Fn6150(m, 8462320, 8, 8570479, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, at, n, au, o, av, L, p, aw, t, f, N, O, P, Q, u int32
	var R, S, T, v, U, V, ax, h, W, i, e, d, ay, q, az, r int32
	var aA, X, s, aB, w, g, Y, Z, aa, ab, x, ac, ad, ae, y, af int32
	var ag, aC, j, ah, z, A, aD, ai, aj, B, k, C, l, D, ak, aE int32
	var aF, E, al, am, an, F, G, aG, aH, aI, ao, H, aJ, ap, I, aK int32
	var aq, ar, J, aL, as, K int32
	var aM int64
	c = *(*int32)(unsafe.Add(b, _consts[47]))
	if c == 0 {
		goto i
	}
	if c&3 == 0 {
		f = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if at == 0 {
		goto j
	}
	n = c + 1
	if n&3 == 0 {
		f = n
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if au == 0 {
		h = n
		goto b
	}
	o = c + 2
	if o&3 == 0 {
		f = o
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if av == 0 {
		h = o
		goto b
	}
	L = 3
	p = c + L
	if p&L == 0 {
		f = p
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aw == 0 {
		h = p
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto b
	}
	f = t
a:
	N = f - 5
	O = f - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 4
	Q = N + P
	u = O + P
	R = *(*int32)(unsafe.Add(b, uint32(u)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = u
		goto k
	}
	T = Q
	v = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ax != 0 {
		T = V
		v = v + U
		goto l
	}
	h = V
b:
	W = h - c
m:
	i = c
	e = W
n:
	d = *(*int32)(unsafe.Add(b, _consts[48]))
	if d == 0 {
		goto o
	}
	if d&3 == 0 {
		g = d
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ay == 0 {
		goto p
	}
	q = d + 1
	if q&3 == 0 {
		g = q
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if az == 0 {
		j = q
		goto d
	}
	r = d + 2
	if r&3 == 0 {
		g = r
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aA == 0 {
		j = r
		goto d
	}
	X = 3
	s = d + X
	if s&X == 0 {
		g = s
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aB == 0 {
		j = s
		goto d
	}
	w = d + 4
	if w&3 != 0 {
		j = w
		goto d
	}
	g = w
c:
	Y = g - 5
	Z = g - 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 4
	ab = Y + aa
	x = Z + aa
	ac = *(*int32)(unsafe.Add(b, uint32(x)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = x
		goto q
	}
	ae = ab
	y = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aC != 0 {
		ae = ag
		y = y + af
		goto r
	}
	j = ag
d:
	ah = j - d
s:
	z = d
	A = ah
t:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aD == 0 {
		goto f
	}
	ai = 8564817
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aj != 0 {
		goto u
	}
	an = ai
v:
	F = an
	G = 0
g:
	m.StepsLeft = a - 1
	aG = Fn6299(m, G)
	b = m.M
	a = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	m.StepsLeft = a - 1
	aI = Fn6299(m, aH)
	b = m.M
	a = m.StepsLeft
	if aG-aI != 0 {
		goto f
	}
	ao = l0 + e + A
	*(*int32)(unsafe.Add(b, uint32(l1))) = ao + 10
	m.StepsLeft = a - 1
	H = Fn4873(m, ao+11)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
	ap = H + l0
	if e != 0 {
		goto w
	}
x:
	I = ap + e
	aK = int32(*(*uint16)(unsafe.Add(b, _consts[49])))
	*(*uint16)(unsafe.Add(b, uint32(I)+8)) = uint16(aK)
	aM = *(*int64)(unsafe.Add(b, _consts[50]))
	*(*int64)(unsafe.Add(b, uint32(I))) = aM
	aq = A + 1
	if aq == 0 {
		K = H
		goto e
	}
	base.MemoryCopy(m, I+10, z, aq)
	m.StepsLeft = a
	return H
i:
	i = 8462614
	e = 9
	goto n
j:
	W = 0
	goto m
o:
	z = 8559568
	A = 5
	goto t
p:
	ah = 0
	goto s
e:
	m.StepsLeft = a
	return K
f:
	ar = l0 + e
	*(*int32)(unsafe.Add(b, uint32(l1))) = ar
	m.StepsLeft = a - 1
	J = Fn4873(m, ar+1)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	as = e + 1
	if as == 0 {
		K = J
		goto e
	}
	base.MemoryCopy(m, l0+J, i, as)
	K = J
	goto e
u:
	B = i + 1
	k = ai
	C = 4
	l = aj
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	ak = 0
	if base.B2i32(D == ak)|base.B2i32(C == ak) != 0 {
		F = k
		G = l
		goto g
	}
	if l != D {
		goto z
	}
A:
	E = 1
	al = k + E
	am = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if am != 0 {
		B = B + E
		k = al
		C = C - E
		l = am
		goto y
	}
	an = al
	goto v
z:
	m.StepsLeft = a - 1
	aE = Fn6299(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aF = Fn6299(m, D)
	b = m.M
	a = m.StepsLeft
	if aE != aF {
		F = k
		G = l
		goto g
	}
	goto A
h:
	m.StepsLeft = a
	return 0
w:
	base.MemoryCopy(m, ap, i, e)
	goto x
}
func Fn1357(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, f, Y, Z, aa, q, y, i, z, r, ab, c, ac, ad, ae, af int32
	var j, ag, k, ah, A, l, ai, s, d, B, C, D, E, t, F, G int32
	var H, u, I, J, aj, g, K, ak, al, am, an, ao, n, ap, o, aq int32
	var L, p, ar, v, e, N, O, P, Q, w, R, S, T, x, U, V int32
	var as, h, W, at, au, av, aw, ax, ay, az, aA, aB int32
	_, _, _, _, _, _, _, _ = Z, ad, ak, am, at, av, ax, aA
	X = m.G0
	f = X - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l1
	Y = *(*int32)(unsafe.Add(b, _consts[51]))
	if Y == 0 {
		goto h
	}
i:
	q = 0
	if q < l0 {
		goto j
	}
	y = q
k:
	i = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != y {
		goto m
	}
	az = *(*int32)(unsafe.Add(b, _consts[51]))
	if az == 0 {
		goto n
	}
f:
	m.G0 = f + 16
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Z = Fn1284(m, 8558073, 14)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return
j:
	y = l0
	goto k
m:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = z + 4
	r = *(*int32)(unsafe.Add(b, uint32(z)))
	if r != 0 {
		goto o
	}
p:
	c = 8581092
q:
	ac = *(*int32)(unsafe.Add(b, _consts[51]))
	if ac == 0 {
		goto r
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ao == 0 {
		goto s
	}
	n = c + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ap == 0 {
		h = n
		goto c
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aq == 0 {
		h = o
		goto c
	}
	L = 3
	p = c + L
	if p&L == 0 {
		e = p
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ar == 0 {
		h = p
		goto c
	}
	v = c + 4
	if v&3 != 0 {
		h = v
		goto c
	}
	e = v
b:
	N = e - 5
	O = e - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 4
	Q = N + P
	w = O + P
	R = *(*int32)(unsafe.Add(b, uint32(w)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = w
		goto t
	}
	T = Q
	x = w
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	as = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if as != 0 {
		T = V
		x = x + U
		goto u
	}
	h = V
c:
	W = h - c
v:
	m.StepsLeft = a - 1
	at = Fn1284(m, c, W)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if i < l0-1 {
		goto w
	}
	m.StepsLeft = a - 1
	ax = Fn1284(m, 8593619, 1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
g:
	i = i + 1
	goto l
o:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ab != 0 {
		c = r
		goto q
	}
	goto p
r:
	m.StepsLeft = a - 1
	ad = Fn1284(m, 8542950, 4)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c&3 == 0 {
		d = c
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if af == 0 {
		goto x
	}
	j = c + 1
	if j&3 == 0 {
		d = j
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ag == 0 {
		g = j
		goto e
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ah == 0 {
		g = k
		goto e
	}
	A = 3
	l = c + A
	if l&A == 0 {
		d = l
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ai == 0 {
		g = l
		goto e
	}
	s = c + 4
	if s&3 != 0 {
		g = s
		goto e
	}
	d = s
d:
	B = d - 5
	C = d - 4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto y
	}
	H = E
	u = t
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aj != 0 {
		H = J
		u = u + I
		goto z
	}
	g = J
e:
	K = g - c
A:
	m.StepsLeft = a - 1
	ak = Fn1284(m, c, K)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn1284(m, 8542955, 5)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
x:
	K = 0
	goto A
s:
	W = 0
	goto v
w:
	m.StepsLeft = a - 1
	av = Fn1284(m, 8580457, 4)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
n:
	m.StepsLeft = a - 1
	aA = Fn1284(m, 8584853, 6)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1374(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, u, g, c, v, w, h, i, x, j, k, l, n, y, d int32
	var z, A, o, p, q, r, B, s, C, D, t int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto d
	}
	if e == 0 {
		goto e
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn678(m, c, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = 9
	k = c
	l = h
	n = 4
g:
	m.StepsLeft = a - 1
	Fn661(m, j, l, 0, n, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	q = p - 97
	if int32(1)<<(uint(q)%32)&2502657 != 0 {
		goto h
	}
	r = 0
i:
	if r == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	s = Fn1360(m, base.I32_extend8_s(p))
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	D = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if D&64 != 0 {
		goto k
	}
	t = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a
	return
b:
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if z == 1 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn668(m, 1, 8439532, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 1
	m.StepsLeft = a - 1
	Fn660(m, 0, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = 0
		j = f
		k = g
		l = 0
		n = g
		goto g
	}
a:
	m.StepsLeft = a
	return
e:
	o = 8522140
	goto c
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	d = w
	goto b
m:
	o = d + 16
	goto c
h:
	r = base.B2i32(uint32(q) <= 21)
	goto i
j:
	m.StepsLeft = a - 1
	Fn668(m, 1, 8574430, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	t = 6
	goto l
}
func Fn1382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, u, v, T, j, k, w, U, V, x, l, y, n, z, W int32
	var X, A, o, Y, Z, aa, f, ab, g, ac, B, h, ad, p, d, C int32
	var D, E, F, q, G, H, I, r, J, K, ae, e, L, N, af, O int32
	var s, ag, ah, ai, aj, P, Q, R, i, ak, al, am, t int32
	S = m.G0
	c = S - 4112
	m.G0 = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u == 47 {
		goto d
	}
	if u == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	if c == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	W = Fn6393(m, n)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(W+1) {
		goto k
	}
	m.StepsLeft = b - 1
	X = Fn6387(m, c, n)
	a = m.M
	b = m.StepsLeft
	A = X
l:
	o = A
e:
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn4881(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = Y
	if c&3 == 0 {
		d = c
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 0 {
		goto m
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab == 0 {
		e = f
		goto c
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ac == 0 {
		e = g
		goto c
	}
	B = 3
	h = c + B
	if h&B == 0 {
		d = h
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ad == 0 {
		e = h
		goto c
	}
	p = c + 4
	if p&3 != 0 {
		e = p
		goto c
	}
	d = p
b:
	C = d - 5
	D = d - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	q = D + E
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = q
		goto n
	}
	I = F
	r = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ae != 0 {
		I = K
		r = r + J
		goto o
	}
	e = K
c:
	L = e - c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = L
	s = l0
f:
	m.StepsLeft = b - 1
	ag = Fn1380(m, c+4104, s, 2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto q
	}
	if l1 != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	t = am
g:
	m.G0 = c + 4112
	m.StepsLeft = b
	return t
d:
	m.StepsLeft = b - 1
	N = Fn4848(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = O
	s = l0
	goto f
i:
	m.StepsLeft = b - 1
	v = Fn4848(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = j
	k = *(*int32)(unsafe.Add(a, _consts[54]))
	if c == j {
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn6393(m, k)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(U+1) {
		goto t
	}
	m.StepsLeft = b - 1
	V = Fn6387(m, c, k)
	a = m.M
	b = m.StepsLeft
	x = V
u:
	l = x
h:
	if l != 0 {
		goto v
	}
	y = l0
w:
	s = y
	goto f
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	w = Fn6389(m, k)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = w
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 48
	l = 0
	goto h
t:
	*(*int32)(unsafe.Add(a, _consts[55])) = 68
	l = 0
	goto h
v:
	y = c
	goto w
j:
	m.StepsLeft = b - 1
	z = Fn6389(m, n)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		A = z
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 48
	o = 0
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[55])) = 68
	o = 0
	goto e
m:
	L = 0
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	m.StepsLeft = b - 1
	Fn4827(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = 0
	goto g
r:
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	Q = 4095
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if uint32(Q) <= uint32(R) {
		goto x
	}
	i = R
y:
	if i != 0 {
		goto z
	}
A:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(ak)
	m.StepsLeft = b - 1
	Fn4827(m, P)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = l1
	goto g
x:
	i = Q
	goto y
z:
	base.MemoryCopy(m, l1, P, i)
	goto A
}
func Fn1413(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	if x == 0 {
		p = h
		q = i
		goto d
	}
	e = h
	f = i
a:
	m.StepsLeft = b - 1
	B = Fn1284(m, e, f)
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
	r = *(*int32)(unsafe.Add(a, _consts[51]))
	if r != 0 {
		goto g
	}
	s = 15
h:
	if r != 0 {
		goto i
	}
	t = 8542934
j:
	e = t
	f = s
	goto a
d:
	m.StepsLeft = b - 1
	Fn625(m, p, q)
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
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	if j != 0 {
		goto m
	}
	k = 15
n:
	if j != 0 {
		goto o
	}
	l = 8542934
p:
	e = l
	f = k
	goto a
q:
	n = d + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, _consts[51]))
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
	l = 8477999
	goto p
g:
	s = 8
	goto h
i:
	t = 8477999
	goto j
}
func Fn1426(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, r, h, s, i, d, t, j, u, v, k, l, n, o int32
	var w, x, e, y, f, p int32
	var z float64
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t&254 == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	u = Fn689(m, d, c+12, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto f
	}
	k = j
	l = d
	n = 9
	o = 22
g:
	m.StepsLeft = b - 1
	Fn661(m, n, k, 0, o, l)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_abs(z)
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = x
	goto c
d:
	h = 1
	m.StepsLeft = b - 1
	Fn660(m, h, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 0
		k = i
		l = 0
		n = g
		o = i
		goto g
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		p = f >> 31
		*(*int32)(unsafe.Add(a, uint32(l1))) = f ^ p - p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4746794007248502784
	goto a
}
func Fn1435(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, ak, B, al, C, o, am, D, an, E, F, G, H, ao, ap, i int32
	var p, I, J, aq, K, ar, L, N, O, as, P, Q int32
	var at, q, e, r, R, g, s, j, S, c, T, l, U, V, W, X float64
	var Y, t, u, Z, f, v, k, aa, d, w, h, ab, ac, ad, ae, af float64
	var x, ag, ah, ai, n float64
	var y, z, aj int64
	A = 1
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ak != A {
		goto d
	}
	o = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if am == 5 {
		goto e
	}
	D = 1
	m.StepsLeft = a - 1
	q = Fn688(m, o, D)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if base.F64_eq(q, q) != 0 {
		e = q
		goto c
	}
	E = D
	F = o
	G = 9
	H = 20
f:
	m.StepsLeft = a - 1
	Fn661(m, G, E, 0, H, F)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	ap = m.G0
	i = ap - 16
	m.G0 = i
	p = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(p) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(p) {
		goto h
	}
	m.StepsLeft = a - 1
	ar = Fn6311(m, e, i)
	b = m.M
	a = m.StepsLeft
	t = *(*float64)(unsafe.Add(b, uint32(i)))
	u = *(*float64)(unsafe.Add(b, uint32(i)+8))
	L = ar & 1
	N = 0
	z = base.I64_reinterpret_f64(t)
	O = base.B2i32(uint64(z&9223372002495037440) < 4604249089280835585)
	if O == N {
		goto i
	}
	f = t
	v = u
	P = N
j:
	k = base.F64_mul(f, f)
	aa = base.F64_mul(f, k)
	d = base.F64_mul(k, k)
	w = base.F64_add(base.F64_mul(aa, float64(0.3333333333333341)), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(aa, base.F64_add(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), v)), v))
	h = base.F64_add(f, w)
	if O == 0 {
		goto k
	}
	if L != 0 {
		goto l
	}
	ah = h
m:
	ai = ah
n:
	n = ai
a:
	m.G0 = i + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
d:
	B = 1
	m.StepsLeft = a - 1
	Fn660(m, B, B)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		C = 0
		E = C
		F = 0
		G = A
		H = C
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	at = *(*float64)(unsafe.Add(b, uint32(o)))
	e = at
	goto c
g:
	if uint32(p) < 1044381696 {
		n = e
		goto a
	}
	r = float64(0)
	I = 0
	y = base.I64_reinterpret_f64(e)
	J = base.B2i32(uint64(y&9223372002495037440) < 4604249089280835585)
	if J == I {
		goto o
	}
	g = e
	s = r
	K = I
p:
	j = base.F64_mul(g, g)
	S = base.F64_mul(g, j)
	c = base.F64_mul(j, j)
	T = base.F64_add(base.F64_mul(S, float64(0.3333333333333341)), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(S, base.F64_add(base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), s)), s))
	l = base.F64_add(g, T)
	if J == 0 {
		goto q
	}
	Y = l
r:
	n = Y
	goto a
o:
	aq = base.B2i32(0 <= y)
	if 0 <= y {
		goto s
	}
	R = base.F64_neg(r)
t:
	g = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(e)), base.F64_sub(float64(3.061616997868383e-17), R))
	s = float64(0)
	K = aq
	goto p
s:
	R = r
	goto t
q:
	U = base.F64_convert_i32_s(int32(1))
	V = base.F64_add(g, base.F64_sub(T, base.F64_div(base.F64_mul(l, l), base.F64_add(l, U))))
	W = base.F64_sub(U, base.F64_add(V, V))
	if K != 0 {
		goto u
	}
	X = base.F64_neg(W)
v:
	Y = X
	goto r
u:
	X = W
	goto v
h:
	n = base.F64_sub(e, e)
	goto a
i:
	as = base.B2i32(0 <= z)
	if 0 <= z {
		goto w
	}
	Z = base.F64_neg(u)
x:
	f = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(t)), base.F64_sub(float64(3.061616997868383e-17), Z))
	v = float64(0)
	P = as
	goto j
w:
	Z = u
	goto x
k:
	Q = 1
	ab = base.F64_convert_i32_s(Q - L<<(uint(Q)%32))
	ac = base.F64_add(f, base.F64_sub(w, base.F64_div(base.F64_mul(h, h), base.F64_add(h, ab))))
	ad = base.F64_sub(ab, base.F64_add(ac, ac))
	if P != 0 {
		goto y
	}
	ae = base.F64_neg(ad)
z:
	ai = ae
	goto n
y:
	ae = ad
	goto z
l:
	af = base.F64_div(float64(-1), h)
	aj = -4294967296
	x = base.F64_reinterpret_i64(base.I64_reinterpret_f64(af) & aj)
	ag = base.F64_reinterpret_i64(base.I64_reinterpret_f64(h) & aj)
	ah = base.F64_add(base.F64_mul(af, base.F64_add(base.F64_mul(x, base.F64_sub(w, base.F64_sub(ag, f))), base.F64_add(base.F64_mul(x, ag), float64(1)))), x)
	goto m
}
func Fn1444(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, L, s, N, t, l, O, u, P, v, w, x, y, Q, z, i int32
	var R, n, d, g, b, A, B, j, C, D, E, e, F, G, o, H float64
	var p, f, I, k, J, S, T, q float64
	var h, K int64
	r = 1
	L = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if L != r {
		goto h
	}
	l = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if O == 5 {
		goto i
	}
	u = 1
	m.StepsLeft = a - 1
	n = Fn688(m, l, u)
	c = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if base.F64_eq(n, n) != 0 {
		d = n
		goto c
	}
	v = u
	w = l
	x = 9
	y = 20
j:
	m.StepsLeft = a - 1
	Fn661(m, x, v, 0, y, w)
	c = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>52)) & 2047
	if uint32(z) <= 1023 {
		goto k
	}
	if uint32(z) <= 1048 {
		goto l
	}
	m.StepsLeft = a - 1
	T = Fn6324(m, d)
	c = m.M
	a = m.StepsLeft
	q = base.F64_add(T, float64(0.6931471805599453))
d:
	*(*float64)(unsafe.Add(c, uint32(l1))) = q
	m.StepsLeft = a
	return
h:
	s = 1
	m.StepsLeft = a - 1
	Fn660(m, s, s)
	c = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		t = 0
		v = t
		w = 0
		x = r
		y = t
		goto j
	}
b:
	m.StepsLeft = a
	return
i:
	R = *(*float64)(unsafe.Add(c, uint32(l)))
	d = R
	goto c
k:
	g = base.F64_add(d, float64(-1))
	b = base.F64_add(g, base.F64_sqrt(base.F64_add(base.F64_mul(g, g), base.F64_add(g, g))))
	A = float64(0)
	h = base.I64_reinterpret_f64(b)
	if h <= 4601133429810003967 {
		goto m
	}
	if uint64(h) <= 9218868437227405311 {
		goto e
	}
	k = b
a:
	q = k
	goto d
f:
	k = I
	goto a
g:
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	H = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	I = base.F64_add(base.F64_mul(F, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_add(H, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), G), H)))
	goto f
e:
	B = float64(1)
	j = base.F64_add(b, B)
	K = base.I64_reinterpret_f64(j)
	i = base.I32_wrap_i64(int64(uint64(K)>>32)) + 614242
	if 1074790399 < uint32(i) {
		goto n
	}
	C = base.F64_sub(b, base.F64_add(j, float64(-1)))
o:
	if uint32(i) <= 1129316351 {
		goto p
	}
	D = float64(0)
q:
	E = base.F64_convert_i32_s(int32(uint32(i)>>20) - 1023)
	e = base.F64_add(base.F64_reinterpret_i64(K&4294967295|base.I64_extend_i32_u(i&1048575+1072079006)<<32), float64(-1))
	F = E
	G = base.F64_add(base.F64_mul(E, float64(1.9082149292705877e-10)), D)
	goto g
m:
	if 13830554455654793216 <= uint64(h) {
		goto r
	}
	if uint32(base.I32_wrap_i64(int64(uint64(h)>>31))) < 2034237440 {
		goto s
	}
	if 13822319959671308288 <= uint64(h) {
		goto e
	}
	e = b
	F = A
	G = A
	goto g
r:
	if base.F64_eq(b, float64(-1)) != 0 {
		I = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	k = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
s:
	k = b
	goto a
n:
	C = base.F64_add(base.F64_sub(b, j), B)
	goto o
p:
	D = base.F64_div(C, j)
	goto q
l:
	J = float64(-1)
	m.StepsLeft = a - 1
	S = Fn6324(m, base.F64_add(base.F64_add(d, d), base.F64_div(J, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), J))))))
	c = m.M
	a = m.StepsLeft
	q = S
	goto d
}
func Fn1445(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, P, s, Q, t, k, R, u, S, v, w, x, y, T, z, h int32
	var U, l, n, d, A, B, b, C, D, i, E, F, G, e, H, I float64
	var o, J, p, f, K, j, q, L float64
	var N, g, O int64
	r = 1
	P = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if P != r {
		goto g
	}
	k = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if R == 5 {
		goto h
	}
	u = 1
	m.StepsLeft = a - 1
	l = Fn688(m, k, u)
	c = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if base.F64_eq(l, l) != 0 {
		n = l
		goto c
	}
	v = u
	w = k
	x = 9
	y = 20
i:
	m.StepsLeft = a - 1
	Fn661(m, x, v, 0, y, w)
	c = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	d = base.F64_abs(n)
	N = base.I64_reinterpret_f64(n)
	z = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if uint32(z) <= 1021 {
		goto j
	}
	B = base.F64_div(d, base.F64_sub(float64(1), d))
	b = base.F64_add(B, B)
k:
	C = float64(0)
	g = base.I64_reinterpret_f64(b)
	if g <= 4601133429810003967 {
		goto l
	}
	if uint64(g) <= 9218868437227405311 {
		goto d
	}
	j = b
a:
	q = base.F64_mul(j, float64(0.5))
m:
	if N < 0 {
		goto n
	}
	L = q
o:
	*(*float64)(unsafe.Add(c, uint32(l1))) = L
	m.StepsLeft = a
	return
g:
	s = 1
	m.StepsLeft = a - 1
	Fn660(m, s, s)
	c = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		t = 0
		v = t
		w = 0
		x = r
		y = t
		goto i
	}
b:
	m.StepsLeft = a
	return
h:
	U = *(*float64)(unsafe.Add(c, uint32(k)))
	n = U
	goto c
j:
	if uint32(z) < 991 {
		q = d
		goto m
	}
	A = base.F64_add(d, d)
	b = base.F64_add(A, base.F64_div(base.F64_mul(d, A), base.F64_sub(float64(1), d)))
	goto k
e:
	j = K
	goto a
f:
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	J = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	K = base.F64_add(base.F64_mul(H, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_add(J, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), I), J)))
	goto e
d:
	D = float64(1)
	i = base.F64_add(b, D)
	O = base.I64_reinterpret_f64(i)
	h = base.I32_wrap_i64(int64(uint64(O)>>32)) + 614242
	if 1074790399 < uint32(h) {
		goto p
	}
	E = base.F64_sub(b, base.F64_add(i, float64(-1)))
q:
	if uint32(h) <= 1129316351 {
		goto r
	}
	F = float64(0)
s:
	G = base.F64_convert_i32_s(int32(uint32(h)>>20) - 1023)
	e = base.F64_add(base.F64_reinterpret_i64(O&4294967295|base.I64_extend_i32_u(h&1048575+1072079006)<<32), float64(-1))
	H = G
	I = base.F64_add(base.F64_mul(G, float64(1.9082149292705877e-10)), F)
	goto f
l:
	if 13830554455654793216 <= uint64(g) {
		goto t
	}
	if uint32(base.I32_wrap_i64(int64(uint64(g)>>31))) < 2034237440 {
		goto u
	}
	if 13822319959671308288 <= uint64(g) {
		goto d
	}
	e = b
	H = C
	I = C
	goto f
t:
	if base.F64_eq(b, float64(-1)) != 0 {
		K = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	j = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
u:
	j = b
	goto a
p:
	E = base.F64_add(base.F64_sub(b, i), D)
	goto q
r:
	F = base.F64_div(E, i)
	goto s
n:
	L = base.F64_neg(q)
	goto o
}
func Fn1464(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn685(m, g, d+12, o)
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
	Fn661(m, r, p, s, s, q)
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
	c = Fn4873(m, e&56+24)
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
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&j)+uint32(_consts[56]))))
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
	Fn660(m, l, l)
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
func Fn1465(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn685(m, g, d+12, n)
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
	Fn661(m, q, o, r, r, p)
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
	c = Fn4873(m, e&120+24)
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
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&7)+uint32(_consts[56]))))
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
	Fn660(m, k, k)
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
func Fn1466(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn685(m, g, d+12, n)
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
	Fn661(m, q, o, r, r, p)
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
	c = Fn4873(m, e&8+24)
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
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[56]))))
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
	Fn660(m, k, k)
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
func Fn1492(m *base.Module, l0 int32, l1 int32) {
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
	p = 9216784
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
		Fn1494(m, l1, F)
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
			Fn1494(m, l1, p+e)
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
		Fn1494(m, l1, K)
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
			Fn1494(m, l1, t+f)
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
func Fn1514(m *base.Module, l0 int32, l1 int32) {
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
	Fn3107(m, x, o, y, c, d, d, d, d)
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
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn4371(m, D, 8471057, 0)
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
	Fn4547(m, c)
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
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, d, x, g, y, z, A, n, B, e, o, C, D, f, h int32
	var p, E, i, j, q, F, k, G, r, s, t, H, l, u, I, J int32
	var K, v, L int32
	w = m.G0
	c = w - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 6 {
		f = l1
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	if g&65280 != 0 {
		goto f
	}
	n = g
g:
	if n&255 == 6 {
		goto h
	}
	e = c + 16
	m.StepsLeft = b - 1
	o = Fn691(m, e, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		f = e
		h = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	v = e
i:
	m.StepsLeft = b - 1
	Fn4547(m, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p != 7 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn1542(m, h, J, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	if f != c+16 {
		goto j
	}
	v = f
	goto i
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	n = A
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = c + 16
	h = B
	goto b
a:
	m.StepsLeft = b
	return
k:
	if p != 1 {
		goto l
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	if j == i {
		l = i
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F == 1 {
		t = q
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn3091(m, j)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch G - 1 {
	case 0:
		t = k
		goto e
	case 1:
		goto m
	default:
		l = i
	}
d:
	u = l
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	Fn4373(m, 8457256, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	Fn666(m, 2, 7, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
e:
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	l = H + 16
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if r != 0 {
		goto o
	}
	s = 8455274
p:
	u = s
	goto n
o:
	s = r + 16
	goto p
}
func Fn1554(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, z, c, A, B, j, k, C, d, D, l, e, E, F int32
	var n, o, G, f, H, p, q, r, I, J, s, t, u, v, w, x int32
	var y, K int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn678(m, c, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k == 0 {
		t = c
		u = j
		goto b
	}
	d = k
f:
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h == 1 {
		goto g
	}
	e = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E == 6 {
		goto h
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn678(m, e, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 0 {
		t = e
		u = n
		goto b
	}
	f = o
i:
	H = *(*int32)(unsafe.Add(b, uint32(f)+12))
	p = f + 16
	q = H
j:
	m.StepsLeft = a - 1
	r = Fn1553(m, d+16, D, p, q)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	J = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if J&64 != 0 {
		goto k
	}
	s = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn661(m, v, x, 0, y, w)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	i = 1
	m.StepsLeft = a - 1
	Fn660(m, i, 2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		v = i
		w = g
		x = g
		y = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	v = 9
	w = t
	x = u
	y = 4
	goto c
e:
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	d = B
	goto f
g:
	l = 0
	p = l
	q = l
	goto j
h:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	f = F
	goto i
k:
	s = 6
	goto l
}
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn691(m, e, 1)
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
	Fn666(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = e
f:
	m.StepsLeft = b - 1
	Fn4547(m, n)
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
	x = Fn686(m, l2, c+12, 2)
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
	Fn1579(m, l0, h, l, 1, 0)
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
	Fn666(m, 2, 0, l2)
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
func Fn1595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, g, n, o, p, h, q, i, r, s, e, f, t int32
	var u, v, w, x, y, j, z int32
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 6 {
		e = l1
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	if g&65280 != 0 {
		goto d
	}
	h = g
e:
	if h&255 == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn691(m, c, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i != 0 {
		e = c
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = c
g:
	m.StepsLeft = b - 1
	Fn4547(m, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t != 7 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn1592(m, l0, f, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	if e != c {
		goto h
	}
	j = e
	goto g
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	h = p
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = c
	f = q
	goto b
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn666(m, 2, 6, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto c
}
func Fn1597(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn678(m, g, k)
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
	Fn661(m, p, n, 0, q, o)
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
	c = Fn4873(m, r&-8+24)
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
	Fn660(m, i, i)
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
func Fn1629(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn678(m, e, n)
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
	r = Fn678(m, c, q)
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
	G = Fn1519(m, p+u, s+u, f, v, l1)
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
	Fn661(m, h, g, 0, j, i)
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
	Fn660(m, 2, -1)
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
	Fn6507(m, 8572085)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1671(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, c, u, h, v, d, w, x, i, y, z, e, A, j, k int32
	var B, C, D, f, l, E, F, G, H, n, o, p, q, r, s, I int32
	g = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	i = 1
	m.StepsLeft = b - 1
	y = Fn685(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		n = d
		o = i
		goto c
	}
g:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	k = 2
	m.StepsLeft = b - 1
	B = Fn685(m, e, c+8, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		n = e
		o = k
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = D
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f < l {
		goto j
	}
	m.StepsLeft = b - 1
	F = Fn1477(m, l, f, c+4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	s = 0
	m.StepsLeft = b - 1
	Fn661(m, r, q, s, s, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	h = 2
	m.StepsLeft = b - 1
	Fn660(m, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = g
		q = g
		r = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	p = n
	q = o
	r = 9
	goto d
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	f = j
	goto i
j:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8567279, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1681(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, r, s, j, t, u, v, w, c, d, f, g, k, x, l int32
	var n, y, o, z, h, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&64 == 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = u
	d = w
	f = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		p = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if g == 0 {
		h = d
		goto b
	}
	if g == 10 {
		goto g
	}
	l = c
	n = g
h:
	if n != 7 {
		h = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	o = Fn1681(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if o < 0 {
		goto i
	}
	h = o + d
b:
	c = c + (t<<1&8 ^ 24)
	d = h
	f = f - 1
	goto f
d:
	if e&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e | 32
		goto e
	}
	i = 0
	m.StepsLeft = b - 1
	Fn6150(m, i, 2, 8503374, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if s != 0 {
		goto j
	}
	j = 0
k:
	m.StepsLeft = b
	return j
c:
	m.StepsLeft = b
	return 0
j:
	j = -1
	goto k
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q&64 == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return p
i:
	p = -1
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = x
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q & -97
	goto m
}
func Fn1741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn4601(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l2
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l2
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l1
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l1
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn4601(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l1
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l1
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l2
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l2
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn1761(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn4433(m, e)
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
	Fn661(m, h, i, 0, f, g)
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
	Fn1762(m, d+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	Fn1760(m, d, c)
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
	Fn660(m, l, l)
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
func Fn1773(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, n, d, f, f, f)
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
	Fn666(m, o, 6, p)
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
	Fn660(m, l, -1)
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
	A = Fn4433(m, e)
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
	Fn4473(m, c, C, 1)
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
func Fn1774(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, n, d, f, f, f)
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
	Fn666(m, o, 6, p)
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
	Fn660(m, l, -1)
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
	A = Fn4433(m, e)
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
	D = Fn1770(m, c, C)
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
func Fn1778(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, o, p, 0, l, n)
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
	Fn660(m, i, i)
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
func Fn1780(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, f, p, g, h, q, i, j, k, l, r, c, d, s, t int32
	var u, v, n, w, x, y int32
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != e {
		goto d
	}
	h = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 7 {
		goto e
	}
	i = 1
	j = 9
	k = h
	l = 6
f:
	m.StepsLeft = b - 1
	Fn661(m, j, i, 0, l, k)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s&4 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != d {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != d {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if n&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	m.StepsLeft = b
	return
d:
	f = 1
	m.StepsLeft = b - 1
	Fn660(m, f, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	x = Fn4472(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto c
}
func Fn1837(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn696(m, n, b+80, b+60, b+56)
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
	Fn661(m, g, h, i, j, f)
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
	Fn697(m, r)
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
	D = Fn1838(m, y, s, r, t, l1, t)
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
	Fn660(m, k, k)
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
func Fn1839(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn696(m, n, b+80, b+60, b+56)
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
	Fn661(m, g, h, i, j, f)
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
	Fn697(m, r)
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
	D = Fn1838(m, y, s, r, l1, t, t)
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
	Fn660(m, k, k)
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
func Fn1840(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, c, w, l, x, n, y, z, o, A, B, p, e, q, r int32
	var f, g, h, i, j, C, s, D, t, k, E, F, u int32
	d = 0
	v = m.G0
	c = v - 128
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	if w != 2 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	o = l0 - -64
	m.StepsLeft = a - 1
	A = Fn696(m, o, c+80, c+60, c+56)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	p = 2
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if e != 0 {
		goto f
	}
	q = 9
g:
	if e != 0 {
		goto h
	}
	r = 12
i:
	f = o
	g = q
	h = p
	i = e
	j = r
b:
	m.StepsLeft = a - 1
	Fn661(m, g, h, i, j, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	m.G0 = c + 128
	m.StepsLeft = a
	return
e:
	s = c + 60
	m.StepsLeft = a - 1
	Fn697(m, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = c + 8
	base.MemoryCopy(m, t, c+80, int32(48))
	k = 0
	m.StepsLeft = a - 1
	E = Fn1838(m, z, t, s, k, k, k)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 1 {
		goto k
	}
	u = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	goto j
c:
	l = 2
	m.StepsLeft = a - 1
	Fn660(m, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = 0
		f = n
		g = 1
		h = d
		i = d
		j = n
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
	q = p
	goto g
h:
	r = 0
	goto i
k:
	u = 3
	goto l
}
func Fn1841(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, c, w, k, x, l, y, z, n, A, B, o, e, p, q int32
	var f, g, h, i, j, C, r, D, s, t, E, F, u int32
	d = 0
	v = m.G0
	c = v - 128
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	if w != 2 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	n = l0 - -64
	m.StepsLeft = a - 1
	A = Fn696(m, n, c+80, c+60, c+56)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	o = 2
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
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
	Fn661(m, g, h, i, j, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	m.G0 = c + 128
	m.StepsLeft = a
	return
e:
	r = c + 60
	m.StepsLeft = a - 1
	Fn697(m, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = c + 8
	base.MemoryCopy(m, s, c+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	E = Fn1838(m, z, s, r, t, t, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto k
	}
	u = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	goto j
c:
	k = 2
	m.StepsLeft = a - 1
	Fn660(m, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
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
k:
	u = 2
	goto l
}
func Fn1860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, n, h, g, o, e, p, b, i, c, j, k, l, q, u, v int32
	var r, w, s, t int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if f == 45 {
		goto d
	}
	n = 2147483647
	if f != 43 {
		h = l0
		g = n
		goto a
	}
	h = l0 + 1
	g = n
a:
	o = h - 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = o + 1
	p = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if p == 48 {
		o = e
		goto e
	}
	i = 0
	j = 0
	l = p
	b = i
	c = j
	k = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((k-48)&255) <= 9 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
i:
	if 10 < b {
		goto b
	}
	if b == 10 {
		goto j
	}
	if uint32(c) <= uint32(g) {
		goto c
	}
b:
	r = 0
	m.StepsLeft = a - 1
	Fn6150(m, r, 2, 8491062, r)
	d = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	if f == 45 {
		goto l
	}
	s = 2147483647
m:
	m.StepsLeft = a
	return s
d:
	h = l0 + 1
	g = -2147483648
	goto a
g:
	q = 1
	u = int32(*(*uint8)(unsafe.Add(d, uint32(b+e+q))))
	i = b + q
	j = c*10 + k - 48
	l = u
	b = i
	c = j
	k = l
	goto f
h:
	*(*int32)(unsafe.Add(d, uint32(l1))) = b + e
	goto i
c:
	if f == 45 {
		goto n
	}
	t = c
o:
	m.StepsLeft = a
	return t
j:
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if base.B2i32(uint32(g) < uint32(c))|base.B2i32(50 < uint32(v)) != 0 {
		goto b
	}
	goto c
k:
	m.StepsLeft = a
	return 0
l:
	s = -2147483648
	goto m
n:
	t = 0 - c
	goto o
}
func Fn1946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4475(m, n, l1)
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
	s = Fn4880(m, 1, 20)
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
	v = Fn4448(m, g, l1, d)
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
	Fn4827(m, c)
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
	e = Fn6404(m, h)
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
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return -1
}
func Fn1982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, c, d, q, r, s, t, u, f, g, v, h int32
	var w, x, y, i, z, A, B, j, k, C, D, E int32
	_, _ = o, A
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if l == 1 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	o = Fn498(m, n, 8440681, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
f:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 0 <= d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	g = -1
i:
	if g == 0 {
		goto b
	}
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = v
k:
	if h == 5 {
		goto l
	}
m:
	if c == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = y
o:
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	A = Fn498(m, z, 8460804, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(k == j)|base.B2i32(l1&65 != 1) != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(E)
c:
	m.StepsLeft = b
	return 0
p:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto q
	}
	f = 0
r:
	g = f
	goto i
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if q&1 != 0 {
		goto p
	}
	goto h
q:
	f = -1
	goto r
j:
	h = 3
	goto k
l:
	m.StepsLeft = b - 1
	w = Fn1955(m, c, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	goto m
n:
	i = 3
	goto o
}
func Fn2046(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, f, r, N, s, O, n, P, t, u, Q, R, v, w, x, y int32
	var S, T, g, z, U, V, W, c, X, j, Y, k, Z, A, l, aa int32
	var o, d, B, C, D, E, p, F, G, H, q, I, J, ab, h, e int32
	var i, ac, K, ad int32
	L = m.G0
	f = L - 16
	m.G0 = f
	r = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != r {
		goto f
	}
	n = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 4 {
		goto g
	}
	u = 1
	m.StepsLeft = b - 1
	Q = Fn685(m, n, f+12, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto h
	}
	v = u
	w = n
	x = 9
i:
	y = 0
	m.StepsLeft = b - 1
	Fn661(m, x, v, y, y, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
j:
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	if int32(base.Ui32(int32(2091007))>>(uint(g)%32))&1&base.B2i32(uint32(g) <= 20) == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[61])))
	c = W
e:
	if c&3 == 0 {
		d = c
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X == 0 {
		goto l
	}
	j = c + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Y == 0 {
		h = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Z == 0 {
		h = k
		goto b
	}
	A = 3
	l = c + A
	if l&A == 0 {
		d = l
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa == 0 {
		h = l
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		h = o
		goto b
	}
	d = o
a:
	B = d - 5
	C = d - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	p = C + D
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = p
		goto m
	}
	H = E
	q = p
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ab != 0 {
		H = J
		q = q + I
		goto n
	}
	h = J
b:
	e = h - c
o:
	m.StepsLeft = b - 1
	i = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	K = i + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e+K))) = uint8(ad)
	goto j
h:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = T
	goto d
f:
	s = 1
	m.StepsLeft = b - 1
	Fn660(m, s, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		v = 0
		w = 0
		x = r
		goto i
	}
c:
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	g = t
	goto d
k:
	m.StepsLeft = b - 1
	z = Fn4475(m, 11289800, g)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(z)))
		V = *(*int32)(unsafe.Add(a, uint32(U)))
		c = V
		goto e
	}
	c = 8461216
	goto e
l:
	e = 0
	goto o
p:
	base.MemoryCopy(m, K, c, e)
	goto q
}
func Fn2075(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, w, i, c, j, k, x, d, y, z, A, B, C, l int32
	var n, o, p, q, r, s, t, D, e, u, E, v, F, G, H int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	c = 0
	if f == c {
		e = c
		goto c
	}
	j = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k != 9 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, _consts[62]))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if x != y {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = B
c:
	m.StepsLeft = a - 1
	u = Fn2076(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+88))
	m.StepsLeft = a - 1
	Fn79(m, v)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[63]))
	if v != G {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2073(m, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn661(m, q, r, 0, t, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	g = 1
	h = 0
	m.StepsLeft = a - 1
	Fn660(m, h, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		i = 0
		q = g
		r = h
		s = i
		t = i
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = 1
	n = *(*int32)(unsafe.Add(b, _consts[13]))
	if n != 0 {
		goto j
	}
	o = 9
k:
	if n != 0 {
		goto l
	}
	p = 15
m:
	q = o
	r = l
	s = j
	t = p
	goto d
g:
	if k != 1 {
		goto e
	}
	e = c
	goto c
n:
	m.StepsLeft = a - 1
	Fn667(m, 1, 8493847, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
h:
	z = *(*int32)(unsafe.Add(b, _consts[64]))
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if z != A {
		goto n
	}
	goto i
j:
	o = l
	goto k
l:
	p = 0
	goto m
}
func Fn2111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, h, c, n, f, o, p, q, r, s, t, i, u, e, v int32
	var w, x, y, j, z, A, k, B, g int32
	var C int64
	l = m.G0
	d = l - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(f)
	C = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	q = Fn3109(m, p, c, d+16, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	e = -1
	if q == e {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if j != 7 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn2112(m, z, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
f:
	m.StepsLeft = b - 1
	Fn4547(m, d+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = k
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 16
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 39, 8577988, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = e
	goto c
e:
	if j != 0 {
		k = e
		goto f
	}
	g = e
	goto c
}
func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, h, i, c, o, t, u, v, N, w, x, O, y, P, Q, R int32
	var S, d, T, j, U, k, V, z, l, W, p, e, A, B, C, D int32
	var q, E, F, G, r, H, I, X, f, s, n, J, K, Y, g int32
	L = m.G0
	h = L - 16
	m.G0 = h
	i = -1
	if l2 != 4097 {
		g = i
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		g = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if t != 0 {
		goto e
	}
	u = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	if uint32(o) < uint32(v) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if K == 0 {
		g = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, K)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	g = i
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
e:
	u = 76
	goto f
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t != 0 {
		goto h
	}
	y = o
i:
	P = *(*int32)(unsafe.Add(a, uint32(N+y<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn2135(m, c, P, Q&1, h+12)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S + 1
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d&3 == 0 {
		e = d
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if T == 0 {
		goto j
	}
	j = d + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U == 0 {
		f = j
		goto c
	}
	k = d + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V == 0 {
		f = k
		goto c
	}
	z = 3
	l = d + z
	if l&z == 0 {
		e = l
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W == 0 {
		f = l
		goto c
	}
	p = d + 4
	if p&3 != 0 {
		f = p
		goto c
	}
	e = p
b:
	A = e - 5
	B = e - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 4
	D = A + C
	q = B + C
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = q
		goto k
	}
	G = D
	r = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = G + H
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 0 {
		G = I
		r = r + H
		goto l
	}
	f = I
c:
	s = f - d
m:
	if 4095 <= uint32(s) {
		goto n
	}
	n = s
o:
	if n != 0 {
		goto p
	}
q:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[67]))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(n+l1))) = uint8(J)
	g = 4097
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if w != 0 {
		goto r
	}
	x = c + 48
s:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	y = O
	goto i
r:
	x = w + o<<2
	goto s
d:
	m.StepsLeft = b
	return 0
j:
	s = 0
	goto m
n:
	n = 4095
	goto o
p:
	base.MemoryCopy(m, l1, d, n)
	goto q
}
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	c := m.M
	var i, f, d, g, r, s, j, h, k, C, l, t, u, D, E, v int32
	var F, n, w, G, o, x, y, H, z, I, A, a, B, b, p, q int32
	i = l1 - l0
	f = 0
	d = l2
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = f + 2
	if uint32(i) <= uint32(g) {
		goto e
	}
	t = l0 + f
	u = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	if u != 37 {
		goto f
	}
	D = int32(*(*int8)(unsafe.Add(c, uint32(l0+g))))
	E = int32(*(*int8)(unsafe.Add(c, uint32(t+1))))
	v = (E - 48) & 255
	if uint32(v) <= 54 {
		goto g
	}
	n = 0
h:
	w = (D - 48) & 255
	if uint32(w) <= 54 {
		goto i
	}
	o = 0
j:
	x = n<<4 + o
	y = x - 45
	if uint32(y) <= 81 {
		goto k
	}
	z = 0
l:
	if z != 0 {
		goto m
	}
	I = 37
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(I)
	switch n {
	case 0:
		A = 48
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	default:
	}
	A = 70
n:
	a = A
a:
	*(*uint8)(unsafe.Add(c, uint32(d)+1)) = uint8(a)
	switch o {
	case 0:
		B = 48
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	default:
	}
	B = 70
C:
	b = B
b:
	*(*uint8)(unsafe.Add(c, uint32(d)+2)) = uint8(b)
	p = g
	q = d + 3
c:
	f = p + 1
	d = q
	goto d
R:
	*(*int32)(unsafe.Add(c, uint32(l3))) = h
	m.StepsLeft = e
	return
e:
	r = i - f
	if uint32(r) <= uint32(i) {
		goto S
	}
	s = 0
T:
	j = l0 + f
	h = d
	k = s
U:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if k == 0 {
		goto R
	}
	C = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(C)
	l = 1
	j = j + l
	h = h + l
	k = k - l
	goto U
S:
	s = r
	goto T
f:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(u)
	p = f
	q = d + 1
	goto c
g:
	F = int32(*(*uint8)(unsafe.Add(c, uint32(v)+uint32(_consts[68]))))
	n = F
	goto h
i:
	G = int32(*(*uint8)(unsafe.Add(c, uint32(w)+uint32(_consts[68]))))
	o = G
	goto j
k:
	H = *(*int32)(unsafe.Add(c, uint32(y<<2)+uint32(_consts[69])))
	z = H
	goto l
m:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(x)
	p = g
	q = d + 1
	goto c
B:
	a = 69
	goto a
A:
	a = 68
	goto a
z:
	a = 67
	goto a
y:
	a = 66
	goto a
x:
	a = 65
	goto a
w:
	a = 57
	goto a
v:
	a = 56
	goto a
u:
	a = 55
	goto a
t:
	a = 54
	goto a
s:
	a = 53
	goto a
r:
	a = 52
	goto a
q:
	a = 51
	goto a
p:
	a = 50
	goto a
o:
	a = 49
	goto a
Q:
	b = 69
	goto b
P:
	b = 68
	goto b
O:
	b = 67
	goto b
N:
	b = 66
	goto b
M:
	b = 65
	goto b
L:
	b = 57
	goto b
K:
	b = 56
	goto b
J:
	b = 55
	goto b
I:
	b = 54
	goto b
H:
	b = 53
	goto b
G:
	b = 52
	goto b
F:
	b = 51
	goto b
E:
	b = 50
	goto b
D:
	b = 49
	goto b
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[70]))
	if o == e {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	if p == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[72]))
	if q == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[73]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[74]))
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
	h = Fn2194(m, b+12, b+96, g+b+100)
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
	Fn2195(m, b+12)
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
func Fn2212(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, h, f, p, q, r, s, t, g, u, j, d, v, w, c int32
	var x, y, z, k, A, l, n, B, C, D, E, e int32
	i = 0
	o = m.G0
	h = o - 96
	m.G0 = h
	if base.B2i32(l0 == i)|base.B2i32(l1 == i) != 0 {
		e = 2
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[70]))
	if p == f {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[71]))
	if q == 0 {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	if r == 0 {
		g = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[73]))
	if s == 0 {
		g = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	g = base.B2i32(t != 0)
b:
	if g != 1 {
		goto f
	}
	if uint32(l1) <= uint32(l0) {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u|32 == 118 {
		goto d
	}
	e = 1
a:
	m.G0 = h + 96
	m.StepsLeft = b
	return e
f:
	e = 10
	goto a
d:
	j = 3
	d = l1 - l0
	if 4294967290 < uint32(d) {
		e = j
		goto a
	}
	v = 9230784
	w = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32, int32) int32)(m, v, d+5)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if c == 0 {
		e = j
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(y)
	z = int32(*(*uint16)(unsafe.Add(a, _consts[76])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
	k = c + 3
	if d != 0 {
		goto g
	}
h:
	A = 93
	*(*uint16)(unsafe.Add(a, uint32(k+d))) = uint16(A)
	l = h + 12
	m.StepsLeft = b - 1
	n = Fn2194(m, l, c, c+d+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
e:
	D = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, 9230784, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		e = n
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, k, l0, d)
	goto h
i:
	m.StepsLeft = b - 1
	Fn2195(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn2278(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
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
	x = int32(*(*uint8)(unsafe.Add(c, uint32(base.I32_wrap_i64(k-t*s))+uint32(_consts[77]))))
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
func Fn2335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, u, e, f, v, d, g, h, q, r, s int32
	var t, w, i, j, x, y, c int32
	b = l3
	if uint32(b) <= 127 {
		goto d
	}
	n = 255
	if b == 58853 {
		c = n
		goto a
	}
	if b == 8364 {
		goto e
	}
	if 65510 < uint32(b) {
		d = 65535
		goto b
	}
	if uint32(b) <= 40891 {
		goto f
	}
	if uint32(b) < 57344 {
		d = 65535
		goto b
	}
	if b == 65510 {
		d = 65535
		goto b
	}
	e = 11123280
	f = -114688
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e+b<<1)))))
	d = v
b:
	g = d & 65535
	if g == 65535 {
		c = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(h+2) {
		c = 254
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + q
	r = 65535
	s = 190
	t = base.I32_div_u_s(g&r, s)
	w = t - 127
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(w)
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + q
	j = g - t*s
	if uint32(j&r) <= 62 {
		goto g
	}
	y = j + 65
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
h:
	c = 2
a:
	return base.I32_extend8_s(c)
d:
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + k
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b)
	c = k
	goto a
e:
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + o
	u = 128
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(u)
	c = o
	goto a
f:
	if uint32(b-164) < 942 {
		goto i
	}
	if uint32(b) <= 7742 {
		d = 65535
		goto b
	}
	e = 11056976
	f = -15486
	goto c
i:
	e = 11055088
	f = -328
	goto c
g:
	x = j | 64
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	goto h
}
func Fn2359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, e, l, f, n, o, p, q, v, r, s, t, c int32
	var d, u, g int32
	if uint32(l3) <= 128 {
		t = l3
		goto b
	}
	if uint32(l3-65377) <= 62 {
		goto d
	}
	h = 1
	if l3 == 165 {
		goto e
	}
	if l3 != 8722 {
		goto f
	}
	i = 65293
g:
	m.StepsLeft = b - 1
	j = Fn2293(m, i)
	a = m.M
	b = m.StepsLeft
	if 8835 < uint32(j) {
		goto h
	}
	k = j
i:
	e = k & 65535
	if e == 65535 {
		goto j
	}
	l = 2
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	n = e & 65535
	if uint32(n) < 5828 {
		goto l
	}
	o = 193
m:
	p = 188
	q = base.I32_div_u_s(n, p)
	v = o + q
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	r = e - q*p
	if uint32(r&65535) < 63 {
		goto n
	}
	s = 65
o:
	c = l
	d = s + r
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(d)
	g = c
c:
	m.StepsLeft = b
	return base.I32_extend8_s(g)
b:
	c = 1
	d = t
	goto a
d:
	t = l3 - -64
	goto b
e:
	c = h
	d = 92
	goto a
f:
	if l3 != 8254 {
		i = l3
		goto g
	}
	c = h
	d = 126
	goto a
h:
	k = -1
	goto i
j:
	g = 255
	goto c
k:
	g = 254
	goto c
l:
	o = 129
	goto m
n:
	s = 64
	goto o
}
func Fn2425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, j, c, d, e, f, k, l, n, g, h, p, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = base.I32_extend8_s(d)
	if 0 <= e {
		goto e
	}
	if uint32((e+1)&255) < 130 {
		b = 2097151
		goto a
	}
	if l2 != c {
		f = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	b = 3145727
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = l - 65
	if 189 < uint32(n) {
		goto c
	}
	g = k&255*190 + n - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if 23749 < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h != 2097151 {
		b = h
		goto a
	}
c:
	if base.I32_extend8_s(l) < 0 {
		b = 2097151
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p - 1
	return 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = o
	k = i
	goto b
e:
	return d
}
func Fn2483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn2470(m, h)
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[79]))))
	j = v
	goto g
}
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	j = Fn2507(m, l2, l3, e+1)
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
						y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
						*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(z)
						A = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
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
func Fn2550(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, A, j, e, c, B, p, q, k, l, r, s, C, D, t int32
	var f, u, g, v, E, F, w, x, h, G, n, H, I, J, d, o int32
	var K, L, y, N, O, P, Q, R int32
	_ = O
	z = m.G0
	i = z - 16
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	if j == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = *(*int32)(unsafe.Add(a, _consts[81]))
	if e != c {
		goto d
	}
	w = j
	x = c
e:
	m.StepsLeft = b - 1
	h = Fn778(m, x, w, 8418480, 6, 1, i)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	d = I
	o = J
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4547(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if B&1 != 0 {
		goto h
	}
	t = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto c
	}
	if f != 0 {
		t = f
		goto i
	}
	g = u
c:
	v = g
j:
	if v == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[81]))
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	w = F
	x = E
	goto e
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto k
	}
	q = p + 1
	k = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = q - 1
	r = 0
	s = base.B2i32(l != r)
	if l == r {
		g = s
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	D = *(*int32)(unsafe.Add(a, uint32(C+k)))
	if D != c {
		q = l
		k = k + 4
		goto l
	}
	g = s
	goto c
k:
	v = 0
	goto j
b:
	m.StepsLeft = b
	return
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if K != 0 {
		goto m
	}
n:
	d = d + (H<<1&8 ^ 24)
	o = o - 1
	goto f
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if L != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	O = Fn4451(m, l0, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto n
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
	goto p
}
func Fn2557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn2496(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	q = Fn2503(m, e, l2, l0, l1, e, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[82]))
	s = *(*int32)(unsafe.Add(b, _consts[83]))
	if s == 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4901(m)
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
	d = Fn2534(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[83]))
	if u == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4547(m, c+16)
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
	Fn4547(m, c+16)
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
	j = 8593637
l:
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if d != 0 {
		goto m
	}
	k = 8593637
n:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	if d != 0 {
		goto o
	}
	l = 8593637
p:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	v = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	n = Fn519(m, v, 0, 8428845, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(n)+16))
	m.StepsLeft = a - 1
	Fn769(m, x, n, 8418480, 6, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
k:
	j = 8573268
	goto l
m:
	k = d
	goto n
o:
	l = 8573162
	goto p
j:
	m.StepsLeft = a - 1
	Fn4547(m, l3)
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
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, u, h, v, c, i, j, k, w, l, n, o, p, x, q int32
	var r, y, z, d, A, B, s, C, D, e, E, t, F int32
	f = 0
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != g {
		goto f
	}
	c = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 6 {
		goto g
	}
	j = 1
	if i == j {
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn678(m, c, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto d
	}
	l = 9
	n = c
	o = j
	p = 5
h:
	m.StepsLeft = b - 1
	Fn661(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if t&65280 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	goto b
d:
	m.StepsLeft = b - 1
	A = m.T0[l4].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	Fn774(m, C, s, l2, l3, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	Fn770(m, y, r, l2, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		d = q
		goto d
	}
	goto c
f:
	h = 1
	m.StepsLeft = b - 1
	Fn660(m, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = g
		n = f
		o = f
		p = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
}
func Fn2673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var ax, n, ay, o, az, N, p, aA, w, e, O, P, Q, R, x, S int32
	var T, U, y, V, W, aB, h, q, d, aC, X, Y, z, r, A, B int32
	var Z, aa, C, ab, ac, ad, ae, af, ag, aD, ah, D, E, ai, i, F int32
	var aj, aE, c, G, j, ak, aF, f, aG, s, aH, t, aI, al, u, aJ int32
	var H, g, am, an, ao, ap, I, aq, ar, as, J, at, au, aK, k, av int32
	var v, K, aL, l, L, aw, aM int32
	if l2&3 == 0 {
		e = l2
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if ax == 0 {
		goto j
	}
	n = l2 + 1
	if n&3 == 0 {
		e = n
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ay == 0 {
		h = n
		goto b
	}
	o = l2 + 2
	if o&3 == 0 {
		e = o
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if az == 0 {
		h = o
		goto b
	}
	N = 3
	p = l2 + N
	if p&N == 0 {
		e = p
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aA == 0 {
		h = p
		goto b
	}
	w = l2 + 4
	if w&3 != 0 {
		h = w
		goto b
	}
	e = w
a:
	O = e - 5
	P = e - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 4
	R = O + Q
	x = P + Q
	S = *(*int32)(unsafe.Add(b, uint32(x)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = x
		goto k
	}
	U = R
	y = x
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 1
	W = U + V
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aB != 0 {
		U = W
		y = y + V
		goto l
	}
	h = W
b:
	q = h - l2
m:
	d = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aC != 0 {
		goto n
	}
	m.StepsLeft = a
	return
j:
	q = 0
	goto m
f:
	l = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	switch L - 10 {
	case 0, 3:
		goto g
	case 1, 2:
		goto p
	default:
	}
	if L == 0 {
		goto g
	}
p:
	l = l + 1
	goto o
n:
	if q == 0 {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if X == 0 {
		goto r
	}
	Y = 1
	z = d + Y
	r = l2
	A = q - Y
	B = X
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = 0
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(A == Z)|(base.B2i32(B != aa)|base.B2i32(aa == Z)) != 0 {
		ad = r
		ae = B
		goto t
	}
	C = 1
	ab = r + C
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ac != 0 {
		z = z + C
		r = ab
		A = A - C
		B = ac
		goto s
	}
	ad = ab
	ae = 0
t:
	af = ad
	ag = ae
u:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	ah = ag - aD
v:
	if ah != 0 {
		goto f
	}
	D = d + q
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if base.B2i32(E == 9)|base.B2i32(E == 32) != 0 {
		goto x
	}
	if E != 58 {
		goto f
	}
	ai = d
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = ai
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	switch F - 10 {
	case 0, 3:
		goto h
	case 1, 2:
		goto A
	default:
	}
	if F == 0 {
		goto h
	}
A:
	i = i + 1
	goto z
q:
	ah = 0
	goto v
r:
	af = l2
	ag = 0
	goto u
x:
	D = D + 1
	goto w
B:
	if G != 0 {
		f = d
		goto i
	}
	j = d
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) <= uint32(l1) {
		f = j
		goto i
	}
	ak = j - 1
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	switch aF - 10 {
	case 0, 3:
		j = ak
		goto C
	default:
		f = j
	}
i:
	if c&3 == 0 {
		g = c
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aG == 0 {
		goto D
	}
	s = c + 1
	if s&3 == 0 {
		g = s
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aH == 0 {
		k = s
		goto d
	}
	t = c + 2
	if t&3 == 0 {
		g = t
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aI == 0 {
		k = t
		goto d
	}
	al = 3
	u = c + al
	if u&al == 0 {
		g = u
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aJ == 0 {
		k = u
		goto d
	}
	H = c + 4
	if H&3 != 0 {
		k = H
		goto d
	}
	g = H
c:
	am = g - 5
	an = g - 4
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = 4
	ap = am + ao
	I = an + ao
	aq = *(*int32)(unsafe.Add(b, uint32(I)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = I
		goto E
	}
	as = ap
	J = I
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 1
	au = as + at
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aK != 0 {
		as = au
		J = J + at
		goto F
	}
	k = au
d:
	av = k - c
G:
	v = av + 1
	K = 0
	aL = base.B2i32(v == K)
	if aL == K {
		goto H
	}
I:
	if v == K {
		d = f
		goto e
	}
	base.MemoryCopy(m, f, c, v)
	d = f
	goto e
J:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(G == 9)|base.B2i32(G == 32) != 0 {
		ai = c
		goto y
	}
	goto B
K:
	aj = base.B2i32(F == 13)
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(i+aj))))
	c = i + (aj + base.B2i32(aE == 10))
	goto J
h:
	goto K
D:
	av = 0
	goto G
H:
	base.MemoryCopy(m, l0+(f-l1), l0+(c-l1), v)
	goto I
L:
	d = l + (aw + base.B2i32(aM == 10))
	goto e
M:
	aw = base.B2i32(L == 13)
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l+aw))))
	goto L
g:
	goto M
}
func Fn2746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = Fn4877(m, c, 1, d, 24)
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
	e = Fn4873(m, d&-8+24)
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
func Fn2747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, h, i, b, j, f, s, t, e, u, v, d, w, x, k, l int32
	var y, z, g, n, o, p, q int32
	r = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(j) {
		goto d
	}
	f = j << 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 1 {
		goto a
	}
	m.StepsLeft = c - 1
	e = Fn4877(m, b, 1, f, 24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v & -513
	g = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = g
	p = n + 1
	q = n
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*uint8)(unsafe.Add(a, uint32(o+q)+16)) = uint8(r)
	m.StepsLeft = c
	return
d:
	o = b
	p = i
	q = h
	goto e
a:
	m.StepsLeft = c - 1
	d = Fn4873(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = x + 1
	if k != 0 {
		goto f
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		g = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z - 1
	g = d
	goto c
b:
	m.StepsLeft = c
	return
f:
	l = 16
	base.MemoryCopy(m, d+l, b+l, k)
	goto g
}
func Fn2753(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn678(m, f, n)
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
	Fn661(m, k, j, 0, h, i)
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
	q = Fn2751(m, A, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn2745(m, g+16, z, q, C, -1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, q)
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
	G = Fn1284(m, d+16, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, d)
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
	Fn660(m, l, l)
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
func Fn2806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, s, c, f, k, t, u, e, l, n, v, g, w, h, x int32
	var y, z, d, i, A, o, B, p, C, q int32
	j = 0
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = s
	f = r
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		q = j
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if t&4 != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = u
	l = c + 24
h:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n == 0 {
		goto a
	}
	if n == 10 {
		goto i
	}
	g = c
j:
	if e == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if w != 7 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x&4 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)+20))
	z = *(*int32)(unsafe.Add(b, uint32(h)+16))
	d = z
	i = y * 24
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if A == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d+20)))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3067(m, l0, e+16, o+16, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
d:
	p = 24
	d = d + p
	i = i - p
	goto k
b:
	m.StepsLeft = a
	return q
l:
	m.StepsLeft = a - 1
	Fn4375(m, 8477526, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	q = -1
	goto b
g:
	e = k
	l = c + 16
	goto h
c:
	goto l
a:
	c = l
	f = f - 1
	k = e
	goto f
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	g = v + 8
	goto j
e:
	m.StepsLeft = a
	return 0
}
func Fn2812(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, h, i, j, u, k, l, n, o, v, d int32
	var w, x, y, z, e, A, B, C, D, p, E, q, F, G int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto d
	}
	i = l0 + 48
	j = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == j {
		goto e
	}
	k = 14
	l = j
	n = i
	o = 1
f:
	m.StepsLeft = a - 1
	Fn661(m, l, o, 0, k, n)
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
e:
	m.StepsLeft = a - 1
	d = Fn2804(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	if A != 1138 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn754(m, B, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn717(m, l1, 8452970, 12, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	p = d + 8
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	if E != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn717(m, l1, 8420908, 7, p)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	g = 1
	m.StepsLeft = a - 1
	Fn660(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		k = h
		l = f
		n = 0
		o = h
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn667(m, 1, 8398032, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	F = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(q))) = F + 1
	goto i
}
func Fn2815(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, j, k, 0, l, i)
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
	n = Fn3065(m)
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
	Fn660(m, 0, 2)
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
	A = Fn2806(m, n, e)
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
	C = Fn2809(m, n, d)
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
func Fn2821(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[13]))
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
	Fn661(m, d, g, 0, f, e)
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
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn3032(m, p, 1, h, 0)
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
	Fn2956(m, p)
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
	Fn660(m, j, j)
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
	s = Fn682(m, r, q)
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
	x = *(*int32)(unsafe.Add(b, _consts[62]))
	c = *(*int32)(unsafe.Add(b, uint32(k)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == y {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[64]))
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z == A {
		goto d
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8493847, 0)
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
func Fn2838(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b int32
	var e, g, f int64
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(d)
	e = 0
	*(*int64)(unsafe.Add(a, _consts[85])) = e
	base.MemoryFill(m, int32(11290700), d, int32(260))
	*(*int32)(unsafe.Add(a, _consts[86])) = d
	*(*int64)(unsafe.Add(a, _consts[87])) = e
	*(*int64)(unsafe.Add(a, _consts[88])) = e
	base.MemoryFill(m, int32(11290968), d, int32(48))
	*(*int32)(unsafe.Add(a, _consts[89])) = d
	*(*int64)(unsafe.Add(a, _consts[90])) = e
	*(*int64)(unsafe.Add(a, _consts[91])) = e
	g = -1
	*(*int64)(unsafe.Add(a, _consts[92])) = g
	*(*int32)(unsafe.Add(a, _consts[93])) = -1
	*(*int64)(unsafe.Add(a, _consts[94])) = g
	m.StepsLeft = c - 1
	Fn4405(m, 11290644, 1, 1140, d)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = b
	f = 0
	*(*int64)(unsafe.Add(a, _consts[96])) = f
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int64)(unsafe.Add(a, _consts[97])) = f
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	*(*int64)(unsafe.Add(a, _consts[99])) = f
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	*(*int32)(unsafe.Add(a, _consts[101])) = b
	*(*int64)(unsafe.Add(a, _consts[102])) = f
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	m.StepsLeft = c
	return b
}
func Fn2842(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, y, k, z, e, A, B, l, n, C, o, p, q, r, D int32
	var s, t, f, g, u, E, h, c, F, d, G, v, w, x, H, I int32
	var J, K, L int32
	_ = K
	i = 0
	j = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != j {
		goto f
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto g
	}
	l = 1
	m.StepsLeft = b - 1
	n = Fn678(m, e, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n != 0 {
		s = n
		goto c
	}
	o = e
	p = 9
	q = l
	r = 4
h:
	m.StepsLeft = b - 1
	Fn661(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	t = 11295648
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto k
	}
l:
	t = f + 32
	goto i
f:
	k = 1
	m.StepsLeft = b - 1
	Fn660(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		o = i
		p = j
		q = i
		r = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	s = B
	goto c
b:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	c = Fn406(m, s, h, 512)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if v&65280 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&15 != 8 {
		goto n
	}
	x = 0
o:
	if x == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4551(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 11 {
		goto b
	}
	m.StepsLeft = b - 1
	K = Fn3103(m, l1, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	goto m
j:
	h = 0
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u|base.B2i32(E != 1) != 0 {
		h = u
		goto e
	}
	goto l
n:
	x = w & 128
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	goto d
}
func Fn2845(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, cI, C, aG, cJ, aH, cK, D, cL, aI, aJ, cM, aK, cN, k, aL int32
	var aM, E, cO, F, cP, G, cQ, H, cR, aa, p, aN, aO, aP, aQ, ab int32
	var aR, aS, aT, ac, aU, aV, cS, s, aW, ad, ae, af, ag, cT, ah, aX int32
	var aY, l, d, e, cU, i, aZ, ai, a0, cV, a1, I, t, a2, cW, aj int32
	var a3, a4, a5, J, cX, a6, a7, ak, a8, cY, a9, K, u, ba, cZ, al int32
	var bb, bc, bd, L, c0, be, bf, am, bg, c1, bh, N, v, bi, c2, an int32
	var bj, bk, bl, O, c3, bm, bn, ao, bo, c4, bp, P, w, bq, c5, ap int32
	var br, bs, bt, c6, bu, c7, bv, h, j, n, aq, bw, bx, by, bz, ar int32
	var bA, bB, bC, as, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, Q, R, at, au, av, bS, bT, c8, q, r, x, aw, bU int32
	var ax, bV, bW, bX, bY, bZ, b0, f, c9, b1, da, b2, db, b3, dc, b4 int32
	var dd, b5, de, b6, df, b7, dg, dh, b8, b9, ca, g, cb, ay, cc, di int32
	var cd, S, y, ce, dj, az, cf, cg, ch, T, dk, ci, cj, aA, ck, dl int32
	var cl, U, z, cm, dm, aB, cn, co, cp, V, dn, cq, cr, aC, cs, do int32
	var ct, W, A, cu, dp, aD, cv, cw, cx, X, dq, cy, cz, aE, cA, dr int32
	var cB, Y, B, cC, ds, aF, cD, cE, cF, dt, b, o, cG, cH int32
	_, _, _, _, _, _, _, _ = cW, cZ, c2, c5, dj, dm, dp, ds
	Z = 0
	cI = m.G0
	C = cI - 16
	m.G0 = C
	aG = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cJ != aG {
		goto n
	}
	D = l0 + 48
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cL != 6 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK != 0 {
		k = aK
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, 12))
	ah = 0
	aX = cN
p:
	if aX != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
j:
	m.G0 = C + 16
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn661(m, ad, af, 0, ag, ae)
	a = m.M
	c = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto k
	}
	goto j
n:
	aH = 1
	m.StepsLeft = c - 1
	Fn660(m, aH, aH)
	a = m.M
	c = m.StepsLeft
	cK = m.ExcPending
	if cK == 0 {
		ad = aG
		ae = Z
		af = Z
		ag = Z
		goto f
	}
k:
	m.StepsLeft = c
	return
i:
	aL = 16
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = k + aL
	if E&3 == 0 {
		p = E
		goto c
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cO == 0 {
		goto s
	}
	F = k + 17
	if F&3 == 0 {
		p = F
		goto c
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cP == 0 {
		s = F
		goto d
	}
	G = k + 18
	if G&3 == 0 {
		p = G
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cQ == 0 {
		s = G
		goto d
	}
	H = k + 19
	if H&3 == 0 {
		p = H
		goto c
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cR == 0 {
		s = H
		goto d
	}
	aa = k + 20
	if aa&3 != 0 {
		s = aa
		goto d
	}
	p = aa
c:
	aN = p - 5
	aO = p - 4
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = 4
	aQ = aN + aP
	ab = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = ab
		goto t
	}
	aT = aQ
	ac = ab
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = 1
	aV = aT + aU
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cS != 0 {
		aT = aV
		ac = ac + aU
		goto u
	}
	s = aV
d:
	aW = s - E
v:
	if aM == aW {
		ah = k
		aX = aM
		goto p
	}
	ad = 9
	ae = D
	af = 1
	ag = aL
	goto f
o:
	aI = 1
	m.StepsLeft = c - 1
	aJ = Fn678(m, D, aI)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto k
	}
	if aJ != 0 {
		k = aJ
		goto i
	}
	ad = 9
	ae = D
	af = aI
	ag = 16
	goto f
s:
	aW = 0
	goto v
w:
	cG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	cH = 16711935
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(cG, int32(24))&cH | base.I32_rotr(cG&cH, int32(8))
	goto j
q:
	aY = 16
	l = ah + aY
	d = C + 12
	e = 0
	cU = m.G0
	i = cU - aY
	switch e {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 5
	o = -1
b:
	if o == 1 {
		goto w
	}
	goto r
a:
	o = b
	goto b
y:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bu == 58 {
		goto z
	}
	bv = l
A:
	h = 0
	j = bv
	n = -1
	aq = bu
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bw = 0
	if base.B2i32(aq&255 == 58)&base.B2i32(n < bw) == bw {
		goto C
	}
	as = 1
	bD = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(as)%32)))) = uint16(bD)
	bE = j + as
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bF == bD {
		goto D
	}
	if h != 7 {
		b8 = bE
		b9 = h
		ca = bF
		goto l
	}
E:
	o = 0
	goto b
x:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	ai = aZ - 48
	if 9 < uint32(ai) {
		b = e
		goto a
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32(a0-48) {
		goto F
	}
	if aZ == 48 {
		b = e
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	a1 = 48
	I = cV - a1
	t = 10
	a2 = ai*t + a0 - a1
	cW = base.B2i32(uint32(I) < uint32(t))
	if uint32(I) < uint32(t) {
		goto G
	}
	aj = a2
H:
	if 255 < uint32(aj) {
		b = e
		goto a
	}
	if uint32(I) < uint32(t) {
		goto I
	}
	a3 = 2
J:
	a4 = aj
	a5 = a3
K:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a4)
	J = l + a5
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cX != 46 {
		b = e
		goto a
	}
	a6 = J + 1
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	ak = a7 - 48
	if 9 < uint32(ak) {
		b = e
		goto a
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(J)+2)))
	if 9 < uint32(a8-48) {
		goto L
	}
	if a7 == 48 {
		b = e
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(J)+3)))
	a9 = 48
	K = cY - a9
	u = 10
	ba = ak*u + a8 - a9
	cZ = base.B2i32(uint32(K) < uint32(u))
	if uint32(K) < uint32(u) {
		goto M
	}
	al = ba
N:
	if 255 < uint32(al) {
		b = e
		goto a
	}
	if uint32(K) < uint32(u) {
		goto O
	}
	bb = 2
P:
	bc = al
	bd = bb
Q:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bc)
	L = bd + a6
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c0 != 46 {
		b = e
		goto a
	}
	be = L + 1
	bf = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	am = bf - 48
	if 9 < uint32(am) {
		b = e
		goto a
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(L)+2)))
	if 9 < uint32(bg-48) {
		goto R
	}
	if bf == 48 {
		b = e
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(L)+3)))
	bh = 48
	N = c1 - bh
	v = 10
	bi = am*v + bg - bh
	c2 = base.B2i32(uint32(N) < uint32(v))
	if uint32(N) < uint32(v) {
		goto S
	}
	an = bi
T:
	if 255 < uint32(an) {
		b = e
		goto a
	}
	if uint32(N) < uint32(v) {
		goto U
	}
	bj = 2
V:
	bk = an
	bl = bj
W:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bk)
	O = bl + be
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c3 != 46 {
		b = e
		goto a
	}
	bm = O + 1
	bn = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	ao = bn - 48
	if 9 < uint32(ao) {
		b = e
		goto a
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	if uint32(bo-48) <= 9 {
		goto X
	}
	bs = 1
	bt = ao
Y:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bt)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+bm))))
	o = base.B2i32(c6 == 0)
	goto b
F:
	a4 = ai
	a5 = 1
	goto K
G:
	aj = I + a2*t
	goto H
I:
	a3 = 3
	goto J
L:
	bc = ak
	bd = 1
	goto Q
M:
	al = K + ba*u
	goto N
O:
	bb = 3
	goto P
R:
	bk = am
	bl = 1
	goto W
S:
	an = N + bi*v
	goto T
U:
	bj = 3
	goto V
X:
	if bn == 48 {
		b = e
		goto a
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	bp = 48
	P = c4 - bp
	w = 10
	bq = ao*w + bo - bp
	c5 = base.B2i32(uint32(P) < uint32(w))
	if uint32(P) < uint32(w) {
		goto Z
	}
	ap = bq
aa:
	if 255 < uint32(ap) {
		b = e
		goto a
	}
	if uint32(P) < uint32(w) {
		goto ab
	}
	br = 2
ac:
	bs = br
	bt = ap
	goto Y
Z:
	ap = P + bq*w
	goto aa
ab:
	br = 3
	goto ac
z:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if c7 == 58 {
		bv = ah + 17
		goto A
	}
	o = 0
	goto b
ad:
	g = 0
	cb = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	ay = cb - 48
	if 9 < uint32(ay) {
		b = g
		goto a
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	if 9 < uint32(cc-48) {
		goto ae
	}
	if cb == 48 {
		b = g
		goto a
	}
	di = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	cd = 48
	S = di - cd
	y = 10
	ce = ay*y + cc - cd
	dj = base.B2i32(uint32(S) < uint32(y))
	if uint32(S) < uint32(y) {
		goto af
	}
	az = ce
ag:
	if 255 < uint32(az) {
		b = g
		goto a
	}
	if uint32(S) < uint32(y) {
		goto ah
	}
	cf = 2
ai:
	cg = az
	ch = cf
aj:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cg)
	T = r + ch
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dk != 46 {
		b = g
		goto a
	}
	ci = T + 1
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	aA = cj - 48
	if 9 < uint32(aA) {
		b = g
		goto a
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	if 9 < uint32(ck-48) {
		goto ak
	}
	if cj == 48 {
		b = g
		goto a
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(T)+3)))
	cl = 48
	U = dl - cl
	z = 10
	cm = aA*z + ck - cl
	dm = base.B2i32(uint32(U) < uint32(z))
	if uint32(U) < uint32(z) {
		goto al
	}
	aB = cm
am:
	if 255 < uint32(aB) {
		b = g
		goto a
	}
	if uint32(U) < uint32(z) {
		goto an
	}
	cn = 2
ao:
	co = aB
	cp = cn
ap:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(co)
	V = cp + ci
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dn != 46 {
		b = g
		goto a
	}
	cq = V + 1
	cr = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	aC = cr - 48
	if 9 < uint32(aC) {
		b = g
		goto a
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(V)+2)))
	if 9 < uint32(cs-48) {
		goto aq
	}
	if cr == 48 {
		b = g
		goto a
	}
	do = int32(*(*int8)(unsafe.Add(a, uint32(V)+3)))
	ct = 48
	W = do - ct
	A = 10
	cu = aC*A + cs - ct
	dp = base.B2i32(uint32(W) < uint32(A))
	if uint32(W) < uint32(A) {
		goto ar
	}
	aD = cu
as:
	if 255 < uint32(aD) {
		b = g
		goto a
	}
	if uint32(W) < uint32(A) {
		goto at
	}
	cv = 2
au:
	cw = aD
	cx = cv
av:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(cw)
	X = cx + cq
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dq != 46 {
		b = g
		goto a
	}
	cy = X + 1
	cz = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	aE = cz - 48
	if 9 < uint32(aE) {
		b = g
		goto a
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(X)+2)))
	if uint32(cA-48) <= 9 {
		goto aw
	}
	cE = 1
	cF = aE
ax:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cF)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(cE+cy))))
	b = base.B2i32(dt == 0)
	goto a
l:
	h = h + 1
	j = b8
	n = b9
	aq = ca
	goto B
ay:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	b8 = at + 1
	b9 = n
	ca = dh
	goto l
g:
	if x < 0 {
		goto h
	}
	bU = 1
	ax = i + x<<(uint(bU)%32)
	bV = (q-x)<<(uint(bU)%32) + 2
	if bV != 0 {
		goto az
	}
aA:
	if 6 < q {
		goto h
	}
	bW = 1
	bX = 7 - q
	if bX <= bW {
		goto aB
	}
	bY = bX
aC:
	bZ = bY << 1
	if bZ == 0 {
		goto h
	}
	base.MemoryFill(m, ax, int32(0), bZ)
h:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	f = 8
	c9 = b0<<(uint(f)%32) | int32(uint32(b0)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(c9)
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	da = b1<<(uint(f)%32) | int32(uint32(b1)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(da)
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	db = b2<<(uint(f)%32) | int32(uint32(b2)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(db)
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	dc = b3<<(uint(f)%32) | int32(uint32(b3)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(dc)
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	dd = b4<<(uint(f)%32) | int32(uint32(b4)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(dd)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	de = b5<<(uint(f)%32) | int32(uint32(b5)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(de)
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	df = b6<<(uint(f)%32) | int32(uint32(b6)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(df)
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	dg = b7<<(uint(f)%32) | int32(uint32(b7)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(dg)
	if aw == 0 {
		goto ad
	}
	o = 1
	goto b
e:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(Q)
	at = j + R
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au == 0 {
		goto aD
	}
	av = 0
	if h == 7 {
		b = av
		goto a
	}
	if au == 58 {
		goto ay
	}
	if base.B2i32(n < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(au != 46) != 0 {
		b = av
		goto a
	}
	bS = 1
	bT = h + bS
	c8 = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bT&7<<(uint(bS)%32)))) = uint16(c8)
	q = bT
	r = j
	x = n
	aw = av
	goto g
m:
	bH = 4
	bI = bG + ar<<(uint(bH)%32)
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bK = bJ - 48
	if 10 <= uint32(bK) {
		goto aE
	}
	bM = bK
aF:
	bN = bI<<(uint(bH)%32) + bM
	bO = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bP = bO - 48
	if 10 <= uint32(bP) {
		goto aG
	}
	bR = bP
aH:
	Q = bN<<4 + bR
	R = 4
	goto e
aI:
	bG = bC - 87
	goto m
C:
	bx = base.I32_extend8_s(aq)
	by = bx - 48
	if 10 <= uint32(by) {
		goto aJ
	}
	ar = by
aK:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bB = bA - 48
	if uint32(bB) < 10 {
		bG = bB
		goto m
	}
	bC = bA | 32
	if uint32(bC-97) <= 5 {
		goto aI
	}
	Q = ar
	R = 1
	goto e
aJ:
	bz = bx | 32
	if 5 < uint32(bz-97) {
		goto E
	}
	ar = bz - 87
	goto aK
D:
	q = h
	r = bE
	x = h
	aw = as
	goto g
aL:
	Q = bN
	R = 3
	goto e
aM:
	Q = bI
	R = 2
	goto e
aE:
	bL = bJ | 32
	if 5 < uint32(bL-97) {
		goto aM
	}
	bM = bL - 87
	goto aF
aG:
	bQ = bO | 32
	if 5 < uint32(bQ-97) {
		goto aL
	}
	bR = bQ - 87
	goto aH
aD:
	if base.B2i32(h == 7)|base.B2i32(0 <= n) != 0 {
		q = h
		r = j
		x = n
		aw = 1
		goto g
	}
	o = 0
	goto b
az:
	base.MemoryCopy(m, ax-q<<1+14, ax, bV)
	goto aA
aB:
	bY = bW
	goto aC
ae:
	cg = ay
	ch = 1
	goto aj
af:
	az = S + ce*y
	goto ag
ah:
	cf = 3
	goto ai
ak:
	co = aA
	cp = 1
	goto ap
al:
	aB = U + cm*z
	goto am
an:
	cn = 3
	goto ao
aq:
	cw = aC
	cx = 1
	goto av
ar:
	aD = W + cu*A
	goto as
at:
	cv = 3
	goto au
aw:
	if cz == 48 {
		b = g
		goto a
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(X)+3)))
	cB = 48
	Y = dr - cB
	B = 10
	cC = aE*B + cA - cB
	ds = base.B2i32(uint32(Y) < uint32(B))
	if uint32(Y) < uint32(B) {
		goto aN
	}
	aF = cC
aO:
	if 255 < uint32(aF) {
		b = g
		goto a
	}
	if uint32(Y) < uint32(B) {
		goto aP
	}
	cD = 2
aQ:
	cE = cD
	cF = aF
	goto ax
aN:
	aF = Y + cC*B
	goto aO
aP:
	cD = 3
	goto aQ
}
func Fn2846(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, q, N, r, O, k, P, s, t, Q, R, u, v, w, x int32
	var S, T, l, y, z, U, V, W, h, X, i, Y, A, j, Z, n int32
	var d, B, C, D, E, o, F, G, H, p, I, J, aa, f, e, g int32
	var ab, K, ac int32
	_ = U
	L = m.G0
	c = L - 48
	m.G0 = c
	q = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != q {
		goto e
	}
	k = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P == 4 {
		goto f
	}
	t = 1
	m.StepsLeft = a - 1
	Q = Fn685(m, k, c+44, t)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto g
	}
	u = t
	v = k
	w = 9
h:
	x = 0
	m.StepsLeft = a - 1
	Fn661(m, w, u, x, x, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	m.G0 = c + 48
	m.StepsLeft = a
	return
d:
	y = 16711935
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = base.I32_rotr(l, int32(24))&y | base.I32_rotr(l&y, int32(8))
	z = 40
	m.StepsLeft = a - 1
	U = Fn6275(m, 1, c+z, c, z)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c&3 == 0 {
		d = c
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if W == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if X == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if Y == 0 {
		f = i
		goto c
	}
	A = 3
	j = c + A
	if j&A == 0 {
		d = j
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Z == 0 {
		f = j
		goto c
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto c
	}
	d = n
b:
	B = d - 5
	C = d - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	o = C + D
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = o
		goto k
	}
	H = E
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aa != 0 {
		H = J
		p = p + I
		goto l
	}
	f = J
c:
	e = f - c
m:
	m.StepsLeft = a - 1
	g = Fn4873(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	K = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(e+K))) = uint8(ac)
	goto i
g:
	T = *(*int32)(unsafe.Add(b, uint32(c)+44))
	l = T
	goto d
e:
	r = 1
	m.StepsLeft = a - 1
	Fn660(m, r, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		u = 0
		v = 0
		w = q
		goto h
	}
a:
	m.StepsLeft = a
	return
f:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = s
	l = s
	goto d
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, K, c, e)
	goto o
}
func Fn2852(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, d, n, L, o, N, h, O, p, q, P, Q, r, s, t, u int32
	var R, S, g, T, U, e, v, w, x, V, b, W, y, X, Y, Z int32
	var z, i int32
	var f, A, j, B, k, C, D, E, F, G, H, I, J, l int64
	K = m.G0
	d = K - 16
	m.G0 = d
	n = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != n {
		goto e
	}
	h = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 4 {
		goto f
	}
	q = 1
	m.StepsLeft = c - 1
	P = Fn685(m, h, d+12, q)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	r = q
	s = h
	t = 9
h:
	u = 0
	m.StepsLeft = c - 1
	Fn661(m, t, r, u, u, s)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
c:
	if g < 0 {
		goto i
	}
	U = m.G0
	e = U - 16
	m.G0 = e
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = 1000000
	x = base.I32_div_u_s(g, w)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(x)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = (g - x*w) * 1000
	f = 0
	V = m.G0
	b = V - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(v)
	W = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 999999999 < uint32(y) {
		i = 28
		goto j
	}
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	if A < 0 {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	Fn6222(m, b, A, b+20)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = 0
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = j - B&1
	if X|base.B2i32(k^B != j)|base.B2i32(k < j) != 0 {
		l = -1
		goto d
	}
	C = -1
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	E = D + base.I64_extend_i32_u(y)
	F = 0
	G = base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(D))) + k
	H = F - G&1
	if H < F {
		goto k
	}
	I = E
l:
	if H^G != 0 {
		goto m
	}
	J = I
n:
	l = J
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	m.StepsLeft = c - 1
	Y = Fn6240(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (Y|Z)&65535 != 0 {
		goto o
	}
	z = 0
p:
	i = z
j:
	m.G0 = b + 112
	if i != 0 {
		goto q
	}
r:
	m.G0 = e + 16
	goto b
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = S
	goto c
e:
	o = 1
	m.StepsLeft = c - 1
	Fn660(m, o, o)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		r = 0
		s = 0
		t = n
		goto h
	}
a:
	m.StepsLeft = c
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	g = p
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	m.StepsLeft = c - 1
	Fn668(m, 1, 8397968, d)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	I = C
	goto l
m:
	J = C
	goto n
o:
	z = 58
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[55])) = i
	goto r
}
func Fn2872(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, g, u, h, v, e, w, x, i, j, y, k, l, n int32
	var o, z, p, A, B, q, C, d, r, D, s, E int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn678(m, e, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		p = j
		goto c
	}
	k = e
	l = 9
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn661(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	A = Fn324(m, p, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	m.StepsLeft = a - 1
	Fn4365(m, 2, 8531687, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	s = D - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	if s != 0 {
		goto b
	}
	if r&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	h = 1
	m.StepsLeft = a - 1
	Fn660(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		k = f
		l = g
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	p = x
	goto c
g:
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn2902(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, y, W, z, X, A, B, C, Y, g, D, h, Z, E, F int32
	var aa, G, ab, c, H, I, i, ac, j, ad, k, ae, l, af, s, d int32
	var J, K, L, N, t, O, P, Q, u, R, S, ag, e, T, n, o int32
	var p, q, ah, U, V, v, w, x, ai int32
	f = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(r) {
		goto h
	}
	z = 0
	if r == z {
		v = f
		w = f
		x = z
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch X - 2 {
	case 0:
		goto i
	case 1:
		g = 1
		goto f
	default:
	}
	A = 1
	B = l0 + 48
	m.StepsLeft = a - 1
	C = Fn682(m, B, A)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if C == 2 {
		n = B
		o = A
		p = 2
		q = 9
		goto b
	}
	g = base.B2i32(C != 0)
f:
	if r != 2 {
		goto j
	}
	h = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Z != 6 {
		goto k
	}
	G = *(*int32)(unsafe.Add(b, uint32(h)))
	if G != 0 {
		c = G
		goto g
	}
	ab = *(*int32)(unsafe.Add(b, 12))
	U = 0
	V = ab
l:
	v = V
	w = g
	x = U + 16
e:
	m.StepsLeft = a - 1
	Fn2898(m, w, x, v)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn661(m, q, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	y = 0
	m.StepsLeft = a - 1
	Fn660(m, y, 2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		n = y
		o = f
		p = f
		q = 1
		goto b
	}
a:
	m.StepsLeft = a
	return
i:
	g = 0
	goto f
j:
	D = 0
	v = D
	w = g
	x = D
	goto e
g:
	H = 16
	I = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = c + H
	if i&3 == 0 {
		d = i
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ac == 0 {
		goto m
	}
	j = c + 17
	if j&3 == 0 {
		d = j
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ad == 0 {
		e = j
		goto d
	}
	k = c + 18
	if k&3 == 0 {
		d = k
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ae == 0 {
		e = k
		goto d
	}
	l = c + 19
	if l&3 == 0 {
		d = l
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if af == 0 {
		e = l
		goto d
	}
	s = c + 20
	if s&3 != 0 {
		e = s
		goto d
	}
	d = s
c:
	J = d - 5
	K = d - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	t = K + L
	O = *(*int32)(unsafe.Add(b, uint32(t)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = t
		goto n
	}
	Q = N
	u = t
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ag != 0 {
		Q = S
		u = u + R
		goto o
	}
	e = S
d:
	T = e - i
p:
	if I == T {
		U = c
		V = I
		goto l
	}
	n = h
	o = 2
	p = H
	q = 9
	goto b
k:
	E = 2
	m.StepsLeft = a - 1
	F = Fn678(m, h, E)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if F != 0 {
		c = F
		goto g
	}
	n = h
	o = E
	p = 16
	q = 9
	goto b
m:
	T = 0
	goto p
}
func Fn2923(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	e = 11203784
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 11207880 <= uint32(e) {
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
	Fn659(m)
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
	n = Fn4406(m)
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
	Fn713(m, c, 8393087, 3, base.F64_convert_i32_u(f))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+28)))
	m.StepsLeft = a - 1
	Fn712(m, c, 8437565, 6, r&1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(d)+26)))
	m.StepsLeft = a - 1
	Fn716(m, c, 8468407, 8, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn710(m, c, 8425164, 7, w)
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
	B = Fn4444(m, y, z, A, c)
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
	Fn710(m, c, 8393087, 3, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2932(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4827(m, c)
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
	Fn6405(m, h-24)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto f
i:
	*(*int32)(unsafe.Add(a, _consts[55])) = 28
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
	v = Fn6233(m, k)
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
	w = Fn6256(m, l+n)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 11299264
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
	y = Fn6386(m, d+4, x+n)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		i = d
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	m.StepsLeft = b - 1
	Fn6405(m, d)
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
	Fn4827(m, f)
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
	t = Fn6345(m, j)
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
	s = 28076556
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = 52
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
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return g
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, Z, e, y, z, n, f, o, g, p, A, aa, ab, q, B, C int32
	var D, r, s, ac, ad, ae, E, F, af, ag, ah, t, G, H, c, ai int32
	var i, aj, j, ak, I, k, al, u, d, J, K, L, N, v, O, P int32
	var Q, w, R, S, am, h, T, an, U, V, W, ao, ap, aq, ar, X int32
	var Y, as, x int32
	l = 0
	Z = m.G0
	e = Z - 272
	m.G0 = e
	y = 8565104
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z != 0 {
		goto f
	}
	D = y
g:
	r = D
	s = 0
d:
	m.StepsLeft = a - 1
	ac = Fn6299(m, s)
	b = m.M
	a = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	ae = Fn6299(m, ad)
	b = m.M
	a = m.StepsLeft
	if ac-ae != 0 {
		goto h
	}
	E = 7
i:
	F = l1 + E
	m.StepsLeft = a - 1
	af = Fn1387(m, F)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		x = l
		goto e
	}
	ah = m.G0
	t = ah - 16
	m.G0 = t
	m.StepsLeft = a - 1
	G = Fn6245(m, F, t+12, 28076588, 28076592, 1)
	b = m.M
	a = m.StepsLeft
	H = -1
	if G == H {
		goto j
	}
	c = *(*int32)(unsafe.Add(b, _consts[105]))
	if c&3 == 0 {
		d = c
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ai == 0 {
		goto k
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aj == 0 {
		h = i
		goto c
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ak == 0 {
		h = j
		goto c
	}
	I = 3
	k = c + I
	if k&I == 0 {
		d = k
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if al == 0 {
		h = k
		goto c
	}
	u = c + 4
	if u&3 != 0 {
		h = u
		goto c
	}
	d = u
b:
	J = d - 5
	K = d - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	v = K + L
	O = *(*int32)(unsafe.Add(b, uint32(v)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = v
		goto l
	}
	Q = N
	w = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	am = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if am != 0 {
		Q = S
		w = w + R
		goto m
	}
	h = S
c:
	T = h - c
n:
	m.StepsLeft = a - 1
	an = m.Wasi_snapshot_preview1.Path_remove_directory(m, G, c, T)
	b = m.M
	a = m.StepsLeft
	U = an & 65535
	if U != 0 {
		goto o
	}
	V = 0
p:
	W = V
q:
	m.G0 = t + 16
	if W < 0 {
		goto r
	}
	X = 1
	Y = 0
	m.StepsLeft = a - 1
	Fn2898(m, X, Y, Y)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = X
e:
	m.G0 = e + 272
	m.StepsLeft = a
	return x
f:
	n = l1 + 1
	f = y
	o = 6
	g = z
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	A = 0
	if base.B2i32(p == A)|base.B2i32(o == A) != 0 {
		r = f
		s = g
		goto d
	}
	if g != p {
		goto t
	}
u:
	q = 1
	B = f + q
	C = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if C != 0 {
		n = n + q
		f = B
		o = o - q
		g = C
		goto s
	}
	D = B
	goto g
t:
	m.StepsLeft = a - 1
	aa = Fn6299(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ab = Fn6299(m, p)
	b = m.M
	a = m.StepsLeft
	if aa != ab {
		r = f
		s = g
		goto d
	}
	goto u
h:
	E = l
	goto i
a:
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, _consts[55])) = 44
	W = H
	goto q
k:
	T = 0
	goto n
o:
	*(*int32)(unsafe.Add(b, _consts[55])) = U
	V = -1
	goto p
r:
	ao = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	ap = Fn808(m, ao, e+16, 256)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = ap
	m.StepsLeft = a - 1
	Fn2960(m, l0, l3, l2, 2, 1, 27, 8432873, e)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = l
	goto e
}
func Fn2953(m *base.Module) {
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
	c = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1000 <= uint32(c) {
		goto a
	}
	if uint32(c) <= 7 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[109]))
	i = c - 8
	f = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(f) <= uint32(i) {
		goto c
	}
	k = h
d:
	e = k + i*12
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = e
	r = 11291772
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = s + 1
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8453646, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = 11291780
		p = *(*int32)(unsafe.Add(a, _consts[107]))
		*(*int32)(unsafe.Add(a, _consts[107])) = p + 1
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	e = c*12 + 11291792
	goto e
c:
	if f != 0 {
		goto h
	}
	g = 8
i:
	m.StepsLeft = b - 1
	j = Fn4874(m, h, g*12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = g
	*(*int32)(unsafe.Add(a, _consts[109])) = j
	k = j
	goto d
h:
	g = f << 1
	goto i
}
func Fn3039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var z, a6, ar, as, t, a7, at, c, l, e, A, a8, au, B, V, C int32
	var a9, av, D, W, E, ba, X, F, Y, G, bb, aw, ax, g, h, u int32
	var ay, bc, H, Z, bd, az, aA, aB, aC, aa, aD, ab, n, o, I, aE int32
	var be, aF, aG, aH, aI, ac, aJ, ad, aK, aL, bf, d, p, f, J, bg int32
	var aM, K, ae, L, bh, aN, N, af, O, bi, ag, P, ah, Q, bj, aO int32
	var aP, i, j, v, aQ, bk, R, ai, bl, aR, aS, aT, aU, aj, aV, ak int32
	var q, r, S, aW, bm, aX, aY, s, bn, al, am, an, aZ, a0, a1, ao int32
	var a2, ap, bo, w, T, U, aq, bp, a3, a4, k, x, bq, br, bs, bt int32
	var a5, y int32
	z = 0
	a6 = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	as = a6 - ar
	if uint32(as) < uint32(l1) {
		goto l
	}
	t = l1
m:
	if uint32(t) <= uint32(l2) {
		y = z
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	at = a7 + ar
	c = at + l2
	if l4 == 1 {
		goto n
	}
	aI = t - l2
	if uint32(aI) < uint32(l4) {
		y = z
		goto a
	}
	ac = t + at
	if base.B2i32(1023 < uint32(aI))&base.B2i32(9 <= uint32(l4)) == 0 {
		goto o
	}
	bo = m.G0
	w = bo - 1024
	m.G0 = w
	if uint32(ac-c) <= uint32(l4-1) {
		goto f
	}
	T = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == 1024 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(T+w))) = l4 + 1
	T = T + 4
	goto p
a:
	m.StepsLeft = a
	return y
l:
	t = as
	goto m
n:
	l = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	e = t - l2
	A = 0
	if base.B2i32(c&3 == A)|base.B2i32(e == A) == A {
		goto r
	}
	g = c
	h = e
	u = base.B2i32(e != A)
d:
	if u == 0 {
		goto g
	}
	ay = l & 255
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bc)|base.B2i32(uint32(h) < 4) == 0 {
		goto s
	}
	aD = g
	ab = h
t:
	if ab == 0 {
		goto g
	}
	n = aD
	o = ab
b:
	I = n
	aE = o
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if l&255 == be {
		goto v
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		I = I + aF
		aE = aG
		goto u
	}
g:
	aH = 0
w:
	m.StepsLeft = a
	return aH
r:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a8 == l&255 {
		goto x
	}
	au = 1
	B = e - au
	V = 0
	C = c + au
	if base.B2i32(C&3 == V)|base.B2i32(B == V) != 0 {
		g = C
		h = B
		u = base.B2i32(B != V)
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if a9 == l&255 {
		n = C
		o = B
		goto b
	}
	av = 2
	D = e - av
	W = 0
	E = c + av
	if base.B2i32(E&3 == W)|base.B2i32(D == W) != 0 {
		g = E
		h = D
		u = base.B2i32(D != W)
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ba == l&255 {
		n = E
		o = D
		goto b
	}
	X = 3
	F = e - X
	Y = 0
	G = c + X
	if base.B2i32(G&X == Y)|base.B2i32(F == Y) != 0 {
		g = G
		h = F
		u = base.B2i32(F != Y)
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == l&255 {
		n = G
		o = F
		goto b
	}
	aw = 4
	ax = e - aw
	g = c + aw
	h = ax
	u = base.B2i32(ax != 0)
	goto d
x:
	n = c
	o = e
	goto b
s:
	H = g
	Z = h
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = *(*int32)(unsafe.Add(b, uint32(H)))
	az = bd ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		n = H
		o = Z
		goto b
	}
	aB = 4
	aC = H + aB
	aa = Z - aB
	if 3 < uint32(aa) {
		H = aC
		Z = aa
		goto y
	}
	aD = aC
	ab = aa
	goto t
v:
	aH = I
	goto w
o:
	aJ = l4 - 2
	ad = 1
	aK = ac - l4
	aL = l4 - ad
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l3+aL))))
	d = c
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aK) < uint32(d) {
		y = z
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	f = aK + ad - d
	J = 0
	if base.B2i32(d&3 == J)|base.B2i32(f == J) == J {
		goto A
	}
	i = d
	j = f
	v = base.B2i32(f != J)
e:
	if v == 0 {
		goto h
	}
	aQ = p & 255
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(aQ == bk)|base.B2i32(uint32(j) < 4) == 0 {
		goto B
	}
	aV = i
	ak = j
C:
	if ak == 0 {
		goto h
	}
	q = aV
	r = ak
c:
	S = q
	aW = r
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if p&255 == bm {
		goto E
	}
	aX = 1
	aY = aW - aX
	if aY != 0 {
		S = S + aX
		aW = aY
		goto D
	}
h:
	s = 0
F:
	if s == 0 {
		y = z
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(s+aL))))
	if bf != bn {
		goto i
	}
	al = 0
	if aJ == al {
		ap = al
		goto j
	}
	am = l3 + ad
	an = s + 1
	aZ = aJ
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if a0 == a1 {
		goto H
	}
	ap = a0 - a1
j:
	if ap != 0 {
		goto i
	}
	m.StepsLeft = a
	return s
A:
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bg == p&255 {
		goto I
	}
	aM = 1
	K = f - aM
	ae = 0
	L = d + aM
	if base.B2i32(L&3 == ae)|base.B2i32(K == ae) != 0 {
		i = L
		j = K
		v = base.B2i32(K != ae)
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bh == p&255 {
		q = L
		r = K
		goto c
	}
	aN = 2
	N = f - aN
	af = 0
	O = d + aN
	if base.B2i32(O&3 == af)|base.B2i32(N == af) != 0 {
		i = O
		j = N
		v = base.B2i32(N != af)
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bi == p&255 {
		q = O
		r = N
		goto c
	}
	ag = 3
	P = f - ag
	ah = 0
	Q = d + ag
	if base.B2i32(Q&ag == ah)|base.B2i32(P == ah) != 0 {
		i = Q
		j = P
		v = base.B2i32(P != ah)
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bj == p&255 {
		q = Q
		r = P
		goto c
	}
	aO = 4
	aP = f - aO
	i = d + aO
	j = aP
	v = base.B2i32(aP != 0)
	goto e
I:
	q = d
	r = f
	goto c
B:
	R = i
	ai = j
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = *(*int32)(unsafe.Add(b, uint32(R)))
	aR = bl ^ aQ*16843009
	aS = -2139062144
	if (16843008-aR|aR)&aS != aS {
		q = R
		r = ai
		goto c
	}
	aT = 4
	aU = R + aT
	aj = ai - aT
	if 3 < uint32(aj) {
		R = aU
		ai = aj
		goto J
	}
	aV = aU
	ak = aj
	goto C
E:
	s = S
	goto F
i:
	d = s + 1
	goto z
H:
	ao = 1
	a2 = aZ - ao
	if a2 != 0 {
		am = am + ao
		an = an + ao
		aZ = a2
		goto G
	}
	ap = al
	goto j
K:
	y = a5
	goto a
k:
	m.G0 = w + 1024
	goto K
f:
	a5 = 0
	goto k
q:
	U = l4
	aq = l3
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U != 0 {
		goto M
	}
	a4 = ac - l4
	k = c
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a4) < uint32(k) {
		goto f
	}
	x = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l4 == x {
		a5 = k
		goto k
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(l3+x))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(k+x))))
	if bq == br {
		x = x + 1
		goto O
	}
	if k == a4 {
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(k+l4))))
	bt = *(*int32)(unsafe.Add(b, uint32(w+bs<<2)))
	k = k + bt
	goto N
M:
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	*(*int32)(unsafe.Add(b, uint32(w+bp<<2))) = U
	a3 = 1
	U = U - a3
	aq = aq + a3
	goto L
}
func Fn3107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, a, d, k, l, n, e, f, o, g, h, p, i, q, r int32
	j = m.G0
	a = j - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 48
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = l4
	if l3 != 0 {
		goto d
	}
	d = a + 80
e:
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l6
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = l7
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	m.StepsLeft = c - 1
	k = Fn3105(m, a+32, a+12)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[13]))
	if n != 0 {
		goto b
	}
	e = 8593637
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f != 0 {
		goto f
	}
	g = e
	h = e
g:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(a))) = g
	i = 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = p + i
	m.StepsLeft = c - 1
	Fn4367(m, i, 8428918, a)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l3
	goto e
b:
	if l3 == 0 {
		goto h
	}
c:
	m.G0 = a + 96
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g = o + 16
	h = 8558608
	goto g
h:
	m.StepsLeft = c - 1
	Fn4547(m, a+80)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3126(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, j, f, d, g, k, l, n, e, o, p, q, r, s, t, b int32
	var i, u int32
	_, _ = l, q
	h = *(*int32)(unsafe.Add(a, _consts[111]))
	j = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	f = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(f-16) <= uint32(l0) {
		goto c
	}
	d = f
d:
	if d == 16384 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[117]))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o-e != d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[117])) = p
	q = 11296752
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = r - 1
	b = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + d
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[112])) = l0 + i
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[115])) = u
	m.StepsLeft = c
	return i
c:
	d = (l0 + f + 15) & (0 - f)
	goto d
a:
	m.StepsLeft = c - 1
	s = Fn4873(m, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	b = s
	goto b
e:
	g = *(*int32)(unsafe.Add(a, _consts[114]))
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, _consts[114])) = k
	l = 11296760
	n = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = n - 1
	b = g
	goto b
f:
	m.StepsLeft = c
	return 0
}
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, e, n, f, o, p, q, r, g, s, t, h, u, v int32
	var d, i, w, j, x int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	e = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = c - 1
	Fn3129(m, l0, l1, l3, b+44, b+40)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	m.StepsLeft = c - 1
	Fn667(m, l2, 8517043, b+16)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = g
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4827(m, d)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	m.StepsLeft = c - 1
	Fn667(m, l2, 8457226, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = h
	goto d
e:
	m.StepsLeft = c - 1
	Fn6405(m, d)
	a = m.M
	c = m.StepsLeft
	goto c
}
func Fn3184(m *base.Module, l0 int32) {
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
func Fn3199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3198(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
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
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3198(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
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
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3202(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn3198(m, l0, l1, d, c)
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
func Fn3205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3204(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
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
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn3204(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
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
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3207(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn3204(m, l0, l1, d, c)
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
func Fn3210(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn3209(m, l0, l1, d, c)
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
func Fn3211(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn3209(m, l0, l1, d, c)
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
func Fn3281(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 11295328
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
	t = Fn4607(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3194(m, l0, p)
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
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
func Fn3287(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 11295328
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
	t = Fn4607(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t ^ 1
c:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn3194(m, l0, p)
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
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
func Fn3389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = Fn4570(m, l1)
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
		o = 8463158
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
	y = Fn656(m, g)
	a = m.M
	b = m.StepsLeft
	f = y
b:
	if uint32(e-132) < 4 {
		h = 8430724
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
	h = 8430685
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	Fn4371(m, 0, h, d)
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
	Fn4827(m, c)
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
	o = 8477279
	goto d
l:
	f = 8481381
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = x + 16
	goto b
g:
	h = 8430776
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+E)+8)) = 1
	goto p
}
func Fn3426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, q, r, f, l, c, n, s, g, o, t, u, d, v, w int32
	var x, y, e, z, h, A, B, i, p, C, D int32
	_ = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 0 {
		goto d
	}
	f = k
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 10 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = g + 8
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t == 0 {
		d = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn3421(m, g, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = o
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + B
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if p&65280 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
d:
	m.StepsLeft = b - 1
	Fn3171(m, j, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 11295328
		goto e
	}
b:
	m.StepsLeft = b
	return 0
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[120])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = d
	goto g
f:
	if n != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3171(m, l, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
	goto a
}
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, g, d, C, D, E, F, G, H, I, J, c, k, r, K, s int32
	var l, t, h, i, L, u, N, O, v, n, w, o, p, P, Q, e int32
	var R, S, T, x, U, y, V, z, A, j, W, X, q, Y, Z, f int32
	B = m.G0
	g = B - 16
	m.G0 = g
	d = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C - 4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 6:
		goto n
	}
	m.StepsLeft = b - 1
	G = Fn3167(m, l0, d, g+8, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	switch G - 4 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	f = 0
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if R&4 != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = y + (V|e)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == -1 {
		goto s
	}
	j = A + y
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if e == W {
		goto t
	}
e:
	z = j + 12
	goto r
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(k+(r|K)<<2)))
	if s == -1 {
		goto g
	}
	l = s + k
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t == c {
		o = l
		goto h
	}
	h = l
	i = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(L != r) != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != N {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn6380(m, i+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		o = h
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v == -1 {
		goto g
	}
	n = v + k
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != c {
		h = n
		i = w
		goto u
	}
	o = n
h:
	p = o
v:
	if p != 0 {
		f = p
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn3156(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	f = P
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	d = F + 8
	goto k
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	c = E
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	goto d
o:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = J
	goto d
p:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = I
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	p = 0
	goto v
c:
	m.StepsLeft = b - 1
	Y = Fn3154(m, l0, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	f = Y
	goto a
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(S) <= uint32(e) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = T + e<<4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if U == 0 {
		goto c
	}
	f = x
	goto a
w:
	if q != 0 {
		f = q
		goto a
	}
	goto c
j:
	goto w
s:
	q = 0
	goto j
t:
	X = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if X == 0 {
		q = j
		goto j
	}
	goto e
	goto e
}
func Fn3456(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3453(m, e, f, d+12)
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
	Fn4530(m, o)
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
	Fn4546(m, c)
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
func Fn3464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, h, t, u, d, v, w, i, x, y, e, z, j int32
	var A, k, B, C, D, f, E, l, F, n, G, H, I, g, J, o int32
	var K, p, L, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 12 {
		goto e
	}
	h = c
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 12 {
		goto g
	}
	i = d
h:
	m.StepsLeft = b - 1
	Fn3465(m, h, l0+t, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4546(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if E == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if J == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 56
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = w
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3487(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4253(m, f, 0, l1, l0)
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
	Fn4546(m, D)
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
	Fn4618(m, g)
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
func Fn3493(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4253(m, f, 0, l1, l0)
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
	Fn4546(m, D)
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
	Fn4620(m, g)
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
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 11295328
e:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto f
	}
	c = l3
g:
	m.StepsLeft = b - 1
	d = Fn4601(m, e, c)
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
	Fn4546(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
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
	B = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if B != 1 {
		l = j
		goto c
	}
	n = j
k:
	m.StepsLeft = b - 1
	D = Fn3194(m, l0, n)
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
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 11295328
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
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
func Fn3558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, D, q, r, E, d, h, s, F, t, i, u, f, g, G int32
	var v, H, I, w, j, x, k, y, e, J, l, K, L, z, N, O int32
	var P, A, Q, n, R, o, S, T, c, B, U int32
	p = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(C+D)))
	if q == p {
		goto f
	}
	A = q
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, _consts[115]))
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(R-o) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = o + n
	c = o
	B = p
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
f:
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(h+(s|F)<<2)))
	if t == -1 {
		goto a
	}
	i = t + h
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == d {
		k = i
		goto b
	}
	f = i
	g = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(G != s) != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != H {
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn6380(m, g+16, d+16, v)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		k = f
		goto b
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == -1 {
		goto a
	}
	j = w + h
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if x != d {
		f = j
		g = x
		goto j
	}
	k = j
b:
	y = k
k:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if l&1 != 0 {
		goto l
	}
	z = l
m:
	if z != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3183(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto e
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(O+P))) = e
	A = e
	goto g
a:
	y = 0
	goto k
l:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = *(*int32)(unsafe.Add(a, uint32(K+l)))
	z = L
	goto m
e:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	S = Fn3126(m, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	c = S
	B = 262144
	goto i
}
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, e, n, o, g, p, q, r, i, j, s, h, k, t int32
	var f, u, v, w int32
	var x int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto e
	}
	if c == 0 {
		goto a
	}
	if e&65280 == 0 {
		f = d
		goto c
	}
	if e&255 != 10 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if s == 0 {
		f = j
		goto c
	}
	h = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	f = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = x
a:
	m.StepsLeft = b - 1
	v = Fn3560(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return v
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if o&4097 != 0 {
		h = d
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q&-1008 == 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4530(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, g, h, s, c, i, j, t, u, d, v, w, k int32
	var l, x, f, y, n, z, o, A, B int32
	var C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + r
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 12 {
		goto c
	}
	c = e
	i = g
d:
	if i&255 == 10 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	k = d
f:
	l = p + q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l1 + 28
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	c = h
	i = s
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3579(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn3190(m, l0+4, n, e+12, o+p)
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
	d = Fn4851(m)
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
func Fn3627(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4567(m, d)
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
	Fn4546(m, w)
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
	Fn4460(m, k, j)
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
	Fn4827(m, c)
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
	Fn4546(m, L)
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
	k = 11295496
	goto j
i:
	m.StepsLeft = b - 1
	B = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3643(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4546(m, G)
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
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	f = Fn4567(m, e)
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
	Fn3165(m, l0)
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
func Fn3644(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, g, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = 11295328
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
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
h:
	m.StepsLeft = b - 1
	f = Fn4567(m, d)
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
	Fn3165(m, l0)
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
func Fn3684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3683(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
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
	Fn4546(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3704(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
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
	Fn4546(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3785(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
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
	Fn4546(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3885(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3190(m, l0+4, p, e+12, q+r)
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
	Fn4546(m, w)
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
	Fn4869(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3919(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn656(m, g)
	a = m.M
	b = m.StepsLeft
	h = F
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8489543, e)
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
	J = Fn3917(m, H, I)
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
	Fn3164(m, l0)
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
	f = 11295328
	goto k
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	w = Fn3915(m, u, v)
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
	s = Fn3918(m, q, r)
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
	h = 8463158
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = E + 16
	goto c
}
func Fn3924(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, F, G, n, e, H, i, h, f, I, J, o, K, L, p int32
	var j, q, N, r, g, s, t, u, v, w, x, y, z, A, O, P int32
	var B, k, C, D, l, Q, R, E, S int32
	var T int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(H) < uint32(e) {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if P&1 != 0 {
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
	*(*int32)(unsafe.Add(a, _consts[20])) = b
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c
	return S | 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if I&1 == 0 {
		goto h
	}
i:
	o = i << 4
	K = *(*int32)(unsafe.Add(a, uint32(h)+44))
	L = *(*int32)(unsafe.Add(a, uint32(h)+60))
	p = K + L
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
	T = *(*int64)(unsafe.Add(a, uint32(g+y)))
	*(*int64)(unsafe.Add(a, uint32(u+y))) = T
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
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O | 524288
b:
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J + f*28
	goto i
j:
	j = b + o + 41
	q = f - i
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N != 0 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	E = R
	goto g
}
func Fn3936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, c, i, j, q, k, d, l, r, s, e, t, u, f, v int32
	var w, x, y, z, A, g, B, n, o, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 8 {
	case 0:
		k = c
		goto d
	case 1:
		goto c
	case 2:
		goto e
	default:
	}
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3389(m, c, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
f:
	m.StepsLeft = b - 1
	Fn3930(m, d, l, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto h
	}
	o = 0
i:
	m.StepsLeft = b - 1
	Fn3503(m, f, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = r + s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.StepsLeft = b - 1
	f = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l, 2, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 15 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 1
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if q != 8 {
		goto c
	}
	k = j + 8
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if B&33554431 != 0 {
		goto j
	}
	n = 0
k:
	o = n
	goto i
j:
	n = g
	goto k
}
func Fn3946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, c, i, j, q, k, d, l, r, s, e, t, u, f, v int32
	var w, x, y, z, g, A, n, o, B, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 8 {
	case 0:
		k = c
		goto d
	case 1:
		goto b
	case 2:
		goto e
	default:
	}
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn3389(m, c, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
f:
	m.StepsLeft = b - 1
	Fn3940(m, d, l, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto h
	}
	o = 0
i:
	m.StepsLeft = b - 1
	Fn3505(m, f, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = r + s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.StepsLeft = b - 1
	f = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l, 2, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 15 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 1
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if q != 8 {
		goto b
	}
	k = j + 8
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if A&33554431 != 0 {
		goto j
	}
	n = 0
k:
	o = n
	goto i
j:
	n = g
	goto k
}
func Fn3963(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, f, l, g, n, o, p, q, r, s, t, h, u, i int32
	var v, w, x, d, y, z, A, B, C, j int32
	_ = A
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g&65280 != 0 {
		goto d
	}
e:
	if g&255 != 11 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	r = Fn3103(m, b, q)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4546(m, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = x
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	A = Fn398(m, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = C + 28
		goto f
	}
b:
	m.StepsLeft = c
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	goto h
}
func Fn3997(m *base.Module, l0 int32, l1 int32) int32 {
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
		s = 8463158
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
	F = Fn656(m, i)
	a = m.M
	b = m.StepsLeft
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4373(m, 8430658, d)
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
	Fn3171(m, j, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
		h = z
		e = 11295328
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
	s = 8477279
	goto c
j:
	f = 8481381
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
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4371(m, g, 8425993, g)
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
	Fn4371(m, e, 8436112, e)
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
func Fn4054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, s, g, t, u, v, h, w, i, j, x, k, c, l, n int32
	var o, y, f, p, z, d, A, q, B, C int32
	var D int64
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = s & -4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if t != 1 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch u {
	case 0:
		goto d
	case 1:
		goto b
	default:
	}
a:
	m.StepsLeft = b - 1
	j = Fn3169(m, e+12, g, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if j != 0 {
		goto f
	}
	k = 11295328
g:
	c = k
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l&65280 == 0 {
		d = c
		goto c
	}
	if l&255 == 10 {
		goto i
	}
	f = c
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
	d = f
c:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(q))) = D
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return C + 28
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(w+g+4)))
	if i != 0 {
		c = i
		goto h
	}
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 1
	if uint32(h) < uint32(v&15-h) {
		goto a
	}
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	k = j
	goto g
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = n + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if y == 0 {
		d = o
		goto c
	}
	f = o
	goto j
}
func Fn4092(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4091(m, d, f, l0)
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
	Fn4546(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[13]))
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3194(m, l0, o)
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
	s = Fn4090(m, r, f, l0)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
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
func Fn4093(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, c, r, f, g, s, h, t, i, u, v, w, d, x, y int32
	var j, z, k, l, A, n, B, o, p, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4091(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
f:
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	if x != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if A != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	C = Fn3194(m, l0, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return C
b:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	v = Fn4090(m, u, e, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if s == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if B == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4094(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4091(m, d, f, l0)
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
	Fn4546(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[13]))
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn3194(m, l0, o)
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
	s = Fn4090(m, r, f, l0)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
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
func Fn4099(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, r, c, s, f, g, t, h, u, i, v, w, x, d, y int32
	var z, j, A, k, l, B, n, C, o, p, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4091(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
f:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	if y != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if B != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	D = Fn3194(m, l0, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
b:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	w = Fn4090(m, v, e, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if t == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if C == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4104(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, g, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 11295328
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
	u = Fn4607(m, f, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
c:
	w = *(*int32)(unsafe.Add(a, _consts[13]))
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if z != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	B = Fn3194(m, l0, p)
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
	A = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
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
func Fn4174(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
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
	Fn3623(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 11295328
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3194(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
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
	Fn3623(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 11295328
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3194(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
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
	Fn3623(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 11295328
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3194(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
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
	Fn3623(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 11295328
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn3194(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4269(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, d, l, n, g, o, p, h, q, r, e, s, f int32
	var t int32
	_, _ = q, r
	c = *(*int32)(unsafe.Add(a, _consts[123]))
	if c == -1 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if i&2 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[126]))
	k = *(*int32)(unsafe.Add(a, uint32(j+c<<2)))
	*(*int32)(unsafe.Add(a, _consts[123])) = k >> 1
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = l0
	m.StepsLeft = b
	return
a:
	d = *(*int32)(unsafe.Add(a, _consts[124]))
	l = *(*int32)(unsafe.Add(a, _consts[125]))
	if d != l {
		*(*int32)(unsafe.Add(a, _consts[124])) = d + 1
		f = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[126]))
	g = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	o = Fn4874(m, n, g<<3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		h = 1
		*(*int32)(unsafe.Add(a, _consts[125])) = g << (uint(h) % 32)
		q = 11295948
		*(*int32)(unsafe.Add(a, _consts[126])) = o
		r = 11295952
		e = *(*int32)(unsafe.Add(a, _consts[124]))
		*(*int32)(unsafe.Add(a, _consts[124])) = e + h
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		s = *(*int32)(unsafe.Add(a, _consts[126]))
		*(*int32)(unsafe.Add(a, uint32(s+e<<2))) = l0
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn4272(m *base.Module, l0 int32) {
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
	Fn4547(m, c+24)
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
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn697(m, c)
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
	Fn4530(m, e)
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
	Fn4827(m, c)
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
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = b - 1
	Fn4270(m, f)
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
	Fn4270(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, g, h, i, j, p, e, k, q, d, r, s, t, l int32
	var u, v, w, x, n, y, z, A, B, C int32
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+248))
	if g != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4314(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if l1 != 0 {
		goto f
	}
	l = 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn3108(m, v, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&65280 == 0 {
		d = l1
		goto c
	}
	if h&255 == 10 {
		goto i
	}
	e = l1
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	d = e
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = t
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if p == 0 {
		d = j
		goto c
	}
	e = j
	goto j
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4320(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, g, h, i, j, k, q, e, l, r, d, s, t, u, v int32
	var n, w, x, f, y, z, o, A, B, C, D, E int32
	p = m.G0
	c = p - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+248))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4314(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&65280 == 0 {
		d = l1
		goto c
	}
	if i&255 == 10 {
		goto f
	}
	e = l1
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	d = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = 0
	m.StepsLeft = b - 1
	Fn3107(m, w, l0, x, f, n, c, f, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if q == 0 {
		d = k
		goto c
	}
	e = k
	goto g
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4334(m *base.Module, l0 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[128]))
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
	x = 8503326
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
	Fn4371(m, 0, 8484471, d)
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
	n = 11295648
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
	x = 8480352
	goto j
k:
	j = 8518399
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8530972, d+16)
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
func Fn4342(m *base.Module, l0 int32) int32 {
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
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, f, d, o, g, h, i, p, j, q, k, r int32
	var e, l int64
	n = m.G0
	c = n - 32
	m.G0 = c
	e = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l1)
	if uint64(e) < 4294967296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	j = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4367(m, j, 8567614, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(e)
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn4367(m, k, 8567614, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = e + base.I64_extend_i32_u(l5)
	if 4294967296 <= uint64(l) {
		goto c
	}
	f = base.I32_wrap_i64(l)
	m.StepsLeft = b - 1
	d = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if l1 != 0 {
		goto d
	}
e:
	h = l1 + g
	if l3 != 0 {
		goto f
	}
g:
	i = h + l3
	if l5 != 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(i+l5))) = uint8(p)
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, g, l0, l1)
	goto e
f:
	base.MemoryCopy(m, h, l2, l3)
	goto g
h:
	base.MemoryCopy(m, i, l4, l5)
	goto i
}
func Fn4412(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn4875(m, l, k, j)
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
	Fn4822(m, l1, 8567679, c)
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
	r = Fn4879(m, h+g<<2, d<<5|8)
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
	u = Fn4888(m, l, k, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto b
}
func Fn4431(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, o, c, j, k, p, q, e, f, l, r, s, t, u, n int32
	var d, g, v int32
	h = *(*int32)(unsafe.Add(a, _consts[129]))
	i = h + l0*12
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = o
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if l0 != c {
			j = c * 12
			k = h + j
			p = *(*int32)(unsafe.Add(a, uint32(k)+8))
			*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
			q = *(*int32)(unsafe.Add(a, _consts[129]))
			e = q + j
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 4294967293 < uint32(f-1) {
			} else {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
				if l == 255 {
				} else {
					r = l - 1
					*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(r)
				}
			}
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			s = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if c != s {
				m.StepsLeft = b - 1
				Fn4431(m, c)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			t = *(*int32)(unsafe.Add(a, _consts[130]))
			if t-1 == c {
				u = *(*int32)(unsafe.Add(a, _consts[129]))
				n = 12
				d = c
				g = u + c*n - n
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if d == 0 {
						break
					}
					v = *(*int32)(unsafe.Add(a, uint32(g)))
					if v != 0 {
						break
					}
					d = d - 1
					g = g - 12
					continue
					break
				}
				*(*int32)(unsafe.Add(a, _consts[130])) = d
			} else {
			}
			c = p
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0
	m.StepsLeft = b
	return
}
func Fn4435(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, f, h, o, p, i, j, q, c, k, r, s, t, l, d int32
	var g, u int32
	n = *(*int32)(unsafe.Add(a, _consts[129]))
	e = n + l0*12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 4294967293 < uint32(f-1) {
	} else {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
		if h == 255 {
		} else {
			o = h - 1
			*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(o)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l0 != p {
		i = *(*int32)(unsafe.Add(a, _consts[129]))
		j = i + l0*12
		q = *(*int32)(unsafe.Add(a, uint32(j)+8))
		c = q
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if l0 != c {
				k = i + c*12
				r = *(*int32)(unsafe.Add(a, uint32(k)+8))
				*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
				m.StepsLeft = b - 1
				Fn4435(m, c)
				a = m.M
				b = m.StepsLeft
				c = r
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	} else {
	}
	s = *(*int32)(unsafe.Add(a, _consts[130]))
	if s-1 == l0 {
		t = *(*int32)(unsafe.Add(a, _consts[129]))
		l = 12
		d = l0
		g = t + l0*l - l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			u = *(*int32)(unsafe.Add(a, uint32(g)))
			if u != 0 {
				break
			}
			d = d - 1
			g = g - 12
			continue
			break
		}
		*(*int32)(unsafe.Add(a, _consts[130])) = d
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn4471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, g, r, s, j, t, u, v, w, d, h, x, k, e int32
	var l, n, y, i, o, z, A, B, C, D, p, E int32
	f = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if q&4 != 0 {
		goto e
	}
	d = f
	h = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(x) <= uint32(h) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	e = k + d
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if l != 12 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if y == 0 {
		goto b
	}
	i = n
h:
	o = *(*int32)(unsafe.Add(b, uint32(e+20)))
	if o != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(b, uint32(d+k+16)))
	m.StepsLeft = a - 1
	C = Fn4453(m, l0, B, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = C
j:
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	d = d + 24
	h = h + 1
	goto f
c:
	m.StepsLeft = a
	return
e:
	c = f
	g = 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(r) <= uint32(c) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	j = s + g
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if t == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn4453(m, l0, c, j-8)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = c + 1
	g = g + 16
	goto k
a:
	m.StepsLeft = a
	return
g:
	if l != 0 {
		i = e
		goto h
	}
	goto b
i:
	m.StepsLeft = a - 1
	z = Fn4437(m, l0, o, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto j
}
func Fn4472(m *base.Module, l0 int32) int32 {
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
	c = Fn4409(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4415(m, c)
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
func Fn4508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, h, u, i, j, v, k, l, w, n, f, x, o, y, d int32
	var z, A, B, p, C, q, D, r, s, g, E, F, c, G, H, I int32
	var J, K, L, N, O int32
	var P int64
	_ = N
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 10 {
		goto f
	}
	k = l1
	l = i
g:
	if l != 8 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	f = int32(uint32(n) >> 3)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if x != 0 {
		goto i
	}
j:
	d = l0 - 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = q + (D|f)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto c
	}
	g = s + q
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f == E {
		goto m
	}
n:
	r = g + 12
	goto l
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8445855, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = v
	goto g
h:
	m.StepsLeft = b - 1
	Fn4373(m, 8410458, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	goto j
o:
	if c != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4495(m, n, d|1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn4450(m, d, f, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
d:
	goto o
c:
	c = 0
	goto d
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(f) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = B + f<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		c = p
		goto d
	}
	goto c
m:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F == 0 {
		c = g
		goto d
	}
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn4547(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4532(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var g, h, o, p, c, q, d, i, r, e, s, t, j, k, u, v int32
	var w, x, y, f, l, z, A, n, B, C, D int32
	_, _, _, _, _ = s, u, x, z, B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & 1023
	h = int32(uint32(g)>>10) & 1048575
	o = *(*int32)(unsafe.Add(a, _consts[131]))
	if 524288 <= uint32(o) {
		p = *(*int32)(unsafe.Add(a, _consts[132]))
		c = p + h<<2
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if q&-4 != l0 {
			d = c
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				i = d + 2097152
				r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
				if l0 != r&-4 {
					d = i
					continue
				}
				break
				break
			}
			e = i
		} else {
			e = c
		}
		s = 11294800
		t = *(*int32)(unsafe.Add(a, _consts[134]))
		j = 2
		k = 1
		*(*int32)(unsafe.Add(a, uint32(e))) = t<<(uint(j)%32) | k
		u = 11294816
		v = *(*int32)(unsafe.Add(a, _consts[135]))
		*(*int32)(unsafe.Add(a, _consts[135])) = v - k
		w = *(*int32)(unsafe.Add(a, _consts[132]))
		*(*int32)(unsafe.Add(a, _consts[134])) = (e - w) >> (uint(j) % 32)
		m.StepsLeft = b
		return
	}
	x = 11294792
	y = *(*int32)(unsafe.Add(a, _consts[132]))
	f = 2
	l = y + h<<(uint(f)%32)
	z = 11294800
	A = *(*int32)(unsafe.Add(a, _consts[134]))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A<<(uint(f)%32) | n
	B = 11294816
	C = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = C - n
	D = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[134])) = (l - D) >> (uint(f) % 32)
	m.StepsLeft = b
	return
}
func Fn4572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, f, j, k, l, n, g, o, d, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == l1 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	d = g
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn4473(m, d, p, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == h {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(i) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4433(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l - 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = n
	goto b
e:
	d = c
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn4573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, l, f, n, o, g, p, q, r, s, h, t, u int32
	var v, w, x, i, c int32
	j = m.G0
	d = j - 16
	m.G0 = d
	e = -1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch k - 3 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4, 6:
		c = e
		goto a
	case 5:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = i
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, 19)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	c = 0 - (base.B2i32(v == -1) | base.B2i32(x != 0))
	goto a
c:
	c = 0
	goto a
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 58 <= n {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	g = Fn4553(m, f+16, o, l1, l1, 1, 0, d+15)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	if g == 0 {
		c = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if q != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8507748, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if s != 0 {
		c = e
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	c = e
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn4584(m, c)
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
	G = Fn4584(m, g)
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
func Fn4596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, e, I, k, o, p, f, q, g, J, r, s, t, u, h, K int32
	var L, v, w, x, N, O, l, c, d, n, y, z, i, A, j, P int32
	var B, C, D, E, Q, R, F, S, T, U, G, V int32
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if H == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4570(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 6 {
		goto e
	}
	v = h
	w = h
f:
	m.StepsLeft = b - 1
	x = Fn4570(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = v
	c = w
	d = x
	n = x
g:
	y = 16
	z = l + y
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = n + y
	j = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if z == A {
		goto h
	}
	P = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto i
	}
	B = j
j:
	m.StepsLeft = b - 1
	C = Fn6380(m, z, A, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto k
	}
	D = base.B2i32(uint32(j) < uint32(i)) - P
l:
	E = D
m:
	if c == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	F = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	G = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return E
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = h
	c = h
	d = 0
	n = O
	goto g
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I != 6 {
		v = e
		w = 0
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == e {
		goto n
	}
	o = 16
	p = e + o
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = k + o
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p == q {
		goto o
	}
	J = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto p
	}
	r = g
q:
	m.StepsLeft = b - 1
	s = Fn6380(m, p, q, r)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto r
	}
	t = base.B2i32(uint32(g) < uint32(f)) - J
s:
	u = t
t:
	m.StepsLeft = b
	return u
n:
	m.StepsLeft = b
	return 0
o:
	u = 0
	goto t
p:
	r = f
	goto q
r:
	t = s
	goto s
a:
	m.StepsLeft = b
	return 0
h:
	E = 0
	goto m
i:
	B = i
	goto j
k:
	D = C
	goto l
}
func Fn4597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, R, k, y, z, f, A, g, S, B, l, n, o, p, T int32
	var U, C, D, q, h, V, W, E, F, G, X, Y, r, c, d, s int32
	var H, I, i, J, j, Z, K, t, u, v, w, aa, ab, L, N, x int32
	var ac, ad, O, ae, af, ag, P, ah int32
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Q == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	h = Fn4570(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W == 6 {
		goto g
	}
	E = h
	F = h
h:
	m.StepsLeft = b - 1
	G = Fn4570(m, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = E
	c = F
	d = G
	s = G
i:
	H = 16
	I = r + H
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = s + H
	j = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if I == J {
		goto j
	}
	Z = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto k
	}
	K = j
l:
	t = I
	u = J
	v = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto n
	}
	w = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[136]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[136]))))
	if L == N {
		t = t + w
		u = u + w
		v = v - w
		goto m
	}
	x = L - N
d:
	if c == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return x
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = h
	c = h
	d = 0
	s = Y
	goto i
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R != 6 {
		E = e
		F = 0
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == e {
		goto o
	}
	y = 16
	z = e + y
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = k + y
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if z == A {
		goto p
	}
	S = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto q
	}
	B = g
r:
	l = z
	n = A
	o = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto t
	}
	p = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[136]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[136]))))
	if C == D {
		l = l + p
		n = n + p
		o = o - p
		goto s
	}
	q = C - D
e:
	m.StepsLeft = b
	return q
o:
	m.StepsLeft = b
	return 0
p:
	q = 0
	goto e
q:
	B = f
	goto r
t:
	q = base.B2i32(uint32(g) < uint32(f)) - S
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	x = 0
	goto d
k:
	K = i
	goto l
n:
	x = base.B2i32(uint32(j) < uint32(i)) - Z
	goto d
}
func Fn4604(m *base.Module, l0 float64, l1 int32) int32 {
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
	C = Fn4553(m, g, B, d+12, d, h, h, h)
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
	c = Fn4565(m, l0)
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
	s = Fn6380(m, q, g, r)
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
	Fn4827(m, c)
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
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, s, l, t, u, v, w, n, c, o int32
	var p, q, f, r, x, y, z, A, B int32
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
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if A&64 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[136]))))
	if k == s {
		d = d + 1
		goto a
	}
	l = e&-8 + 24
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn4873(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	n = 22
	c = v
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	o = 16
	p = c + o
	q = d - o
	if q != 0 {
		goto h
	}
i:
	f = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = l0 + f
	if uint32(r) < uint32(i) {
		goto k
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(p+e))) = uint8(z)
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	t = Fn4825(m, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 150
		c = t
		goto g
	}
f:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, p, h, q)
	goto i
k:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(y)
	f = f + 1
	goto j
c:
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = B + 1
	goto d
}
func Fn4632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, q, d, f, g, n, o, p, c, i, j, k, l, r, s, t int32
	var u, v, h int32
	e = 0
	q = m.G0
	d = q - 1024
	m.G0 = d
	if uint32(l3-l0) <= uint32(l2-1) {
		h = e
		goto a
	}
	f = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 1024 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f+d))) = l2 + 1
	f = f + 4
	goto b
a:
	m.G0 = d + 1024
	m.StepsLeft = a
	return h
c:
	g = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = g - 1
	if !(n < 0) {
		v = int32(*(*uint8)(unsafe.Add(b, uint32(g+(l1-1)))))
		*(*int32)(unsafe.Add(b, uint32(d+v<<2))) = g
		g = n
		goto d
	}
	o = l3
	p = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = o - p
	if uint32(c) < uint32(l0) {
		h = e
		goto a
	}
	i = l2
	j = c
	k = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto g
	}
	l = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if r == s {
		i = i - l
		j = j + l
		k = k + l
		goto f
	}
	if l0 == c {
		h = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	u = *(*int32)(unsafe.Add(b, uint32(d+t<<2)))
	o = c
	p = u
	goto e
g:
	h = c
	goto a
}
func Fn4659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn4400(m, 8573269, h, c+16, s, 8573162, h)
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
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
b:
	m.StepsLeft = a - 1
	k = Fn4661(m, l0, d, 0)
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
	Fn4827(m, d)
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
	q = Fn4661(m, c, p, 1)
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
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	d = f
	goto b
h:
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return k
}
func Fn4660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, f, E, F, G, o, p, q, r, ad, ae, H, I, s int32
	var af, ag, d, J, K, ah, L, N, O, t, u, v, w, ai, aj, P int32
	var Q, x, R, S, ak, c, h, al, k, am, l, an, n, ao, y, g int32
	var T, U, V, W, z, X, Y, Z, A, aa, ab, ap, i, e, aq, j int32
	var ar, ac, as, at, au int32
	if l1 == 0 {
		c = l0
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+260))
	f = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if B == f {
		goto f
	}
	d = B
	J = C
g:
	K = *(*int32)(unsafe.Add(a, uint32(J)+264))
	ah = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if d != ah {
		c = l0
		goto a
	}
	L = 16
	N = l0 + L
	O = K + L
	if N == O {
		goto h
	}
	t = N
	u = O
	v = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto j
	}
	w = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[136]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[136]))))
	if P == Q {
		t = t + w
		u = u + w
		v = v - w
		goto i
	}
	x = P - Q
d:
	if x != 0 {
		c = l0
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		c = l0
		goto a
	}
	S = R
k:
	ak = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c = ak
a:
	h = c + 16
	if h&3 == 0 {
		g = h
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if al == 0 {
		goto l
	}
	k = c + 17
	if k&3 == 0 {
		g = k
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if am == 0 {
		i = k
		goto c
	}
	l = c + 18
	if l&3 == 0 {
		g = l
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if an == 0 {
		i = l
		goto c
	}
	n = c + 19
	if n&3 == 0 {
		g = n
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ao == 0 {
		i = n
		goto c
	}
	y = c + 20
	if y&3 != 0 {
		i = y
		goto c
	}
	g = y
b:
	T = g - 5
	U = g - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	z = U + V
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = z
		goto m
	}
	Z = W
	A = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ap != 0 {
		Z = ab
		A = A + aa
		goto n
	}
	i = ab
c:
	e = i - h
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != aq {
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if at&64 == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return c
f:
	E = 16
	F = l0 + E
	G = D + E
	if F == G {
		goto s
	}
	o = F
	p = G
	q = f
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto u
	}
	r = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[136]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[136]))))
	if H == I {
		o = o + r
		p = p + r
		q = q - r
		goto t
	}
	s = H - I
e:
	if s == 0 {
		S = l1
		goto k
	}
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = ag
	J = af
	goto g
s:
	s = 0
	goto e
u:
	s = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto e
h:
	x = 0
	goto d
j:
	x = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
l:
	e = 0
	goto o
p:
	m.StepsLeft = b - 1
	j = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ac = j + 16
	if e != 0 {
		goto w
	}
x:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(e+ac))) = uint8(as)
	m.StepsLeft = b
	return j
v:
	m.StepsLeft = b
	return 0
w:
	base.MemoryCopy(m, ac, h, e)
	goto x
q:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	goto r
}
func Fn4668(m *base.Module, l0 int32, l1 int32) {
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if h&4 != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = base.B2i32(g == 1)
	m.StepsLeft = b - 1
	Fn4405(m, l0+88, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4405(m, l0+132, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4405(m, l0+44, 8, 157, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 10206340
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
func Fn4693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, O, e, u, v, w, l, x, P, Q, R, f, n, y, S int32
	var z, T, U, V, i, A, B, W, C, X, D, g, Y, E, o, p int32
	var Z, F, aa, ab, q, G, j, ac, ad, H, h, r, s, ae, I, af int32
	var ag, t, J, ah, ai, K, aj, ak, L, al, k, c int32
	d = 0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if N != 64 {
		c = d
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if O == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8487158, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	c = 1
	goto a
e:
	k = 6
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+260))
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if u == l {
		goto i
	}
	f = u
	n = v
j:
	y = *(*int32)(unsafe.Add(a, uint32(n)+264))
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if S == f {
		goto k
	}
	i = f
	A = n
l:
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	W = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if W != i {
		goto m
	}
	C = 16
	m.StepsLeft = b - 1
	X = Fn4594(m, e+C, i, B+C, i)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto n
	}
	D = 3
o:
	g = D
d:
	m.StepsLeft = b - 1
	Fn4774(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	switch g - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		c = d
		goto a
	default:
	}
	m.StepsLeft = b - 1
	K = Fn4691(m, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if ak&64 != 0 {
		goto r
	}
	L = 262
s:
	k = L
	goto b
i:
	x = 16
	m.StepsLeft = b - 1
	P = Fn4594(m, e+x, l, w+x, l)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		R = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = R
		n = Q
		goto j
	}
	g = 1
	goto d
k:
	z = 16
	m.StepsLeft = b - 1
	T = Fn4594(m, e+z, f, y+z, f)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		U = *(*int32)(unsafe.Add(a, _consts[6]))
		V = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = V
		A = U
		goto l
	}
	g = 2
	goto d
m:
	g = 0
	goto d
n:
	D = 0
	goto o
c:
	m.StepsLeft = b
	return 0
q:
	H = *(*int32)(unsafe.Add(a, _consts[138]))
	if H == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if h == 0 {
		c = d
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if s == r {
		t = r
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ae&64 != 0 {
		t = r
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	if I == 0 {
		goto t
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	t = base.B2i32(ag&2 == 0)
f:
	J = t
u:
	if J == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai + 1
	k = 262
	goto b
p:
	E = *(*int32)(unsafe.Add(a, _consts[138]))
	if E == 0 {
		c = d
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == o {
		q = o
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if Z&64 != 0 {
		q = o
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[138]))
	if F == 0 {
		goto v
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	q = base.B2i32(ab&2 == 0)
g:
	G = q
w:
	if G == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ac&64 != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	k = 262
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	G = base.B2i32(aa != 0)
	goto w
t:
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	J = base.B2i32(af != 0)
	goto u
r:
	L = 6
	goto s
}
func Fn4698(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, i, j, k, l, g, n, o, p, q, r, s, t int32
	var h, u, v, w int32
	_ = n
	e = 0
	if l0 == e {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch f - 68 {
	case 0:
		goto e
	case 1, 2:
		goto d
	case 3:
		goto f
	default:
	}
	if f != 132 {
		goto d
	}
	c = l0 + 12
	d = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(i) <= uint32(d) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4698(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = c + 4
	d = d + 1
	goto g
a:
	m.StepsLeft = a
	return
c:
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(h == 281)|base.B2i32(h == 542) != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, _consts[139])))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, _consts[140])))
	if v&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4367(m, 64, 8388628, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	Fn4700(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[5])) = q
	m.StepsLeft = a - 1
	Fn4699(m, 0, l0, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, _consts[5])) = s
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[5])) = l
	g = 0
	m.StepsLeft = a - 1
	n = Fn4697(m, g, l0, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		*(*int32)(unsafe.Add(b, _consts[5])) = p
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn4713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = *(*int32)(unsafe.Add(b, _consts[141]))
	m.StepsLeft = a - 1
	x = Fn4570(m, k)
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
	B = Fn4666(m, c)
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
	D = int32(*(*uint8)(unsafe.Add(b, _consts[142])))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if E != 20 {
		goto b
	}
	g = c + 16
	h = 8441550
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
	I = Fn4716(m, c)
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
	Fn4827(m, c)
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
	u = Fn4648(m, k)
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
	*(*uint8)(unsafe.Add(b, _consts[142])) = uint8(G)
	goto b
i:
	m.StepsLeft = a - 1
	Fn4365(m, 8192, 8514852, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = 11295016
	p = *(*int32)(unsafe.Add(a, _consts[143]))
	q = 11295020
	e = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[143])) = e
	f = e + 1
	*(*int32)(unsafe.Add(a, _consts[144])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = 11295024
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = c - 1
	g = Fn4874(m, s, f*20)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = g
	u = *(*int32)(unsafe.Add(a, _consts[144]))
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
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+64))
	j = x
c:
	*(*int32)(unsafe.Add(a, uint32(d-h))) = j
	m.StepsLeft = c - 1
	z = Fn408(m, 11294888, b)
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
func Fn4768(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn4658(m, c+16, 0)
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
	G = Fn4658(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8529977, c)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[136]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[136]))))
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
func Fn4836(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn4839(m, l0, c)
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
	Fn4824(m, 8502842)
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
	l = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[146])))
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
	w = Fn4837(m, l0, f)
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
	y = Fn4838(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return y
}
func Fn4890(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, c, n, A, B, f, C, o, p, h, D, E, F, G, q int32
	var r, s, t, e, i, g, u, v, H, w, x, j, y, k, z, I int32
	var J int32
	l = 2147483647
	if uint32(l) <= uint32(l0) {
		goto d
	}
	d = l0
e:
	c = *(*int32)(unsafe.Add(a, _consts[147]))
	n = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(d) < uint32(n) {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = d
	r = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if r != -1 {
		e = r
		goto b
	}
	if uint32(d) < 1073741825 {
		e = 200
		goto b
	}
	s = 1073741824
	if s < d {
		goto h
	}
	t = d + s
i:
	k = t
c:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = k
	z = 0
j:
	m.StepsLeft = b
	return z
k:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if uint32(d) < uint32(n-A<<21) {
		z = -1
		goto j
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c)+176))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = B ^ (f + 12) ^ C
	p = 16711935
	h = base.I32_rotr(o&p, int32(8)) | base.I32_rotr(o, int32(24))&p
	if h&2097151 != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D != h {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = h
	m.StepsLeft = b - 1
	Fn4829(m, c, f, 2097152)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = F - 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q = G - 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = q
	if uint32(d) < uint32(q) {
		goto m
	}
	goto g
a:
	m.StepsLeft = b
	return 0
b:
	i = base.I32_div_u_s(d, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(e)*base.I64_extend_i32_u(i))>>32)) != 0 {
		k = 2147483647
		goto c
	}
	g = 100
	u = base.I32_div_u_s(e, g)
	v = d - i*g
	H = base.I32_div_u_s((e-u*g)*v&65535, g)
	w = u*v + H
	x = w + e*i
	if uint32(x) < uint32(w) {
		goto n
	}
	j = x
o:
	if 2147483647 <= uint32(j) {
		goto p
	}
	y = j
q:
	k = y
	goto c
h:
	t = 2147483647
	goto i
n:
	j = -1
	goto o
p:
	y = 2147483647
	goto q
}
func Fn4955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn5030(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, k, l, g, e, h, f, i, n, t, u, o, v, d, p, q int32
	var w, x, y, r, j, s, z, A int32
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == 16 {
			break
		}
		j = l0 + c
		s = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
		*(*uint8)(unsafe.Add(b, uint32(j+16))) = uint8(s)
		z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
		A = s ^ z
		*(*uint8)(unsafe.Add(b, uint32(j+32))) = uint8(A)
		c = c + 1
		continue
		break
	}
	k = 0
	g = k
	h = k
	l = g
	e = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(e&255) <= 17 {
			f = 0
			i = l
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if f != 48 {
					n = l0 + f
					t = int32(*(*uint8)(unsafe.Add(b, uint32(i&255)+uint32(_consts[148]))))
					u = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
					o = t ^ u
					*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(o)
					f = f + 1
					i = o
					continue
				}
				break
				break
			}
			g = i + e
			h = e + 1
			l = g
			e = h
			continue
		}
		break
		break
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	d = 0
	p = v
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 16 {
			q = d + (l0 + 48)
			w = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
			x = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
			y = int32(*(*uint8)(unsafe.Add(b, uint32(x^p&255)+uint32(_consts[148]))))
			r = w ^ y
			*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(r)
			d = d + 1
			p = r
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn5052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn5060(m *base.Module, l0 int32, l1 int32) {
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
			Fn5049(m, l1, w, aO)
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
					Fn5054(m, l1)
					b = m.M
					a = m.StepsLeft
					y = x
				}
			}
			m.StepsLeft = a - 1
			Fn5049(m, l1, 128, y)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn5054(m, l1)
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
				Fn5049(m, l1, Z, aV)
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
						Fn5054(m, l1)
						b = m.M
						a = m.StepsLeft
						C = B
					}
				}
				m.StepsLeft = a - 1
				Fn5049(m, l1, 128, C)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn5054(m, l1)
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
							Fn5054(m, l1)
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
							Fn5052(m, l1, ab, i+c&-8, 0, c&7)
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
					Fn5054(m, l1)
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
					Fn5052(m, l1, au, e+d&-8, 0, d&7)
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
						Fn5052(m, l1, V, U, W, v)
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
func Fn5097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, g, d, p, i, q, r, s, j, e, h, k, t, l, f int32
	var u, v, w, x, y, z, n int32
	var B, C, A int64
	o = 0
	B = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+68)))
	C = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+64)))
	A = 32
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = base.I64_rotr(B|C<<(uint(A)%64)+base.I64_extend_i32_u(l2)<<3, A)
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	g = l2 + c
	if uint32(g) <= 31 {
		if l2 == 0 {
			n = g
		} else {
			base.MemoryCopy(m, l0+c+73, l1, l2)
			n = g
		}
	} else {
		d = g & 31
		if c != 0 {
			p = l0 + 73
			i = 32 - c
			if i != 0 {
				base.MemoryCopy(m, c+p, l1, i)
			} else {
			}
			q = i
			r = p
			s = 0
		} else {
			q = o
			r = o
			s = 1
		}
		e = s
		k = q
		l = r
		j = e
		h = k
		t = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if j == 0 {
				f = -32
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if f != 0 {
						u = *(*int32)(unsafe.Add(b, uint32(t+f+32)))
						v = 16711935
						*(*int32)(unsafe.Add(b, uint32(l0+f - -64))) = base.I32_rotr(u&v, int32(8)) | base.I32_rotr(u, int32(24))&v
						f = f + 4
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn5099(m, l0)
				b = m.M
				a = m.StepsLeft
				w = 32
				m.StepsLeft = a - 1
				Fn6378(m, l0+w, w)
				b = m.M
				a = m.StepsLeft
				e = 1
				j = e
				continue
			}
			x = h + 32
			if uint32(x) <= uint32(l2) {
				e = 0
				k = x
				l = l1 + h
				j = e
				h = k
				t = l
				continue
			}
			break
			break
		}
		y = l0 + 73
		if d != 0 {
			base.MemoryCopy(m, y, l1+h, d)
		} else {
		}
		z = 32 - d
		if z != 0 {
			base.MemoryFill(m, y+d, int32(0), z)
		} else {
		}
		n = d
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+72)) = uint8(n)
	m.StepsLeft = a
	return
}
func Fn5104(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
				Fn5106(m, l0, i)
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
func Fn5148(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, k, l, v, d, c, g, w, P, Q, R, S, T, U, V, W int32
	var e, x, f, X, y, n, Y, z, o, Z, A, p, aa, B, q, ab int32
	var C, r, ac, D, E, ad, s, F, ae, G, H, i, af, t, ag, ah int32
	var h, I, J, ai, K, L, N, aj int32
	var j, O int64
	u = 0
	base.MemoryFill(m, l0, u, int32(88))
	if l1 == u {
		goto a
	}
	k = 8510750
	l = 4
	v = 0
	d = 5381
	c = v
	g = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = l + g
	if 8 <= uint32(w) {
		goto l
	}
	f = k - g
	switch w - 1 {
	case 0:
		goto m
	case 1:
		C = d
		r = f
		goto c
	case 2:
		goto n
	case 3:
		A = d
		p = f
		goto d
	case 4:
		goto o
	case 5:
		y = d
		n = f
		goto e
	case 6:
		goto p
	default:
		s = d
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = F + (ae|s)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto s
	}
	i = H + F
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if af != s|-2147483648 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ag != l {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn6380(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		h = i
		goto f
	}
b:
	G = i + 12
	goto r
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	m.StepsLeft = b
	return
t:
	j = int64(*(*int32)(unsafe.Add(a, uint32(K))))
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j - 4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j + 6983438078262162902
	O = j + 7046029288634856825
	goto g
a:
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6983438078262162902
	O = 7046029288634856825
	goto g
u:
	if h == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I == 10 {
		goto v
	}
	K = h
	L = I
w:
	if L == 4 {
		goto t
	}
	N = 0
	m.StepsLeft = b - 1
	Fn6150(m, N, 8192, 8564680, N)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto x
	}
	goto a
l:
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))))
	e = 33
	x = 8
	d = P + (Q+(R+(S+(T+(U+(V+(W+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + x
	g = g - x
	goto k
h:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	s = ad + D*33
	goto q
c:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	D = ac + C*33
	E = r + 1
	goto h
i:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	C = ab + B*33
	r = q + 1
	goto c
d:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	B = aa + A*33
	q = p + 1
	goto i
j:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	A = Z + z*33
	p = o + 1
	goto d
e:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	z = Y + y*33
	o = n + 1
	goto j
p:
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))))
	y = X + d*33
	n = k - g + 1
	goto e
m:
	D = d
	E = f
	goto h
n:
	B = d
	q = f
	goto i
o:
	z = d
	o = f
	goto j
f:
	goto u
s:
	h = 0
	goto f
v:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	K = J + 8
	L = ai
	goto w
x:
	m.StepsLeft = b
	return
}
func Fn5159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, l, e, n, g, J, d, o, f, K, L, p, N, O, P, k int32
	var q, Q, R, i, h, r, s, t, u, v, S int32
	var w, T, j, U, V, x, y, W, X, z, Y, A, Z, aa, ab, c int64
	var B, C, D, E, F, G, H int64
	_ = O
	I = m.G0
	l = -64
	e = I + l
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if n != 0 {
		g = n
	} else {
		g = l1 - l
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(w) {
		J = m.G0
		d = J + -64
		m.G0 = d
		o = 64
		base.MemoryCopy(m, e, l1, o)
		f = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if uint32(o) <= uint32(f) {
			K = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			*(*int32)(unsafe.Add(a, uint32(d))) = K
			L = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			p = l1 + 256
			N = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			O = Fn5165(m, e, d, L, p, int32(uint32(f-1)>>6), g, N)
			a = m.M
			b = m.StepsLeft
			P = *(*int32)(unsafe.Add(a, uint32(l1)+512))
			q = p + P + -64
		} else {
			k = 64 - f
			if k != 0 {
				base.MemoryCopy(m, d, l1+f+448, k)
			} else {
			}
			if f != 0 {
				base.MemoryCopy(m, k+d, l1+256, f)
			} else {
			}
			q = d
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		m.StepsLeft = b - 1
		Fn5172(m, e, q, g+Q-7)
		a = m.M
		b = m.StepsLeft
		m.G0 = d - -64
		T = *(*int64)(unsafe.Add(a, uint32(l1)+528))
		R = m.G0
		i = R - 16
		m.G0 = i
		j = T * -7046029288634856825
		h = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != 64 {
				r = g + 11 + h
				s = 8
				U = *(*int64)(unsafe.Add(a, uint32(r+s)))
				t = e + h
				V = *(*int64)(unsafe.Add(a, uint32(t+s)))
				x = U ^ V
				y = 0
				W = *(*int64)(unsafe.Add(a, uint32(r)))
				X = *(*int64)(unsafe.Add(a, uint32(t)))
				z = W ^ X
				m.StepsLeft = b - 1
				Fn6422(m, i, x, y, z, y)
				a = m.M
				b = m.StepsLeft
				Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
				j = Y ^ x*z + j
				h = h + 16
				continue
			}
			break
			break
		}
		m.G0 = i + 16
		A = (int64(uint64(j)>>37) ^ j) * 1609587791953885689
		c = int64(uint64(A)>>32) ^ A
	} else {
		u = l1 + 256
		v = base.I32_wrap_i64(w)
		S = *(*int32)(unsafe.Add(a, uint32(l1)+516))
		if S != 0 {
			Z = *(*int64)(unsafe.Add(a, uint32(l1)+544))
			m.StepsLeft = b - 1
			aa = Fn5162(m, u, v, Z, 10409856)
			a = m.M
			b = m.StepsLeft
			c = aa
		} else {
			m.StepsLeft = b - 1
			ab = Fn5162(m, u, v, 0, g)
			a = m.M
			b = m.StepsLeft
			c = ab
		}
	}
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = c<<(uint(B)%64) | c&C<<(uint(D)%64) | (c&E<<(uint(F)%64) | c&G<<(uint(H)%64)) | (int64(uint64(c)>>(uint(H)%64))&G | int64(uint64(c)>>(uint(F)%64))&E | (int64(uint64(c)>>(uint(D)%64))&C | int64(uint64(c)>>(uint(B)%64))))
	m.G0 = e - -64
	m.StepsLeft = b
	return
}
func Fn5204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5236(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, f, s, t, u, v, w, g, d, h, i, x, e, j int32
	var y, z, A, B, k, C, D, E, F, G, l, H, I, J, n, K int32
	var o, L, p int32
	_ = u
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5235(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = l0 - 12
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4265(m, c, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 16
	d = c - g
	h = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	i = 8
	x = *(*int32)(unsafe.Add(a, uint32(l0-i)))
	*(*int32)(unsafe.Add(a, uint32(c-i))) = x
	e = c - 12
	m.StepsLeft = b - 1
	j = Fn5210(m, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, k, C, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+36))
	m.StepsLeft = b - 1
	n = Fn4880(m, 1, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-4))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if o == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if p == 0 {
		goto b
	}
	base.MemoryCopy(m, n, o, p)
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	t = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	u = Fn498(m, t, 8398755, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5211(m, l, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b
	return c
}
func Fn5252(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[158]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	b = Fn4884(m, (k-int32(uint32(l^-1)>>30)&1)<<4+48)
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
	e = Fn4407(m)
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
	Fn4269(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10206340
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
func Fn5302(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, h, o, p, i, q, r, s, t, u, e, v, w int32
	var f, x, d, y, j, z, g, A, B int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 2 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if e&1 != 0 {
		goto g
	}
	f = e
h:
	if f != 0 {
		g = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	d = Fn4433(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	g = d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4471(m, A, g, 303)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	if h != 0 {
		goto j
	}
k:
	i = 0
	m.StepsLeft = b - 1
	Fn4371(m, i, 8410174, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = *(*int32)(unsafe.Add(a, _consts[159]))
	if o == p {
		goto d
	}
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto d
g:
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v+e)))
	f = w
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(z+j))) = d
	g = d
	goto c
}
func Fn5349(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn5348(m, c, f)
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
	Fn4546(m, C)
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
	Fn659(m)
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
	Fn4371(m, h, 8410174, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	if q == r {
		goto a
	}
	goto h
f:
	v = *(*int32)(unsafe.Add(a, _consts[159]))
	i = 0
	m.StepsLeft = b - 1
	w = Fn519(m, v, i, 8477704, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5380(m *base.Module, l0 int32, l1 int32) {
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
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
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
	t = *(*int32)(unsafe.Add(a, _consts[159]))
	if s == t {
		goto i
	}
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
f:
	h = 0
	goto g
h:
	c = h - f
	m.StepsLeft = b - 1
	d = Fn4873(m, c&-8+24)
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
func Fn5405(m *base.Module, l0 int32, l1 int32) {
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
	Fn4551(m, l1)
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
	Fn659(m)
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
	Fn4371(m, g, 8410174, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[159]))
	if o == p {
		goto b
	}
	goto l
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8451958, h)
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
	w = Fn702(m, c, u, v)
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
func Fn5435(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, D, g, h, p, E, F, q, G, r, d, s, H int32
	var I, i, j, J, t, k, u, e, f, K, v, L, N, w, l, x int32
	var n, o, y, O, P, Q, z, R, S, T, U, V int32
	_ = H
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	C = Fn698(m, B, 8532791, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if h == 0 {
		goto h
	}
	r = h + 88
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto i
	}
	i = s
j:
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(J|i)<<2)))
	if t == -1 {
		goto c
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == d {
		n = k
		goto d
	}
	e = k
	f = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(K != i) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != L {
		goto e
	}
	m.StepsLeft = b - 1
	N = Fn6380(m, f+16, d+16, v)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		n = e
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == -1 {
		goto c
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != d {
		e = l
		f = x
		goto k
	}
	n = l
d:
	o = n
l:
	if o == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if O&4 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	if p != 0 {
		goto o
	}
p:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8410174, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = *(*int32)(unsafe.Add(a, _consts[159]))
	if E == F {
		goto a
	}
	goto p
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g-24))))
	if Q == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(g-32)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, R, 2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
i:
	m.StepsLeft = b - 1
	H = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = I
	goto j
c:
	o = 0
	goto l
m:
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P != h {
		goto f
	}
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, c, o, p, q, f, r, s, g, h, t, i, d int32
	var u, v, j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	l = Fn707(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	c = Fn4850(m)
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
func Fn5444(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn698(m, G, 8532791, c)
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
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(K+s)))
	if t != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn700(m, e)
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
	T = Fn6380(m, h+16, d+16, y)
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
	Fn5442(m, U, V, l1)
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
	Fn4371(m, r, 8410174, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = *(*int32)(unsafe.Add(a, _consts[159]))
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
	O = Fn4386(m, d)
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
func Fn5446(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, e, d, g, p, q, h, r, s, i, t, u, v int32
	var w, x, j, y, z, f, A, B, C, k, D int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if d == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s&268435539 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if i != 0 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if u != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	y = Fn707(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A | 256
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != 0 {
		goto h
	}
	k = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	m.StepsLeft = b - 1
	Fn4547(m, c)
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
c:
	m.StepsLeft = b - 1
	Fn659(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	if g != 0 {
		goto j
	}
k:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8410174, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, _consts[159]))
	if p == q {
		goto a
	}
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t&1 | 2
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(e-32)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
l:
	j = 3
	goto m
h:
	k = 3
	goto i
}
func Fn5464(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, E, c, n, F, G, o, H, p, I, q, J, r, i, K, s int32
	var e, L, t, u, j, k, v, w, N, O, x, f, y, g, z, P int32
	var d, Q, R, S, T, U, V, W, h, X, Y, A, B, C, D, Z int32
	_ = R
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if c == l {
		goto f
	}
	p = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != p {
		goto g
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 8 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c != e {
		goto h
	}
	d = s
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q < 0 {
		goto j
	}
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if U&64 != 0 {
		goto l
	}
	h = d
m:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	if n != 0 {
		goto n
	}
o:
	o = 0
	m.StepsLeft = b - 1
	Fn4371(m, o, 8410174, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, _consts[159]))
	if F == G {
		goto b
	}
	goto o
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn661(m, B, D, A, 0, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	q = 1
	m.StepsLeft = b - 1
	Fn660(m, q, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	A = r
	B = p
	C = l
	D = r
	goto e
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = Y + 16
	B = 3
	C = i
	D = 1
	goto e
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto p
	}
	x = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(f == c)
	if f == c {
		g = y
		goto c
	}
	if f != 0 {
		x = f
		goto q
	}
	g = y
c:
	z = g
r:
	if z == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	d = P
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if t == 0 {
		goto s
	}
	u = t + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = u - 1
	v = 0
	w = base.B2i32(k != v)
	if k == v {
		g = w
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+288))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	if O != c {
		u = k
		j = j + 4
		goto t
	}
	g = w
	goto c
s:
	z = 0
	goto r
j:
	m.StepsLeft = b - 1
	R = Fn4279(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T < 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	V = Fn4273(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = W
	goto m
}
func Fn5469(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, c, g, o, p, h, q, r, s, t, e, f int32
	var u, v, i, w, x, y, z, A, B, C, D, E, F int32
	_ = E
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	e = 0
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if uint32(u) <= uint32(f) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+292))
	i = v + e
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	y = Fn3121(m, w, x, 6)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5277(m, y, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+292))
	D = *(*int32)(unsafe.Add(a, uint32(C+e)))
	m.StepsLeft = b - 1
	E = Fn4437(m, B, D, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = e + 8
	f = f + 1
	goto f
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8410174, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = *(*int32)(unsafe.Add(a, _consts[159]))
	if o == p {
		goto b
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
}
func Fn5480(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[159]))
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
	e = Fn4873(m, d&-8+24)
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
func Fn5529(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, r, H, l, I, J, K, L, N, n, O, d int32
	var P, i, Q, j, R, s, k, S, o, e, t, u, v, w, p, x int32
	var y, z, q, A, B, T, g, f, h, U, C, V int32
	_ = L
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	F = Fn698(m, E, 8532791, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	l = Fn4403(m, 11202132, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4547(m, n+32)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if d&3 == 0 {
		e = d
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if P == 0 {
		goto f
	}
	i = d + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 0 {
		g = i
		goto c
	}
	j = d + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		g = j
		goto c
	}
	s = 3
	k = d + s
	if k&s == 0 {
		e = k
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if S == 0 {
		g = k
		goto c
	}
	o = d + 4
	if o&3 != 0 {
		g = o
		goto c
	}
	e = o
b:
	t = e - 5
	u = e - 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	p = u + v
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = p
		goto g
	}
	z = w
	q = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if T != 0 {
		z = B
		q = q + A
		goto h
	}
	g = B
c:
	f = g - d
i:
	m.StepsLeft = b - 1
	h = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	if f != 0 {
		goto j
	}
k:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(r-16))) = l
	*(*int64)(unsafe.Add(a, uint32(r-12))) = 0
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	K = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	L = Fn519(m, K, 0, 8400421, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
f:
	f = 0
	goto i
j:
	base.MemoryCopy(m, C, d, f)
	goto k
}
func Fn5534(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	j = *(*int32)(unsafe.Add(a, _consts[161]))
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
	Fn5318(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	D = Fn4437(m, B, C, c)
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
	Fn659(m)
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
	Fn4371(m, i, 8410174, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	if q == r {
		goto b
	}
	goto d
	goto d
}
func Fn5543(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, r, J, s, i, K, L, j, N, O, P, Q int32
	var t, d, R, k, S, l, T, u, n, U, o, e, v, w, x, y int32
	var p, z, A, B, q, C, D, V, g, f, h, W, E, X int32
	_ = P
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	H = Fn698(m, G, 8532791, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H == -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s = 11292156
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if i == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	L = Fn6386(m, K, J+16)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		s = i
		goto e
	}
	j = i + 8
g:
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d&3 == 0 {
		e = d
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if R == 0 {
		goto i
	}
	k = d + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if S == 0 {
		g = k
		goto b
	}
	l = d + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T == 0 {
		g = l
		goto b
	}
	u = 3
	n = d + u
	if n&u == 0 {
		e = n
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if U == 0 {
		g = n
		goto b
	}
	o = d + 4
	if o&3 != 0 {
		g = o
		goto b
	}
	e = o
a:
	v = e - 5
	w = e - 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	y = v + x
	p = w + x
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = p
		goto j
	}
	B = y
	q = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	D = B + C
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if V != 0 {
		B = D
		q = q + C
		goto k
	}
	g = D
b:
	f = g - d
l:
	m.StepsLeft = b - 1
	h = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	E = h + 16
	if f != 0 {
		goto m
	}
n:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(r-16))) = j
	*(*int64)(unsafe.Add(a, uint32(r-12))) = 0
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	j = 0
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	P = Fn519(m, O, 0, 8400416, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto d
i:
	f = 0
	goto l
m:
	base.MemoryCopy(m, E, d, f)
	goto n
}
func Fn5552(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, T, U, A, V, W, X, Y, Z, aa, ab, ac, c, B, p int32
	var q, r, C, ad, s, j, D, f, t, E, F, u, v, w, G, ae int32
	var x, k, H, g, y, I, J, af, h, z, l, K, L, N, O, P int32
	var Q, R, i, n, o, ag, ah, ai, aj, ak, e, al, am, an int32
	var ao, ap int64
	_ = X
	S = m.G0
	d = S - 112
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A-24))))
	if V != 10 {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if Z == 0 {
		goto g
	}
h:
	c = d + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c))) = -1167088121787636991
	B = 32
	p = A - B
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = r + B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad + base.B2i32(uint32(C) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	j = 64 - s
	if uint32(q) < uint32(j) {
		goto i
	}
	D = d + 48
	if j != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1494(m, c, D)
	a = m.M
	b = m.StepsLeft
	f = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f+63) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1494(m, c, p+f)
	a = m.M
	b = m.StepsLeft
	f = f - -64
	goto l
a:
	m.G0 = d + 112
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	W = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	X = Fn498(m, W, 8410726, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	aa = Fn1476(m, 11297269, 16, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == -1 {
		goto a
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, _consts[162])) = uint8(ac)
	goto h
n:
	u = 11297269
	v = 16
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = w + 128
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae + base.B2i32(uint32(G) < uint32(w)) + 0
	x = int32(uint32(w)>>3) & 63
	k = 64 - x
	if uint32(v) < uint32(k) {
		goto o
	}
	H = d + 48
	if k != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1494(m, c, H)
	a = m.M
	b = m.StepsLeft
	g = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(g+63) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1494(m, c, u+g)
	a = m.M
	b = m.StepsLeft
	g = g - -64
	goto r
c:
	F = q - t
	if F != 0 {
		goto t
	}
u:
	goto n
i:
	t = 0
	E = s
	goto c
j:
	base.MemoryCopy(m, s+D, p, j)
	goto k
m:
	t = f
	E = 0
	goto c
t:
	base.MemoryCopy(m, c+E+28, p+t, F)
	goto u
v:
	af = m.G0
	h = af - 16
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = 16711935
	K = 8
	L = 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = base.I32_rotr(z&l, K) | base.I32_rotr(z, L)&l
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.I32_rotr(N&l, K) | base.I32_rotr(N, L)&l
	O = 56
	P = int32(uint32(z)>>3) & 63
	if uint32(P) < uint32(O) {
		goto w
	}
	Q = 120
x:
	m.StepsLeft = b - 1
	Fn1491(m, c, 9216784, Q-P)
	a = m.M
	b = m.StepsLeft
	R = 8
	m.StepsLeft = b - 1
	Fn1491(m, c, h+R, R)
	a = m.M
	b = m.StepsLeft
	i = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 20 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn6378(m, c, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 16
	m.StepsLeft = b - 1
	e = Fn4852(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ap
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	goto a
d:
	J = v - y
	if J != 0 {
		goto A
	}
B:
	goto v
o:
	y = 0
	I = x
	goto d
p:
	base.MemoryCopy(m, x+H, u, k)
	goto q
s:
	y = g
	I = 0
	goto d
A:
	base.MemoryCopy(m, c+I+28, u+y, J)
	goto B
w:
	Q = O
	goto x
z:
	n = d + i
	o = c + i
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = int32(uint32(ai) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(ak)
	i = i + 4
	goto y
}
func Fn5558(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[159]))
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
	e = Fn4873(m, d&-8+24)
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
func Fn5561(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn4406(m)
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
	z = Fn232(m, c, i, e, y)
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
	E = Fn4451(m, j, c)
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
	Fn659(m)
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
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8410174, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	if q == r {
		goto a
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto a
h:
	m.StepsLeft = b - 1
	C = Fn4439(m, j, k, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5573(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, F, u, G, e, c, H, f, I, g, J, v, w, j, k int32
	var x, y, K, L, z, h, A, i, B, N, l, C, O, n, o, p int32
	var q, r, P, D, E, Q, R, s, S, T int32
	d = 0
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != t {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[163]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto g
	}
	l = c
h:
	C = 1
	if l == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 3
	o = e
	p = C
	q = O + 16
	r = 0
c:
	m.StepsLeft = b - 1
	Fn661(m, n, p, q, r, o)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	D = f - 32
	E = f - 12
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if Q != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f-8))) = 3
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	T = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(E))) = T
	m.StepsLeft = b
	return
f:
	u = 1
	m.StepsLeft = b - 1
	Fn660(m, u, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		n = t
		o = d
		p = d
		q = d
		r = 0
		goto c
	}
d:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if g == c {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto k
	}
	z = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(h == c)
	if h == c {
		i = A
		goto b
	}
	if h != 0 {
		z = h
		goto l
	}
	i = A
b:
	B = i
m:
	if B != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[163]))
	l = N
	goto h
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto n
	}
	w = v + 1
	j = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		i = y
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+288))
	L = *(*int32)(unsafe.Add(a, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto o
	}
	i = y
	goto b
n:
	B = 0
	goto m
i:
	n = 9
	o = e
	p = C
	q = d
	r = 18
	goto c
j:
	m.StepsLeft = b - 1
	Fn4547(m, D)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn5583(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[159]))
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
	e = Fn4873(m, d&-8+24)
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
func Fn5595(m *base.Module, l0 int32) {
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
	Fn4547(m, l0-32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4261(m, l0)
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
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4827(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn5483(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn5326(m, c)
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
	Fn4827(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn5325(m, c)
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
	Fn6405(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
j:
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn5641(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn4284(m, c)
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
	i = Fn4409(m, J+1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4471(m, i, e, 303)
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
	d = *(*int32)(unsafe.Add(b, _consts[164]))
	if f != d {
		goto i
	}
	x = d
j:
	m.StepsLeft = a - 1
	Fn5597(m, x, 8491599, 7, i, n)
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
	Fn659(m)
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
	C = Fn4282(m, c)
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
	H = Fn4433(m, e)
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
	w = 11297532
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
	w = 11297528
	goto p
}
func Fn5645(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn5601(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	C = Fn698(m, B, 8465502, c+16)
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
	Fn5644(m, f)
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
	F = Fn5601(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn5646(m, f, F)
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
	V = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	W = Fn519(m, V, 0, 8491117, c)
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
	L = *(*int32)(unsafe.Add(b, _consts[129]))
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
	Fn5615(m, d, f)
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
func Fn5647(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn5601(m, r)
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
	H = *(*int32)(unsafe.Add(a, _consts[129]))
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
	Fn659(m)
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
	Fn5615(m, c, r)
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
func Fn5713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, d, q, r, s, t, h, u, v, c, w, e, x, i, y int32
	var j, z, k, l, A, B, C, D, n, E, o, f int32
	m.StepsLeft = b - 1
	Fn5714(m, l0)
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
	Fn4547(m, l)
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
func Fn5758(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, j, w, p, x, y, z, A, B, C, D, E, F, G, H int32
	var q, f, k, l, I, h, r, g, J, n, o, s, t, d, i, K int32
	var L, u, e, N, O, P, Q, R int32
	_, _, _ = G, O, Q
	v = m.G0
	c = v - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(j-48)))
	if w == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	z = Fn698(m, y, 8532791, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j-39))))
	if B&1 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k <= 47 {
		goto g
	}
h:
	h = f + 16
	r = c + 28
	g = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = base.B2i32(J == 45)
	o = int32(*(*int8)(unsafe.Add(a, uint32(h+n))))
	if base.B2i32(o == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		e = g
		goto a
	}
	s = l - n
	t = 10
	if base.B2i32(t < s)|base.B2i32(s == t)&base.B2i32(51 <= o) != 0 {
		e = g
		goto a
	}
	d = o - 48
	i = n + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	if l == i {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	u = (L - 48) & 255
	if 9 < uint32(u) {
		e = g
		goto a
	}
	d = d*10 + u
	i = i + 1
	goto i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	p = 0
	m.StepsLeft = b - 1
	Fn4371(m, p, 8508962, p)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = *(*int32)(unsafe.Add(a, _consts[166]))
	m.StepsLeft = b - 1
	G = Fn519(m, F, 0, 8568060, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto b
d:
	m.StepsLeft = b - 1
	Q = Fn4459(m, q, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
g:
	if k != 45 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((I-58)&255) < 246 {
		goto d
	}
	goto h
k:
	if e == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	O = Fn4462(m, q, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto b
a:
	goto k
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 45 {
		goto l
	}
	if d < 0 {
		e = g
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0 - d
	goto m
}
func Fn5761(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn698(m, s, 8465502, d)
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
	Fn4466(m, E)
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
	Fn4371(m, i, 8508962, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8534163, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[167]))
	m.StepsLeft = b - 1
	z = Fn498(m, y, 8488864, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[167]))
	m.StepsLeft = b - 1
	C = Fn498(m, B, 8488814, 0)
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
func Fn5831(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, F, k, G, H, s, I, J, d, K, c, L, l, N, n, O int32
	var t, o, P, p, h, u, v, w, x, q, y, z, A, r, B, C int32
	var Q, i, e, j, R, D, S, T, U, V, W, X, E, Y, f int32
	g = 0
	F = m.G0
	k = F - 16
	m.G0 = k
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G != 0 {
		f = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch H {
	case 0, 2:
		goto e
	case 1:
		goto f
	default:
		f = g
	}
a:
	m.G0 = k + 16
	m.StepsLeft = b
	return f
f:
	J = 47
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(J)
	m.StepsLeft = b - 1
	d = Fn5810(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = l0 - -64
	if c&3 == 0 {
		h = c
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == 0 {
		goto g
	}
	l = c + 1
	if l&3 == 0 {
		h = l
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if N == 0 {
		i = l
		goto d
	}
	n = c + 2
	if n&3 == 0 {
		h = n
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O == 0 {
		i = n
		goto d
	}
	t = 3
	o = c + t
	if o&t == 0 {
		h = o
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if P == 0 {
		i = o
		goto d
	}
	p = c + 4
	if p&3 != 0 {
		i = p
		goto d
	}
	h = p
c:
	u = h - 5
	v = h - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	q = v + w
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = q
		goto h
	}
	A = x
	r = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q != 0 {
		A = C
		r = r + B
		goto i
	}
	i = C
d:
	e = i - c
j:
	if d == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	U = Fn4400(m, d+16, T, k+15, 1, c, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		f = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	E = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	f = g
	goto a
e:
	s = 0
	m.StepsLeft = b - 1
	Fn4371(m, s, 8500381, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		f = -1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	e = 0
	goto j
k:
	m.StepsLeft = b - 1
	j = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	D = j + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(S)
	f = g
	goto a
l:
	base.MemoryCopy(m, D, c, e)
	goto m
}
func Fn5856(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, d, G, H, I, J, K, p, q, r, L, N, O int32
	var i, P, j, Q, s, k, R, l, e, t, u, v, w, n, x, y int32
	var z, o, A, B, S, g, f, h, T, C, U int32
	D = m.G0
	c = D - 4096
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d-4148)))
	if G != 1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d-4152)))
	if H != 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d-4104))))
	if I == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	J = Fn5831(m, d-4168)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J == -1 {
		goto e
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(d-4156)))
	if p == 0 {
		goto h
	}
	r = p
i:
	m.StepsLeft = b - 1
	L = Fn1382(m, r+16, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L == 0 {
		goto f
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O == 0 {
		goto j
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Q == 0 {
		g = j
		goto b
	}
	s = 3
	k = c + s
	if k&s == 0 {
		e = k
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R == 0 {
		g = k
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		g = l
		goto b
	}
	e = l
a:
	t = e - 5
	u = e - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto k
	}
	z = w
	o = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S != 0 {
		z = B
		o = o + A
		goto l
	}
	g = B
b:
	f = g - c
m:
	m.StepsLeft = b - 1
	h = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	if f != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(U)
e:
	m.G0 = c + 4096
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto e
	}
d:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(d-4152)))
	if q == 0 {
		goto f
	}
	r = q
	goto i
j:
	f = 0
	goto m
n:
	base.MemoryCopy(m, C, c, f)
	goto o
}
func Fn5883(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, d, g, q, h, r, e, i, c, s, t, j, u, k, v int32
	var l, w, x, y, z, A, B, C, f, D, E, n, F int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 4128
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto c
	}
	e = d - 4168
	i = d - 4096
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	w = Fn5884(m, e, l, l, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if D&64 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	m.StepsLeft = b - 1
	Fn5879(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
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
c:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8500381, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b - 1
	Fn5879(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = d - 4088
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	m.StepsLeft = b
	return
h:
	j = 6
	goto i
e:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	z = Fn3031(m, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5885(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
f:
	n = 6
	goto g
}
func Fn5913(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn698(m, o, 8465502, c)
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
	Fn5878(m, g, e)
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
	w = Fn5880(m, g, e)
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
	Fn5879(m, e)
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
	Fn4371(m, f, 8500381, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn668(m, 1, 8564229, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = 11298168
	u = *(*int32)(unsafe.Add(a, _consts[168]))
	j = 1
	*(*int32)(unsafe.Add(a, _consts[168])) = u + j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	d = c + 16
	m.StepsLeft = b - 1
	Fn3107(m, i, l1 - -64, v, d, j, c+32, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = -1
	x = 11298168
	y = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[168])) = y - 1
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
		q = 8463158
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
	F = Fn656(m, h)
	a = m.M
	b = m.StepsLeft
	e = F
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn4373(m, 8508281, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, d)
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
	q = 8477279
	goto d
i:
	e = 8481381
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = E + 16
	goto c
}
func Fn5943(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn5933(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, d)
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
	Fn4530(m, c)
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
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5954(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn698(m, x, 8389056, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == -1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[168]))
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
	Fn4371(m, s, 8503150, s)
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
	Fn4547(m, c+8)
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
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, n, o, p, c, e, q, d, r, j, s, t, u, f, v int32
	var g, w, x, y, z, h, A, B, k, C, D, E int32
	var F int64
	i = 11296552
	l = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[170])) = l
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
	k = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	C = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (C - k) >> 4
	m.StepsLeft = b - 1
	D = Fn4286(m, l0)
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
	j = *(*int32)(unsafe.Add(a, _consts[170]))
	s = *(*int32)(unsafe.Add(a, _consts[171]))
	if j == s {
		goto e
	}
	f = j
f:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	v = *(*int32)(unsafe.Add(a, _consts[170]))
	g = v + 16
	*(*int32)(unsafe.Add(a, _consts[170])) = g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[171]))
	if x == g {
		goto g
	}
	h = g
h:
	F = *(*int64)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = F
	B = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = B + 16
b:
	c = c + (n<<1&8 ^ 24)
	e = e - 1
	goto c
e:
	m.StepsLeft = b - 1
	Fn4543(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[170]))
		f = u
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4543(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[170]))
	h = z
	goto h
}
func Fn6016(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, f, n, o, g, p, q, r, s, t, u, v int32
	var w, d, x, h, y, z, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _, _, _ = r, y, E, L
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 24
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	g = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	r = Fn4451(m, g, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	v = Fn4409(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = o
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn4451(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn4286(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn4494(m, G, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	L = Fn4451(m, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = d + 8
	m.StepsLeft = b - 1
	y = Fn4451(m, x, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if A != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d = C
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto g
}
func Fn6037(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, p, q, r, j, s, t, u, v, w, x, y, z, d, g int32
	var f, k, A, l, B, h, C, i, n, D, o, E int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4286(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto c
	}
	j = e - 16
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if 0 <= t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	v = Fn6034(m, j, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = y
	g = z
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4466(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	k = d + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A != 0 {
		goto f
	}
	o = f
g:
	d = d + (x<<1&8 ^ 24)
	g = g - 1
	f = o
	goto d
f:
	l = 4
	B = *(*int32)(unsafe.Add(a, uint32(d+l)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(e-12)))
	i = C + f<<(uint(l)%32)
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if n&65280 != 0 {
		goto h
	}
i:
	o = f + 1
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	goto i
}
func Fn6050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, k, l, n, o, e, p, q, r, s, t, c, u, g int32
	var v, w, x, d, y, h, z, A, B, C int32
	var D, E int64
	_ = r
	if l1 == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn6046(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	if o != 0 {
		goto b
	}
	e = l
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) <= uint32(e) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = t + e<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if u != 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w != 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = E
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4371(m, f, 8394584, f)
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
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = k
	goto e
f:
	q = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	r = Fn498(m, q, 8491150, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = D
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn4546(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn6083(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn4406(m)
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
	Fn717(m, l0, 8520443, 4, l1)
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
	Fn717(m, l0, 8389915, 8, g)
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
func Fn6128(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, d, s, t, u, h, v, w, x, e, i int32
	var y, j, k, f, g, l, z, A, B, C, D, E int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	q = Fn698(m, p, 8519168, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 34, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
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
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if j == 0 {
		goto b
	}
	k = 0
	f = k
	g = k
	l = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(g) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	A = *(*int32)(unsafe.Add(a, uint32(z+f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn6127(m, i, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	f = f + 4
	g = g + 1
	l = D
	goto f
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = x
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	h = Fn6126(m, t, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6129(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn698(m, n, 8519168, c)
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
	Fn666(m, 1, 34, d)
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
	i = Fn4406(m)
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
	Fn6127(m, i, z)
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
	h = Fn6126(m, r, s)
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
func Fn6151(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn698(m, j, 8465502, d)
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
	e = Fn4564(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4852(m)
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
	A = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	r = int32(*(*uint16)(unsafe.Add(a, _consts[174])))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(r)
	m.StepsLeft = b - 1
	s = Fn316(m, c, e, 16)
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
	Fn4827(m, c)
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
	Fn4827(m, e)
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
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, f, e, k, l, g, b int32
	var h, i int64
	j = m.G0
	d = j - 32
	m.G0 = d
	switch l1 - 1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 28
b:
	b = -1
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	l = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, k&4095)
	a = m.M
	c = m.StepsLeft
	g = l & 65535
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = g
	goto b
d:
	m.StepsLeft = c - 1
	f = Fn6235(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto g
	}
	h = *(*int64)(unsafe.Add(a, uint32(d)+16))
	i = h & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if base.B2i32(h&16386 == 0) == 0 {
		goto h
	}
	if base.B2i32(i == 0) == 0 {
		goto i
	}
	b = e | 134217728
	goto a
c:
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[55])) = f
	goto b
h:
	if base.B2i32(i == 0) != 0 {
		b = e | 67108864
		goto a
	}
	b = e | 335544320
	goto a
i:
	b = e | 268435456
	goto a
f:
	b = 0
	goto a
}
func Fn6251(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn6245(m, l0, d+12, 28076588, 28076592, 1)
	a = m.M
	b = m.StepsLeft
	h = -1
	if e == h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	r = m.G0
	c = r - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn6239(m, e, 1, q, c+32)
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
	j = Fn6235(m, e, c+8)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = 2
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
	*(*int32)(unsafe.Add(a, _consts[55])) = 44
	k = h
	goto k
d:
	*(*int32)(unsafe.Add(a, _consts[55])) = 28
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[55])) = i
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[55])) = j
	goto a
g:
	l = 16384
	goto h
i:
	n = l
	goto j
}
func Fn6282(m *base.Module, l0 int32) int32 {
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
func Fn6302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, t, u, e, h, v, w, f, j, c, x, O, k, P, l, Q int32
	var y, n, R, p, g, z, A, B, C, q, D, E, F, r, G, H int32
	var S, i, I, J, K, L, s, o, T, U, V, d int32
	if l0 == 14 {
		goto f
	}
	u = 65535
	e = l0 & u
	h = l0 >> 16
	if base.B2i32(e != u)|base.B2i32(5 < h) == 0 {
		goto g
	}
	f = 8593637
	switch h - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		d = f
	case 3:
		goto j
	case 4:
		goto k
	}
a:
	m.StepsLeft = a
	return d
f:
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	if N != 0 {
		goto l
	}
	t = 8537784
m:
	m.StepsLeft = a
	return t
l:
	t = 8559568
	goto m
g:
	v = *(*int32)(unsafe.Add(b, uint32(l1+h<<2)))
	if v != 0 {
		goto n
	}
	w = 8542104
o:
	m.StepsLeft = a
	return w
n:
	w = v + 8
	goto o
e:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if T == 0 {
		d = o
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1+h<<2)))
	m.StepsLeft = a - 1
	V = Fn6301(m, o, U)
	b = m.M
	a = m.StepsLeft
	d = V
	goto a
d:
	if e != 0 {
		goto p
	}
	s = j
q:
	if h == 1 {
		d = s
		goto a
	}
	o = s
	goto e
k:
	if 3 < uint32(e) {
		d = f
		goto a
	}
	j = 10456016
	goto d
j:
	if e == 0 {
		o = f
		goto e
	}
	d = f
	goto a
i:
	if 49 < uint32(e) {
		d = f
		goto a
	}
	j = 10455696
	goto d
h:
	if 1 < uint32(e) {
		d = f
		goto a
	}
	j = 10455680
	goto d
p:
	c = j
	x = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if O == 0 {
		goto s
	}
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if P == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Q == 0 {
		i = l
		goto c
	}
	y = 3
	n = c + y
	if n&y == 0 {
		g = n
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if R == 0 {
		i = n
		goto c
	}
	p = c + 4
	if p&3 != 0 {
		i = p
		goto c
	}
	g = p
b:
	z = g - 5
	A = g - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	q = A + B
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = q
		goto t
	}
	F = C
	r = q
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	S = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if S != 0 {
		F = H
		r = r + G
		goto u
	}
	i = H
c:
	I = i - c
v:
	J = 1
	K = I + c + J
	L = x - J
	if L != 0 {
		c = K
		x = L
		goto r
	}
	s = K
	goto q
s:
	I = 0
	goto v
}
func Fn6334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, q, k, c, l, n, o, p, r, s, b int32
	var d int32
	e = 0
	if l0 == e {
		d = e
		goto c
	}
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[175]))
	if h != 0 {
		goto e
	}
	i = 28076628
	*(*int32)(unsafe.Add(a, _consts[175])) = i
	j = i
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		b = 1
		goto b
	}
	k = f - 194
	if 50 < uint32(k) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[176])))
	l = 6
	if base.B2i32(c<<(uint(l1*l-l)%32) < 0)&base.B2i32(uint32(l1) <= 3) != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	o = int32(uint32(n) >> 3)
	if 7 < uint32(o-16|(o+c>>26)) {
		goto a
	}
	p = n - 128 | c<<6
	if 0 <= p {
		b = 2
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if 63 < uint32(r-128) {
		goto a
	}
	if 0 <= p<<6 {
		b = 3
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if 63 < uint32(s-128) {
		goto a
	}
	b = 4
b:
	d = b
c:
	return d
a:
	*(*int32)(unsafe.Add(a, _consts[55])) = 25
	b = -1
	goto b
d:
	d = base.B2i32(g != 0)
	goto c
e:
	j = h
	goto f
}
func Fn6349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, g, ae, af, ag, y, z, A, ah, h, n, ai, B, C, D, E int32
	var o, F, p, i, j, k, G, aj, H, I, J, f, ak, K, L, N int32
	var al, O, q, P, Q, am, R, r, s, S, an, t, T, U, ao, ap int32
	var d, V, aq, e, u, ar, W, c, X, as, v, w, at, au, av, Y int32
	var Z, aa, aw, ab, ac, ax, ay, l, az, x int32
	_, _, _, _ = ak, au, aw, az
	ad = 8519534
	g = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	if ae == g&255 {
		goto e
	}
	af = 8519535
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	if ag == g&255 {
		i = af
		j = 3
		goto a
	}
	y = 2
	z = 8519536
	A = g & 255
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if base.B2i32(A == ah)|1 == 0 {
		goto f
	}
	F = z
	p = y
g:
	if p == 0 {
		goto h
	}
	i = F
	j = p
a:
	k = i
	G = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g&255 == aj {
		goto j
	}
	H = 1
	I = G - H
	if I != 0 {
		k = k + H
		G = I
		goto i
	}
h:
	J = 0
k:
	if J == 0 {
		goto l
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ak = base.B2i32(f == 114)
	if f == 114 {
		goto m
	}
	K = 268435456
n:
	L = 43
	m.StepsLeft = b - 1
	N = Fn6385(m, l1, L)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if al == L {
		goto o
	}
	O = 0
p:
	if O != 0 {
		goto q
	}
	q = K
r:
	P = 120
	m.StepsLeft = b - 1
	Q = Fn6385(m, l1, P)
	a = m.M
	b = m.StepsLeft
	am = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if am == P {
		goto s
	}
	R = 0
t:
	if R != 0 {
		goto u
	}
	r = q
v:
	if f == 114 {
		goto w
	}
	s = r | 4096
x:
	if f == 119 {
		goto y
	}
	S = s
z:
	an = m.G0
	t = an - 16
	m.G0 = t
	m.StepsLeft = b - 1
	T = Fn6245(m, l0, t+12, 28076588, 28076592, 1)
	a = m.M
	b = m.StepsLeft
	U = -1
	if T == U {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	ap = Fn6241(m, T, ao, S|base.B2i32(f == 97))
	a = m.M
	b = m.StepsLeft
	d = ap
B:
	m.G0 = t + 16
	if d < 0 {
		x = 0
		goto b
	}
	V = 0
	aq = m.G0
	e = aq - 32
	m.G0 = e
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	m.StepsLeft = b - 1
	ar = Fn6379(m, 8519534, u, 4)
	a = m.M
	b = m.StepsLeft
	if ar == V {
		goto C
	}
	W = 0
	m.StepsLeft = b - 1
	c = Fn6404(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == W {
		l = W
		goto c
	}
	X = 0
	base.MemoryFill(m, c, X, int32(112))
	m.StepsLeft = b - 1
	as = Fn6384(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	if as == X {
		goto D
	}
	w = V
E:
	m.StepsLeft = b - 1
	at = Fn6384(m, l1, 101)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto F
	}
	Y = u
G:
	if Y&255 == 97 {
		goto H
	}
	ac = w
I:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if ac&8 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ax = Fn6249(m, d)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3874
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3875
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3876
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3877
	m.StepsLeft = b - 1
	ay = Fn6360(m, c)
	a = m.M
	b = m.StepsLeft
	l = ay
c:
	m.G0 = e + 32
	if l != 0 {
		x = l
		goto b
	}
	m.StepsLeft = b - 1
	az = Fn6233(m, d)
	a = m.M
	b = m.StepsLeft
	x = 0
b:
	m.StepsLeft = b
	return x
e:
	i = ad
	j = 4
	goto a
f:
	h = z
	n = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	B = ai ^ A*16843009
	C = -2139062144
	if (16843008-B|B)&C != C {
		i = h
		j = n
		goto a
	}
	D = 4
	E = h + D
	o = n - D
	if 3 < uint32(o) {
		h = E
		n = o
		goto J
	}
	F = E
	p = o
	goto g
j:
	J = k
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[55])) = 28
	m.StepsLeft = b
	return 0
m:
	K = 67108864
	goto n
o:
	O = N
	goto p
q:
	q = 335544320
	goto r
s:
	R = Q
	goto t
u:
	r = q | 16384
	goto v
w:
	s = r
	goto x
y:
	S = s | 32768
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[55])) = 44
	d = U
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[55])) = 28
	l = 0
	goto c
D:
	if u == 114 {
		goto K
	}
	v = 4
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = v
	goto E
K:
	v = 8
	goto L
F:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	m.StepsLeft = b - 1
	au = Fn6219(m, d, 2, e+16)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Y = av
	goto G
H:
	Z = 0
	m.StepsLeft = b - 1
	aa = Fn6219(m, d, 3, Z)
	a = m.M
	b = m.StepsLeft
	if aa&1 == Z {
		goto M
	}
N:
	ab = w | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = ab
	goto I
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa | 1
	m.StepsLeft = b - 1
	aw = Fn6219(m, d, 4, e)
	a = m.M
	b = m.StepsLeft
	goto N
}
func Fn6359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, o, p, q, n, x, r, y, s, g, z, A, B, t, C int32
	var e, D, u, h, E, v, F, G, i, j, k, d, H, f, w, I int32
	l = 0
	c = l1 * l2
	o = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = p - 1 | p
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = n
	x = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = n + x
	r = 0
e:
	if r != 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = y
f:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(s-g) < uint32(c) {
		goto g
	}
	if c == 0 {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if C < t {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	e = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+(l0+c)-1))))
	if D == 10 {
		goto i
	}
	u = e - 1
	if c+u != 0 {
		e = u
		goto h
	}
	i = l0
	j = g
	k = 0
	d = c
b:
	if d != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = H + d
	f = d + k
a:
	if c == f {
		goto l
	}
	I = base.I32_div_u_s(f, l1)
	m.StepsLeft = b
	return I
c:
	s = o
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q | 32
	r = -1
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = A
		goto a
	}
m:
	m.StepsLeft = b
	return 0
i:
	h = e + c
	E = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	v = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	if uint32(v) < uint32(h) {
		f = v
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	i = l0 + h
	j = G
	k = h
	d = 0 - e
	goto b
j:
	base.MemoryCopy(m, j, i, d)
	goto k
l:
	if l1 != 0 {
		goto n
	}
	w = 0
o:
	m.StepsLeft = b
	return w
n:
	w = l2
	goto o
}
func Fn6428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, t, H, u, I, v, d, c, J, j, e, K, w, x, k, l int32
	var y, z, L, N, A, f, B, g, C, O, h, D, P, Q, R, S int32
	var n, E, T, o, p, q, r, s, U, F, V, G, W, X, Y, Z int32
	var aa, ab int32
	i = 0
	t = 1
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H != t {
		goto e
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(b, uint32(l3)))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J == 8 {
		goto f
	}
	n = c
g:
	E = 1
	if n == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = E
	p = 3
	q = d
	r = T + 16
	s = 0
c:
	m.StepsLeft = a - 1
	Fn661(m, p, o, r, s, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(b, uint32(l2)))
	if F != 0 {
		goto j
	}
	G = V
k:
	m.StepsLeft = a - 1
	W = Fn707(m, l1, G)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto l
	}
m:
	m.StepsLeft = a
	return
e:
	u = 1
	m.StepsLeft = a - 1
	Fn660(m, u, u)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		v = 0
		o = v
		p = t
		q = i
		r = i
		s = v
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		h = j
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if e == c {
		h = j
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if K&1 != 0 {
		goto n
	}
	A = e
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto b
	}
	if f != 0 {
		A = f
		goto o
	}
	g = B
b:
	C = g
p:
	if C == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)))
	h = O
d:
	D = h - 8
	P = *(*int32)(unsafe.Add(b, uint32(D)))
	if P != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	Fn1116(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
q:
	S = *(*int32)(unsafe.Add(b, uint32(l3)))
	n = S
	goto g
n:
	w = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if w == 0 {
		goto r
	}
	x = w + 1
	k = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = x - 1
	y = 0
	z = base.B2i32(l != y)
	if l == y {
		g = z
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(e)+288))
	N = *(*int32)(unsafe.Add(b, uint32(L+k)))
	if N != c {
		x = l
		k = k + 4
		goto s
	}
	g = z
	goto b
r:
	C = 0
	goto p
h:
	o = E
	p = 9
	q = d
	r = i
	s = 18
	goto c
j:
	G = F
	goto k
l:
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	Z = *(*int32)(unsafe.Add(b, uint32(D)))
	m.StepsLeft = a - 1
	aa = Fn958(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Y-8))) = aa
	goto m
}
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, d, f, q, r, s, j, e, t, k, g, l, u, h, n int32
	var v, w, x, i, y, z, A, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= 127 {
		goto f
	}
	s = base.I32_rem_u_s(d, l3)
	j = 12
	e = l4 + s*j + j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == d {
		g = e
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != 0 {
		e = l4 + k*12
		goto g
	}
	g = 0
h:
	if g == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(z)
b:
	c = c + 4
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return o
j:
	o = 15
	goto c
e:
	m.StepsLeft = b
	return 0
a:
	goto j
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(d)
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		o = 1
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(h+n) {
		goto a
	}
	if h != 0 {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+n, l, h)
	goto l
}
func Fn6460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, v, f, w, g, h, x, y, d, z, A, B, C, i, j, k int32
	var l, n, o, p, D, c, E, q, F, G, H, r, I, s, t, J int32
	var K, u, L int32
	e = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != e {
		goto c
	}
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 9 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(b, _consts[13]))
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
	m.StepsLeft = a - 1
	Fn661(m, n, p, 0, l, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	F = Fn3032(m, c, 14, q, q)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto k
	}
	s = 2
	if l2 != 0 {
		goto l
	}
	t = 1
m:
	m.StepsLeft = a - 1
	J = Fn3032(m, c, 14, t, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto n
	}
	u = 3
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	m.StepsLeft = a - 1
	Fn2956(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn660(m, f, f)
	b = m.M
	a = m.StepsLeft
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
	m.StepsLeft = a
	return
d:
	y = *(*int32)(unsafe.Add(b, _consts[62]))
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[64]))
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8493847, 0)
	b = m.M
	a = m.StepsLeft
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
	m.StepsLeft = a - 1
	Fn2956(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn6150(m, r, 2, 8577917, r)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
l:
	t = s
	goto m
n:
	u = s
	goto o
}
func Fn6472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3623(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = 11295328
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
	Fn4546(m, z)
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
func Fn6479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, e, n, i, x, y, z, o, A, B, C, f, p, D, E, R int32
	var q, j, F, g, r, G, H, k, s, t, I, J, S, u, l, K int32
	var h, v, L, N, c, w, d, T, O, U, V, W, X, P int32
	Q = m.G0
	e = Q - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	i = 16711935
	x = 8
	y = 24
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = base.I32_rotr(n&i, x) | base.I32_rotr(n, y)&i
	z = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = base.I32_rotr(z&i, x) | base.I32_rotr(z, y)&i
	o = 10353872
	A = 56
	B = int32(uint32(n)>>3) & 63
	if uint32(B) < uint32(A) {
		C = A
	} else {
		C = 120
	}
	f = C - B
	p = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	D = 3
	E = p + f<<(uint(D)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = E
	R = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = R + base.B2i32(uint32(E) < uint32(p)) + int32(uint32(f)>>29)
	q = int32(uint32(p)>>(uint(D)%32)) & 63
	j = 64 - q
	if uint32(f) < uint32(j) {
		r = 0
		G = q
	} else {
		F = l1 + 40
		if j != 0 {
			base.MemoryCopy(m, q+F, o, j)
		} else {
		}
		m.StepsLeft = a - 1
		Fn5035(m, l1, F)
		b = m.M
		a = m.StepsLeft
		g = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn5035(m, l1, o+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		r = g
		G = 0
	}
	H = f - r
	if H != 0 {
		base.MemoryCopy(m, l1+G+40, o+r, H)
	} else {
	}
	k = 8
	s = e + k
	t = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	I = 64
	J = t + I
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = J
	S = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = S + base.B2i32(uint32(J) < uint32(t)) + 0
	u = int32(uint32(t)>>3) & 63
	l = I - u
	if uint32(k) < uint32(l) {
		v = 0
		L = u
	} else {
		K = l1 + 40
		if l != 0 {
			base.MemoryCopy(m, u+K, s, l)
		} else {
		}
		m.StepsLeft = a - 1
		Fn5035(m, l1, K)
		b = m.M
		a = m.StepsLeft
		h = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(k) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn5035(m, l1, s+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		v = h
		L = 0
	}
	N = k - v
	if N != 0 {
		base.MemoryCopy(m, l1+L+40, s+v, N)
	} else {
	}
	c = l0
	w = int32(uint32(l2+3) >> 2)
	d = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if w != 0 {
			T = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(T)
			O = 1
			U = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+O))) = uint8(U)
			V = *(*int32)(unsafe.Add(b, uint32(d)))
			W = int32(uint32(V) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(W)
			X = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(X)
			P = 4
			c = c + P
			w = w - O
			d = d + P
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
