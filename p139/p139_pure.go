package p139

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p133"
	"unsafe"
)

func Fn41(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = 1
	if uint32(l0) <= uint32(c) {
		goto b
	}
	d = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e = Fn24568(m, d)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto c
	}
	m.StepsLeft = a
	return e
b:
	d = c
	goto a
d:
	m.StepsLeft = a - 1
	Fn40(m, 8721078, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn129(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g int32
	m.StepsLeft = b - 1
	Fn127(m, l0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d&65280 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn150(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, e, l, n, o int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn147(m, l0+16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn148(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+48))
	k = *(*int32)(unsafe.Add(b, uint32(d)+68))
	*(*int32)(unsafe.Add(b, uint32(d)+68)) = k + 1
	e = *(*int32)(unsafe.Add(b, uint32(c)+48))
	l = *(*int32)(unsafe.Add(b, uint32(e)+64))
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn151(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, l, n, o, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn147(m, l0+16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn148(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+48))
	k = *(*int32)(unsafe.Add(b, uint32(d)+64))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	e = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	e = 2
	goto e
}
func Fn181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	return
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k int32
	var l int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if c&1 != 0 {
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		h = *(*int32)(unsafe.Add(a, uint32(g+c)))
		e = h
	} else {
		e = c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = i + l1
	m.StepsLeft = b - 1
	Fn4702(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b
	return
}
func Fn223(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var g, a, d, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	a = g
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		d = *(*int32)(unsafe.Add(b, uint32(a)+128))
		if d != 0 {
			a = d
			continue
		}
		break
		break
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+140))
	if e != 0 {
		f = 0
		*(*int32)(unsafe.Add(b, uint32(e)+140)) = f
		*(*int32)(unsafe.Add(b, uint32(a)+140)) = f
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(a)+140)) = l0
	*(*int32)(unsafe.Add(b, uint32(l0)+140)) = a
	m.StepsLeft = c
	return a
}
func Fn247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, e, n, d, f, g, h, i, o, p, q, r, j int32
	_ = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn230(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if e != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if f != 0 {
		d = f
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if g != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	i = d
g:
	o = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn224(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if r != 0 {
		goto h
	}
	j = -1
i:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
c:
	i = e
	goto g
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
	goto f
h:
	j = 0
	goto i
}
func Fn248(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, g, n, d, h, i, j, e, o, p, q, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn230(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+128))
	if l == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+140))
	if g == 0 {
		goto d
	}
	e = g
e:
	o = *(*int32)(unsafe.Add(b, uint32(e)+48))
	if o != 0 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn224(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
b:
	m.StepsLeft = a
	return f + 56
a:
	m.StepsLeft = a
	return 0
c:
	f = c
	goto b
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+128))
	d = n
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+128))
	if h != 0 {
		d = h
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+140))
	if i != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = d
	e = d
	goto e
g:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(i)+140)) = j
	*(*int32)(unsafe.Add(b, uint32(d)+140)) = j
	goto h
}
func Fn276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+19)))
	if f&d != 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 0
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4521(m, 1, 8842452, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn335(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, e, g int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	if l1 == 2 {
		d = 57624112
	} else {
		d = 57529248
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)))
	*(*int32)(unsafe.Add(c, _consts[2])) = e
	m.StepsLeft = a - 1
	Fn4624(m, e, 154, b+12)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn344(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, f, l, n, o, p, e, q, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(j)
	d = c + 15
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	f = Fn4556(m, k, l0, l1)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		if d != 0 {
			n = 1
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
		} else {
		}
		o = *(*int32)(unsafe.Add(a, uint32(l)+20))
		e = o
	} else {
		if d != 0 {
			p = 0
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p)
		} else {
		}
		e = 0
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	m.G0 = c + 16
	if e != 0 {
		g = e
	} else {
		g = q
	}
	if r != 0 {
		h = g
	} else {
		h = 0
	}
	m.StepsLeft = b
	return h
}
func Fn364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h int32
	_ = e
	d = m.G0
	a = d - 32
	m.G0 = a
	m.StepsLeft = b - 1
	e = Fn4823(m, l2, a+28, a+24, 0)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l1
	g = *(*int32)(unsafe.Add(c, uint32(a)+24))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = g
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8688881, a)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
}
func Fn380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b&512 == 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+l1<<2)))
	e = base.B2i32(f != 0)
d:
	return e
a:
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(b&128 == c) != 0 {
		e = 1
		goto d
	}
	goto b
c:
	return 0
}
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, n, o, p, w, x, g, h, y, q, i, r, d, e, z int32
	var s, A, B, t, j, u, k, v, C, l int32
	_ = w
	if l0 != l4 {
		l = l4
		goto a
	}
	c = l1
	f = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		l = l4
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n != 0 {
		goto f
	}
g:
	c = c + 4
	f = f - 1
	goto e
a:
	m.StepsLeft = a
	return l
h:
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	l = C
	goto a
f:
	o = n + 88
	p = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if p == 0 {
		goto i
	}
	g = p
j:
	h = *(*int32)(unsafe.Add(b, uint32(o)+16))
	y = *(*int32)(unsafe.Add(b, uint32(o)+12))
	q = *(*int32)(unsafe.Add(b, uint32(h+(y|g)<<2)))
	if q == -1 {
		goto b
	}
	i = q + h
	r = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if r == l3 {
		k = i
		goto c
	}
	d = i
	e = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(z != g) != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	A = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if s != A {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn24543(m, e+16, l3+16, s)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		k = d
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if t == -1 {
		goto b
	}
	j = t + h
	u = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if u != l3 {
		d = j
		e = u
		goto k
	}
	k = j
c:
	v = k
l:
	if v != 0 {
		goto h
	}
	goto g
i:
	m.StepsLeft = a - 1
	w = Fn4540(m, l3)
	b = m.M
	a = m.StepsLeft
	x = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	g = x
	goto j
b:
	v = 0
	goto l
}
func Fn399(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, _consts[5]))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn4617(m, d, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	Fn549(m, 8509385, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, h, o, i, j, c, d, e, f, p, q, k, l, g, r int32
	if l0&32 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = 36
	if n&h != h {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if o == 11 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4519(m, 128, 8503501, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
c:
	i = l2 + 16
	j = 8459691
	if i == j {
		goto f
	}
	c = i
	d = j
	e = 11
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto h
	}
	f = 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[6]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[6]))))
	if k == l {
		c = c + f
		d = d + f
		e = e - f
		goto g
	}
	g = k - l
b:
	if g == 0 {
		goto a
	}
	goto d
f:
	g = 0
	goto b
h:
	g = 0
	goto b
e:
	m.StepsLeft = a
	return
}
func Fn420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, e, g, h, i, j, k int32
	_ = j
	f = m.G0
	b = f - 32
	m.G0 = b
	if l2 != 0 {
		goto b
	}
	d = 2
c:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	e = 1
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3<<8 | e
	g = *(*int32)(unsafe.Add(c, _consts[7]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = h
	m.StepsLeft = a - 1
	j = Fn422(m, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return
b:
	d = 3
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn424(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h, i, j int32
	_ = i
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(c, uint32(b))) = l2
	d = 1
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3<<8 | d
	f = *(*int32)(unsafe.Add(c, _consts[7]))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = g
	m.StepsLeft = a - 1
	i = Fn422(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn428(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, i, l, j, n, d, e, o, p, q, r, s, t, u, v, f int32
	var w, x, y, z, A, b, g, h int32
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	i = Fn4556(m, k, l0, l1)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	j = Fn429(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	if j != 0 {
		h = j
		goto d
	}
	if l1&-2 != 4 {
		h = 0
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 4 {
		goto h
	}
	f = 0
	if d|32 != 102 {
		b = f
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if w|32 != 97 {
		b = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if x|32 != 108 {
		b = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if y|32 != 115 {
		b = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if z|32 != 101 {
		b = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	b = A
a:
	g = b
e:
	h = g
d:
	m.StepsLeft = c
	return h
f:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c
	return l
g:
	m.StepsLeft = c
	return 0
h:
	e = 0
	if d != 78 {
		goto i
	}
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o|32 != 117 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if p|32 != 108 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if q|32 != 108 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	g = r
	goto e
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if s|32 != 114 {
		b = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if t|32 != 117 {
		b = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if u|32 != 101 {
		b = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	g = v
	goto e
i:
	if base.B2i32(d == 84)|base.B2i32(d == 116) != 0 {
		goto c
	}
	if d != 110 {
		b = e
		goto a
	}
	goto j
b:
	if d != 84 {
		b = e
		goto a
	}
	goto c
	goto c
}
func Fn478(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn730(m, e, 8836234, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = a + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	i = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn479(m, l1, h, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn514(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i, j, k, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	g = Fn730(m, f, 8851131, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	j = Fn4557(m, 57530296, i)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = d
	goto c
d:
	d = 3
	goto e
}
func Fn599(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f int32
	var g int64
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	c = Fn597(m, 24)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 64
	g = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	m.StepsLeft = b
	return c
}
func Fn600(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	c = Fn597(m, 24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = 64
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if f&d != 0 {
		e = 6
	} else {
		e = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	m.StepsLeft = a
	return c
}
func Fn679(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, d, f, a, g, h, i int32
	_ = h
	e = l0
	d = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*uint16)(unsafe.Add(c, uint32(a)+9)) = uint16(d)
	*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(e)
	*(*uint8)(unsafe.Add(c, uint32(a)+11)) = uint8(d)
	g = *(*int32)(unsafe.Add(c, _consts[12]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = g
	m.StepsLeft = b - 1
	h = Fn434(m, 57530228, a+8)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn689(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, e, b, g, h, i, j int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c == 10 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
		e = d + 8
		b = f
	} else {
		e = l0
		b = c
	}
	if b == 0 {
		return 8620815
	}
	if b == 8 {
		g = *(*int32)(unsafe.Add(a, uint32(e)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+16))
		i = *(*int32)(unsafe.Add(a, uint32(h)+4))
		return i + 16
	}
	j = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[13])))
	return j
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, g, k, e, l, h, n, o, p, q, f, i, r int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != 1 {
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if l == 1 {
			f = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
			if n&252 != 204 {
				f = e
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[15]))
				p = *(*int32)(unsafe.Add(a, uint32(h)+16))
				q = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
				f = q
			}
		}
		i = f
	} else {
		i = g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	m.StepsLeft = b - 1
	Fn701(m, l0, i, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if f&d != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4519(m, l2, 8803283, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn777(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if e&1 == 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn4519(m, 2, 8393189, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if f&d == 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4519(m, l2, 8803250, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn24363(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if f&1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, a, c int32
	b = m.G0
	a = b + -64
	m.G0 = a
	c = 48
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = c
	base.MemoryFill(m, b+-48, int32(0), c)
	*(*int32)(unsafe.Add(d, _consts[16])) = 52
	m.G0 = a - -64
	return -1
}
func Fn859(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, f, h, c, i, j, d int32
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == e {
		d = e
	} else {
		m.StepsLeft = b - 1
		f = Fn4556(m, g, 8705312, 27)
		a = m.M
		b = m.StepsLeft
		if f == 0 {
			d = e
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
			if h != 6 {
				d = e
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(f)))
				i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
				if i&64 != 0 {
					d = c
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
					d = c
				}
			}
		}
	}
	m.StepsLeft = b
	return d
}
func Fn910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var g, b, h, c, d, e, f int32
	m.StepsLeft = a - 1
	g = Fn24556(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b = Fn24544(m, l1, 92, g+1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn24556(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn24544(m, l1, 47, h+1)
	a = m.StepsLeft
	d = 0
	if base.B2i32(b == 0)|base.B2i32(c == d) == d {
		if uint32(c) < uint32(b) {
			e = b
		} else {
			e = c
		}
		m.StepsLeft = a
		return e + 1
	}
	if b != 0 {
		m.StepsLeft = a
		return b + 1
	}
	if c != 0 {
		f = c + 1
	} else {
		f = l1
	}
	m.StepsLeft = a
	return f
}
func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, i, j, e, k, l, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 == 11 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn3183(m, e, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = k
d:
	m.StepsLeft = a
	return f
a:
	d = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if g == d {
		f = d
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn4626(m, h, i, 303)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -2
}
func Fn958(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, f, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn4986(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4986(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int64
	var f, g, h int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if b == c {
		goto a
	}
	if b < c {
		goto b
	}
	g = 1
c:
	h = g
d:
	return h
a:
	d = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if d == e {
		h = 0
		goto d
	}
	if d < e {
		goto e
	}
	f = 1
f:
	return f
e:
	f = -1
	goto f
b:
	g = -1
	goto c
}
func Fn1008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c int64
	var d, e int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if uint64(b-2147483648) <= 18446744069414584319 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	c = b
c:
	e = base.I32_wrap_i64(c)
d:
	return e
a:
	d = 0
	if l1 == d {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	c = f
	goto c
}
func Fn1018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, i, j, d, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c&(c-1) == 0 {
		goto a
	}
	d = c
	h = e
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d + 1
	m.StepsLeft = a
	return h + d<<4
a:
	if c != 0 {
		goto c
	}
	f = 16
d:
	m.StepsLeft = a - 1
	g = Fn5035(m, e, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = j
	h = g
	goto b
c:
	f = c << 5
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn1019(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if 9223372035 < uint64(l1) {
		return 10
	}
	if 999999999 < uint32(l2) {
		return 11
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	b = 0
	c = (base.B2i32(l2 != b) | base.B2i32(l1 != 0)) & l3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(c)
	return b
}
func Fn1024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, p, g, h, b, i, j, c, d int32
	var k, l, n, o int64
	e = 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if p == e {
		goto d
	}
	if f&1 != 0 {
		d = e
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(n) < uint64(o) {
		c = -1
		goto a
	}
	if uint64(o) < uint64(n) {
		c = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < uint32(j) {
		c = -1
		goto a
	}
	c = base.B2i32(uint32(j) < uint32(i))
a:
	d = c
c:
	return d
d:
	if f&1 == 0 {
		d = -1
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(k) < uint64(l) {
		b = -1
		goto b
	}
	if uint64(l) < uint64(k) {
		b = 1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) < uint32(h) {
		b = -1
		goto b
	}
	b = base.B2i32(uint32(h) < uint32(g))
b:
	return b
}
func Fn1059(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, f, g, i, j int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		e = d - 32
		if int32(1)<<(uint(e)%32)&57345 != 0 {
			f = base.B2i32(uint32(e) <= 15)
		} else {
			f = 0
		}
		if f|base.B2i32(d == 9) != 0 {
			g = c + 1
			*(*int32)(unsafe.Add(b, uint32(l0))) = g
			c = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	i = Fn1069(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return i
}
func Fn1073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var a, d, e, g, c int32
	a = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 15
	if a == 0 {
		c = d
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if e == 0 {
		c = d
		goto a
	}
	if l0&255 != e {
		goto c
	}
	g = *(*int32)(unsafe.Add(f, uint32(a+4)))
	c = g
a:
	m.StepsLeft = b
	return c
c:
	a = a + 8
	goto b
}
func Fn1085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, C, n, o, i, j, p, q, D, E, r, e, s, f, t int32
	var d, F, u, v, k, l, w, x, G, H, y, g, z, h, A, I int32
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if B != 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[17]))
	if l1 == c {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 != 0 {
		goto d
	}
	r = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(e == c)
	if e == c {
		f = s
		goto b
	}
	if e != 0 {
		r = e
		goto e
	}
	f = s
b:
	t = f
f:
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[18]))
	if l1 == d {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if F&1 != 0 {
		goto g
	}
	y = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(g == d)
	if g == d {
		h = z
		goto c
	}
	if g != 0 {
		y = g
		goto h
	}
	h = z
c:
	A = h
i:
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4521(m, 1, 8503446, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if n == 0 {
		goto k
	}
	o = n + 1
	i = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = o - 1
	p = 0
	q = base.B2i32(j != p)
	if j == p {
		f = q
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		o = j
		i = i + 4
		goto l
	}
	f = q
	goto b
k:
	t = 0
	goto f
g:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if u == 0 {
		goto m
	}
	v = u + 1
	k = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = v - 1
	w = 0
	x = base.B2i32(l != w)
	if l == w {
		h = x
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	H = *(*int32)(unsafe.Add(b, uint32(G+k)))
	if H != d {
		v = l
		k = k + 4
		goto n
	}
	h = x
	goto c
m:
	A = 0
	goto i
j:
	m.StepsLeft = a
	return 0
}
func Fn1092(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, n, o, p, q, F, r, G, H, s, i int32
	var I, c, d, t, J, j, u, v, K, w, L, x, y, f, g, z int32
	var k, A int32
	var l, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (B-int32(uint32(C^-1)>>30)&1)<<4+72)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	h = e + 24
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = e + 56
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	A = z - k
	if A != 0 {
		f = f + k
		g = g + k
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	c = i
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = L
	x = 16
	y = c + x
	if y != i+q {
		c = y
		d = d + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn1098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, c, d, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	h = e + 16
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	r = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = L
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn1105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if c != 8 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if d != 8 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	g = *(*int32)(unsafe.Add(b, uint32(f)+96))
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)+96))
	if g == j {
		goto b
	}
a:
	m.StepsLeft = a - 1
	k = Fn4489(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	Fn4519(m, 2, 8476557, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return 1
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn1110(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0-32)))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0-24)))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0-20)))
	if e != 0 {
		goto g
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	m.StepsLeft = a - 1
	Fn1002(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4415(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn998(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn998(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn998(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, k, l, n, g, o, c, p, f, q, r, s int32
	var t int32
	var u int64
	d = 0
	h = m.G0
	e = h - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch i - 3 {
	case 0:
		goto d
	default:
		c = d
	case 2:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 8:
		goto h
	case 13:
		goto i
	case 15:
		goto j
	}
a:
	f = c
c:
	if f != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4473(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto l
	}
m:
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	f = 1
	goto c
j:
	m.StepsLeft = a - 1
	p = Fn24543(m, l1+16, 8677363, 18)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(p == 0)
	goto c
i:
	g = 16
	m.StepsLeft = a - 1
	o = Fn24543(m, l1+g, 8677395, g)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(o == 0)
	goto a
h:
	m.StepsLeft = a - 1
	n = Fn24543(m, l1+16, 8510521, 11)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto b
	}
	c = d
	goto a
g:
	u = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if u == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
d:
	m.StepsLeft = a - 1
	l = Fn24543(m, l1+16, 8747379, 3)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	k = Fn24543(m, l1+16, 8441852, 7)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	c = d
	goto a
e:
	m.StepsLeft = a - 1
	j = Fn24543(m, l1+16, 8433670, 5)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		c = d
		goto a
	}
	goto b
k:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(e))) = r
	m.StepsLeft = a - 1
	Fn4525(m, 0, 8838287, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto m
	}
l:
	m.StepsLeft = a
	return
}
func Fn1123(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h int32
	c = *(*int32)(unsafe.Add(b, _consts[19]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[20]))
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4618(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	Fn5031(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, _consts[19])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn1007(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[20])) = 0
	goto e
}
func Fn1124(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, o, e, c, p, i, q, r, s, t, f, j, k, l int32
	var n, u, v, w int32
	g = *(*int32)(unsafe.Add(a, _consts[21]))
	if g != 0 {
		goto e
	}
	h = 9507956
f:
	d = *(*int32)(unsafe.Add(a, _consts[22]))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	if e == 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 0 {
		f = e
		goto b
	}
a:
	f = 8899745
b:
	j = f
j:
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	if k != 0 {
		goto k
	}
	l = 9507956
l:
	m.StepsLeft = b - 1
	n = Fn1125(m, j, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if n == 0 {
		goto m
	}
d:
	m.StepsLeft = b
	return n
e:
	h = g
	goto f
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		f = d
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	c = Fn4556(m, 57536124, 8696225, 14)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 6 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if q == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn966(m, i+16, h)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s + 16
	goto j
k:
	l = k
	goto l
c:
	m.StepsLeft = b
	return 0
m:
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	Fn4525(m, v, 8605031, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, k, l, n, o, d, e, f, p, q, r, s, t, u int32
	var g, h, i, j int64
	m.StepsLeft = a - 1
	b = Fn997(m)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	Fn976(m, l2, b, b+8, b+16)
	c = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(c, uint32(b)+212)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(c, uint32(b)+176)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+56)) = d
	g = 86400
	h = base.I64_rem_s(l2, g)
	i = h>>63&g + h
	e = base.I32_wrap_i64(i)
	f = 60
	p = base.I32_rem_u_s(e, f)
	*(*int64)(unsafe.Add(c, uint32(b)+40)) = base.I64_extend_i32_u(p)
	q = base.I32_div_u_s(e, int32(3600))
	j = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(c, uint32(b)+24)) = j
	r = base.I32_div_s(base.I32_wrap_i64(j*4294963696+i), f)
	*(*int64)(unsafe.Add(c, uint32(b)+32)) = base.I64_extend_i32_s(r)
b:
	m.StepsLeft = a - 1
	s = Fn1127(m, l0, l1, b, l3)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn998(m, b)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return s
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	l = Fn1124(m)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(c, uint32(b)+64)) = l
	m.StepsLeft = a - 1
	Fn979(m, b, l2)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1165(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c - 8
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1166(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1167(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1156(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1175(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[20]))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	f = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	h = *(*int32)(unsafe.Add(b, _consts[20]))
	m.StepsLeft = a - 1
	Fn1176(m, l1, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = d - 8
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_s(l1)
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(l2)
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_s(l3)
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn995(m, j, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1156(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
}
func Fn1213(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h int32
	var i int64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c-8)))
	if d == 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(d)+48))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(i)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1156(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn1221(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c - 24
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1222(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1167(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1156(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1222(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	_, _ = f, i
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	e = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	f = Fn4599(m, l1, 8688539, 13, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1223(m, l0, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn4599(m, l1, 8696334, 8, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn1248(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		m.StepsLeft = a - 1
		Fn691(m)
		b = m.M
		a = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c-12)))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c-6))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c-7))))
	e = (h + i) & 3
	if d != e {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = d - e
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1261(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, e, h, i, j, d, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = c - 32
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1262(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1167(m, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1156(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1268(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, c, i, j, e, k, l, n, f, o, p int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = l0 + 16
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)+56))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn1260(m, c-32, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1266(m, d, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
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
c:
	f = 0
	m.StepsLeft = a - 1
	Fn4525(m, f, 8462877, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1333(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if e&1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if g&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4986(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1340(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, e, h, i, j, k, f int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn1342(m, 9697488, 22, 503, d, 112)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	m.StepsLeft = a - 1
	i = Fn1343(m, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	f = d
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn1327(m, b+12)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = -1
	goto c
}
func Fn1345(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e int32
	var f int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b & c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e&c | b&1
	return
}
func Fn1376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	var h int64
	_ = f
	d = *(*int32)(unsafe.Add(b, _consts[25]))
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	c = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		f = 57531584
		h = *(*int64)(unsafe.Add(b, _consts[26]))
		*(*int64)(unsafe.Add(b, _consts[26])) = h + base.I64_extend_i32_u(c)
	} else {
	}
	if uint32(c) < uint32(l1) {
		g = 1
		*(*uint8)(unsafe.Add(b, _consts[27])) = uint8(g)
	} else {
	}
	m.StepsLeft = a
	return c
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b int32
	d = l2
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn5014(m)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = g
c:
	base.MemoryFill(m, b, int32(0), int32(64))
	*(*int32)(unsafe.Add(c, uint32(b)+36)) = l4
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	*(*uint8)(unsafe.Add(c, uint32(b)+40)) = uint8(d)
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	e = Fn4984(m, 64)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		b = e
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn1411(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, i, d, j int32
	m.StepsLeft = b - 1
	e = Fn1410(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	if e != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		if l1 == g {
			c = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			d = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
			*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
			d = i
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j - 1
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1423(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	_, _, _ = e, g, i
	m.StepsLeft = a - 1
	Fn1417(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[28]))
	if l0 != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn1329(m, 9076890, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn1329(m, 9060652, 19)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn1329(m, 9060632, 19)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1429(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, e, j int32
	_ = h
	d = 0
	m.StepsLeft = a - 1
	c = Fn1298(m, l0, l1, d, 3, 8931921, 1, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn1329(m, c+16, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	if e&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1462(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if f != 6 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	e = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn1469(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	switch l0 - 4 {
	case 0, 1, 2, 3, 4, 5, 6, 8, 11, 12, 13, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54:
		goto a
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn1462(m, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn1545(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, k, l, n, o, p, g, d, e, h, i int32
	var q int64
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	k = 57536300
	m.StepsLeft = a - 1
	l = Fn1537(m, c+12, 4, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn1726(m, 57536270)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = base.I32_wrap_i64(q)
c:
	*(*int32)(unsafe.Add(b, _consts[29])) = g
	d = 1
	e = 57536312
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 624 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[30])) = 624
	m.StepsLeft = a - 1
	Fn1540(m, k)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = o
	goto c
e:
	h = 4
	i = *(*int32)(unsafe.Add(b, uint32(e-h)))
	*(*int32)(unsafe.Add(b, uint32(e))) = d + (int32(uint32(i)>>30)^i)*1812433253
	d = d + 1
	e = e + h
	goto d
}
func Fn1563(m *base.Module, l0 int32) int64 {
	d := m.M
	var e, a, b, c int64
	e = *(*int64)(unsafe.Add(d, uint32(l0)))
	a = e - 7046029254386353131
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	b = (int64(uint64(a)>>30) ^ a) * -4658895280553007687
	c = (int64(uint64(b)>>27) ^ b) * -7723592293110705685
	return int64(uint64(c)>>31) ^ c
}
func Fn1578(m *base.Module, l0 float64, l1 float64, l2 float64) int64 {
	var b, c, a, d, e float64
	b = base.F64_div(l1, l2)
	c = base.F64_div(l0, l2)
	a = base.F64_sub(b, c)
	d = base.F64_ceil(a)
	if base.F64_le(base.F64_abs(l0), base.F64_abs(l1)) != 0 {
		e = base.F64_sub(base.F64_div(base.F64_neg(l0), l2), base.F64_sub(a, b))
	} else {
		e = base.F64_sub(b, base.F64_add(c, a))
	}
	return base.I64_trunc_sat_f64_u(d) + base.I64_extend_i32_u(base.F64_eq(a, d)&base.F64_gt(e, float64(0)))
}
func Fn1605(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, e, h, p, f, q, i, j, k, r, g, l, s int32
	var t, u, v int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o != 7 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn1603(m, t, u, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	if e == d {
		g = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == 1 {
		k = h
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn3244(m, e)
	a = m.M
	b = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch q - 1 {
	case 0:
		k = f
		goto c
	case 1:
		goto f
	default:
		g = d
	}
b:
	l = g
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn4527(m, 8602509, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
c:
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	g = r + 16
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i != 0 {
		goto h
	}
	j = 8597803
i:
	l = j
	goto g
h:
	j = i + 16
	goto i
a:
	m.StepsLeft = b
	return
}
func Fn1718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, k, D, l, n, o, p, E, q, F, G, r, h int32
	var H, d, e, s, I, i, t, u, J, v, K, w, x, f, g, y int32
	var j, z, L, N int32
	var O, P int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5034(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = c + 8
	m.StepsLeft = b - 1
	Fn4411(m, k, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = c + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	f = h
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	j = 16
	z = y - j
	if z != 0 {
		f = f + j
		g = g + j
		y = z
		goto f
	}
b:
	m.StepsLeft = b - 1
	L = Fn1717(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = h
	e = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(d+s)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = K
	w = 16
	x = d + w
	if x != h+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	goto i
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, d int32
	switch l5 - 1 {
	case 0:
		d = 0
		goto a
	default:
	case 3:
		goto b
	}
	d = -1
a:
	m.StepsLeft = a
	return d
b:
	e = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	g = Fn1443(m, l1+16, 57539396)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	c = -1
g:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn1950(m, 57539380, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
f:
	c = 0
	goto g
}
func Fn1969(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, d, e, f int32
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a - 1
	c = Fn4556(m, l0, 8636600, 11)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn4715(m, c, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	d = i
e:
	e = 0
	if e < d {
		goto f
	}
	f = e
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	goto b
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h
	goto e
d:
	m.StepsLeft = a
	return
f:
	f = d
	goto g
}
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, i, n, j, c, d, k, s, t, o, p, q, e, f, u int32
	var v, w, x, y, z, A, g, B, C, r int32
	h = l2
	l = 8776794
	i = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n == i {
		e = l
		f = i
		goto a
	}
	j = l0 + 1
	c = l
	d = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 0 {
		goto e
	}
	if d == k {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn24442(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn24442(m, k)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto b
	}
	e = c
	f = d
a:
	m.StepsLeft = a - 1
	u = Fn24442(m, f)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn24442(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	z = Fn5042(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	g = z
h:
	*(*int64)(unsafe.Add(b, uint32(g))) = -4294967296
	*(*uint8)(unsafe.Add(b, uint32(g)+8)) = uint8(h)
	m.StepsLeft = a - 1
	B = Fn1406(m, 9703336, g, h, 1, 3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	r = B
i:
	m.StepsLeft = a
	return r
j:
	e = p
	f = i
	goto a
e:
	e = c
	f = d
	goto a
b:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q != 0 {
		j = j + o
		c = p
		d = q
		goto d
	}
	goto j
f:
	r = 0
	goto i
g:
	m.StepsLeft = a - 1
	x = Fn5064(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = x
		goto h
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, i, n, j, c, d, k, s, t, o, p, q, e, f, u int32
	var v, w, x, y, z, A, g, B, C, r int32
	h = l2
	l = 8628494
	i = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n == i {
		e = l
		f = i
		goto a
	}
	j = l0 + 1
	c = l
	d = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 0 {
		goto e
	}
	if d == k {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn24442(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn24442(m, k)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto b
	}
	e = c
	f = d
a:
	m.StepsLeft = a - 1
	u = Fn24442(m, f)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn24442(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	z = Fn5042(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	g = z
h:
	*(*uint8)(unsafe.Add(b, uint32(g)+8)) = uint8(h)
	*(*int64)(unsafe.Add(b, uint32(g))) = 0
	m.StepsLeft = a - 1
	B = Fn1406(m, 9703356, g, h, 1, 3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	r = B
i:
	m.StepsLeft = a
	return r
j:
	e = p
	f = i
	goto a
e:
	e = c
	f = d
	goto a
b:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q != 0 {
		j = j + o
		c = p
		d = q
		goto d
	}
	goto j
f:
	r = 0
	goto i
g:
	m.StepsLeft = a - 1
	x = Fn5064(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = x
		goto h
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn1990(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g int32
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 28
	m.StepsLeft = b - 1
	f = Fn730(m, e, 8621143, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f != -1 {
		*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 3
	} else {
	}
	m.G0 = a + 32
	m.StepsLeft = b
	return
}
func Fn2012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, c int32
	if l2&64 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 11
		m.StepsLeft = a
		return -1
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	d = Fn4630(m, f, l1)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		c = 0
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		c = g
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 5
		m.StepsLeft = a
		return -1
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	m.StepsLeft = a
	return 0
}
func Fn2017(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c int32
	d = 0
	if l0 == -1 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[32])))
	if e == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[33]))
	if f == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[34]))
	if g != l0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[35]))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return 0
}
func Fn2038(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = a - 1
		Fn691(m)
		b = m.M
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(f-56)))
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
		m.StepsLeft = a
		return
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + 8
	m.StepsLeft = a
	return
}
func Fn2058(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, e, C, h, D, l, n, o, p, E, q, F, G, r, i int32
	var H, c, d, s, I, j, t, u, J, v, K, w, x, f, g, y int32
	var k, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	h = e + 8
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 56395220
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = K
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	goto i
}
func Fn2107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn24556(m, l0)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, _consts[7]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	j = Fn4591(m, 57617932, h, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = c + 16
	if j != 0 {
		goto b
	}
	d = -1
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
}
func Fn2166(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var g, b, h, i, c, d, e int32
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	h = Fn3180(m, l0, b+12, 4)
	f = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	if h == 4 {
		c = *(*int32)(unsafe.Add(f, uint32(b)+12))
		d = 16711935
		e = base.I32_rotr(c&d, int32(8)) | base.I32_rotr(c, int32(24))&d
	} else {
		e = 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn2205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, c int32
	a = 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == a {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(d, uint32(l0+a))))
	if uint32(c) < 48 {
		goto a
	}
	if base.B2i32(uint32(l1) < 3)|base.B2i32(base.I32_extend8_s(c) < 58) != 0 {
		a = a + 1
		goto b
	}
a:
	m.StepsLeft = b
	return base.B2i32(uint32(a) < uint32(l1))
}
func Fn2249(m *base.Module) int32 {
	c := m.M
	var a, d, e, f, g, h, b int32
	a = 0
	d = *(*int32)(unsafe.Add(c, _consts[36]))
	if d == a {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(c, _consts[37]))
		if e == 0 {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, _consts[38]))
			if f == 0 {
				b = a
			} else {
				g = *(*int32)(unsafe.Add(c, _consts[39]))
				if g == 0 {
					b = a
				} else {
					h = *(*int32)(unsafe.Add(c, _consts[40]))
					b = base.B2i32(h != 0)
				}
			}
		}
	}
	return b
}
func Fn2256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = e - f
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l2, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l1)))
		base.MemoryCopy(m, d, i, c)
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d + c
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return 1
}
func Fn2257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0))) = 0
		m.StepsLeft = a
		return 1
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if e == c {
		d = 8826489
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	f = Fn2256(m, l0, l1, 9723184)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return f
}
func Fn2267(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, i, j, k, f, h, l, e, n, o, p, q, r, c int32
	d = 1
	if l0 == 0 {
		goto c
	}
	g = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		f = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != 0 {
		f = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = base.B2i32(k != 0)
b:
	h = f
d:
	if h != 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == n {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != p {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn2266(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	c = q
a:
	m.StepsLeft = b
	return c
c:
	h = 0
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn2268(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, i, j, d, f, c, k, l, n, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if g != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	e = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = base.B2i32(j != 0)
b:
	f = d
d:
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != n {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
a:
	m.StepsLeft = b
	return
c:
	f = 0
	goto d
e:
	m.StepsLeft = b
	return
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d&l1 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if uint32(e) <= uint32(c) {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn2256(m, l2, l2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = h | l1
a:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, e, d, g, h, i, j int32
	b = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if f != 47 {
		goto d
	}
	e = b + 1
	m.StepsLeft = a - 1
	d = Fn2295(m, l0, e, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn2296(m, l0, e, d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		b = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn2300(m, l0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l2
d:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
}
func Fn2381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	if l0 == 0 {
		m.StepsLeft = a
		return 3
	}
	if l1 == 0 {
		m.StepsLeft = a
		return 9
	}
	d = (l1 + 3) & -4
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	m.StepsLeft = a - 1
	c = Fn2382(m, l0, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		m.StepsLeft = a
		return 2
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 1
	m.StepsLeft = a
	return 0
}
func Fn2383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = f
	d = (l2 + 3) & -4
	if uint32(c) <= uint32(d^-1) {
		g = c
	} else {
		g = f
	}
	if uint32(c) < uint32(d) {
		e = d + g
	} else {
		e = c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a - 1
	h = Fn2376(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return h
}
func Fn2392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) <= uint32(c) {
		goto a
	}
	d = c
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(i+d<<2))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = j + 1
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	f = Fn2391(m, l0, 128)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = h
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 2
}
func Fn2411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, j, k, l, n, d, o, p, e int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn2385(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if l1 != 0 {
		goto e
	}
	e = l0
f:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	j = Fn2398(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	l = Fn2379(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto d
e:
	m.StepsLeft = a - 1
	o = Fn2379(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto f
}
func Fn2416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, f int32
	if l0 == 0 {
		goto a
	}
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l2 == c) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	m.StepsLeft = a - 1
	d = Fn2376(m, l1*l2<<2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d != 0 {
		goto d
	}
	e = 2
e:
	f = e
f:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 3
b:
	f = 7
	goto f
c:
	m.StepsLeft = a
	return 0
d:
	e = 0
	goto e
}
func Fn2417(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, g, i, c, j, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 4294967167 < uint32(f) {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = f + 128
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	c = Fn2377(m, h, g*i<<2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, f, g, e int32
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	b = Fn2412(m, l1, l3+1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b == 0 {
		e = d
		goto a
	}
	if l3 != 0 {
		goto c
	}
d:
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(b+l3))) = uint8(g)
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	e = b
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, b, l2, l3)
	goto d
}
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, h, i, j, k, l, f, n, o, p, d int32
	_ = i
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	i = Fn2621(m, l0, l2, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l
d:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	o = Fn2626(m, l0, l2, f, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = o
a:
	m.StepsLeft = a
	return d
c:
	f = e
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn2634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, e, f, g, j, h, i int32
	c = l0
	d = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[41]))))
		g = 0
		j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
		h = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[41]))))
		if base.B2i32(e == g)|base.B2i32(f != h) == g {
			i = 1
			c = c + i
			d = d + i
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return base.B2i32(h == f)
}
func Fn2651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = g + l2
	h = *(*int32)(unsafe.Add(b, uint32(c-4)))
	if uint32(d) <= uint32(h) {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2625(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 2
d:
	m.StepsLeft = a - 1
	e = Fn2621(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn2667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, c, g, d, b, h int32
	if l3 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 7 {
		goto a
	}
	switch l2 - l1 - 2 {
	case 0:
		goto b
	case 1:
		goto d
	default:
	}
a:
	return
b:
	c = 0
	if uint32(l2-l1) < 2 {
		b = c
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 25 < uint32((g&223-65)&255) {
		b = c
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	b = base.B2i32(d == 58) | base.B2i32(d == 124)
c:
	if b == 0 {
		goto a
	}
	h = 58
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(h)
	goto a
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2-1))))
	if f != 47 {
		goto a
	}
	goto b
	goto b
}
func Fn2678(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[42]))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l0))) = 10715036
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	e = Fn4563(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a - 1
	g = Fn2679(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn2688(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[43]))
	m.StepsLeft = a - 1
	d = Fn526(m, f, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(c))) = 10715036
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn810(m, h, d, 8482280, 6, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2765(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[44]))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	i = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	j = Fn547(m, i, 0, 8651478, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn5063(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn2804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, C, k, D, l, n, o, p, E, q, F, G, r, h int32
	var H, d, e, s, I, i, t, u, J, v, K, w, x, f, g, y int32
	var j, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5034(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = c + 8
	m.StepsLeft = b - 1
	Fn4411(m, k, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = c + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	f = h
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	j = 16
	z = y - j
	if z != 0 {
		f = f + j
		g = g + j
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = h
	e = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(d+s)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = K
	w = 16
	x = d + w
	if x != h+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	goto i
}
func Fn2820(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, q, n, o, r, c, e, f, g, h, i, s, t, u, v int32
	var w, x, j, k, p, y int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn5034(m, l&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	n = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	o = 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = l0 + o
	e = r
	f = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = d + o + f
	if e == 0 {
		goto e
	}
	h = e - 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if i == 43 {
		goto f
	}
	if base.B2i32(i != 37)|base.B2i32(uint32(h) < 2) != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	u = Fn24441(m, t)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	w = Fn24441(m, v)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn871(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(x)
	j = c + 2
	k = e - 3
b:
	p = 1
	c = j + p
	e = k
	f = f + p
	goto d
c:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	m.StepsLeft = a
	return d
e:
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(y)
	goto g
f:
	s = 32
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(s)
	j = c
	k = h
	goto b
a:
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(i)
	j = c
	k = h
	goto b
}
func Fn2824(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, h, f, b, g, i int32
	e = 0
	if l0 == e {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn2820(m, l0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(d)+12))
	b = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b != f {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn4986(m, d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(uint32(b) < uint32(f))
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
e:
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b+d+16))))
	if base.B2i32(g == 127)|base.B2i32(uint32(g) < 32) == 0 {
		b = b + 1
		goto d
	}
	goto b
	goto b
}
func Fn2825(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	e := m.M
	var a, c, d, f int32
	a = l0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch c - 10 {
	case 0, 3:
		goto a
	case 1, 2:
		goto c
	default:
	}
	if c == 0 {
		goto a
	}
c:
	a = a + 1
	goto b
d:
	d = base.B2i32(c == 13)
	f = int32(*(*uint8)(unsafe.Add(e, uint32(a+d))))
	m.StepsLeft = b
	return a + (d + base.B2i32(f == 10))
a:
	goto d
}
func Fn2830(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, q, i, j, r, c, e, f, g, k, l, s, t, u, v int32
	var w, n, o, p, x int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn5034(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	i = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	j = 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = l0 + j
	e = r
	f = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = d + j + f
	if e == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = e - 1
	if base.B2i32(k != 37)|base.B2i32(uint32(l) < 2) != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	t = Fn24441(m, s)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	v = Fn24441(m, u)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn871(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(w)
	n = c + 2
	o = e - 3
e:
	p = 1
	c = n + p
	e = o
	f = f + p
	goto c
b:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	m.StepsLeft = a
	return d
d:
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(x)
	goto f
a:
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(k)
	n = c
	o = l
	goto e
}
func Fn2840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, i, j, k, e int32
	_, _ = f, i
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	i = Fn3174(m, h, 3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	f = Fn3174(m, d, 3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2876(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if uint32((h-2)&255) <= 4 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	d = 1
	m.StepsLeft = a - 1
	Fn692(m, d, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	c = 0
	m.StepsLeft = a - 1
	Fn693(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn3018(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	m.StepsLeft = a - 1
	c = Fn344(m, 8444384, 17)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		d = c + 16
	} else {
		d = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	m.StepsLeft = a - 1
	e = Fn344(m, 8449272, 17)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		f = e + 16
	} else {
		f = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	m.StepsLeft = a - 1
	g = Fn344(m, 8619971, 14)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		h = g + 16
	} else {
		h = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	m.StepsLeft = a - 1
	i = Fn344(m, 8741573, 17)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		j = i + 16
	} else {
		j = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = j
	k = 16
	m.StepsLeft = a - 1
	l = Fn344(m, 8649585, k)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		n = l + k
	} else {
		n = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = n
	m.StepsLeft = a
	return
}
func Fn3077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, b, h, i int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5020(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
c:
	base.MemoryFill(m, b, int32(0), int32(176))
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = 34359738400
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0
	m.StepsLeft = a - 1
	h = Fn3172(m, 57120476, b, l2, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	d = Fn4984(m, 176)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		b = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3101(m *base.Module) int32 {
	b := m.M
	var a, d, e, c int32
	a = *(*int32)(unsafe.Add(b, _consts[46]))
	d = *(*int32)(unsafe.Add(b, _consts[47]))
	if uint32(d) < uint32(a) {
		goto a
	}
	c = 0
b:
	return c
a:
	if !(uint32(a) <= 8) {
		e = *(*int32)(unsafe.Add(b, _consts[48]))
		c = e + a*12 - 108
		goto b
	}
	return a*12 + 57619956
}
func Fn3127(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3104(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn3076(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3107(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+88))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	j = int32(*(*uint16)(unsafe.Add(b, uint32(c)+64)))
	k = j | 16
	*(*uint16)(unsafe.Add(b, uint32(c)+64)) = uint16(k)
	m.StepsLeft = a
	return
}
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, d, h, i, j, k int32
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
	m.StepsLeft = a - 1
	f = Fn4499(m, b+12, 0, l1, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if d != 0 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	h = Fn3184(m, l0, d, f)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn4986(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, d, e, f, g int32
	b = l0
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 26) == 0 {
		goto e
	}
a:
	f = 1
	b = b + f
	c = c - f
	goto c
f:
	m.StepsLeft = a
	return g
b:
	goto f
d:
	g = 0
	goto b
e:
	e = d - 43
	if base.B2i32(3 < uint32(e))|base.B2i32(e == 1) != 0 {
		g = -1
		goto b
	}
	goto a
	goto a
}
func Fn3221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, o, p, g, q, r, s, e, h, t, d, i, j, k, u int32
	var l, n int32
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	f = 8479607
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	p = Fn24556(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4556(m, o, l0, p)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	r = Fn24556(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn4556(m, q, f, r)
	b = m.M
	a = m.StepsLeft
	e = s
d:
	if e == 0 {
		d = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if h == 1 {
		d = c
		goto a
	}
	if h != 6 {
		n = c
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	d = t
a:
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	j = Fn4558(m, 57618472, d)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto b
	}
	k = j
g:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	l = u
h:
	n = l
e:
	m.StepsLeft = a
	return n
c:
	e = 0
	goto d
b:
	l = 0
	goto h
f:
	m.StepsLeft = a - 1
	i = Fn4556(m, 57618472, 8618095, 9)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		k = i
		goto g
	}
	goto b
	goto b
}
func Fn3244(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, i, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 1 {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
		if f&252 != 204 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[15]))
			h = *(*int32)(unsafe.Add(a, uint32(d)+16))
			i = *(*int32)(unsafe.Add(a, uint32(g+h<<2)))
			c = i
		}
	}
	return c
}
func Fn3254(m *base.Module) int32 {
	a := m.StepsLeft
	b := m.M
	var e, c, d, f, h, g int32
	e = 57623824
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		goto e
	}
a:
	e = c + 32
	goto c
f:
	m.StepsLeft = a
	return g
b:
	goto f
d:
	g = 0
	goto b
e:
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if f|base.B2i32(h != 1) != 0 {
		g = f
		goto b
	}
	goto a
	goto a
}
func Fn3259(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, e, h int32
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, _consts[49])) = uint8(f)
	d = *(*int32)(unsafe.Add(b, _consts[50]))
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 1 {
		e = 9076941
	} else {
		e = 8527735
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	m.StepsLeft = a - 1
	Fn4521(m, 1, 8787186, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3263(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, a, e, f, g int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	a = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a != d {
		goto c
	}
a:
	m.StepsLeft = b
	return base.B2i32(uint32(d) <= uint32(a))
c:
	e = 1
	f = int32(*(*uint8)(unsafe.Add(c, uint32(a+(l0+16)))))
	g = *(*int32)(unsafe.Add(c, uint32(int32(uint32(f)>>3)&28)+uint32(_consts[51])))
	if int32(uint32(g)>>(uint(f)%32))&e != 0 {
		a = a + e
		goto b
	}
	goto a
	goto a
}
func Fn3267(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var e, a, g, h, f, i, j, k, d int32
	e = 0
	a = l0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a == 0 {
		d = e
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+24)))
	if g == 8 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if f != 0 {
		goto e
	}
b:
	k = *(*int32)(unsafe.Add(b, uint32(a)+32))
	a = k
	goto c
f:
	m.StepsLeft = c
	return d
a:
	goto f
d:
	h = *(*int32)(unsafe.Add(b, uint32(a)+16))
	d = h
	goto a
e:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if i != 1 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j != 0 {
		d = e
		goto a
	}
	goto b
	goto b
}
func Fn3283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, f, g, p, h, e, q, r, s, t, i, d int32
	var j int32
	var u int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	m.StepsLeft = b - 1
	n = Fn4817(m, c+8, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	if l2 != 0 {
		goto d
	}
	j = 8696674
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 10 {
		goto f
	}
	h = l2
	e = f
g:
	switch e {
	case 0:
		i = 8620815
		goto b
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	t = Fn688(m, e)
	a = m.M
	b = m.StepsLeft
	d = t
a:
	j = d
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	e = p
	goto g
b:
	d = i
	goto a
i:
	i = 8667609
	goto b
h:
	d = 8681756
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = s + 16
	goto a
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, f, c, g, h int32
	if l2 != 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+8)))
	if f != 1 {
		goto a
	}
	c = base.B2i32(l0&124 != 0) & l3
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	g = Fn3285(m, l0, l1)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	m.StepsLeft = a
	return g
c:
	b = 0
	if l0&32 == b {
		c = b
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+8)))
	if e != 4 {
		c = b
		goto b
	}
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn3325(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[52]))
	if f == 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(b, uint32(g)+80))
	d = 2
	i = *(*int32)(unsafe.Add(b, uint32(h+int32(uint32(l0)>>(uint(d)%32))&1073741820-12)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	Fn4519(m, d, 8838607, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn3334(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i int32
	d = 0
	*(*uint8)(unsafe.Add(b, _consts[53])) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(b, _consts[49])))
	if e != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3259(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(b, _consts[44]))
	if f != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, _consts[54]))
	if c != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5063(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4521(m, 1, 8979778, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g == 0 {
		goto a
	}
	e = d
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	j = Fn4737(m, l0+i, f, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3325(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		e = 57623504
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f == 0 {
		goto a
	}
	e = d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn4737(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3325(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 57623504
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g == 0 {
		goto a
	}
	e = d
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	j = Fn4734(m, l0+i, f, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3325(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		e = 57623504
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f == 0 {
		goto a
	}
	e = d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn4734(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3325(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 57623504
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 4 {
		f = *(*int32)(unsafe.Add(b, uint32(c)))
		g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		d = l0 + g
		*(*int32)(unsafe.Add(b, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(d))) = f ^ -1
		m.StepsLeft = a
		return l1 + 28
	}
	m.StepsLeft = a - 1
	h = Fn3421(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return h
}
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + e
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 4 {
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		d = l0 + h
		*(*int32)(unsafe.Add(b, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(d))) = g ^ -1
		m.StepsLeft = a
		return l1 + 28
	}
	m.StepsLeft = a - 1
	i = Fn3421(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return i
}
func Fn3429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f == 0 {
		goto a
	}
	e = d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn4740(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3325(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 57623504
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn3625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	c = l0 + e
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	} else {
	}
	m.StepsLeft = a - 1
	Fn3624(m, l0+16, d, c, l1, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return h + 56
}
func Fn3632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	} else {
	}
	m.StepsLeft = b - 1
	Fn3616(m, l0+e, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return i + 56
}
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	f = Fn3331(m, l0, l2, int32(uint32(e)>>31))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	c = 57623504
d:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h == 10 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn3607(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn3326(m, l+24, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l1
	goto d
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn3332(m, i+24, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4701(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return k + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3741(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3743(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3745(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3747(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3749(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3751(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3753(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3755(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3757(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3759(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3761(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3763(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3766(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3768(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3770(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	c = Fn4563(m, int32(uint32(f)>>2))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l0 + e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if h&2 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3772(m, l0, l1)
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
c:
	m.StepsLeft = a - 1
	Fn4571(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k, l int32
	_ = h
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if f&10 != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+26)))
	if g&16 == 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	c = j
d:
	m.StepsLeft = a - 1
	Fn4615(m, c, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	c = 57623672
	goto d
b:
	m.StepsLeft = a - 1
	h = Fn3276(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn3823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3325(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 57623504
c:
	m.StepsLeft = a - 1
	Fn686(m, f, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+j)+8)) = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return k + 28
b:
	e = d
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn3982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, l, g, h, n, i, f, o, p, q, r, j, d, s int32
	var t int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+l)+8)) = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 10 {
		goto c
	}
	i = e
	f = g
d:
	switch f {
	case 0:
		j = 8620815
		goto b
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 8:
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn688(m, f)
	a = m.M
	b = m.StepsLeft
	d = r
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4527(m, 8600654, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return t
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	f = n
	goto d
b:
	d = j
	goto a
f:
	j = 8667609
	goto b
e:
	d = 8681756
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = q + 16
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn4148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g, h, i int32
	var j int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 1 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn5030(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, f, g, h int32
	var i int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + e
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[14])) = g
	m.StepsLeft = b - 1
	Fn217(m, c, 1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return 1
}
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+68))
	i = base.I32_div_s(l1-h, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if j == 1 {
		goto a
	}
	e = d
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b - 1
	k = Fn3348(m, l0, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = k
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn4195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g == 0 {
		goto a
	}
	e = d
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	j = Fn4757(m, l0+i, f, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3325(m, c, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		e = 57623504
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn4199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k, l int32
	_ = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if f == 0 {
		goto a
	}
	e = d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn4757(m, l0+h, e, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return l + 28
a:
	m.StepsLeft = a - 1
	Fn3325(m, c, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = 57623504
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn4269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if i == 1 {
		goto c
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return k + 28
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn3334(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_lt(j, k) == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3348(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	var j, k float64
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*float64)(unsafe.Add(b, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(b, uint32(l0+f)))
	if base.F64_le(j, k) == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	if g == 1 {
		goto b
	}
	d = c
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return l1 + 56
b:
	m.StepsLeft = a - 1
	h = Fn3348(m, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn4375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = c + 1
	if d < c {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
	}
	return l1 + 28
}
func Fn4379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = c - 1
	if c <= d {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
	}
	return l1 + 28
}
func Fn4412(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, e, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	d = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if h&15 == 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4620(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn4436(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, f, g, j, k, h, l, n, e int32
	d = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn4433(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 1073741823 < uint32(k) {
		d = c
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if h != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4438(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if f != 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = g
	m.StepsLeft = a
	return g
}
func Fn4448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, e, f, h, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if d&4 != 0 {
		e = 8674750
	} else {
		e = 8764289
	}
	if d&1 != 0 {
		f = 8803844
	} else {
		f = e
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(c, uint32(b))) = f
	m.StepsLeft = a - 1
	Fn4525(m, 0, 8837566, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn4457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, e, i, f, j int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if h&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(e)+212))
	f = 0
	m.StepsLeft = a - 1
	Fn3260(m, i, l0, e, l2, 1, c, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, e, i, f, j int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if h&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(e)+200))
	f = 0
	m.StepsLeft = a - 1
	Fn3260(m, i, l0, e, l2, 1, c, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, d, g, e, h int32
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	if l1 != c {
		goto c
	}
	e = 1
d:
	m.StepsLeft = a
	return e
c:
	h = *(*int32)(unsafe.Add(f, uint32(c)+8))
	c = h
	goto a
b:
	b = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = 0
	if base.B2i32(b == d)|base.B2i32(l0 == b) != 0 {
		e = base.B2i32(b != d)
		goto d
	}
	g = *(*int32)(unsafe.Add(f, uint32(b)+8))
	b = g
	goto e
}
func Fn4503(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, d, h, i, j, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = 0
	m.StepsLeft = a - 1
	Fn4504(m, b+8, l0, 0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+8))
	if d != 0 {
		h = *(*int32)(unsafe.Add(c, uint32(d)+12))
		i = 0
		*(*uint8)(unsafe.Add(c, uint32(d+h)+16)) = uint8(i)
		j = *(*int32)(unsafe.Add(c, uint32(b)+8))
		e = j
	} else {
		e = 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn4506(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, d, l int32
	_ = h
	m.StepsLeft = a - 1
	c = Fn4503(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, c+16, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn4516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, f, j, k, l, n, o, p, g, e, q, r, s, t int32
	var h, u int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	h = l1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	m.StepsLeft = b - 1
	Fn4518(m, l0, h, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = c + 12
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	f = base.I32_ctz(l0)
	if base.B2i32(14 < uint32(f))|base.B2i32(int32(1)<<(uint(f)%32)&30671 == 0) != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if j != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn3245(m)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn3252(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	p = Fn3253(m)
	a = m.M
	b = m.StepsLeft
	e = p
b:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = e
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = t
	goto d
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	e = g
	goto b
f:
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	e = l
	goto b
g:
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto h
e:
	m.StepsLeft = b
	return
}
func Fn4528(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, e, j, k, l int32
	_, _ = g, j
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	g = Fn4499(m, c+8, d, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[60]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	j = Fn526(m, i, e, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	if l1 == 0 {
		*(*int32)(unsafe.Add(b, _consts[61])) = 1048576
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn349(m, l1, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if 0 <= c {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4519(m, 2, 8554310, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, _consts[61])) = c
	m.StepsLeft = a
	return 0
}
func Fn4542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, e, g, h, f, i, j int32
	c = l0
	d = l1
	e = l2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[62]))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
			f = 1
			i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[62]))))
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(j)
			c = c + 2
			d = d + f
			e = e - f
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn4552(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, d int32
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	if l0 != 0 {
		b = e
	} else {
		b = 2773
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	f = *(*int32)(unsafe.Add(a, _consts[65]))
	if l0 != 0 {
		c = f
	} else {
		c = 2772
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = c
	g = *(*int32)(unsafe.Add(a, _consts[66]))
	if l0 != 0 {
		d = g
	} else {
		d = 2774
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = d
	return
}
func Fn4560(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d int32
	m.StepsLeft = c - 1
	a = Fn5012(m)
	b = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 131
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 10715036
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
	*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	m.StepsLeft = c
	return a
}
func Fn4581(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, p, q, r, c, e, g, s, t, u, h, l, v, w, x, y int32
	var z, d, f, i, A, B, C, j, n, D, o int32
	_ = w
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&32 != 0 {
		goto c
	}
	if l0 == 57623672 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = D
e:
	m.StepsLeft = b
	return o
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = r
	e = q
	g = p * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != v {
		o = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k & -33
	m.StepsLeft = b
	return c
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if s != 12 {
		h = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u != 0 {
		h = c
		goto a
	}
	h = c - 1
a:
	l = 24
	c = h
	e = e + l
	g = g - l
	goto f
d:
	w = 57623672
	x = *(*int32)(unsafe.Add(a, _consts[68]))
	y = *(*int32)(unsafe.Add(a, _consts[69]))
	z = *(*int32)(unsafe.Add(a, _consts[70]))
	d = z
	f = y
	i = x * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		m.StepsLeft = b
		return d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if A != 12 {
		j = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if C != 0 {
		j = d
		goto b
	}
	j = d - 1
b:
	n = 24
	d = j
	f = f + n
	i = i - n
	goto h
}
func Fn4642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int64
	var f, g int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn4664(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	g = Fn730(m, f, 8389957, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn4665(m, i, j, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	goto c
d:
	d = 3
	goto e
}
func Fn4670(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i, j int32
	c = *(*int32)(unsafe.Add(b, _consts[71]))
	f = *(*int32)(unsafe.Add(b, uint32(c)+24))
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	d = Fn5034(m, (f-int32(uint32(g^-1)>>30)&1)<<4+56)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(d))) = 0
	e = d + 8
	i = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	Fn4411(m, e, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4674(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, e, j, f, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn5034(m, (g-int32(uint32(h^-1)>>30)&1)<<4+96)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 48
	base.MemoryFill(m, c, int32(0), d)
	e = c + d
	m.StepsLeft = a - 1
	Fn4411(m, e, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4559(m, c, f, 131, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4698(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = e - c
	if c == e {
		g = 64
	} else {
		g = int32(uint32(f) >> 3)
	}
	h = g << 4
	m.StepsLeft = a - 1
	d = Fn5035(m, c, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = d + f
	m.StepsLeft = a
	return
}
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, h, i, q, j, d, r, s, t, u, f, k, l, v int32
	var n, e, w, x, y, z, g, A int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	if p == 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 10 {
		goto e
	}
	j = l1
	d = h
f:
	if d == 0 {
		goto g
	}
	if d == 8 {
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn688(m, d)
	a = m.M
	b = m.StepsLeft
	f = u
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if k == 10 {
		goto i
	}
	n = l2
	e = k
j:
	if e == 0 {
		goto k
	}
	if e == 8 {
		goto l
	}
	m.StepsLeft = b - 1
	z = Fn688(m, e)
	a = m.M
	b = m.StepsLeft
	g = z
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4527(m, 8518618, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto m
	}
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	d = q
	goto f
g:
	f = 8620815
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = t + 16
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	e = v
	goto j
k:
	g = 8620815
	goto b
l:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = y + 16
	goto b
m:
	m.StepsLeft = b
	return
}
func Fn4756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, e, f int32
	var k, l, c, n, o, d float64
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if g == 5 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4726(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = l
c:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if i == 5 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn4726(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = o
e:
	if base.F64_lt(c, d) != 0 {
		goto f
	}
	e = 1
g:
	if base.F64_ne(c, d) != 0 {
		goto h
	}
	f = 0
i:
	m.StepsLeft = a
	return f
b:
	k = *(*float64)(unsafe.Add(b, uint32(l0)))
	c = k
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	n = *(*float64)(unsafe.Add(b, uint32(l1)))
	d = n
	goto e
f:
	e = -1
	goto g
h:
	f = e
	goto i
}
func Fn4772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, c, h, i, j int32
	e = 0
	f = *(*int32)(unsafe.Add(d, uint32(l0)+272))
	if f == e {
		goto a
	}
	g = f + 1
	b = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = g - 1
	h = 0
	if c == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(d, uint32(l0)+288))
	j = *(*int32)(unsafe.Add(d, uint32(i+b)))
	if j != l1 {
		g = c
		b = b + 4
		goto b
	}
c:
	m.StepsLeft = a
	return base.B2i32(c != h)
a:
	m.StepsLeft = a
	return 0
}
func Fn4780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, d, e, f, g int32
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = l1 + b
		if uint32(d) < uint32(l1+l2) {
			e = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
			f = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[6]))))
			*(*uint8)(unsafe.Add(c, uint32(l0+b))) = uint8(f)
			b = b + 1
			continue
		}
		break
		break
	}
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(l0+l2))) = uint8(g)
	m.StepsLeft = a
	return l0
}
func Fn4799(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f int32
	var d int64
	e = 57623220
	base.MemoryCopy(m, l0, e, int32(68))
	c = 0
	*(*int32)(unsafe.Add(b, _consts[72])) = c
	d = 0
	*(*int64)(unsafe.Add(b, _consts[73])) = d
	*(*int64)(unsafe.Add(b, _consts[74])) = d
	*(*uint16)(unsafe.Add(b, _consts[75])) = uint16(c)
	m.StepsLeft = a - 1
	Fn4559(m, 57623244, 8, c, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4814(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, g, h int32
	e = int32(*(*uint8)(unsafe.Add(b, _consts[76])))
	if e == 1 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	if f&4 != 0 {
		goto a
	}
	d = 57528300
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	d = c
	goto d
a:
	goto c
e:
	m.StepsLeft = a
	return
}
func Fn4861(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, _consts[78]))
	if c != 0 {
		d = 16
		e = *(*int32)(unsafe.Add(b, uint32(c)+12))
		f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		m.StepsLeft = a - 1
		g = Fn4912(m, c+d, e, l0+d, f)
		b = m.M
		a = m.StepsLeft
		h = m.ExcPending
		if h != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return g
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if i&64 == 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0)))
		*(*int32)(unsafe.Add(b, uint32(l0))) = j + 1
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn4863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, e, j, k, l, n int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	i = Fn4824(m, h)
	b = m.M
	a = m.StepsLeft
	e = i
c:
	if e != 0 {
		goto d
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	m.StepsLeft = a - 1
	l = Fn4919(m, d, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return l
b:
	e = 0
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4521(m, 64, 8757555, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = *(*int32)(unsafe.Add(a, _consts[79]))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d == 1 {
		return int32(uint32(b&16) >> 4)
	}
	if b&8192 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+320))
		c = base.B2i32(e != l1)
	} else {
		c = 0
	}
	return c
}
func Fn4867(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g&64 != 0 {
		e = 6
	} else {
		e = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	h = Fn4834(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	m.G0 = c + 16
	m.StepsLeft = a
	return h
}
func Fn4897(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	_, _ = d, i
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	d = 57623192
	e = *(*int32)(unsafe.Add(a, _consts[81]))
	b = c + e*20
	f = *(*int32)(unsafe.Add(a, _consts[82]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[81])) = h
	i = 57623064
	j = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = j - 1
	return
}
func Fn4913(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, g, h, i, j, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if g&64 == 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d != 0 {
		goto c
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	m.StepsLeft = b
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn4863(m, d, 8702787)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = i
		goto d
	}
	m.StepsLeft = b
	return
}
func Fn4932(m *base.Module) int32 {
	a := m.M
	var b, c, f, e, g, h, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[82]))
	if c == b {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if f&64 != 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[84]))
	if e == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	d = base.B2i32(h&2 == 0)
a:
	return d
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	return base.B2i32(g != 0)
}
func Fn4954(m *base.Module) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, f, g, h, i, c int32
	e = 0
	b = 57623164
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(b)+4))
	g = *(*int32)(unsafe.Add(d, uint32(f)+4))
	if g&16 != 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(d, uint32(f)+12))
	if h != 0 {
		goto c
	}
	if g&4194304 == 0 {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(d, uint32(b)))
	b = i
	goto b
d:
	m.StepsLeft = a
	return c
a:
	goto d
c:
	c = 1
	goto a
}
func Fn4966(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, f, e, g, b int32
	d = 1
	a = *(*int32)(unsafe.Add(c, _consts[79]))
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if f == d {
		return int32(uint32(a&8) >> 3)
	}
	if a&512 != 0 {
		b = d
	} else {
		e = 0
		if a&8192 == e {
			b = e
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l0)+104))
			b = base.B2i32(g != l1)
		}
	}
	return b
}
func Fn4979(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4701(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	_ = h
	d = m.G0
	b = d - 1040
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+1036)) = l2
	if l0 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+1036))
	m.StepsLeft = a - 1
	h = Fn24527(m, b, 1024, l1, g)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4983(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(c, uint32(b)+1036))
	m.StepsLeft = a - 1
	Fn4982(m, l1, e)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 1040
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn4997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, c, f, g int32
	d = l1 + 4095
	m.StepsLeft = a - 1
	e = Fn5027(m, l0, int32(uint32(d)>>12))
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	if e != 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		c = i + d&4190208
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
		f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		if uint32(c) < uint32(f) {
			g = f
		} else {
			g = c
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	} else {
	}
	m.StepsLeft = a
	return e
}
func Fn5057(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, n, o, p, h, q, i, r, j, k, f, s, t, g int32
	var u, v, l, w, x int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[85]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+228))
	e = int32(uint32(l0) >> 3)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n&4 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = i + (r|e)<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == -1 {
		goto a
	}
	f = k + i
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == s {
		goto g
	}
h:
	j = f + 12
	goto f
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	l = u - v
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	w = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	Fn4613(m, w, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn24569(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	goto i
a:
	g = 0
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(o) <= uint32(e) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = p + e<<4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if q != 0 {
		g = h
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if t == 0 {
		g = f
		goto b
	}
	goto h
j:
	m.StepsLeft = b
	return
}
func Fn5077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, f, c, g, h, d int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 < b) != 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(e, _consts[86]))
	m.StepsLeft = a - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, l1+1)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		d = b
		goto a
	}
	if l1 != 0 {
		goto c
	}
d:
	h = 0
	*(*uint8)(unsafe.Add(e, uint32(l1+c))) = uint8(h)
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, c, l0, l1)
	goto d
}
func Fn5080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, i, d, e, f, g int32
	if l0 != l1 {
		goto a
	}
b:
	g = 0
c:
	m.StepsLeft = a
	return g
a:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	b = l0
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	d = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
	e = i - d
	if e != 0 {
		g = e
		goto c
	}
	f = 1
	if d != 0 {
		b = b + f
		c = c + f
		goto f
	}
	goto b
d:
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a
	return 1
}
func Fn5081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, c, d, g, e int32
	if l0 == l1 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	b = l0
	c = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	g = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
	if d != g {
		goto e
	}
	e = 1
	if d != 0 {
		b = b + e
		c = c + e
		goto d
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, f, g, k int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn5108(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = j
f:
	m.StepsLeft = a
	return f
d:
	g = -1
	m.StepsLeft = a - 1
	Fn5114(m, l0, l1, 0, l2, g, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return l2
c:
	f = 0
	goto f
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	e = -1
	m.StepsLeft = a - 1
	Fn5114(m, l0, l1, 0, c, e, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, e, f, i, b int32
	c = -1
	if l0 == 0 {
		b = c
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
		if g&7 != 0 {
			b = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(h-d) < uint32(l1) {
				b = c
			} else {
				e = l1 + d
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
				f = 0
				i = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*uint8)(unsafe.Add(a, uint32(i+e))) = uint8(f)
				b = f
			}
		}
	}
	return b
}
func Fn5205(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f int32
	var d int64
	e = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = c - 1
	a = m.T0[e].(func(*base.Module, int32) int32)(m, 44)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = 0
		d = 0
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(a))) = d
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var Q, R, w, p, k, q, x, y, S, r, a, c, e, T, z, U int32
	var A, B, l, C, D, s, t, E, F, i, j, G, H, V, W, I int32
	var J, K, L, n, u, o, v, f, g, h, N, O, P int32
	_ = U
	if l3 == 0 {
		goto c
	}
	k = 0
	if base.B2i32(l4 == k)|(base.B2i32(l1 == k)|base.B2i32(l2 == k)) == k {
		goto d
	}
	P = -1
e:
	m.StepsLeft = d
	return P
c:
	Q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if !(2 <= Q) {
		p = 0
		*(*int32)(unsafe.Add(b, uint32(l2))) = p
		*(*int32)(unsafe.Add(b, uint32(l4))) = p
		m.StepsLeft = d
		return p
	}
	R = 65279
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(R)
	w = 2
	*(*int32)(unsafe.Add(b, uint32(l2))) = w
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	m.StepsLeft = d
	return w
d:
	if l3 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l4)))
	if x <= 0 {
		o = l1
		v = l3
		goto b
	}
	y = x + l3
	S = *(*int32)(unsafe.Add(b, uint32(l2)))
	r = l1 + S&-2
	a = l1
	c = l3
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 0 <= e {
		goto h
	}
	z = e & 255
	if uint32(e) <= 4294967263 {
		goto i
	}
	U = base.B2i32(uint32(e) < 4294967280)
	if uint32(e) < 4294967280 {
		goto j
	}
	A = 65536
k:
	if uint32(e) < 4294967280 {
		goto l
	}
	B = 4
m:
	l = B
	C = A
	D = z & 15
n:
	if y-c < l {
		o = a
		v = c
		goto b
	}
	s = D
	t = 1
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	E = -2
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c+t))))
	if F&192 != 128 {
		f = a
		g = c
		h = E
		goto a
	}
	i = s << 6
	j = i | F&63
	G = t + 1
	if l != G {
		s = j
		t = G
		goto o
	}
	if base.B2i32(uint32(j) < uint32(C))|base.B2i32(1114111 < uint32(i))|base.B2i32(s&67108832 == 864) != 0 {
		f = a
		g = c
		h = E
		goto a
	}
	if uint32(i) <= 65535 {
		goto p
	}
	if r-a < 4 {
		goto q
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(j)
	H = j - 65536
	V = int32(uint32(H) >> 10)
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(V)
	W = int32(uint32(H)>>18) | 216
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(W)
	I = 3
	J = I
	K = int32(uint32(i)>>8)&I | -36
	L = 4
r:
	*(*uint8)(unsafe.Add(b, uint32(a+J))) = uint8(K)
	n = c + l
	u = a + L
s:
	if uint32(n) < uint32(y) {
		a = u
		c = n
		goto g
	}
	o = u
	v = n
b:
	f = o
	g = v
	h = o - l1
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f - l1
	N = h
	O = g - l3
t:
	*(*int32)(unsafe.Add(b, uint32(l4))) = O
	P = N
	goto e
f:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	N = q
	O = q
	goto t
h:
	if !(uint32(r) <= uint32(a)) {
		T = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(T)
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(e)
		n = c + 1
		u = a + 2
		goto s
	}
	f = a
	g = c
	h = -3
	goto a
i:
	if !(uint32(e) < 4294967234) {
		l = 2
		C = 128
		D = z & 31
		goto n
	}
	f = a
	g = c
	h = -2
	goto a
j:
	A = 2048
	goto k
l:
	B = 3
	goto m
p:
	if !(uint32(r) <= uint32(a)) {
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(j)
		J = 1
		K = int32(uint32(i) >> 8)
		L = 2
		goto r
	}
	f = a
	g = c
	h = -3
	goto a
q:
	f = a
	g = c
	h = -3
	goto a
}
func Fn5389(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	e = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 8)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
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
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5078(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return c
}
func Fn5408(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = f
d:
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
c:
	c = 0
	goto d
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		goto i
	}
a:
	k = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto f
g:
	g = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto h
	}
b:
	m.StepsLeft = a
	return
i:
	i = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5442(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j int32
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
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto g
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	g = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, f, i, j, k, l, n, d int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn5520(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = h - 2
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn5493(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	l = Fn5078(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto b
d:
	if f == 14 {
		goto c
	}
	d = e
	goto b
	goto c
}
func Fn5523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, h, f, i, j, k, l, n, e int32
	d = 0
	m.StepsLeft = a - 1
	c = Fn5481(m, l0, l1, d, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = h - 2
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn5493(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	l = Fn5078(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto b
d:
	if f == 14 {
		goto c
	}
	e = d
	goto b
	goto c
}
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, f, i, j, k, l, n, d int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn5481(m, l0, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = h - 2
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn5493(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	l = Fn5078(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto b
d:
	if f == 14 {
		goto c
	}
	d = e
	goto b
	goto c
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	_ = h
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[88]))
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, _consts[89]))
		*(*int32)(unsafe.Add(b, _consts[88])) = f
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	g = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	h = Fn36(m, g, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn5622(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, d, f, g, h, i, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if e == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if d == 0 {
		b = a
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if f != 1 {
		b = a
		goto a
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	b = i
a:
	return b
b:
	g = *(*int32)(unsafe.Add(c, uint32(e)))
	if d == g {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+44))
	return h
}
func Fn5694(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e, h, g, i int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	g = d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 0
	m.StepsLeft = a - 1
	Fn5684(m, l0, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
d:
	c = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5684(m, c, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto f
	}
	g = e
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn5725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, e, f, i, c, j, g, h, b int32
	d = -1
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		b = d
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn6040(m, l1, 8817704)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if f == 0 {
		b = d
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn6043(m, f, l2, l3, l4)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	switch c {
	case 0:
		goto c
	default:
	case 2:
		b = c
		goto a
	}
	g = 0
	if c <= g {
		goto d
	}
	h = g
e:
	b = h
a:
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
d:
	h = -1
	goto e
}
func Fn5735(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 160)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, c, int32(0), int32(160))
	m.StepsLeft = a - 1
	h = Fn5078(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = h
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
	Fn5536(m, d, d, d, 18, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5809(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, g, d, h int32
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto d
	}
	d = 0
	m.StepsLeft = a - 1
	Fn5536(m, d, d, d, 1, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return
c:
	c = 0
	m.StepsLeft = a - 1
	Fn5536(m, c, c, c, 1, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn6065(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, g, i, c, j, d int32
	e = 0
	if l1 == e {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5078(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	Fn5536(m, c, c, c, 1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	d = 0
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6065(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5834(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, e, i, f, g, h, a int32
	d = -1
	if l0 == 0 {
		a = d
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c == 0 {
		a = d
		goto a
	}
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i != 1 {
		a = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if f == 0 {
		goto b
	}
	h = f
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = h
	a = 1
a:
	return a
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if g == 0 {
		a = e
		goto a
	}
	h = g
	goto c
}
func Fn5847(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, j, c int32
	d = 0
	if l0 == d {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		c = d
		goto a
	}
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g != 0 {
		goto d
	}
	b = e
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 1 {
		goto f
	}
b:
	c = 0
a:
	return c
c:
	return -1
d:
	b = g
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i != 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j != 0 {
		c = f
		goto a
	}
	goto b
	goto b
}
func Fn5848(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, f, g, b int32
	a = 0
	if l0 == a {
		return -1
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+64))
	if d == 0 {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(c, uint32(l0)+68))
		if e != 0 {
			f = e
		} else {
			f = d
		}
		g = *(*int32)(unsafe.Add(c, uint32(f)+4))
		if base.B2i32(18 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&262556 == 0) != 0 {
			b = a
		} else {
			b = 1
		}
	}
	return b
}
func Fn5870(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto e
f:
	e = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+120))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5944(m, c, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn6038(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f int32
	var d int64
	e = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = c - 1
	a = m.T0[e].(func(*base.Module, int32) int32)(m, 32)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		d = 0
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(a))) = d
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		*(*int32)(unsafe.Add(b, uint32(a))) = 21
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn6053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, b, f, g, h, c, i, j, k, n, o, l int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(d, uint32(l0)))
	f = 2
	if b == f {
		goto b
	}
	g = 3
c:
	if b == 1 {
		goto d
	}
	h = g
e:
	c = *(*int32)(unsafe.Add(d, uint32(l1)))
	i = 2
	if c == i {
		goto f
	}
	j = 3
g:
	if c == 1 {
		goto h
	}
	k = j
i:
	m.StepsLeft = a - 1
	n = Fn6054(m, b, l0, 0, h, c, l1, 0, k)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto j
	}
	l = n
k:
	m.StepsLeft = a
	return l
a:
	l = -2
	goto k
b:
	g = f
	goto c
d:
	h = 1
	goto e
f:
	j = i
	goto g
h:
	k = 1
	goto i
j:
	m.StepsLeft = a
	return 0
}
func Fn6233(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	m.StepsLeft = a - 1
	Fn6193(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	m.StepsLeft = a - 1
	g = Fn4591(m, 57626064, f, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
	goto b
}
func Fn6234(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, w, x, y, f, p, z, c, q, A, B, g, h, C, r, i int32
	var s, d, e, D, t, E, F, u, j, v, k, l, G, H, I, n int32
	_, _ = z, A
	o = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w != 8 {
		n = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f = y
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p != 0 {
		f = p
		goto e
	}
	z = 57626064
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto f
	}
	g = q
g:
	h = *(*int32)(unsafe.Add(a, _consts[90]))
	C = *(*int32)(unsafe.Add(a, _consts[91]))
	r = *(*int32)(unsafe.Add(a, uint32(h+(C|g)<<2)))
	if r == -1 {
		goto b
	}
	i = r + h
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == c {
		k = i
		goto c
	}
	d = i
	e = s
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(D != g) != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != E {
		goto d
	}
	m.StepsLeft = b - 1
	F = Fn24543(m, e+16, c+16, t)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		k = d
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto b
	}
	j = u + h
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != c {
		d = j
		e = v
		goto h
	}
	k = j
c:
	l = k
i:
	if l == 0 {
		n = o
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	n = H
a:
	m.StepsLeft = b
	return n
f:
	m.StepsLeft = b - 1
	A = Fn4540(m, c)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = B
	goto g
b:
	l = 0
	goto i
j:
	m.StepsLeft = b
	return 0
}
func Fn6236(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = f - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	if c == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return c
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn4986(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto g
	}
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn6294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		d = e
		goto a
	}
	if b == 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == g {
		d = e
		goto a
	}
	if g < f {
		goto d
	}
	h = 1
e:
	d = h
a:
	return d
b:
	return 1
c:
	return -1
d:
	h = -1
	goto e
}
func Fn6323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var h, b, i, c, j, d, k, l, e, o, n, f int32
	h = 0
	if l2 == h {
		goto b
	}
	b = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = l0 + b
	c = int32(*(*int8)(unsafe.Add(g, uint32(i))))
	if uint32(c-65) < 26 {
		goto d
	}
	j = c
e:
	d = int32(*(*int8)(unsafe.Add(g, uint32(l1+b))))
	if uint32(d-65) < 26 {
		goto f
	}
	k = d
g:
	l = j - k
	if l != 0 {
		f = l
		goto a
	}
	e = 0
	o = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	if o == e {
		f = e
		goto a
	}
	n = b + 1
	if uint32(n) < uint32(l2) {
		b = n
		goto c
	}
	f = e
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
d:
	j = c ^ 32
	goto e
f:
	k = d ^ 32
	goto g
}
func Fn6349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b, d, e, f, h, i, g int32
	c = 0
	if c < l1 {
		goto a
	}
	b = c
b:
	if b < l2 {
		goto c
	}
	d = l2
d:
	e = d + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = e - 1
	if f == 0 {
		g = 1
		goto f
	}
	m.StepsLeft = a - 1
	h = Fn6346(m, l0, 9035034)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto g
	}
	if h == 1 {
		e = f
		goto e
	}
	g = 0
f:
	m.StepsLeft = a
	return g
a:
	b = l1
	goto b
c:
	d = b
	goto d
g:
	m.StepsLeft = a
	return 0
}
func Fn6353(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d int32
	_ = f
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	f = Fn6345(m, l0, 7, 0, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+44)) = c
	} else {
	}
	if c != 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	} else {
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+44)) = 0
	m.StepsLeft = a
	return e
}
func Fn6389(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_ = k
	if l1 != 0 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn6280(m, c, 3083)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn6256(m, e, 3084)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn6251(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l1, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	m.StepsLeft = a - 1
	k = Fn6381(m, j, l0, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6390(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto d
	}
	d = 0
e:
	m.StepsLeft = a - 1
	Fn6377(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11773(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11773(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn6378(m, c, 3082, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		d = f
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn6395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, p, e, q, r, f, g, h, c, s, i, j, t, k, l, n int32
	var u, v, d int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(e == 0)|base.B2i32(e != q) != 0 {
		i = e
		j = q
		goto b
	}
	r = 1
	f = o + r
	g = p + r
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c == 0 {
		i = c
		j = h
		goto b
	}
	s = 1
	if c == h {
		f = f + s
		g = g + s
		goto c
	}
	i = c
	j = h
b:
	t = i - j
	if t != 0 {
		d = t
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == k {
		d = k
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == 0 {
		d = k
		goto a
	}
	if uint32(n) < uint32(l) {
		goto d
	}
	u = 0
e:
	if uint32(l) < uint32(n) {
		goto f
	}
	v = u
g:
	d = v
a:
	m.StepsLeft = b
	return d
d:
	u = -1
	goto e
f:
	v = 1
	goto g
}
func Fn6506(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, g, d, e, f int32
	var h, i, j int64
	m.StepsLeft = c - 1
	b = Fn11759(m, 76, 9076941, 0)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		d = b + 4
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		h = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(d))) = h
		e = b + 24
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(e))) = i
		f = b + 44
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
		j = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(f))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	} else {
	}
	m.StepsLeft = c
	return b
}
func Fn6589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, c, r, j, s, k, t, u, d, e, f, l, n, o, g, p int32
	var h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = r * 24
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	k = c - s
	if k != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	d = 0
	if c == d {
		h = d
		goto a
	}
	e = t
	f = u
	l = c
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == o {
		goto e
	}
	h = n - o
a:
	q = h
f:
	m.StepsLeft = b
	return q
b:
	q = k
	goto f
c:
	m.StepsLeft = b
	return 0
e:
	g = 1
	p = l - g
	if p != 0 {
		e = e + g
		f = f + g
		l = p
		goto d
	}
	h = d
	goto a
}
func Fn6595(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, f, e, g, b int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 < a) != 0 {
		b = a
	} else {
		d = int32(uint32(l1) >> 3)
		f = *(*int32)(unsafe.Add(c, uint32(l0)))
		if f <= d {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			if e == 0 {
				b = a
			} else {
				g = int32(*(*uint8)(unsafe.Add(c, uint32(e+d))))
				b = int32(uint32(g)>>(uint((l1^-1)&7)%32)) & 1
			}
		}
	}
	return b
}
func Fn6642(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var d, h, b, i, j, e, c int32
	var f int64
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == d {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6639(m, b+8, l0, 2)
	g = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		c = -1
		goto a
	}
	f = *(*int64)(unsafe.Add(g, uint32(b)+8))
	if uint64(f-2147483648) < 18446744069414584320 {
		goto c
	}
	e = base.I32_wrap_i64(f)
d:
	c = e
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	e = -1
	goto d
}
func Fn6700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ap, w, x, aq, e, n, y, h, z, c, A, o, B, C, D, E int32
	var f, F, p, ar, as, at, au, q, G, H, I, J, K, r, L, av int32
	var N, O, P, Q, s, d, g, t, R, S, T, aw, U, V, ax, W int32
	var X, Y, Z, aa, ab, ac, i, ad, j, ae, ay, af, ag, az, ah, ai int32
	var u, aj, k, ak, al int32
	var l, am, an, v, ao int64
	ap = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int64)(unsafe.Add(b, uint32(ap)))
	w = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if w&1 != 0 {
		goto d
	}
e:
	am = 0
	x = int32(uint32(w)>>1) & base.B2i32(l < am)
	if x != 0 {
		goto f
	}
	an = l
g:
	aq = m.G0
	e = aq - 16
	v = an
	n = 7
	y = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = base.I32_wrap_i64(v)
	*(*uint8)(unsafe.Add(b, uint32(e+8+n))) = uint8(h)
	z = 1
	c = y + z
	ao = int64(uint64(v) >> 8)
	if ao != 0 {
		v = ao
		n = n - z
		y = c
		goto h
	}
	if c != 0 {
		goto i
	}
	if l1 == 0 {
		k = 1
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(aw)
	ak = 1
j:
	al = ak
k:
	m.StepsLeft = a
	return al
d:
	if l == 0 {
		al = -1
		goto k
	}
	goto e
f:
	an = am - l
	goto g
a:
	ak = k
	goto j
c:
	if c == 1 {
		k = t
		goto a
	}
	ab = 2
	ac = X
	i = aa - ab
	ad = Y
	j = Z - ab
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 1
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(i+ae))))
	af = 255
	ag = ad + (ay^d)&af
	*(*uint8)(unsafe.Add(b, uint32(j+ae))) = uint8(ag)
	az = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ah = 8
	ai = (az^d)&af + int32(uint32(ag)>>(uint(ah)%32))
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ai)
	u = 2
	aj = ac - u
	if aj != 0 {
		ac = aj
		i = i - u
		ad = int32(uint32(ai) >> (uint(ah) % 32))
		j = j - u
		goto l
	}
	k = t
	goto a
m:
	U = c - 1
	V = T + U
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	W = S + (ax ^ d&255)
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(W)
	X = U
	Y = int32(uint32(W) >> 8)
	Z = V
	aa = e + 15
	goto c
i:
	if x == 0 {
		goto n
	}
	o = 255
	if 128 < uint32(h&o) {
		goto o
	}
	if h&255 != 128 {
		goto p
	}
	if 2 <= uint32(c) {
		goto q
	}
	s = 0
r:
	d = 0 - s
	g = s
b:
	t = g + c
	if l1 == 0 {
		k = t
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(d)
	R = 1
	S = d & R
	T = l1 + g
	if c&R != 0 {
		goto m
	}
	X = c
	Y = S
	Z = T + c
	aa = e + 16
	goto c
n:
	A = 0
	d = A
	g = base.B2i32(base.I32_extend8_s(h) < A)
	goto b
o:
	d = o
	g = 1
	goto b
p:
	d = o
	g = 0
	goto b
q:
	B = c - 1
	C = 3
	D = B & C
	E = 0
	if uint32(C) <= uint32(c-2) {
		goto s
	}
	I = E
	J = 1
t:
	K = D
	r = J + e - c + 16
	L = I
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	N = L | av
	O = 1
	P = K - O
	if P != 0 {
		K = P
		r = r + O
		L = N
		goto u
	}
	Q = N
v:
	s = base.B2i32(Q != 0)
	goto r
s:
	f = e - c + 20
	F = E
	p = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(f-2))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(f-3))))
	q = ar | (as | (at | (F | au)))
	G = 4
	H = p + G
	if B&-4 != H {
		f = f + G
		F = q
		p = H
		goto w
	}
	if D == 0 {
		Q = q
		goto v
	}
	I = q
	J = p + 5
	goto t
}
func Fn6708(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, j, k, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == b {
		goto b
	}
	c = e
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h&1 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = c + k
a:
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		d = b
		goto a
	}
	c = g
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return c + i - j
}
func Fn6711(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, d, g int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = e & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	m.StepsLeft = b - 1
	d = Fn11760(m, 20, 9076941, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	m.StepsLeft = b
	return base.B2i32(d != 0)
}
func Fn6714(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	c = Fn11760(m, 20, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
		g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		*(*int32)(unsafe.Add(b, uint32(c))) = g
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
		h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
		d = 1
	} else {
		d = 0
	}
	m.StepsLeft = a
	return d
}
func Fn6742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j int32
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	m.StepsLeft = a - 1
	h = Fn24556(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn6743(m, l0, l1, h, 4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	c = l0
	goto c
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8649446)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 15, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if e == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8528958)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 197, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if e == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8528951)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 198, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6773(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11514(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, b, e, g, i, j, f int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	e = 0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = e
	g = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if g == e {
		f = e
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6255(m, g, b+4)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = i
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
}
func Fn6803(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	_ = g
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn24500(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = d
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn6822(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i int32
	e = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 57158248)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8412320)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 524302, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
}
func Fn6879(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6662(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6280(m, f, 3207)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11763(m, h, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l1 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	d = Fn6518(m, l1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	g = Fn6518(m, l2, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	if l3 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	j = Fn6518(m, l3, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
d:
	m.StepsLeft = a
	return 1
}
func Fn6989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, h, i, j, k, l, g, d int32
	e = 1
	if l1 == 0 {
		d = e
		goto a
	}
	f = l1
	c = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+108))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		goto d
	}
	d = 0
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 0
d:
	g = f - 1
	if g != 0 {
		f = g
		c = c + 4
		goto b
	}
	d = e
	goto a
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, y, e, z, A, B, C, D, f, r, E, s, g, F, c int32
	var h, d, i, t, j, u, G, H, k, l, v, n, I, J, o, K int32
	var L, w, x int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn6449(m, l4)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6451(m, l4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	A = Fn6942(m, e, l3, q, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn6941(m, l1, l2, e, q, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = base.B2i32(C != 0)
b:
	if l4 != 0 {
		goto f
	}
c:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if r != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	F = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	c = *(*int32)(unsafe.Add(a, uint32(F+s<<2)))
	if uint32(g) <= uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	d = g - c
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = h - d
	i = 1
	t = (h - i) & 15
	if d&i == 0 {
		k = d
		l = t
		goto e
	}
	j = 1
	u = d - j
	if h&15 != j {
		k = u
		l = t - j
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = H
	k = u
	l = 15
e:
	if g == c+i {
		goto d
	}
	v = k
	n = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto i
	}
	o = n - 1
j:
	if o != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = L
	w = 15
l:
	x = v - 2
	if x != 0 {
		v = x
		n = w
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = c
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = r - 1
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = J
	o = 15
	goto j
k:
	w = o - 1
	goto l
}
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l5)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+52))
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8401699)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 152, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a - 1
	f = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+192))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8559603)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 170, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+196))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8657519)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 170, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+200))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8657470)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 170, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, c int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	m.StepsLeft = a - 1
	g = Fn6518(m, e, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	m.StepsLeft = a - 1
	k = Fn6518(m, i, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	m.StepsLeft = a - 1
	p = Fn6518(m, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = r
	c = 1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn7072(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, d, h, c, e, i, j, n, o, f, p, k, q, r, s int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	d = l
f:
	if 0 < d {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn6265(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	d = -1
	goto f
g:
	h = d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = 0
	if c == e {
		f = e
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i == 0 {
		f = e
		goto b
	}
	j = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n+j<<2)))
	f = o
b:
	m.StepsLeft = a - 1
	Fn11763(m, f, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	k = h - 1
	if k != 0 {
		h = k
		goto i
	}
	goto h
a:
	m.StepsLeft = a
	return
}
func Fn7114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, c, i, j, k, l, n, o, p int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	if c == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, j, k)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return o
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn7131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, e, h, i, j int32
	_ = i
	m.StepsLeft = a - 1
	d = Fn6796(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11759(m, 8, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6331(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, e, h, i, j int32
	_ = i
	m.StepsLeft = a - 1
	d = Fn7118(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11759(m, 8, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6331(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var H, g, t, I, ah, c, d, h, J, ai, u, i, K, aj, f, j int32
	var v, n, w, L, o, N, ak, x, O, al, y, P, Q, am, z, R int32
	var an, A, B, S, ao, T, ap, aq, U, C, e, k, V, W, X, ar int32
	var D, Y, as, E, Z, aa, at, p, ab, au, q, r, ac, ad, ae, F int32
	var af, ag, av, aw, ax, l, s, G int32
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == H {
		G = 1
		goto c
	}
	t = l0 + 8
	I = 0
	if l0 == I {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if ah&2 == 0 {
		goto d
	}
	c = 10830144
i:
	if g <= 0 {
		goto j
	}
	d = g
	h = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if J < 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J+c))))
	if ai != 224 {
		goto e
	}
	u = 1
	if u < d {
		d = d - u
		h = h + u
		goto k
	}
	s = 0
f:
	if s < 0 {
		G = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	G = 1
c:
	m.StepsLeft = b
	return G
d:
	c = 10830272
	goto i
a:
	s = l
	goto f
b:
	v = -1
	if f&3 != 0 {
		l = v
		goto a
	}
	if f == 0 {
		goto l
	}
	if 5 <= f {
		goto m
	}
	e = l1
	k = j
	V = 3
n:
	W = 255
	X = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= X {
		goto o
	}
	D = W
p:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 0 <= Y {
		goto q
	}
	E = W
r:
	Z = 255
	aa = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if 0 <= aa {
		goto s
	}
	p = Z
t:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	if 0 <= ab {
		goto u
	}
	q = Z
v:
	if base.I32_extend8_s(D|E|p|q) < 0 {
		l = v
		goto a
	}
	r = 255
	ac = E&r<<12 | D&r<<18
	ad = p << 6 & 16320
	ae = ac | ad
	F = int32(uint32(ac) >> 16)
	af = 61
	ag = base.B2i32(q&r == af) + base.B2i32(p&r == af)
	switch ag - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	aw = q | ad
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aw)
	ax = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ax)
g:
	l = V - ag
	goto a
j:
	f = g
	j = t
	goto b
e:
	if uint32(d) < 4 {
		goto y
	}
	i = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(t+g-1+i))))
	if K < 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K+c))))
	if aj&236 != 224 {
		goto h
	}
	if 4 < d+i {
		i = i - 1
		goto z
	}
	l = -1
	goto a
y:
	f = d
	j = h
	goto b
A:
	f = d + i
	j = h
	goto b
h:
	goto A
l:
	s = 0
	goto f
m:
	n = 0
	w = I
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 255
	o = j + w
	N = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= N {
		goto C
	}
	x = L
D:
	O = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	if 0 <= O {
		goto E
	}
	y = L
F:
	P = 255
	Q = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	if 0 <= Q {
		goto G
	}
	z = P
H:
	R = int32(*(*int8)(unsafe.Add(a, uint32(o+3))))
	if 0 <= R {
		goto I
	}
	A = P
J:
	if base.I32_extend8_s(x|y|z|A) < 0 {
		l = v
		goto a
	}
	B = n + l1
	S = z << 6
	ao = A | S
	*(*uint8)(unsafe.Add(a, uint32(B+2))) = uint8(ao)
	T = y << 12
	ap = int32(uint32(T|S&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(ap)
	aq = int32(uint32(T&983040|x<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aq)
	U = n + 3
	C = w + 4
	if C < f-4 {
		n = U
		w = C
		goto B
	}
	e = U + l1
	k = j + C
	V = n + 6
	goto n
C:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(N+c))))
	x = ak
	goto D
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(O+c))))
	y = al
	goto F
G:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+Q))))
	z = am
	goto H
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+R))))
	A = an
	goto J
o:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(X+c))))
	D = ar
	goto p
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Y+c))))
	E = as
	goto r
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+aa))))
	p = at
	goto t
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ab+c))))
	q = au
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	av = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(av)
	goto g
x:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	goto g
}
func Fn7200(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 3
	c = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	return
}
func Fn7222(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, j, e, k int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a - 1
	Fn7228(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		d = i
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn7228(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6287(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11514(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7240(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6287(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11514(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, H, q, l, c, I, d, r, e, s, t, J, u, K, v, w int32
	var f, n, x, y, o, g, L, h, z, i, A, B, N, C, O, D int32
	var E, j, p, F, P, G int32
	_ = H
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	if base.B2i32(l0 == k)|base.B2i32(l1 == k) != 0 {
		goto e
	}
	H = 57121464
	if l1 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto g
	}
	c = 1
h:
	I = *(*int32)(unsafe.Add(a, _consts[95]))
	if l != I {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, _consts[96]))
	if r < d {
		f = c
		goto a
	}
	if r <= d {
		goto i
	}
j:
	if l != 0 {
		goto k
	}
	w = -1
l:
	f = w
a:
	n = f
c:
	if n < 0 {
		goto m
	}
	if l0 != 0 {
		goto n
	}
	x = 0
o:
	if x == 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o != 0 {
		goto q
	}
	g = 1
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != L {
		j = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z < h {
		j = g
		goto b
	}
	if z <= h {
		goto s
	}
t:
	if o != 0 {
		goto u
	}
	E = -1
v:
	j = E
b:
	p = j
d:
	if p < 0 {
		goto w
	}
	F = 32
x:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = F | P
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	m.StepsLeft = b
	return 0
e:
	G = 64
	goto y
f:
	if l1 != 0 {
		goto z
	}
	q = 1
A:
	n = q
	goto c
z:
	q = -1
	goto A
g:
	c = -1
	goto h
i:
	e = d<<2 - 4
	s = d + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s - 1
	if t <= 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(J+e)))
	K = *(*int32)(unsafe.Add(a, _consts[97]))
	v = *(*int32)(unsafe.Add(a, uint32(K+e)))
	if uint32(v) < uint32(u) {
		f = c
		goto a
	}
	if uint32(v) <= uint32(u) {
		e = e - 4
		s = t
		goto B
	}
	goto j
C:
	n = 0
	goto c
k:
	w = 1
	goto l
m:
	F = 16
	goto x
n:
	x = l1
	goto o
p:
	if l1 != 0 {
		goto D
	}
	y = base.B2i32(l0 != 0)
E:
	p = y
	goto d
D:
	y = -1
	goto E
q:
	g = -1
	goto r
s:
	i = h<<2 - 4
	A = h + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if B <= 0 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(N+i)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(O+i)))
	if uint32(D) < uint32(C) {
		j = g
		goto b
	}
	if uint32(D) <= uint32(C) {
		i = i - 4
		A = B
		goto F
	}
	goto t
G:
	p = 0
	goto d
u:
	E = 1
	goto v
w:
	m.StepsLeft = b
	return 1
}
func Fn7309(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, b, d, e, j, f, g, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if d != 0 {
		goto a
	}
	h = -1
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return h
a:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	m.StepsLeft = a - 1
	e = Fn7023(m, b+8, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = 0
	if f < e {
		goto d
	}
	g = f
e:
	h = g
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	g = e
	goto e
}
func Fn7385(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn11763(m, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn7394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, h, i, e, j, f, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c
	if c != 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8424905)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11757(m, 60, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	k = Fn6277(m, f, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return base.B2i32(0 < k)
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7426(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn8045(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6434(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8248(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn11763(m, j, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l4)))
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
	} else {
	}
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		e = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
	} else {
	}
	if l3 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l4)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = g
	} else {
	}
	return 1
}
func Fn7571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 9076941
	m.StepsLeft = a - 1
	f = Fn6358(m, l2, 8514628, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn7103(m, l2, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = base.B2i32(h != 0)
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
}
func Fn7575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 9076941
	m.StepsLeft = a - 1
	f = Fn6358(m, l2, 8514628, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn7567(m, l2, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = base.B2i32(0 < h)
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
}
func Fn7600(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11514(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, g, h, f, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return -1
b:
	d = 0
	m.StepsLeft = a - 1
	g = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, d, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return g
	}
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
}
func Fn7662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	_ = g
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn7663(m, c, l2, l3, 8758145)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6346(m, l2, 9076890)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn7663(m, i, l2, l3, 8785970)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7669(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k int32
	m.StepsLeft = a - 1
	d = Fn8486(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn7938(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+133)))
	if k&32 == 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8776580)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 11, 108, c, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a
	return 0
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, e, h, i, j, f, k, l, n int32
	if l1 < 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		c = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l1
		c = l1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = 0
	if base.B2i32(d == e)|base.B2i32(c < e) != 0 {
		f = e
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		if h <= c {
			f = 0
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			j = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
			f = j
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return l
}
func Fn7684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d, f, g int32
	m.StepsLeft = a - 1
	b = Fn11760(m, 152, 9076941, 0)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(c, uint32(b)+144)) = l0
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn6311(m, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+148)) = d
	if d != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11763(m, b, 9076941, 0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return b
e:
	m.StepsLeft = a
	return b
}
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 9076941
	m.StepsLeft = a - 1
	f = Fn6358(m, l2, 8514628, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn6562(m, l2, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = base.B2i32(0 < h)
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
}
func Fn7825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, e, i, f int32
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = l1
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	m.StepsLeft = a - 1
	Fn11763(m, g, 9076941, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+220)) = d
	if l2 == d {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6311(m, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+220)) = e
	if e == 0 {
		f = c
		goto c
	}
a:
	f = 1
c:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
}
func Fn7853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, bg, af, bh, j, e, ag, ah, ai, k, aj, ak, l int32
	var n, al, am, o, p, an, q, r, ao, s, t, ap, aq, ar, as, at int32
	var au, av, aw, bi, u, ax, ay, v, az, w, x, aA, y, z, aB, A int32
	var B, aC, aD, C, aE, bj, D, aF, E, F, aG, aH, aI, bk, aJ, G int32
	var aK, H, d, aL, bl, bm, aM, aN, aO, aP, aQ, I, J, K, bn, aR int32
	var bo, L, f, aS, aT, aU, N, aV, aW, O, P, aX, aY, Q, R, aZ int32
	var S, T, a0, U, V, a1, a2, a3, a4, a5, a6, a7, a8, bp, W, a9 int32
	var ba, X, bb, Y, Z, bc, aa, ab, bd, ac, ad, be, bf, ae, bq int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = h - 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bg&4 != 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(bi+i<<2)))
	ax = 0
	ay = 16
	v = int32(uint32(u) >> (uint(ay) % 32))
	if v != 0 {
		goto g
	}
	az = ax
h:
	if v != 0 {
		goto i
	}
	w = u
j:
	x = int32(uint32(w) >> 8)
	if x != 0 {
		goto k
	}
	aA = 0
l:
	if x != 0 {
		goto m
	}
	y = w
n:
	z = int32(uint32(y) >> 4)
	if z != 0 {
		goto o
	}
	aB = 0
p:
	if z != 0 {
		goto q
	}
	A = y
r:
	B = int32(uint32(A) >> 2)
	if B != 0 {
		goto s
	}
	aC = 0
t:
	if B != 0 {
		goto u
	}
	aD = A
v:
	C = i<<5 | base.B2i32(u != ax) | az | aA | aB | aC + base.B2i32(1 < uint32(aD))
b:
	aE = C & 7
	if l1 != 0 {
		goto w
	}
x:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = J - 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bn&4 != 0 {
		goto y
	}
	if J == 0 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(bp+K<<2)))
	a9 = 0
	ba = 16
	X = int32(uint32(W) >> (uint(ba) % 32))
	if X != 0 {
		goto A
	}
	bb = a9
B:
	if X != 0 {
		goto C
	}
	Y = W
D:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto E
	}
	bc = 0
F:
	if Z != 0 {
		goto G
	}
	aa = Y
H:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto I
	}
	bd = 0
J:
	if ab != 0 {
		goto K
	}
	ac = aa
L:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto M
	}
	be = 0
N:
	if ad != 0 {
		goto O
	}
	bf = ac
P:
	ae = K<<5 | base.B2i32(W != a9) | bb | bc | bd | be + base.B2i32(1 < uint32(bf))
c:
	bq = base.I32_div_s(ae+7, int32(8))
	m.StepsLeft = b
	return bq + base.B2i32(aE == 0)
d:
	m.StepsLeft = b
	return -1
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < af {
		goto Q
	}
	av = g
R:
	if h != 0 {
		goto S
	}
	aw = 0
T:
	C = aw
	goto b
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	j = bh
	e = i
	ag = g
	ah = af
	ai = g
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto V
	}
	k = -1
W:
	aj = 0
	ak = 16
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	n = int32(uint32(l) >> (uint(ak) % 32))
	if n != 0 {
		goto X
	}
	al = aj
Y:
	am = 0
	if n != 0 {
		goto Z
	}
	o = l
aa:
	p = int32(uint32(o) >> 8)
	if p != 0 {
		goto ab
	}
	an = am
ac:
	if p != 0 {
		goto ad
	}
	q = o
ae:
	r = int32(uint32(q) >> 4)
	if r != 0 {
		goto af
	}
	ao = 0
ag:
	if r != 0 {
		goto ah
	}
	s = q
ai:
	t = int32(uint32(s) >> 2)
	if t != 0 {
		goto aj
	}
	ap = 0
ak:
	if t != 0 {
		goto al
	}
	aq = s
am:
	if e != 0 {
		goto an
	}
	ar = al | base.B2i32(l != am) | an | ao | ap + base.B2i32(1 < uint32(aq))
ao:
	as = (k^-1)&32 + ag + ar
	at = 1
	au = ah - at
	if au != 0 {
		j = j + 4
		e = e - at
		ag = as
		ah = au
		ai = k
		goto U
	}
	av = as
	goto R
V:
	k = ai
	goto W
X:
	al = ak
	goto Y
Z:
	o = n
	goto aa
ab:
	an = 8
	goto ac
ad:
	q = p
	goto ae
af:
	ao = 4
	goto ag
ah:
	s = r
	goto ai
aj:
	ap = 2
	goto ak
al:
	aq = t
	goto am
an:
	ar = aj
	goto ao
S:
	aw = av
	goto T
f:
	C = 0
	goto b
g:
	az = ay
	goto h
i:
	w = v
	goto j
k:
	aA = 8
	goto l
m:
	y = x
	goto n
o:
	aB = 4
	goto p
q:
	A = z
	goto r
s:
	aC = 2
	goto t
u:
	aD = B
	goto v
w:
	if aE != 0 {
		goto ap
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bj)
	D = l1 + 1
aq:
	aF = 0
	m.StepsLeft = b - 1
	E = Fn6512(m, c)
	a = m.M
	b = m.StepsLeft
	F = base.I32_div_s(E+7, int32(8))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG == aF {
		goto ar
	}
	if uint32(E+14) < 15 {
		goto a
	}
	aH = 1
	aI = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = 2
	G = aI - bk<<(uint(aJ)%32)
	aK = aI
	H = F
	d = aF
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 31
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+d&-4)))
	aM = 255
	aN = G >> (uint(aL) % 32) & int32(uint32(bm)>>(uint(d<<3)%32)) & aM
	aO = aN + aK
	*(*uint8)(unsafe.Add(a, uint32(H+(D-aH)))) = uint8(aO)
	aP = 1
	aQ = H - aP
	if aQ != 0 {
		G = G + aP
		aK = base.B2i32(uint32(aO&aM) < uint32(aN))
		H = aQ
		d = int32(uint32(d+(aH-aG<<(uint(aJ)%32)))>>(uint(aL)%32)) + d
		goto as
	}
a:
	goto x
ap:
	D = l1
	goto aq
ar:
	if uint32(E+14) < 15 {
		goto a
	}
	if F == 0 {
		goto a
	}
	base.MemoryFill(m, D, int32(0), F)
	goto a
y:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < aR {
		goto at
	}
	a7 = I
au:
	if J != 0 {
		goto av
	}
	a8 = 0
aw:
	ae = a8
	goto c
at:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	L = bo
	f = K
	aS = I
	aT = aR
	aU = I
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto ay
	}
	N = -1
az:
	aV = 0
	aW = 16
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	P = int32(uint32(O) >> (uint(aW) % 32))
	if P != 0 {
		goto aA
	}
	aX = aV
aB:
	aY = 0
	if P != 0 {
		goto aC
	}
	Q = O
aD:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto aE
	}
	aZ = aY
aF:
	if R != 0 {
		goto aG
	}
	S = Q
aH:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto aI
	}
	a0 = 0
aJ:
	if T != 0 {
		goto aK
	}
	U = S
aL:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto aM
	}
	a1 = 0
aN:
	if V != 0 {
		goto aO
	}
	a2 = U
aP:
	if f != 0 {
		goto aQ
	}
	a3 = aX | base.B2i32(O != aY) | aZ | a0 | a1 + base.B2i32(1 < uint32(a2))
aR:
	a4 = (N^-1)&32 + aS + a3
	a5 = 1
	a6 = aT - a5
	if a6 != 0 {
		L = L + 4
		f = f - a5
		aS = a4
		aT = a6
		aU = N
		goto ax
	}
	a7 = a4
	goto au
ay:
	N = aU
	goto az
aA:
	aX = aW
	goto aB
aC:
	Q = P
	goto aD
aE:
	aZ = 8
	goto aF
aG:
	S = R
	goto aH
aI:
	a0 = 4
	goto aJ
aK:
	U = T
	goto aL
aM:
	a1 = 2
	goto aN
aO:
	a2 = V
	goto aP
aQ:
	a3 = aV
	goto aR
av:
	a8 = a7
	goto aw
z:
	ae = 0
	goto c
A:
	bb = ba
	goto B
C:
	Y = X
	goto D
E:
	bc = 8
	goto F
G:
	aa = Z
	goto H
I:
	bd = 4
	goto J
K:
	ac = ab
	goto L
M:
	be = 2
	goto N
O:
	bf = ad
	goto P
}
func Fn7880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ab, ac, ad, ae, af, e, f, g, ag, B, ah, h, c, C, D, E int32
	var i, F, G, j, k, H, I, l, n, J, o, p, K, q, r, L int32
	var N, O, P, Q, R, S, T, ai, s, U, V, t, W, u, v, X int32
	var w, x, Y, y, z, Z, aa, A, d int32
	m.StepsLeft = a - 1
	ab = Fn6481(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ad == 0 {
		d = 0
		goto a
	}
	m.StepsLeft = a - 1
	ae = Fn6495(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		d = -1
		goto a
	}
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = f - 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if ag&4 != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(ai+g<<2)))
	U = 0
	V = 16
	t = int32(uint32(s) >> (uint(V) % 32))
	if t != 0 {
		goto f
	}
	W = U
g:
	if t != 0 {
		goto h
	}
	u = s
i:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto j
	}
	X = 0
k:
	if v != 0 {
		goto l
	}
	w = u
m:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto n
	}
	Y = 0
o:
	if x != 0 {
		goto p
	}
	y = w
q:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto r
	}
	Z = 0
s:
	if z != 0 {
		goto t
	}
	aa = y
u:
	A = g<<5 | base.B2i32(s != U) | W | X | Y | Z + base.B2i32(1 < uint32(aa))
c:
	d = base.B2i32(l3>>1-100 < A)
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 0 < B {
		goto v
	}
	S = e
w:
	if f != 0 {
		goto x
	}
	T = 0
y:
	A = T
	goto c
v:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = ah
	c = g
	C = e
	D = B
	E = e
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto A
	}
	i = -1
B:
	F = 0
	G = 16
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	k = int32(uint32(j) >> (uint(G) % 32))
	if k != 0 {
		goto C
	}
	H = F
D:
	I = 0
	if k != 0 {
		goto E
	}
	l = j
F:
	n = int32(uint32(l) >> 8)
	if n != 0 {
		goto G
	}
	J = I
H:
	if n != 0 {
		goto I
	}
	o = l
J:
	p = int32(uint32(o) >> 4)
	if p != 0 {
		goto K
	}
	K = 0
L:
	if p != 0 {
		goto M
	}
	q = o
N:
	r = int32(uint32(q) >> 2)
	if r != 0 {
		goto O
	}
	L = 0
P:
	if r != 0 {
		goto Q
	}
	N = q
R:
	if c != 0 {
		goto S
	}
	O = H | base.B2i32(j != I) | J | K | L + base.B2i32(1 < uint32(N))
T:
	P = (i^-1)&32 + C + O
	Q = 1
	R = D - Q
	if R != 0 {
		h = h + 4
		c = c - Q
		C = P
		D = R
		E = i
		goto z
	}
	S = P
	goto w
A:
	i = E
	goto B
C:
	H = G
	goto D
E:
	l = k
	goto F
G:
	J = 8
	goto H
I:
	o = n
	goto J
K:
	K = 4
	goto L
M:
	q = p
	goto N
O:
	L = 2
	goto P
Q:
	N = r
	goto R
S:
	O = F
	goto T
x:
	T = S
	goto y
e:
	A = 0
	goto c
f:
	W = V
	goto g
h:
	u = t
	goto i
j:
	X = 8
	goto k
l:
	w = v
	goto m
n:
	Y = 4
	goto o
p:
	y = x
	goto q
r:
	Z = 2
	goto s
t:
	aa = z
	goto u
}
func Fn7908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
	} else {
	}
	if l1 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		e = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
	} else {
	}
	if l3 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		*(*int32)(unsafe.Add(a, uint32(l3))) = h
	} else {
	}
	return 1
}
func Fn7943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, d, j, k, l, n, o, e, p, q, r, s, t int32
	var c int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	m.StepsLeft = a - 1
	h = Fn8475(m, f, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		c = 29
		goto b
	}
	d = 1
	m.StepsLeft = a - 1
	j = Fn7938(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn7938(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+152))
	m.StepsLeft = a - 1
	e = Fn7939(m, l0, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8486(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn7940(m, q, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, h, i, j, k, l, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	m.StepsLeft = a - 1
	h = Fn8601(m, d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h <= l2 {
		goto b
	}
	f = 0
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	j = Fn8461(m, d, l1, b+12)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if j <= 0 {
		goto d
	}
	e = l
e:
	f = e
	goto c
d:
	e = -1
	goto e
}
func Fn7994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	e = Fn6585(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	switch e - 22 {
	case 0, 2:
		goto b
	default:
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8677676)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 113, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	k = Fn8481(m, j+8, l1, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return k
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, e, f, g, k, l int32
	c = 0
	if l0 == c {
		e = c
		f = c
		goto a
	}
	h = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == h {
		e = c
		f = h
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	j = *(*int32)(unsafe.Add(b, uint32(d)+28))
	e = i
	f = j
a:
	m.StepsLeft = a - 1
	g = Fn6676(m, l0, l1, l2, 57181616, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn7996(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e int32
	if l0 != 0 {
		goto b
	}
c:
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if l2 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return
}
func Fn8052(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, c, l, n, d, o, e, p, f int32
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn6585(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn6577(m, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8039(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = c
d:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 57193876
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, d, 8747921)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, 229, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = d
	goto d
}
func Fn8080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8663664)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 786689, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8663683)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 786689, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8096(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, k, d, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 407 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j == 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k != 0 {
		goto c
	}
	d = 683
d:
	b = d
a:
	return b
b:
	return 682
c:
	d = 0
	goto d
}
func Fn8101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+188))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8403289)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 160, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8140(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, d, e, n, o, p, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	c = Fn6444(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = 0
	m.StepsLeft = a - 1
	e = Fn8093(m, j, k, l, d, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6448(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 1 {
		goto c
	}
	g = e
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = p + f
	g = f
	goto d
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, h, i, c int32
	m.StepsLeft = a - 1
	d = Fn8174(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if d <= 0 {
		c = d
	} else {
		e = 0
		switch l0 - 2 {
		case 0, 3:
			g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
			if g != 1 {
				c = e
			} else {
				h = *(*int32)(unsafe.Add(b, uint32(l2)+24))
				i = *(*int32)(unsafe.Add(b, uint32(l2)+28))
				*(*int32)(unsafe.Add(b, uint32(h))) = i
				c = 1
			}
		default:
			c = e
		}
	}
	m.StepsLeft = a
	return c
}
func Fn8276(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11514(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn8328(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e int32
	m.StepsLeft = a - 1
	c = Fn11760(m, 60, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = -1
		*(*int64)(unsafe.Add(b, uint32(c))) = 8589936640
		d = 1
		*(*uint8)(unsafe.Add(b, uint32(c)+36)) = uint8(d)
		*(*int32)(unsafe.Add(b, uint32(l0)+80)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+56)) = 2
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c + 28
		e = d
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn8339(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e int32
	m.StepsLeft = a - 1
	c = Fn11759(m, 24, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		d = 0
		*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(c))) = 962072676352
		*(*int32)(unsafe.Add(b, uint32(l0)+80)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+56)) = 2
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c + 12
		e = 1
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn8345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	h = Fn8253(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if c != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	k = Fn7311(m, l3, l4, l1, l2, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
d:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn8598(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if base.B2i32(d <= 0)|base.B2i32(l4 != d) != 0 {
		e = 0
		goto d
	}
	goto b
	goto b
}
func Fn8397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, i, f, j, k, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8375(m, d, 135)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	c = e
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = Fn8250(m, l0, i, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto e
	}
	m.StepsLeft = a - 1
	Fn7375(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	g = 0
e:
	m.StepsLeft = a
	return g
b:
	c = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, b, g, h, i, j, k, l, d int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	m.StepsLeft = a - 1
	g = Fn8416(m, l0, b+12, b+8)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 32
	d = 1
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	k = Fn7344(m, l1, i, j)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	goto c
	goto c
}
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, b, g, h, i, j, k, l, d int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	m.StepsLeft = a - 1
	g = Fn8416(m, l0, b+12, b+8)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 56
	d = 1
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	k = Fn7372(m, l1, i, j)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	goto c
	goto c
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d, e, f, c, g, h, i int32
	if l3 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8748077)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 152, c, c)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	h = Fn8441(m, l0, -1, l1, l2, 0, b)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	b = Fn8039(m, l3)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn8481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, h, i, e, j, f, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8416301)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11757(m, 11, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	k = Fn8482(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return k
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8528(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, e int32
	m.StepsLeft = a - 1
	c = Fn11766(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[98])) = c
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8630121)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 524303, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
c:
	*(*int32)(unsafe.Add(b, _consts[99])) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	e = 1
	goto c
}
func Fn8534(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, e int32
	m.StepsLeft = a - 1
	c = Fn11771(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[100])) = c
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11773(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[100])) = 0
	e = 0
c:
	*(*int32)(unsafe.Add(b, _consts[102])) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	d = 1
	*(*uint8)(unsafe.Add(b, _consts[101])) = uint8(d)
	e = d
	goto c
	goto b
}
func Fn8551(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j int32
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c - d
	if d < c {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn11763(m, f, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn11514(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn8574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, e, f, k, l, n int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if g&2 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+40))
	e = j
d:
	m.StepsLeft = a - 1
	f = Fn8593(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f <= 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn8539(m, e, l1, f, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < l)
b:
	m.StepsLeft = a - 1
	h = Fn8558(m, l0, 6, 0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
c:
	e = 0
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn8580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, e, j, k, l, f, n, o int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if c != 0 {
		goto c
	}
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if e != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn6577(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
e:
	m.StepsLeft = a - 1
	n = Fn8872(m, d, d, f, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	h = Fn8872(m, c, g, 0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = e
	goto e
}
func Fn8595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, e, j, k, l, f, n, o int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c != 0 {
		goto c
	}
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if e != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn6577(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
e:
	m.StepsLeft = a - 1
	n = Fn8872(m, d, d, f, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a - 1
	h = Fn8872(m, c, g, 0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = e
	goto e
}
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, b, d int32
	e = l1
	c = 1600 - l2<<1
	if uint32(c) <= 1351 {
		b = 0
		base.MemoryFill(m, l0, b, int32(200))
		*(*int32)(unsafe.Add(a, uint32(l0)+396)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+376)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+380)) = uint8(e)
		d = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = int32(uint32(c) >> (uint(d) % 32))
		*(*int32)(unsafe.Add(a, uint32(l0)+372)) = int32(uint32(l3) >> (uint(d) % 32))
	} else {
	}
	return
}
func Fn8673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	j = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8451362)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 524294, 524556, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8683(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8448(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn8448(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8448(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8452(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn8452(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8452(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn8756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, l, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	f = Fn6585(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 912 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8738(m, l0, 0, l3, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < k {
		goto c
	}
	d = -1
d:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8401518)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 155, c, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	d = 2
	goto d
}
func Fn8764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, i, f, j, k, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn7915(m, d, 135)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	c = e
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = Fn8250(m, l0, i, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto e
	}
	m.StepsLeft = a - 1
	Fn8696(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	g = 0
e:
	m.StepsLeft = a
	return g
b:
	c = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, i, f, j, k, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8171(m, d, 135)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	c = e
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = Fn8250(m, l0, i, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto e
	}
	m.StepsLeft = a - 1
	Fn7293(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	g = 0
e:
	m.StepsLeft = a
	return g
b:
	c = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn8807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, e, f, j, k, l, g, n, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn7320(m, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	if c != 0 {
		e = c
		goto a
	}
	m.StepsLeft = a
	return 0
a:
	f = 8
	j = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	k = Fn7211(m, e+f, j+f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(b, uint32(g)+108))
	h = 1
	*(*int32)(unsafe.Add(b, uint32(g)+108)) = n + h
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn8813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k int32
	_ = j
	m.StepsLeft = a - 1
	c = Fn7857(m, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+108))
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = i + 1
	m.StepsLeft = a - 1
	j = Fn8250(m, l0, 116, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8732160)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 10, 524298, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, n, g, h, i, o, j, k, l int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(b, uint32(d)+16))
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(b, uint32(n)+16))
	if base.B2i32(e == c)|(base.B2i32(f == c)|base.B2i32(g == c)) != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	i = Fn8084(m, f, g, e, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if i != 1 {
		goto c
	}
	j = h
d:
	if i != 0 {
		goto e
	}
	k = 1
f:
	l = k
g:
	m.StepsLeft = a
	return l
a:
	l = -2
	goto g
b:
	m.StepsLeft = a
	return 0
c:
	j = -2
	goto d
e:
	k = j
	goto f
}
func Fn8849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, f, h, i, d, j, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if e != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	k = Fn8245(m, l0, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	c = Fn8135(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn8250(m, l0, 408, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	Fn8134(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn8853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e int32
	if l4 == 0 {
		return
	}
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l4)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
	} else {
	}
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
	} else {
	}
	if l2 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
	} else {
	}
	if l3 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l4)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = e
	} else {
	}
	return
}
func Fn8862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, d, e, f, n, o, p, b, g, q, r, s, h, j int32
	var i int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 <= c) != 0 {
		i = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = *(*int32)(unsafe.Add(a, uint32(k)))
		if base.B2i32(l == 1) == 0 {
			i = c
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			e = l1 - 1
			f = 0
			if base.B2i32(d == f)|base.B2i32(e < f) != 0 {
				b = f
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(d)))
				if n <= e {
					b = 0
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(d)+4))
					p = *(*int32)(unsafe.Add(a, uint32(o+e<<2)))
					b = p
				}
			}
			if b != 0 {
				g = 0
				if base.B2i32(b == g)|0 != 0 {
					h = g
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(b)))
					if q <= g {
						h = 0
					} else {
						r = *(*int32)(unsafe.Add(a, uint32(b)+4))
						s = *(*int32)(unsafe.Add(a, uint32(r+0)))
						h = s
					}
				}
				j = h
			} else {
				j = 0
			}
			i = j
		}
	}
	return i
}
func Fn8865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, b, g, h, e, i int32
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l0
	m.StepsLeft = a - 1
	g = Fn8866(m, b+8, d, l1, l2, l3, l4, l5, l6)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+28))
	if e != 0 {
		goto c
	}
b:
	m.G0 = b + 48
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6390(m, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, d, h, i, e, j int32
	f = m.G0
	b = f - 48
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	d = g
d:
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	m.StepsLeft = a - 1
	h = Fn8866(m, b+8, l0, l1, l2, l3, l4, l5, l6)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+28))
	if e != 0 {
		goto e
	}
b:
	m.G0 = b + 48
	m.StepsLeft = a
	return h
c:
	d = 0
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6390(m, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, k, l, n, o, p, d int32
	e = 0
	m.StepsLeft = a - 1
	f = Fn11569(m, l1, 18)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn11516(m, l1, i, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn11514(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+104)))
	if n&1 != 0 {
		goto d
	}
c:
	d = 1
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	o = Fn11523(m, c, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = e
		goto b
	}
	goto c
	goto c
}
func Fn8895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, c, i, g, j, k, l, n, f int32
	_ = l
	d = 0
	if l0 == d {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = h
e:
	if e == 0 {
		f = d
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn6330(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if c == 0 {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[103]))
	if g != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	l = Fn6331(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return f
d:
	e = 0
	goto e
b:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = l1
	f = c
	goto a
f:
	m.StepsLeft = a - 1
	j = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn8942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, n, i, j, d, o, p, q, k, r, l, s, e int32
	f = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto b
	}
	c = l1
	h = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn24549(m, 8662475, h)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto e
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto d
	}
b:
	d = 0
f:
	if d == 0 {
		e = f
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6726(m, d, l0+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		e = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, k, 8492904)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 103, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = k
c:
	m.StepsLeft = a
	return e
e:
	d = c
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn8951(m, l2, l1, l3, f, l0+32, c+12, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = i
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
}
func Fn8961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, d, i, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	d = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8954(m, l2, l1, l3, g, l0+32, int32(uint32(h)>>(uint(d)%32))&d, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = k
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
}
func Fn9026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, b, h, c, i, d, j, e int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn9027(m, l0, l1, l2, l5, l4, l5)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = 1
		goto c
	}
	b = 102
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, c, 8676672)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, b, d, d)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = c
c:
	m.StepsLeft = a
	return e
b:
	b = 106
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, i, c, j, k, l, n, o, g, p, h, d int32
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	f = 1
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == e {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn8552(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = a - 1
	Fn8553(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	d = h
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = Fn8575(m, c, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = f
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = o
	goto d
}
func Fn9134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b int32
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 6
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -4294967284
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32(l2) >> 3)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	d = c | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(d)
	if l0 == 0 {
		b = 0
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b = e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = b
	return
}
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn9141(m, l0, l1, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = 0
d:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8549831)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 106, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
	d = 1
	goto d
}
func Fn9166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, b, R, S, f, o, p, q, T, v, U, w, V, x, y, z int32
	var W, g, az, n, A, aA, aB, X, aC, aD, B, aE, Y, aF, Z, aa int32
	var ab, r, ac, ad, ae, af, s, i, ag, ah, ai, aj, C, h, aG, D int32
	var aH, aI, aJ, aK, E, F, G, H, aL, ak, al, am, t, an, ao, ap int32
	var aq, u, j, ar, as, at, au, I, d, aM, J, aN, aO, aP, aQ, K int32
	var L, N, k, aR, aS, O, aT, aU, aV, av, aW, aw, aX, ax, ay, P int32
	var l, aY, aZ, a0, a1, a2 int32
	var Q int64
	e = l2 << 3
	b = l0 + 128
	R = 0
	if base.B2i32(l1 == R)|base.B2i32(b == R) != 0 {
		goto a
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto b
	}
	if e == 128 {
		goto e
	}
	if e == 192 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 14
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	o = 8
	p = 24
	q = base.I32_rotr(S&f, o) | base.I32_rotr(S, p)&f
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.I32_rotr(T&f, o) | base.I32_rotr(T, p)&f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_rotr(U&f, o) | base.I32_rotr(U, p)&f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = base.I32_rotr(V&f, o) | base.I32_rotr(V, p)&f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if e == 128 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = 16711935
	ac = 8
	ad = 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_rotr(ab&r, ac) | base.I32_rotr(ab, ad)&r
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = base.I32_rotr(ae&r, ac) | base.I32_rotr(ae, ad)&r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	if e == 192 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = 16711935
	an = 8
	ao = 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = base.I32_rotr(am&t, an) | base.I32_rotr(am, ao)&t
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aq = base.I32_rotr(ap&t, an) | base.I32_rotr(ap, ao)&t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	if e != 256 {
		goto a
	}
	u = -192
	j = aq
	ar = v
	as = w
	at = q
	au = x
	I = 10911104
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = u + b
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[107]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[104]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[105]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[106]))))
	K = aM ^ (aN ^ (aO<<24 ^ at ^ aP<<16 ^ aQ<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = K
	L = ar ^ K
	*(*int32)(unsafe.Add(a, uint32(d+228))) = L
	N = L ^ as
	*(*int32)(unsafe.Add(a, uint32(d+232))) = N
	k = N ^ au
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if u == 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[107]))))
	aS = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[104]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[105]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[106]))))
	av = aR ^ (aS ^ aT<<24 ^ aU<<16 ^ aV<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = av
	aW = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aw = aW ^ av
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aw
	aX = *(*int32)(unsafe.Add(a, uint32(d+216)))
	ax = aX ^ aw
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
	goto i
b:
	P = 56
	l = l0 + P
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = Q
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 4198
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = Q
	a0 = (aZ-1)&7 | (aY<<2+P)&P
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	a2 = a1 | 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a2)
	m.StepsLeft = c
	return 1
a:
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 10
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 12
	goto c
d:
	goto a
g:
	y = 10911104
	z = -160
	W = q
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = b + z
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	n = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = 1020
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>14)&A)+uint32(_consts[104]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&A)+uint32(_consts[105]))))
	X = 16
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n&255<<2)+uint32(_consts[106]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>22)&A)+uint32(_consts[107]))))
	B = az ^ (aA<<24 ^ W ^ aB<<(uint(X)%32) ^ aC<<8 ^ aD)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = B
	aE = *(*int32)(unsafe.Add(a, uint32(g+164)))
	Y = aE ^ B
	*(*int32)(unsafe.Add(a, uint32(g+180))) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(g+168)))
	Z = aF ^ Y
	*(*int32)(unsafe.Add(a, uint32(g+184))) = Z
	*(*int32)(unsafe.Add(a, uint32(g+188))) = n ^ Z
	aa = z + X
	if aa != 0 {
		y = y + 4
		z = aa
		W = B
		goto j
	}
	goto d
h:
	s = -168
	i = af
	ag = v
	ah = w
	ai = q
	aj = x
	C = 10911104
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = s + b
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[107]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[104]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[105]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[106]))))
	E = aG ^ (aH ^ (aI<<24 ^ ai ^ aJ<<16 ^ aK<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = E
	F = ag ^ E
	*(*int32)(unsafe.Add(a, uint32(h+196))) = F
	G = F ^ ah
	*(*int32)(unsafe.Add(a, uint32(h+200))) = G
	H = G ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+204))) = H
	if s == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+184)))
	ak = aL ^ H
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
	goto k
}
func Fn9172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, b, h, c, i, d, j, e int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn9173(m, l0, l1, l2, l4, l5)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = 1
		goto c
	}
	b = 102
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, c, 8676739)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, b, d, d)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = c
c:
	m.StepsLeft = a
	return e
b:
	b = 106
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, aC, bB, bC, P, aD, Q, aE, ap, bD, K, y, R, s, bE int32
	var S, T, t, bF, U, bG, V, bH, W, bI, aF, bJ, aG, aH, aq, bK int32
	var z, bL, X, bM, bN, bO, bP, aI, aJ, bQ, aK, aL, ar, bR, A, bS int32
	var Y, bT, bU, bV, bW, aM, aN, as, bX, aO, aP, at, bY, B, bZ, Z int32
	var b0, b1, b2, b3, aQ, au, aR, aS, aT, aU, aV, aW, av, aw, b4, aX int32
	var aY, aa, aZ, a0, a1, a2, a3, a4, ab, a5, a6, a7, ax, e, f, ay int32
	var g, d, h, i, j, k, l, n, b5, ac, D, c, b6, E, b7, F int32
	var b8, G, H, b9, a8, ca, ad, cb, cc, cd, ce, a9, ba, cf, ae, cg int32
	var ch, ci, cj, bb, bc, L, N, bd, ck, af, cl, cm, cn, co, be, bf int32
	var bg, bh, bi, bj, bk, o, bl, bm, bn, bo, p, q, r, cp, ag, cq int32
	var cr, cs, ct, bp, cu, ah, cv, cw, cx, cy, bq, cz, ai, cA, cB, cC int32
	var cD, br, bs, bt, bu, cE, aj, cF, cG, cH, cI, bv, bw, az, bx, by int32
	var u, bz, v, ak, bA, w, x, I, J, al, am, an, ao, aA, O, cJ int32
	var cK, cL, cM, cN int32
	var aB int64
	_ = b4
	C = l2 << 3
	b = l0 + 112
	aC = 0
	bB = base.I32_div_s(C+256, int32(32))
	if base.B2i32(l1 == aC)|base.B2i32(b == aC) != 0 {
		goto a
	}
	if base.B2i32(C == 128)|base.B2i32(C == 256) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	P = 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	Q = 24
	aE = bC<<(uint(P)%32) | aD<<(uint(Q)%32)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	K = 8
	y = aE | (ap | bD<<(uint(K)%32))
	R = 2
	s = int32(uint32(C-128) >> (uint(R) % 32))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	S = y ^ bE
	T = 14
	t = 1020
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(T)%32))&t)+uint32(_consts[109])))
	U = 22
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(U)%32))&t)+uint32(_consts[110])))
	V = 6
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(V)%32))&t)+uint32(_consts[111])))
	W = 255
	bI = *(*int32)(unsafe.Add(a, uint32(S&W<<(uint(R)%32))+uint32(_consts[112])))
	aF = bF ^ bG ^ bH ^ bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aH = bJ<<(uint(P)%32) | aG<<(uint(Q)%32)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	z = aH | (aq | bK<<(uint(K)%32))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	X = z ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(T)%32))&t)+uint32(_consts[109])))
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(U)%32))&t)+uint32(_consts[110])))
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(V)%32))&t)+uint32(_consts[111])))
	bP = *(*int32)(unsafe.Add(a, uint32(X&W<<(uint(R)%32))+uint32(_consts[112])))
	aI = bM ^ bN ^ bO ^ bP
	aJ = aF ^ aI
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aL = bQ<<(uint(P)%32) | aK<<(uint(Q)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	A = aL | (ar | bR<<(uint(K)%32))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	Y = A ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(T)%32))&t)+uint32(_consts[109])))
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(U)%32))&t)+uint32(_consts[110])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&t)+uint32(_consts[111])))
	bW = *(*int32)(unsafe.Add(a, uint32(Y&W<<(uint(R)%32))+uint32(_consts[112])))
	aM = bT ^ bU ^ bV ^ bW
	aN = aJ ^ aM
	as = 16711935
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aP = bX<<(uint(P)%32) | aO<<(uint(Q)%32)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	B = aP | (at | bY<<(uint(K)%32))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	Z = B ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(T)%32))&t)+uint32(_consts[109])))
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(U)%32))&t)+uint32(_consts[110])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&t)+uint32(_consts[111])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Z&W<<(uint(R)%32))+uint32(_consts[112])))
	aQ = b0 ^ b1 ^ b2 ^ b3 ^ aI
	au = aQ ^ aM
	aR = base.I32_rotl(aJ^au, P)
	aS = aN<<(uint(K)%32)&-16711936 | int32(uint32(aN)>>(uint(K)%32))&as ^ aR
	aT = aS ^ au
	aU = aF ^ aQ
	aV = base.I32_rotr(aU&as, K) | base.I32_rotr(aU, Q)&as
	aW = aR ^ aV
	av = aT ^ aW
	aw = aV ^ aS
	b4 = base.B2i32(uint32(C) < 129)
	if uint32(C) < 129 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aa = 16711935
	aZ = 8
	a0 = 24
	a1 = base.I32_rotr(aY&aa, aZ) | base.I32_rotr(aY, a0)&aa
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = base.I32_rotr(a2&aa, aZ) | base.I32_rotr(a2, a0)&aa
	if uint32(C) < 193 {
		ax = a3
		e = aw
		f = av
		ay = a1
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ab = 16711935
	a5 = 8
	a6 = 24
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ax = a3
	e = aw ^ (base.I32_rotr(a4&ab, a5) | base.I32_rotr(a4, a6)&ab)
	f = base.I32_rotr(a7&ab, a5) | base.I32_rotr(a7, a6)&ab ^ av
	ay = a1
b:
	g = 31
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f<<(uint(g)%32) | int32(uint32(e)>>(uint(d)%32)) ^ z
	h = 29
	i = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f<<(uint(h)%32) | int32(uint32(e)>>(uint(i)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f<<(uint(d)%32) | int32(uint32(e)>>(uint(g)%32)) ^ y
	j = 13
	k = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f<<(uint(j)%32) | int32(uint32(e)>>(uint(k)%32)) ^ y
	l = ax ^ aT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e<<(uint(g)%32) | int32(uint32(l)>>(uint(d)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e<<(uint(h)%32) | int32(uint32(l)>>(uint(i)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e<<(uint(d)%32) | int32(uint32(l)>>(uint(g)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b))) = e<<(uint(j)%32) | int32(uint32(l)>>(uint(k)%32)) ^ A
	n = ay ^ au ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n<<(uint(g)%32) | int32(uint32(f)>>(uint(d)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l<<(uint(g)%32) | int32(uint32(n)>>(uint(d)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l<<(uint(h)%32) | int32(uint32(n)>>(uint(i)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n<<(uint(h)%32) | int32(uint32(f)>>(uint(i)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n<<(uint(d)%32) | int32(uint32(f)>>(uint(g)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l<<(uint(d)%32) | int32(uint32(n)>>(uint(g)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n<<(uint(j)%32) | int32(uint32(f)>>(uint(k)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l<<(uint(j)%32) | int32(uint32(n)>>(uint(k)%32)) ^ B
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	ac = b5 ^ e
	D = 14
	c = 1020
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(D)%32))&c)+uint32(_consts[112])))
	E = 22
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(E)%32))&c)+uint32(_consts[111])))
	F = 6
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(F)%32))&c)+uint32(_consts[110])))
	G = 255
	H = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(ac&G<<(uint(H)%32))+uint32(_consts[109])))
	a8 = b6 ^ b7 ^ b8 ^ b9
	ca = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	ad = ca ^ f
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(D)%32))&c)+uint32(_consts[112])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(E)%32))&c)+uint32(_consts[111])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(F)%32))&c)+uint32(_consts[110])))
	ce = *(*int32)(unsafe.Add(a, uint32(ad&G<<(uint(H)%32))+uint32(_consts[109])))
	a9 = cb ^ cc ^ cd ^ ce
	ba = a8 ^ a9
	cf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	ae = cf ^ l
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(D)%32))&c)+uint32(_consts[112])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&c)+uint32(_consts[111])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(F)%32))&c)+uint32(_consts[110])))
	cj = *(*int32)(unsafe.Add(a, uint32(ae&G<<(uint(H)%32))+uint32(_consts[109])))
	bb = cg ^ ch ^ ci ^ cj
	bc = ba ^ bb
	L = 16711935
	N = 8
	bd = 24
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[119])))
	af = ck ^ n
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(D)%32))&c)+uint32(_consts[112])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[111])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[110])))
	co = *(*int32)(unsafe.Add(a, uint32(af&G<<(uint(H)%32))+uint32(_consts[109])))
	be = cl ^ cm ^ cn ^ co ^ a9
	bf = bb ^ be
	bg = ba ^ bf
	bh = base.I32_rotr(bc&L, N) | base.I32_rotr(bc, bd)&L ^ bg
	bi = 16
	bj = base.I32_rotl(bf, bi)
	bk = bh ^ bj
	o = bk ^ A
	bl = a8 ^ be
	bm = -16711936
	bn = bl<<(uint(N)%32)&bm | int32(uint32(bl)>>(uint(N)%32))&L
	bo = bn ^ bg
	p = bo ^ (bj ^ B)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o<<(uint(h)%32) | int32(uint32(p)>>(uint(i)%32)) ^ e
	q = bh ^ y ^ bn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q<<(uint(h)%32) | int32(uint32(o)>>(uint(i)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o<<(uint(d)%32) | int32(uint32(p)>>(uint(g)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q<<(uint(d)%32) | int32(uint32(o)>>(uint(g)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o<<(uint(j)%32) | int32(uint32(p)>>(uint(k)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q<<(uint(j)%32) | int32(uint32(o)>>(uint(k)%32)) ^ l
	r = z ^ bk ^ bo
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r<<(uint(h)%32) | int32(uint32(q)>>(uint(i)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p<<(uint(h)%32) | int32(uint32(r)>>(uint(i)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r<<(uint(d)%32) | int32(uint32(q)>>(uint(g)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p<<(uint(d)%32) | int32(uint32(r)>>(uint(g)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r<<(uint(j)%32) | int32(uint32(q)>>(uint(k)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p<<(uint(j)%32) | int32(uint32(r)>>(uint(k)%32)) ^ f
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120])))
	ag = q ^ cp
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(D)%32))&c)+uint32(_consts[109])))
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[110])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[111])))
	ct = *(*int32)(unsafe.Add(a, uint32(ag&G<<(uint(H)%32))+uint32(_consts[112])))
	bp = cq ^ cr ^ cs ^ ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	ah = r ^ cu
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(D)%32))&c)+uint32(_consts[109])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[110])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[111])))
	cy = *(*int32)(unsafe.Add(a, uint32(ah&G<<(uint(H)%32))+uint32(_consts[112])))
	bq = cv ^ cw ^ cx ^ cy
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	ai = p ^ cz
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(D)%32))&c)+uint32(_consts[109])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[110])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[111])))
	cD = *(*int32)(unsafe.Add(a, uint32(ai&G<<(uint(H)%32))+uint32(_consts[112])))
	br = bq ^ (cA ^ cB ^ cC ^ cD)
	bs = bp ^ br
	bt = base.I32_rotr(bs&L, N) | base.I32_rotr(bs, bd)&L
	bu = bp ^ bq
	cE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123])))
	aj = o ^ cE
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(D)%32))&c)+uint32(_consts[109])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[110])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[111])))
	cI = *(*int32)(unsafe.Add(a, uint32(aj&G<<(uint(H)%32))+uint32(_consts[112])))
	bv = cF ^ cG ^ cH ^ cI
	bw = bu ^ bv
	az = br ^ bv
	bx = base.I32_rotl(bu^az, bi)
	by = bw<<(uint(N)%32)&bm | int32(uint32(bw)>>(uint(N)%32))&L ^ bx
	u = bt ^ e ^ by
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u ^ (ar<<(uint(h)%32) | int32(uint32(B)>>(uint(i)%32)))
	bz = bx ^ bt
	v = bz ^ (n ^ az)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v ^ (aq<<(uint(h)%32) | int32(uint32(y)>>(uint(i)%32)))
	ak = 7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u ^ (z<<(uint(d)%32) | int32(uint32(aD)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v ^ (A<<(uint(d)%32) | int32(uint32(aO)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u ^ (z<<(uint(j)%32) | int32(uint32(aE)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v ^ (A<<(uint(j)%32) | int32(uint32(aP)>>(uint(k)%32)))
	bA = az ^ by
	w = bA ^ (f ^ bz)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w ^ (ap<<(uint(h)%32) | int32(uint32(A)>>(uint(i)%32)))
	x = l ^ bA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x ^ (at<<(uint(h)%32) | int32(uint32(z)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w ^ (B<<(uint(d)%32) | int32(uint32(aG)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x ^ (y<<(uint(d)%32) | int32(uint32(aK)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w ^ (B<<(uint(j)%32) | int32(uint32(aH)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x ^ (y<<(uint(j)%32) | int32(uint32(aL)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x<<(uint(h)%32) | int32(uint32(v)>>(uint(i)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u<<(uint(h)%32) | int32(uint32(x)>>(uint(i)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w<<(uint(h)%32) | int32(uint32(u)>>(uint(i)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = v<<(uint(h)%32) | int32(uint32(w)>>(uint(i)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w<<(uint(d)%32) | int32(uint32(u)>>(uint(g)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v<<(uint(d)%32) | int32(uint32(w)>>(uint(g)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x<<(uint(d)%32) | int32(uint32(v)>>(uint(g)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u<<(uint(d)%32) | int32(uint32(x)>>(uint(g)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w<<(uint(j)%32) | int32(uint32(u)>>(uint(k)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v<<(uint(j)%32) | int32(uint32(w)>>(uint(k)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x<<(uint(j)%32) | int32(uint32(v)>>(uint(k)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u<<(uint(j)%32) | int32(uint32(x)>>(uint(k)%32)) ^ o
	if uint32(C) < 129 {
		goto a
	}
	I = 31
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u<<(uint(I)%32) | int32(uint32(x)>>(uint(J)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = w<<(uint(I)%32) | int32(uint32(u)>>(uint(J)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = v<<(uint(I)%32) | int32(uint32(w)>>(uint(J)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x<<(uint(I)%32) | int32(uint32(v)>>(uint(J)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q<<(uint(I)%32) | int32(uint32(o)>>(uint(J)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = r<<(uint(I)%32) | int32(uint32(q)>>(uint(J)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p<<(uint(I)%32) | int32(uint32(r)>>(uint(J)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o<<(uint(I)%32) | int32(uint32(p)>>(uint(J)%32)) ^ l
	if uint32(C) < 193 {
		goto a
	}
	al = 19
	am = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e<<(uint(al)%32) | int32(uint32(l)>>(uint(am)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f<<(uint(al)%32) | int32(uint32(e)>>(uint(am)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n<<(uint(al)%32) | int32(uint32(f)>>(uint(am)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l<<(uint(al)%32) | int32(uint32(n)>>(uint(am)%32)) ^ A
	an = 31
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u ^ (ap<<(uint(an)%32) | int32(uint32(A)>>(uint(ao)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = w ^ (aq<<(uint(an)%32) | int32(uint32(y)>>(uint(ao)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v ^ (at<<(uint(an)%32) | int32(uint32(z)>>(uint(ao)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = x ^ (ar<<(uint(an)%32) | int32(uint32(B)>>(uint(ao)%32)))
a:
	aA = 56
	O = l0 + aA
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = aB
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = 4441
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = aB
	cL = (cK-1)&7 | (cJ<<2+aA)&aA
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cN = cM | 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cN)
	return 1
c:
	if C != 192 {
		goto a
	}
	goto d
e:
	aX = 0
	ax = aX
	e = aw
	f = av
	ay = aX
	goto b
}
func Fn9299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, e, g, c, q, r, j, s, t, u, v, w, k, x, y, l int32
	var z, A, B, C, D, E, F, G, f, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, h, d, aa, ab, ac int32
	var n, ad, ae, af, ag, ah, o, ai, aj, p, ak, al, am, an, ao, ap int32
	var aq, ar, i, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ int32
	var aL, aM int64
	aK = m.G0
	e = aK - 16
	m.G0 = e
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	if l5 != 0 {
		g = 8
		c = e + g
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		r = *(*int32)(unsafe.Add(a, uint32(c)+4))
		j = 4
		s = 252645135
		t = (q ^ int32(uint32(r)>>(uint(j)%32))) & s
		u = t<<(uint(j)%32) ^ r
		v = 65535
		w = q ^ t
		k = 16
		x = u&v ^ int32(uint32(w)>>(uint(k)%32))
		y = x ^ u
		l = 2
		z = x<<(uint(k)%32) ^ w
		A = 858993459
		B = (int32(uint32(y)>>(uint(l)%32)) ^ z) & A
		C = B ^ z
		D = B<<(uint(l)%32) ^ y
		E = 16711935
		F = (int32(uint32(C)>>(uint(g)%32)) ^ D) & E
		G = F ^ D
		f = 1
		H = F<<(uint(g)%32) ^ C
		I = 1431655765
		J = (int32(uint32(G)>>(uint(f)%32)) ^ H) & I
		*(*int32)(unsafe.Add(a, uint32(c))) = J ^ H
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = J<<(uint(f)%32) ^ G
		m.StepsLeft = b - 1
		Fn9294(m, c, l2, f)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9294(m, c, l3, 0)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9294(m, c, l4, f)
		a = m.M
		b = m.StepsLeft
		K = *(*int32)(unsafe.Add(a, uint32(c)))
		L = *(*int32)(unsafe.Add(a, uint32(c)+4))
		N = (K ^ int32(uint32(L)>>(uint(f)%32))) & I
		O = N ^ K
		P = N<<(uint(f)%32) ^ L
		Q = (int32(uint32(O)>>(uint(g)%32)) ^ P) & E
		R = Q ^ P
		S = Q<<(uint(g)%32) ^ O
		T = (int32(uint32(R)>>(uint(l)%32)) ^ S) & A
		U = T<<(uint(l)%32) ^ R
		V = S ^ T
		W = U&v ^ int32(uint32(V)>>(uint(k)%32))
		X = W ^ U
		Y = W<<(uint(k)%32) ^ V
		Z = (int32(uint32(X)>>(uint(j)%32)) ^ Y) & s
		*(*int32)(unsafe.Add(a, uint32(c))) = Z ^ Y
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z<<(uint(j)%32) ^ X
	} else {
		h = 8
		d = e + h
		aa = 0
		ab = *(*int32)(unsafe.Add(a, uint32(d)))
		ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
		n = 4
		ad = 252645135
		ae = (ab ^ int32(uint32(ac)>>(uint(n)%32))) & ad
		af = ae<<(uint(n)%32) ^ ac
		ag = 65535
		ah = ab ^ ae
		o = 16
		ai = af&ag ^ int32(uint32(ah)>>(uint(o)%32))
		aj = ai ^ af
		p = 2
		ak = ai<<(uint(o)%32) ^ ah
		al = 858993459
		am = (int32(uint32(aj)>>(uint(p)%32)) ^ ak) & al
		an = am ^ ak
		ao = am<<(uint(p)%32) ^ aj
		ap = 16711935
		aq = (int32(uint32(an)>>(uint(h)%32)) ^ ao) & ap
		ar = aq ^ ao
		i = 1
		as = aq<<(uint(h)%32) ^ an
		at = 1431655765
		au = (int32(uint32(ar)>>(uint(i)%32)) ^ as) & at
		*(*int32)(unsafe.Add(a, uint32(d))) = au ^ as
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = au<<(uint(i)%32) ^ ar
		m.StepsLeft = b - 1
		Fn9294(m, d, l4, aa)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9294(m, d, l3, i)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9294(m, d, l2, aa)
		a = m.M
		b = m.StepsLeft
		av = *(*int32)(unsafe.Add(a, uint32(d)))
		aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
		ax = (av ^ int32(uint32(aw)>>(uint(i)%32))) & at
		ay = ax ^ av
		az = ax<<(uint(i)%32) ^ aw
		aA = (int32(uint32(ay)>>(uint(h)%32)) ^ az) & ap
		aB = aA ^ az
		aC = aA<<(uint(h)%32) ^ ay
		aD = (int32(uint32(aB)>>(uint(p)%32)) ^ aC) & al
		aE = aD<<(uint(p)%32) ^ aB
		aF = aC ^ aD
		aG = aE&ag ^ int32(uint32(aF)>>(uint(o)%32))
		aH = aG ^ aE
		aI = aG<<(uint(o)%32) ^ aF
		aJ = (int32(uint32(aH)>>(uint(n)%32)) ^ aI) & ad
		*(*int32)(unsafe.Add(a, uint32(d))) = aJ ^ aI
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ<<(uint(n)%32) ^ aH
	}
	aM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aM
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn9341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var q, a, k, l, r, f, i, n, g, h, d, o, s, p, e, j int32
	var t, u, v int32
	_ = t
	q = m.G0
	a = q - 96
	m.G0 = a
	base.MemoryFill(m, a+20, int32(0), int32(76))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = -1009589776
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(a))) = -1167088121787636991
	if l1 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+20))
	l = k + l1<<3
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l
	r = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = r + base.B2i32(uint32(l) < uint32(k)) + int32(uint32(l1)>>29)
	f = *(*int32)(unsafe.Add(b, uint32(a)+92))
	if f != 0 {
		goto c
	}
	h = l0
	d = l1
d:
	o = int32(uint32(d) >> 6)
	if o != 0 {
		goto e
	}
	p = h
	e = d
f:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = e
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a+28, p, e)
a:
	if l2 != 0 {
		goto g
	}
	j = 57626480
h:
	m.StepsLeft = c - 1
	t = Fn8619(m, j, a)
	b = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn6424(m, a, 96)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.G0 = a + 96
	m.StepsLeft = c
	return j
e:
	m.StepsLeft = c - 1
	Fn8617(m, a, h, o)
	b = m.M
	c = m.StepsLeft
	p = h + d&-64
	e = d & 63
	goto f
i:
	if l1 != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(b, uint32(a)+92))
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = s + l1
	goto a
c:
	i = a + 28
	n = i + f
	if uint32(l1+f|l1) < 64 {
		goto i
	}
	g = 64 - f
	if g != 0 {
		goto l
	}
m:
	m.StepsLeft = c - 1
	Fn8617(m, a, i, 1)
	b = m.M
	c = m.StepsLeft
	base.MemoryFill(m, i, int32(0), int32(68))
	h = l0 + g
	d = l1 - g
	goto d
l:
	base.MemoryCopy(m, n, l0, g)
	goto m
j:
	base.MemoryCopy(m, n, l0, l1)
	goto k
g:
	j = l2
	goto h
b:
	m.StepsLeft = c
	return 0
}
func Fn9357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var C, P, Q, D, E, F, e, k, l, G, H, I, J, h, n, w int32
	var g, K, o, R, p, c, b, S, f, T, d, U, V, x, q, r int32
	var i, L, W, s, X, Y, Z, aa, y, t, ab, u, ac, ad, ae, af int32
	var z, A, ag, v, ah, ai, aj, ak, B, N, O int32
	C = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = C
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if P&2 == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if uint32(Q-1) < 2 {
			D = 4626
		} else {
			D = 4614
		}
		E = D
	} else {
		E = 4614
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 16711935
	k = 8
	l = 24
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = base.I32_rotr(I&e, k) | base.I32_rotr(I, l)&e ^ -1548633402
	h = base.I32_rotr(F&e, k) | base.I32_rotr(F, l)&e ^ -1301273892
	n = base.I32_rotr(G&e, k) | base.I32_rotr(G, l)&e ^ 1736282519
	w = base.I32_rotr(H&e, k) | base.I32_rotr(H, l)&e ^ 1453994832
	g = 0
	K = -4
	for {
		j--
		if j < 0 {
			j = base.StepsOut(m, j)
		}
		o = C + g
		R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
		p = h ^ R ^ n ^ w
		c = 16
		b = 255
		S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[125]))))
		f = 24
		T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32)))+uint32(_consts[125]))))
		d = 8
		U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[125]))))
		V = int32(*(*uint8)(unsafe.Add(a, uint32(p&b)+uint32(_consts[125]))))
		x = S<<(uint(c)%32) | T<<(uint(f)%32) | U<<(uint(d)%32) | V
		q = 13
		r = 23
		i = J ^ base.I32_rotl(x, q) ^ base.I32_rotl(x, r) ^ x
		*(*int32)(unsafe.Add(a, uint32(o))) = i
		L = 4
		W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
		s = h ^ W ^ n ^ i
		X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[125]))))
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32)))+uint32(_consts[125]))))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[125]))))
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(s&b)+uint32(_consts[125]))))
		y = X<<(uint(c)%32) | Y<<(uint(f)%32) | Z<<(uint(d)%32) | aa
		t = w ^ (base.I32_rotl(y, q) ^ base.I32_rotl(y, r)) ^ y
		*(*int32)(unsafe.Add(a, uint32(o+L))) = t
		ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
		u = h ^ ab ^ i ^ t
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[125]))))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[125]))))
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[125]))))
		af = int32(*(*uint8)(unsafe.Add(a, uint32(u&b)+uint32(_consts[125]))))
		z = ac<<(uint(c)%32) | ad<<(uint(f)%32) | ae<<(uint(d)%32) | af
		A = n ^ (base.I32_rotl(z, q) ^ base.I32_rotl(z, r)) ^ z
		*(*int32)(unsafe.Add(a, uint32(o+d))) = A
		ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
		v = i ^ ag ^ t ^ A
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[125]))))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32)))+uint32(_consts[125]))))
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[125]))))
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(v&b)+uint32(_consts[125]))))
		B = ah<<(uint(c)%32) | ai<<(uint(f)%32) | aj<<(uint(d)%32) | ak
		N = h ^ (base.I32_rotl(B, q) ^ base.I32_rotl(B, r)) ^ B
		*(*int32)(unsafe.Add(a, uint32(o+12))) = N
		O = K + L
		if uint32(O) < 28 {
			J = i
			h = N
			n = A
			w = t
			g = g + c
			K = O
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = E
	m.StepsLeft = j
	return 1
}
func Fn9372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, b, h, c, i, d, j, e int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn9373(m, l0, l1, l2, l5, l4, l5)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = 1
		goto c
	}
	b = 102
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, c, 8676694)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, b, d, d)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = c
c:
	m.StepsLeft = a
	return e
b:
	b = 106
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, k, l, n, o, f, g int32
	_ = k
	d = 0
	m.StepsLeft = a - 1
	c = Fn8921(m, l0, l1, l2, l3, l4, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l3 == d)|base.B2i32(c == e) == e {
		goto b
	}
	if c == 0 {
		g = d
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn9383(m, c, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	f = 0
f:
	g = f
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	f = c
	goto f
}
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, k, l, n, o, f, g int32
	_ = k
	d = 0
	m.StepsLeft = a - 1
	c = Fn8923(m, l0, l1, l2, l3, l4, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l3 == d)|base.B2i32(c == e) == e {
		goto b
	}
	if c == 0 {
		g = d
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn9383(m, c, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	f = 0
f:
	g = f
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	f = c
	goto f
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	if l2 == 12 {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+616)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+292)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+620)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+296)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+624)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+300)) = d
		e = 1
	} else {
		e = 0
	}
	return e
}
func Fn9404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, e, i, j, k, l, n, o, f, g int32
	_ = k
	c = 0
	m.StepsLeft = a - 1
	d = Fn8921(m, l0, l1, l2, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l3 == c)|base.B2i32(d == e) == e {
		goto b
	}
	if d == 0 {
		g = c
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn9405(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	f = 0
f:
	g = f
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	f = d
	goto f
}
func Fn9406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, e, i, j, k, l, n, o, f, g int32
	_ = k
	c = 0
	m.StepsLeft = a - 1
	d = Fn8923(m, l0, l1, l2, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l3 == c)|base.B2i32(d == e) == e {
		goto b
	}
	if d == 0 {
		g = c
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn9405(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	f = 0
f:
	g = f
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	f = d
	goto f
}
func Fn9409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if uint32(l3) < uint32(l5) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(i != 0)
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8549905)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 106, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9496(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 16842816
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	return
}
func Fn9505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	if l3 == 0 {
		goto b
	}
	if uint32(l3) < uint32(c) {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn9495(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626114)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 218, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+228))
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	if l3 == 0 {
		goto b
	}
	if uint32(l3) < uint32(c) {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn9500(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626140)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 218, d, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, p, i, j, d, q, r, s, k, e, l, t, n, o int32
	var f, u, v int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto a
	}
	c = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn24549(m, 8663024, h)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto f
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto e
	}
a:
	d = 0
g:
	if d == 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+232)))
	m.StepsLeft = a - 1
	r = Fn6729(m, d, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn24549(m, 8662464, l)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto j
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto i
	}
c:
	f = 0
k:
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn6729(m, f, 128)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
f:
	d = c
	goto g
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
j:
	f = e
	goto k
}
func Fn9580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, p, i, j, d, q, r, s, k, e, l, t, n, o int32
	var f, u, v int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto a
	}
	c = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn24549(m, 8663024, h)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto f
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto e
	}
a:
	d = 0
g:
	if d == 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	m.StepsLeft = a - 1
	r = Fn6729(m, d, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn24549(m, 8662464, l)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto j
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto i
	}
c:
	f = 0
k:
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn6729(m, f, 64)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
f:
	d = c
	goto g
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
j:
	f = e
	goto k
}
func Fn9582(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, d, g, h, e int32
	m.StepsLeft = a - 1
	b = Fn11759(m, 136, 9076941, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn8552(m)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	if d != 0 {
		*(*int32)(unsafe.Add(c, uint32(b)+132)) = -1
		e = b
		goto c
	}
	m.StepsLeft = a - 1
	Fn11763(m, b, 9076941, 0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, d, i, j, k, l, n, c, o, p, f int32
	m.StepsLeft = a - 1
	g = Fn9589(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	o = Fn9584(m, e, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto c
d:
	d = l0 + 8
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	k = Fn9584(m, e, l1, l2, i, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8896(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
}
func Fn9595(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, e int32
	m.StepsLeft = a - 1
	c = Fn11760(m, 20, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn8552(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(c))) = l0
		e = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn8553(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8896(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, p, i, j, d, q, r, s, k, e, l, t, n, o int32
	var f, u, v, w, x, y int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto b
	}
	c = l1
	h = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn24549(m, 8663024, h)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto f
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto e
	}
b:
	d = 0
g:
	if d == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	r = Fn6729(m, d, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn24549(m, 8662464, l)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto j
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto i
	}
c:
	f = 0
k:
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	m.StepsLeft = a - 1
	v = Fn8597(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn6723(m, f, v)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
f:
	d = c
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
j:
	f = e
	goto k
}
func Fn9648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, i, r, c, e, j, k, d, f, g, h, l, n int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 1
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8676900)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 114, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	c = l0 + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+224))
	if e != 0 {
		goto f
	}
	f = l1
	g = l2
g:
	h = g & 15
	if 16 <= uint32(g) {
		goto h
	}
	n = f
i:
	if h != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = 0
b:
	goto e
j:
	if h != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = h
	goto b
m:
	if l2 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = l2 + e
	goto b
f:
	j = l0 + 224
	k = j + e
	d = 16 - e
	if uint32(l2) < uint32(d) {
		goto m
	}
	if d != 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	Fn9394(m, c, j, 16, 1)
	b = m.M
	a = m.StepsLeft
	f = l1 + d
	g = l2 - d
	goto g
p:
	base.MemoryCopy(m, k, l1, d)
	goto q
h:
	l = g & -16
	m.StepsLeft = a - 1
	Fn9394(m, c, f, l, 1)
	b = m.M
	a = m.StepsLeft
	n = f + l
	goto i
n:
	base.MemoryCopy(m, k, l1, l2)
	goto o
k:
	base.MemoryCopy(m, l0+224, n, h)
	goto l
}
func Fn9649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 1
	m.StepsLeft = a - 1
	Fn9395(m, l0+16, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 16
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626368)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 114, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn9746(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, d, a, g, e int32
	if l0 == 0 {
		d = 0
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		d = f
	}
	m.StepsLeft = b - 1
	a = Fn11760(m, 64, 9076941, 0)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a)+48)) = 1074790400
		*(*int64)(unsafe.Add(c, uint32(a)+40)) = 1
		*(*int64)(unsafe.Add(c, uint32(a)+32)) = 8
		*(*int64)(unsafe.Add(c, uint32(a)+24)) = 1048576
		*(*int32)(unsafe.Add(c, uint32(a))) = d
		e = a
	} else {
		e = 0
	}
	m.StepsLeft = b
	return e
}
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a - 1
	f = Fn9793(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	d = 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
	}
e:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	h = Fn9766(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto d
	goto e
}
func Fn9794(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	m.StepsLeft = a - 1
	Fn6424(m, d+20, 64)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6424(m, d+84, 64)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
	}
c:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
	goto c
}
func Fn9802(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h int32
	m.StepsLeft = a - 1
	c = Fn11760(m, 172, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+148)) = l0
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8416423)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786688, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a - 1
	f = Fn9831(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	d = 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
	}
e:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	h = Fn9766(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto d
	goto e
}
func Fn9847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a - 1
	f = Fn9848(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	d = 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
	}
e:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	h = Fn9766(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto d
	goto e
}
func Fn9857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, c, i, e int32
	if l1 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11760(m, 8, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8416564)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 229, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	e = c
	goto d
}
func Fn9872(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, f, k, g, l, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if h != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn11771(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = e
	if e != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, f, 8654156)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 180, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = f
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn9888(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11765(m, g, h, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, f, g, c, h, i, d int32
	b = 0
	if base.B2i32(l1&7 == b)|base.B2i32(l0 == b) != 0 {
		d = b
		goto a
	}
	e = l1 & 3
	m.StepsLeft = a - 1
	f = Fn8167(m, l0, l2)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = 0
	if base.B2i32(e == c)|base.B2i32(f == c) != 0 {
		d = base.B2i32(e == 0) & base.B2i32(f != c)
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn8168(m, l0, l2, l1&1)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = base.B2i32(h != 0)
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn9916(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11765(m, g, h, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, f, g, c, h, i, d int32
	b = 0
	if base.B2i32(l1&7 == b)|base.B2i32(l0 == b) != 0 {
		d = b
		goto a
	}
	e = l1 & 3
	m.StepsLeft = a - 1
	f = Fn7326(m, l0, l2)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = 0
	if base.B2i32(e == c)|base.B2i32(f == c) != 0 {
		d = base.B2i32(e == 0) & base.B2i32(f != c)
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn8158(m, l0, l2, l1&1)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = base.B2i32(h != 0)
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn10007(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var b, h, c, d, e, f, i, a int32
	b = 0
	if l0 == b {
		a = b
		goto a
	}
	if l1&2 != 0 {
		goto c
	}
	f = 1
	if l1&f == 0 {
		a = f
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(g, uint32(l0)+68))
	a = base.B2i32(i != 0)
a:
	return a
c:
	h = int32(*(*uint8)(unsafe.Add(g, uint32(l0)+8)))
	c = 1
	d = h & c
	if l1&c == 0 {
		a = d
		goto a
	}
	e = 0
	if d == e {
		a = e
		goto a
	}
	goto b
	goto b
}
func Fn10115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k int32
	m.StepsLeft = a - 1
	d = Fn10107(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn8898(m, l0+16, l1, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8494204)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524550, c, c)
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
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
}
func Fn10137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, k, l, n, o, e int32
	d = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	if l3 == d {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+52))
	m.StepsLeft = a - 1
	j = Fn8544(m, g, c, 32, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j <= 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn10134(m, l0, l1, l2, c, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6424(m, c, 32)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = l
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn10283(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn7293(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7293(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn8447(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11765(m, k, l, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn10289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, g, h, i, j, d int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) != 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = e + 1
	if base.B2i32(0 < e) == 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8134(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = 4294967295
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	m.StepsLeft = a - 1
	i = Fn10290(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = i
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn10340(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	m.StepsLeft = a - 1
	Fn8452(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	Fn8447(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	m.StepsLeft = a - 1
	Fn11763(m, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11763(m, i, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7321(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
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
}
func Fn10511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, n, g, h, d, i, j, k, o, p, l int32
	if l0 == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto a
	}
	c = l1
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn24549(m, 8754154, f)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto d
	}
	g = c + 20
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		c = g
		f = h
		goto c
	}
a:
	d = 0
e:
	if d != 0 {
		goto f
	}
g:
	l = 1
h:
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a
	return 0
d:
	d = c
	goto e
f:
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	if j != 0 {
		goto i
	}
	k = i
j:
	m.StepsLeft = a - 1
	o = Fn6744(m, d, k, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	if o == 0 {
		l = i
		goto h
	}
	goto g
i:
	k = l0 + 8
	goto j
k:
	m.StepsLeft = a
	return 0
}
func Fn10628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, n, g, h, d, i, j, k, o, p, l int32
	if l0 == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto a
	}
	c = l1
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn24549(m, 8754154, f)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto d
	}
	g = c + 20
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		c = g
		f = h
		goto c
	}
a:
	d = 0
e:
	if d != 0 {
		goto f
	}
g:
	l = 1
h:
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a
	return 0
d:
	d = c
	goto e
f:
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+572))
	if j != 0 {
		goto i
	}
	k = i
j:
	m.StepsLeft = a - 1
	o = Fn6744(m, d, k, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	if o == 0 {
		l = i
		goto h
	}
	goto g
i:
	k = l0 + 316
	goto j
k:
	m.StepsLeft = a
	return 0
}
func Fn10664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, n, g, h, d, i, j, k, o, p, l int32
	if l0 == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto a
	}
	c = l1
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn24549(m, 8754154, f)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto d
	}
	g = c + 20
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		c = g
		f = h
		goto c
	}
a:
	d = 0
e:
	if d != 0 {
		goto f
	}
g:
	l = 1
h:
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a
	return 0
d:
	d = c
	goto e
f:
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+580))
	if j != 0 {
		goto i
	}
	k = i
j:
	m.StepsLeft = a - 1
	o = Fn6744(m, d, k, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	if o == 0 {
		l = i
		goto h
	}
	goto g
i:
	k = l0 + 324
	goto j
k:
	m.StepsLeft = a
	return 0
}
func Fn10690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, f, i, j, k, l, c int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = e + 1
	if base.B2i32(0 < e) == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8134(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	f = 1
	if l2 == 0 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if i == 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn8902(m, l0+8, l2, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = base.B2i32(k != 0)
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn10711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = 4096
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	h = Fn10712(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450947)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 128, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = 8192
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	h = Fn10712(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450996)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 128, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, g, i, e, j, f, k, l, n, o, p int32
	m.StepsLeft = a - 1
	c = Fn7244(m, l1, 134, 8868048, 8570133)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	if c == d {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn6281(m, g)
	b = m.M
	a = m.StepsLeft
	e = i
b:
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn7218(m, c, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7234(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return n
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn7234(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn7177(m, 5995, 8824559, l0, l1, f, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
}
func Fn10935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, k, e int32
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	d = Fn6314(m, l0+9, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8553769)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786690, c, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	k = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	e = k
	goto d
}
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, d, l, e, n, f int32
	if l0 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	d = k << 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	e = Fn6314(m, l, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8553827)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786690, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	f = d
	goto d
}
func Fn11117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = int32(uint32(l0+7) >> 3)
	if l1 != 0 {
		if l2 != 0 {
			return a*3 + 44
		}
		return a<<1 - -64
	}
	if l2 != 0 {
		return a + 4
	}
	b = 4
	return int32(uint32(l0+15)>>(uint(b)%32))*5 + a<<1 + b
}
func Fn11141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, f, d, g, l, h, i, e, n, o, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 4
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		goto a
	}
	d = l1
	g = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn24549(m, 8508471, g)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto d
	}
	h = d + 20
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		d = h
		g = i
		goto c
	}
a:
	e = 0
e:
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6739(m, e, c+12, 256)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		goto b
	}
	j = 0
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
b:
	j = 1
	goto g
d:
	e = d
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn11233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, h, i, j, k, l, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	e = f & 61440
	if e != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+260))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if j != 6 {
		c = d
		goto a
	}
c:
	m.StepsLeft = a - 1
	k = Fn8716(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	c = base.B2i32(k != 0)
a:
	m.StepsLeft = a
	return c
b:
	if e != 4096 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+260))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 912 {
		goto c
	}
	c = d
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn11265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, f, d, g, l, h, i, e, n, o, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		goto a
	}
	d = l1
	g = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn24549(m, 8683806, g)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto d
	}
	h = d + 20
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		d = h
		g = i
		goto c
	}
a:
	e = 0
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 4
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6739(m, e, c+12, 32)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		goto b
	}
	j = 0
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
d:
	e = d
	goto e
b:
	j = 1
	goto g
f:
	m.StepsLeft = a
	return 0
}
func Fn11280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, i, d, e, f, j, g int32
	m.StepsLeft = a - 1
	b = Fn11278(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	g = 0
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	d = 16
	e = i - d
	if int32(1)<<(uint(e)%32)&65793 != 0 {
		goto d
	}
	f = 0
e:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 2
	g = b
	goto c
d:
	f = base.B2i32(uint32(e) <= uint32(d))
	goto e
f:
	m.StepsLeft = a - 1
	Fn11277(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11298(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d int32
	var f, g, h, i int64
	m.StepsLeft = b - 1
	c = Fn11759(m, 32, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return 0
	}
	if c != 0 {
		f = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
		g = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
		h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		i = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		d = c
	} else {
		d = 0
	}
	m.StepsLeft = b
	return d
}
func Fn11367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, i, j, r, k, d, l, c, e, g, n, o, p, q int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(h) <= uint32(l3) {
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = f + l2
			j = f + l1
			r = m.G0
			k = 16
			d = r - k
			m.G0 = d
			l = *(*int32)(unsafe.Add(b, uint32(i)))
			c = 16711935
			e = 8
			g = 24
			*(*int32)(unsafe.Add(b, uint32(d)+8)) = base.I32_rotr(l&c, e) | base.I32_rotr(l, g)&c
			n = *(*int32)(unsafe.Add(b, uint32(i)+4))
			*(*int32)(unsafe.Add(b, uint32(d)+12)) = base.I32_rotr(n&c, e) | base.I32_rotr(n, g)&c
			m.StepsLeft = a - 1
			Fn11359(m, d+e, l0+128)
			b = m.M
			a = m.StepsLeft
			o = *(*int32)(unsafe.Add(b, uint32(d)+8))
			*(*int32)(unsafe.Add(b, uint32(j))) = base.I32_rotr(o&c, e) | base.I32_rotr(o, g)&c
			p = *(*int32)(unsafe.Add(b, uint32(d)+12))
			*(*int32)(unsafe.Add(b, uint32(j)+4)) = base.I32_rotr(p&c, e) | base.I32_rotr(p, g)&c
			m.G0 = d + k
			q = f + h
			if uint32(q) <= uint32(l3-h) {
				f = q
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var ay, g, p, K, L, N, d, k, C, q, e, O, D, az, aA, r int32
	var s, P, Q, f, aB, aC, R, h, S, l, T, t, U, V, E, W int32
	var u, v, aD, X, aE, Y, aF, Z, aG, aa, ab, w, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, c, x, i, j, F, an, ao, aH, aI int32
	var aJ, n, G, o, aK, y, z, H, I, ap, aq, ar, as, at, J, au int32
	var A, B, aL, aM, av, aN, aw, aO, ax int32
	var aP, aQ int64
	ay = m.G0
	g = ay - 16
	m.G0 = g
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aP
	if l3 != 0 {
		p = g + 8
		K = *(*int32)(unsafe.Add(a, uint32(p)+4))
		L = 16
		N = *(*int32)(unsafe.Add(a, uint32(p)))
		d = int32(uint32(K) >> (uint(L) % 32))
		k = K
		C = N
		q = int32(uint32(N) >> (uint(L) % 32))
		e = l2
		O = 3
		D = 5
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			az = *(*int32)(unsafe.Add(a, uint32(e+12)))
			aA = *(*int32)(unsafe.Add(a, uint32(e)))
			r = -1
			s = 65535
			P = (aA + (q&(d^r) + C + d&k)) & s
			Q = 1
			f = P<<(uint(Q)%32) | int32(uint32(P)>>15)
			aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
			aC = *(*int32)(unsafe.Add(a, uint32(e+4)))
			R = (aC + q + k&(f^r) + d&f) & s
			h = R<<2 | int32(uint32(R)>>14)
			S = (aB + k + d&(h^r) + f&h) & s
			l = S<<3 | int32(uint32(S)>>13)
			T = (az + d + f&(l^r) + l&h) & s
			t = T<<5 | int32(uint32(T)>>11)
			U = e + 16
			V = D - Q
			if V != 0 {
				d = t
				k = l
				C = f
				q = h
				e = U
				D = V
				continue
			}
			E = O - 1
			if E != 0 {
				if E == 2 {
					W = 6
				} else {
					W = 5
				}
				u = 63
				v = 2
				aD = *(*int32)(unsafe.Add(a, uint32(l2+t&u<<(uint(v)%32))))
				X = aD + f
				aE = *(*int32)(unsafe.Add(a, uint32(l2+X&u<<(uint(v)%32))))
				Y = aE + h
				aF = *(*int32)(unsafe.Add(a, uint32(l2+Y&u<<(uint(v)%32))))
				Z = aF + l
				aG = *(*int32)(unsafe.Add(a, uint32(l2+Z&u<<(uint(v)%32))))
				d = aG + t
				k = Z
				C = X
				q = Y
				e = U
				O = E
				D = W
				continue
			}
			break
			break
		}
		aa = 65535
		ab = 16
		*(*int32)(unsafe.Add(a, uint32(p)+4)) = l&aa | t<<(uint(ab)%32)
		*(*int32)(unsafe.Add(a, uint32(p))) = f&aa | h<<(uint(ab)%32)
	} else {
		w = g + 8
		ac = *(*int32)(unsafe.Add(a, uint32(w)+4))
		ad = 16
		ae = *(*int32)(unsafe.Add(a, uint32(w)))
		af = ae
		ag = ac
		ah = int32(uint32(ae) >> (uint(ad) % 32))
		ai = l2 + 252
		aj = int32(uint32(ac) >> (uint(ad) % 32))
		ak = 3
		al = 5
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			am = 65535
			c = af & am
			x = ag & am
			i = ah
			j = ai
			F = aj
			an = al
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ao = 1
				aH = *(*int32)(unsafe.Add(a, uint32(j-12)))
				aI = *(*int32)(unsafe.Add(a, uint32(j-4)))
				aJ = *(*int32)(unsafe.Add(a, uint32(j)))
				n = F<<11 | int32(uint32(F)>>5) - (aJ + ((c^i)&x ^ c))
				G = -1
				o = x<<13 | int32(uint32(x)>>3) - (aI + c&i + n&(i^G))
				aK = *(*int32)(unsafe.Add(a, uint32(j-8)))
				y = i<<14 | int32(uint32(i)>>2) - (aK + c&n + o&(c^G))
				z = 65535
				H = n & z
				I = c<<15 | int32(uint32(c)>>(uint(ao)%32)) - (aH + o&n + y&(H^G))
				ap = I & z
				aq = o & z
				ar = y & z
				as = j - 16
				at = an - ao
				if at != 0 {
					c = ap
					x = aq
					i = ar
					j = as
					F = H
					an = at
					continue
				}
				break
				break
			}
			J = ak - 1
			if J != 0 {
				if J == 2 {
					au = 6
				} else {
					au = 5
				}
				A = 63
				B = 2
				aL = *(*int32)(unsafe.Add(a, uint32(l2+y&A<<(uint(B)%32))))
				aM = *(*int32)(unsafe.Add(a, uint32(l2+I&A<<(uint(B)%32))))
				av = 65535
				aN = *(*int32)(unsafe.Add(a, uint32(l2+o&A<<(uint(B)%32))))
				aw = n - aN
				aO = *(*int32)(unsafe.Add(a, uint32(l2+aw&A<<(uint(B)%32))))
				af = I - aO
				ag = o - aL
				ah = (y - aM) & av
				ai = as
				aj = aw & av
				ak = J
				al = au
				continue
			}
			break
			break
		}
		ax = 16
		*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq | H<<(uint(ax)%32)
		*(*int32)(unsafe.Add(a, uint32(w))) = ap | ar<<(uint(ax)%32)
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aQ
	m.G0 = g + 16
	m.StepsLeft = b
	return
}
func Fn11432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, T, f, c, d, n, s, t, g, U, h, V, i, W, X, Y int32
	var u, o, j, v, e, w, Z, x, y, z, aa, A, B, p, ab, C int32
	var D, E, ac, F, G, H, q, ad, I, J, K, ae, L, r, af, N int32
	var O, P, ag, Q, R, k, S int32
	l = l0 + 128
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(T)
	f = l0 + 130
	c = 4
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = l + c
		n = 3
		s = c + n
		*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(s)
		t = 4
		g = 2
		U = c + g
		*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(U)
		h = 1
		V = c + h
		*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(V)
		*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(c)
		i = c - t
		W = i + n
		*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(W)
		X = i + g
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(X)
		Y = i + h
		*(*uint8)(unsafe.Add(a, uint32(d-h))) = uint8(Y)
		*(*uint8)(unsafe.Add(a, uint32(d-g))) = uint8(i)
		if s != 255 {
			c = c + 8
			continue
		}
		break
		break
	}
	u = 0
	o = u
	j = 5
	v = u
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		e = l + j
		w = e - 3
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		y = Z + (v + x)
		z = f + y&255
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aa)
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(x)
		A = e - 2
		B = o + 1
		if l2 != B {
			p = B
		} else {
			p = 0
		}
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
		D = ab + (y + C)
		E = f + D&255
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
		*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ac)
		*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(C)
		F = 1
		G = e - F
		H = p + F
		if l2 != H {
			q = H
		} else {
			q = 0
		}
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
		I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
		J = ad + (D + I)
		K = f + J&255
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
		*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ae)
		*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(I)
		L = q + 1
		if l2 != L {
			r = L
		} else {
			r = 0
		}
		af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
		N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		O = (af + (N + J)) & 255
		P = f + O
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ag)
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(N)
		Q = r + 1
		if l2 != Q {
			R = Q
		} else {
			R = 0
		}
		if uint32(j-5) < 252 {
			o = R
			j = j + 4
			v = O
			continue
		}
		break
		break
	}
	k = l0 + 392
	base.MemoryFill(m, l0+408, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(k))) = -1167088121787636991
	S = 92
	base.MemoryCopy(m, l0+484, k, S)
	base.MemoryCopy(m, l0+576, k, S)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = -1
	m.StepsLeft = b
	return 1
}
func Fn11488(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn8899(m, l0+20)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11763(m, d, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11765(m, f, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6424(m, l0, 32)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn11554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, e, c, i, j, k, l, d int32
	if l1 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = 1
	c = h + e
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if i&e == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn8884(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn11514(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	f = Fn11524(m, l0, 1, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn11563(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, j, k, l, e, n, f, b, o, g, h, i int32
	if l0 != 0 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	j = Fn11774(m, 57628780, 7405)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(c, _consts[129]))
	if l == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(c, _consts[130]))
	if uint32(e) <= 255 {
		goto d
	}
	f = 0
e:
	b = f
a:
	o = int32(*(*uint8)(unsafe.Add(c, _consts[132])))
	if o&1 != 0 {
		goto f
	}
	g = b
g:
	if b != 0 {
		goto h
	}
	h = g
i:
	i = h
j:
	m.StepsLeft = a
	return i
b:
	i = l0
	goto j
c:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(c, uint32(e<<3)+uint32(_consts[131])))
	f = n
	goto e
f:
	g = 57628612
	goto g
h:
	h = b
	goto i
}
func Fn11567(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, i, j, k, e, l, f, b, n, g, h int32
	d = 0
	if l0 == d {
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	i = Fn11774(m, 57628780, 7405)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	if i == 0 {
		b = d
	} else {
		k = *(*int32)(unsafe.Add(c, _consts[129]))
		if k == 0 {
			b = d
		} else {
			e = *(*int32)(unsafe.Add(c, _consts[130]))
			if uint32(e) <= 255 {
				l = *(*int32)(unsafe.Add(c, uint32(e<<3)+uint32(_consts[131])))
				f = l
			} else {
				f = 0
			}
			b = f
		}
	}
	n = int32(*(*uint8)(unsafe.Add(c, _consts[132])))
	if n&1 != 0 {
		g = 57628612
	} else {
		g = b
	}
	if b != 0 {
		h = b
	} else {
		h = g
	}
	m.StepsLeft = a
	return base.B2i32(l0 == h)
}
func Fn11587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, e, d, j, k, l, g, c, h int32
	var n, o int64
	if l0 == 0 {
		f = 0
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		f = i
	}
	e = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if uint32(e) <= uint32(l3) {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			l = m.G0
			g = 16
			c = l - g
			m.G0 = c
			n = *(*int64)(unsafe.Add(b, uint32(l2+d)))
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = n
			m.StepsLeft = a - 1
			Fn9293(m, c+8, j, k)
			b = m.M
			a = m.StepsLeft
			o = *(*int64)(unsafe.Add(b, uint32(c)+8))
			*(*int64)(unsafe.Add(b, uint32(l1+d))) = o
			m.G0 = c + g
			h = d + e
			if uint32(h) <= uint32(l3-e) {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, i, h, f, j, k, t, u, l, d, n, c, e, g, o, p int32
	var q, r int32
	if l0 == 0 {
		i = 0
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = s
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(h) <= uint32(l3) {
		f = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = l2 + f
			k = l1 + f
			t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			u = m.G0
			l = 16
			d = u - l
			m.G0 = d
			n = *(*int32)(unsafe.Add(a, uint32(j)))
			c = 16711935
			e = 8
			g = 24
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(n&c, e) | base.I32_rotr(n, g)&c
			o = *(*int32)(unsafe.Add(a, uint32(j)+4))
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(o&c, e) | base.I32_rotr(o, g)&c
			m.StepsLeft = b - 1
			Fn11359(m, d+e, t)
			a = m.M
			b = m.StepsLeft
			p = *(*int32)(unsafe.Add(a, uint32(d)+8))
			*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_rotr(p&c, e) | base.I32_rotr(p, g)&c
			q = *(*int32)(unsafe.Add(a, uint32(d)+12))
			*(*int32)(unsafe.Add(a, uint32(k)+4)) = base.I32_rotr(q&c, e) | base.I32_rotr(q, g)&c
			m.G0 = d + l
			r = f + h
			if uint32(r) <= uint32(l3-h) {
				f = r
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 1
}
func Fn11616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, d, c, f, g, h, k, i int32
	if l0 == 0 {
		e = 0
	} else {
		j = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = j
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if uint32(d) <= uint32(l3) {
		c = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = l2 + c
			g = l1 + c
			h = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			if k != 0 {
				m.StepsLeft = a - 1
				Fn11379(m, f, g, h)
				b = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn11380(m, f, g, h)
				b = m.M
				a = m.StepsLeft
			}
			i = c + d
			if uint32(i) <= uint32(l3-d) {
				c = i
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8591(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(d)+128))
	m.StepsLeft = a - 1
	Fn8951(m, l2, l1, l3, d, l0+32, c+12, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8592(m, l0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, e, d, j, g, k, l, c, h int32
	var n, o int64
	if l0 == 0 {
		f = 0
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		f = i
	}
	e = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if uint32(e) <= uint32(l3) {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			g = j + 4
			k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			l = m.G0
			c = l - 16
			m.G0 = c
			n = *(*int64)(unsafe.Add(b, uint32(l2+d)))
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = n
			if k != 0 {
				m.StepsLeft = a - 1
				Fn11396(m, c+8, g)
				b = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn11397(m, c+8, g)
				b = m.M
				a = m.StepsLeft
			}
			o = *(*int64)(unsafe.Add(b, uint32(c)+8))
			*(*int64)(unsafe.Add(b, uint32(l1+d))) = o
			m.G0 = c + 16
			h = d + e
			if uint32(h) <= uint32(l3-e) {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, h, g, d, i, j, k, w, x, c, l, e, n, o, p, q int32
	var f, r, s, t, u int32
	if l0 == 0 {
		h = 0
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = v
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(g) <= uint32(l3) {
		d = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = l2 + d
			j = l1 + d
			k = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			x = m.G0
			c = x - 16
			m.G0 = c
			l = *(*int32)(unsafe.Add(a, uint32(i)))
			e = 16711935
			n = 8
			o = 24
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(l&e, n) | base.I32_rotr(l, o)&e
			p = *(*int32)(unsafe.Add(a, uint32(i)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(p&e, n) | base.I32_rotr(p, o)&e
			if w != 0 {
				m.StepsLeft = b - 1
				Fn11338(m, c+8, k)
				a = m.M
				b = m.StepsLeft
			} else {
				m.StepsLeft = b - 1
				Fn11339(m, c+8, k)
				a = m.M
				b = m.StepsLeft
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)+8))
			f = 16711935
			r = 8
			s = 24
			*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_rotr(q&f, r) | base.I32_rotr(q, s)&f
			t = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = base.I32_rotr(t&f, r) | base.I32_rotr(t, s)&f
			m.G0 = c + 16
			u = d + g
			if uint32(u) <= uint32(l3-g) {
				d = u
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 1
}
func Fn11640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, h, g, d, i, j, k, w, x, c, l, e, n, o, p, q int32
	var f, r, s, t, u int32
	if l0 == 0 {
		h = 0
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = v
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(g) <= uint32(l3) {
		d = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = l2 + d
			j = l1 + d
			k = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			x = m.G0
			c = x - 16
			m.G0 = c
			l = *(*int32)(unsafe.Add(a, uint32(i)))
			e = 16711935
			n = 8
			o = 24
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(l&e, n) | base.I32_rotr(l, o)&e
			p = *(*int32)(unsafe.Add(a, uint32(i)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(p&e, n) | base.I32_rotr(p, o)&e
			if w != 0 {
				m.StepsLeft = b - 1
				Fn11317(m, c+8, k)
				a = m.M
				b = m.StepsLeft
			} else {
				m.StepsLeft = b - 1
				Fn11318(m, c+8, k)
				a = m.M
				b = m.StepsLeft
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)+8))
			f = 16711935
			r = 8
			s = 24
			*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_rotr(q&f, r) | base.I32_rotr(q, s)&f
			t = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = base.I32_rotr(t&f, r) | base.I32_rotr(t, s)&f
			m.G0 = c + 16
			u = d + g
			if uint32(u) <= uint32(l3-g) {
				d = u
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 1
}
func Fn11643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, i, b, g, d, j, k, h int32
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f == 0 {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(f)+4))
	b = i
a:
	g = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	if uint32(b) <= uint32(l3) {
		goto b
	}
c:
	m.StepsLeft = a
	return 1
b:
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(c, uint32(g)+248))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, d+l2, d+l1, g)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	h = d + b
	if uint32(h) <= uint32(l3-b) {
		d = h
		goto d
	}
	goto c
e:
	m.StepsLeft = a
	return 0
}
func Fn11644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8591(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	Fn8951(m, l2, l1, l3, d, l0+32, c+12, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8592(m, l0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8591(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(d)+248))
	m.StepsLeft = a - 1
	Fn8954(m, l2, l1, l3, d, l0+32, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8592(m, l0, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var bb, ao, ag, G, u, c, g, ah, ai, bc, ap, h, s, v, H, I int32
	var e, bd, J, be, K, bf, L, w, bg, aq, bh, ar, N, bi, bj, bk int32
	var bl, as, at, bm, au, O, bn, bo, bp, bq, av, br, aw, P, bs, bt int32
	var bu, bv, ax, aj, ay, az, aA, aB, bw, aC, aD, aE, bx, by, bz, x int32
	var k, y, z, A, aF, l, i, bA, n, b, bB, o, bC, p, bD, aG int32
	var bE, bF, bG, bH, aH, aI, bI, bJ, bK, bL, aJ, aK, t, q, aL, bM int32
	var bN, bO, bP, aM, aN, aO, aP, bQ, aQ, aR, aS, Q, bR, bS, bT, bU int32
	var aT, aU, ak, aV, aW, aX, al, bV, R, bW, bX, bY, bZ, aY, aZ, am int32
	var b0, S, b1, b2, b3, b4, a0, b5, T, b6, b7, b8, b9, a1, an, a2 int32
	var a3, a4, a5, ca, a6, a7, a8, B, cb, C, cc, D, cd, E, F, a9 int32
	var ce, d, cf, cg, ch, U, V, ci, W, f, cj, X, Y, ck, Z, aa int32
	var cl, r, ab, cm, cn, co, cp, ac, cq, cr, cs, ct, ad, cu, cv, cw int32
	var cx, ae, cy, af, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, ba int32
	if l0 == 0 {
		ao = 0
	} else {
		bb = *(*int32)(unsafe.Add(a, uint32(l0)))
		ao = bb
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if uint32(ag) <= uint32(l3) {
		G = 0
		for {
			j--
			if j < 0 {
				j = base.StepsOut(m, j)
			}
			u = l2 + G
			c = l1 + G
			g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			ah = 0
			if base.B2i32(g == ah)|(base.B2i32(u == ah)|base.B2i32(c == ah)) != 0 {
			} else {
				ai = *(*int32)(unsafe.Add(a, uint32(g)+272))
				if base.B2i32(16 < uint32(ai))|base.B2i32(int32(1)<<(uint(ai)%32)&86016 == 0) != 0 {
				} else {
					bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
					ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
					h = 16711935
					s = 8
					v = 24
					H = bc ^ (base.I32_rotr(ap&h, s) | base.I32_rotr(ap, v)&h)
					I = 14
					e = 1020
					bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(I)%32))&e)+uint32(_consts[109])))
					J = 22
					be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(J)%32))&e)+uint32(_consts[110])))
					K = 6
					bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(K)%32))&e)+uint32(_consts[111])))
					L = 255
					w = 2
					bg = *(*int32)(unsafe.Add(a, uint32(H&L<<(uint(w)%32))+uint32(_consts[112])))
					aq = bd ^ be ^ bf ^ bg
					bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
					ar = *(*int32)(unsafe.Add(a, uint32(u)+8))
					N = bh ^ (base.I32_rotr(ar, v)&h | base.I32_rotr(ar&h, s))
					bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(I)%32))&e)+uint32(_consts[109])))
					bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(J)%32))&e)+uint32(_consts[110])))
					bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(K)%32))&e)+uint32(_consts[111])))
					bl = *(*int32)(unsafe.Add(a, uint32(N&L<<(uint(w)%32))+uint32(_consts[112])))
					as = bi ^ bj ^ bk ^ bl
					at = aq ^ as
					bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
					au = *(*int32)(unsafe.Add(a, uint32(u)+4))
					O = bm ^ (base.I32_rotr(au&h, s) | base.I32_rotr(au, v)&h)
					bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(I)%32))&e)+uint32(_consts[109])))
					bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(J)%32))&e)+uint32(_consts[110])))
					bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&e)+uint32(_consts[111])))
					bq = *(*int32)(unsafe.Add(a, uint32(O&L<<(uint(w)%32))+uint32(_consts[112])))
					av = as ^ (bn ^ bo ^ bp ^ bq)
					br = *(*int32)(unsafe.Add(a, uint32(g)))
					aw = *(*int32)(unsafe.Add(a, uint32(u)))
					P = br ^ (base.I32_rotr(aw&h, s) | base.I32_rotr(aw, v)&h)
					bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(I)%32))&e)+uint32(_consts[109])))
					bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(J)%32))&e)+uint32(_consts[110])))
					bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(K)%32))&e)+uint32(_consts[111])))
					bv = *(*int32)(unsafe.Add(a, uint32(P&L<<(uint(w)%32))+uint32(_consts[112])))
					ax = bs ^ bt ^ bu ^ bv
					aj = av ^ ax
					ay = base.I32_rotl(at^aj, int32(16))
					az = aq ^ av
					aA = base.I32_rotr(az&h, s) | base.I32_rotr(az, v)&h
					aB = ay ^ aA
					bw = *(*int32)(unsafe.Add(a, uint32(g)+24))
					aC = ax ^ at
					aD = aC<<(uint(s)%32)&-16711936 | int32(uint32(aC)>>(uint(s)%32))&h ^ ay
					aE = aD ^ aj
					bx = *(*int32)(unsafe.Add(a, uint32(g)+28))
					by = *(*int32)(unsafe.Add(a, uint32(g)+20))
					bz = *(*int32)(unsafe.Add(a, uint32(g)+16))
					x = aB ^ bw ^ aE
					k = g + 44
					y = bx ^ aA ^ aD
					z = by ^ aj ^ aB
					A = aE ^ bz
					aF = ai + w
					for {
						j--
						if j < 0 {
							j = base.StepsOut(m, j)
						}
						l = 255
						i = 2
						bA = *(*int32)(unsafe.Add(a, uint32(y&l<<(uint(i)%32))+uint32(_consts[109])))
						n = 6
						b = 1020
						bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(n)%32))&b)+uint32(_consts[110])))
						o = 14
						bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(o)%32))&b)+uint32(_consts[112])))
						p = 22
						bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(p)%32))&b)+uint32(_consts[111])))
						aG = bA ^ (bB ^ (bC ^ bD))
						bE = *(*int32)(unsafe.Add(a, uint32(x&l<<(uint(i)%32))+uint32(_consts[109])))
						bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(n)%32))&b)+uint32(_consts[110])))
						bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(o)%32))&b)+uint32(_consts[112])))
						bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(p)%32))&b)+uint32(_consts[111])))
						aH = bE ^ (bF ^ (bG ^ bH))
						aI = aG ^ aH
						bI = *(*int32)(unsafe.Add(a, uint32(A&l<<(uint(i)%32))+uint32(_consts[109])))
						bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(n)%32))&b)+uint32(_consts[110])))
						bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(o)%32))&b)+uint32(_consts[112])))
						bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(p)%32))&b)+uint32(_consts[111])))
						aJ = bI ^ (bJ ^ (bK ^ bL))
						aK = aI ^ aJ
						t = 16711935
						q = 8
						aL = 24
						bM = *(*int32)(unsafe.Add(a, uint32(z&l<<(uint(i)%32))+uint32(_consts[109])))
						bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(n)%32))&b)+uint32(_consts[110])))
						bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(o)%32))&b)+uint32(_consts[112])))
						bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(p)%32))&b)+uint32(_consts[111])))
						aM = bM ^ (bN ^ (bO ^ bP)) ^ aH
						aN = aM ^ aJ
						aO = aI ^ aN
						aP = base.I32_rotr(aK&t, q) | base.I32_rotr(aK, aL)&t ^ aO
						bQ = *(*int32)(unsafe.Add(a, uint32(k)))
						aQ = aM ^ aG
						aR = -16711936
						aS = aQ<<(uint(q)%32)&aR | int32(uint32(aQ)>>(uint(q)%32))&t
						Q = aP ^ bQ ^ aS
						bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(o)%32))&b)+uint32(_consts[109])))
						bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(p)%32))&b)+uint32(_consts[110])))
						bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(n)%32))&b)+uint32(_consts[111])))
						bU = *(*int32)(unsafe.Add(a, uint32(Q&l<<(uint(i)%32))+uint32(_consts[112])))
						aT = bR ^ bS ^ bT ^ bU
						aU = aS ^ aO
						ak = 16
						aV = base.I32_rotl(aN, ak)
						aW = aP ^ aV
						aX = 12
						al = k - aX
						bV = *(*int32)(unsafe.Add(a, uint32(al+q)))
						R = aU ^ (aW ^ bV)
						bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(o)%32))&b)+uint32(_consts[109])))
						bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(p)%32))&b)+uint32(_consts[110])))
						bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(n)%32))&b)+uint32(_consts[111])))
						bZ = *(*int32)(unsafe.Add(a, uint32(R&l<<(uint(i)%32))+uint32(_consts[112])))
						aY = bW ^ bX ^ bY ^ bZ
						aZ = aT ^ aY
						am = 4
						b0 = *(*int32)(unsafe.Add(a, uint32(al+am)))
						S = b0 ^ aV ^ aU
						b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(o)%32))&b)+uint32(_consts[109])))
						b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(p)%32))&b)+uint32(_consts[110])))
						b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(n)%32))&b)+uint32(_consts[111])))
						b4 = *(*int32)(unsafe.Add(a, uint32(S&l<<(uint(i)%32))+uint32(_consts[112])))
						a0 = aY ^ (b1 ^ b2 ^ b3 ^ b4)
						b5 = *(*int32)(unsafe.Add(a, uint32(al)))
						T = aW ^ b5
						b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(o)%32))&b)+uint32(_consts[109])))
						b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(p)%32))&b)+uint32(_consts[110])))
						b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(n)%32))&b)+uint32(_consts[111])))
						b9 = *(*int32)(unsafe.Add(a, uint32(T&l<<(uint(i)%32))+uint32(_consts[112])))
						a1 = b6 ^ b7 ^ b8 ^ b9
						an = a0 ^ a1
						a2 = base.I32_rotl(aZ^an, ak)
						a3 = a0 ^ aT
						a4 = base.I32_rotr(a3&t, q) | base.I32_rotr(a3, aL)&t
						a5 = a2 ^ a4
						ca = *(*int32)(unsafe.Add(a, uint32(k+aX)))
						a6 = a1 ^ aZ
						a7 = a6<<(uint(q)%32)&aR | int32(uint32(a6)>>(uint(q)%32))&t ^ a2
						a8 = a7 ^ an
						B = a5 ^ ca ^ a8
						cb = *(*int32)(unsafe.Add(a, uint32(k+ak)))
						C = cb ^ a4 ^ a7
						cc = *(*int32)(unsafe.Add(a, uint32(k+q)))
						D = cc ^ an ^ a5
						cd = *(*int32)(unsafe.Add(a, uint32(k+am)))
						E = a8 ^ cd
						F = k + 32
						a9 = aF - i
						if uint32(am) < uint32(a9) {
							x = B
							k = F
							y = C
							z = D
							A = E
							aF = a9
							continue
						}
						break
						break
					}
					ce = *(*int32)(unsafe.Add(a, uint32(F-12)))
					d = 8
					cf = *(*int32)(unsafe.Add(a, uint32(F-d)))
					cg = *(*int32)(unsafe.Add(a, uint32(F-4)))
					ch = *(*int32)(unsafe.Add(a, uint32(F)))
					U = 255
					V = 2
					ci = int32(*(*uint8)(unsafe.Add(a, uint32(C&U<<(uint(V)%32))+uint32(_consts[109]))))
					W = 6
					f = 1020
					cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(W)%32))&f)+uint32(_consts[110])))
					X = 65280
					Y = 14
					ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(Y)%32))&f)+uint32(_consts[112])))
					Z = 16711680
					aa = 22
					cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(aa)%32))&f)+uint32(_consts[111])))
					r = 24
					ab = ch ^ (ci | (cj<<(uint(d)%32)&X | (ck<<(uint(d)%32)&Z | cl<<(uint(r)%32))))
					*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ab)
					cm = int32(*(*uint8)(unsafe.Add(a, uint32(B&U<<(uint(V)%32))+uint32(_consts[109]))))
					cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(W)%32))&f)+uint32(_consts[110])))
					co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(Y)%32))&f)+uint32(_consts[112])))
					cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(aa)%32))&f)+uint32(_consts[111])))
					ac = cg ^ (cm | (cn<<(uint(d)%32)&X | (co<<(uint(d)%32)&Z | cp<<(uint(r)%32))))
					*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ac)
					cq = int32(*(*uint8)(unsafe.Add(a, uint32(D&U<<(uint(V)%32))+uint32(_consts[109]))))
					cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(W)%32))&f)+uint32(_consts[110])))
					cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(Y)%32))&f)+uint32(_consts[112])))
					ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(aa)%32))&f)+uint32(_consts[111])))
					ad = cf ^ (cq | (cr<<(uint(d)%32)&X | (cs<<(uint(d)%32)&Z | ct<<(uint(r)%32))))
					*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ad)
					cu = int32(*(*uint8)(unsafe.Add(a, uint32(E&U<<(uint(V)%32))+uint32(_consts[109]))))
					cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(W)%32))&f)+uint32(_consts[110])))
					cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(Y)%32))&f)+uint32(_consts[112])))
					cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(aa)%32))&f)+uint32(_consts[111])))
					ae = ce ^ (cu | (cv<<(uint(d)%32)&X | (cw<<(uint(d)%32)&Z | cx<<(uint(r)%32))))
					*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ae)
					cy = int32(uint32(ab) >> (uint(d) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(cy)
					af = 16
					cz = int32(uint32(ab) >> (uint(af) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(cz)
					cA = int32(uint32(ab) >> (uint(r) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(cA)
					cB = int32(uint32(ac) >> (uint(d) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(cB)
					cC = int32(uint32(ac) >> (uint(af) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(cC)
					cD = int32(uint32(ac) >> (uint(r) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cD)
					cE = int32(uint32(ad) >> (uint(d) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cE)
					cF = int32(uint32(ad) >> (uint(af) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cF)
					cG = int32(uint32(ad) >> (uint(r) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(cG)
					cH = int32(uint32(ae) >> (uint(d) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cH)
					cI = int32(uint32(ae) >> (uint(af) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cI)
					cJ = int32(uint32(ae) >> (uint(r) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cJ)
				}
			}
			ba = G + ag
			if uint32(ba) <= uint32(l3-ag) {
				G = ba
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = j
	return 1
}
func Fn11682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, i, b, g, d, j, k, h int32
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f == 0 {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(f)+4))
	b = i
a:
	g = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	if uint32(b) <= uint32(l3) {
		goto b
	}
c:
	m.StepsLeft = a
	return 1
b:
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(c, uint32(g)+280))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, d+l2, d+l1, g)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	h = d + b
	if uint32(h) <= uint32(l3-b) {
		d = h
		goto d
	}
	goto c
e:
	m.StepsLeft = a
	return 0
}
func Fn11683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8591(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(d)+280))
	m.StepsLeft = a - 1
	Fn8951(m, l2, l1, l3, d, l0+32, c+12, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8592(m, l0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	f = Fn8591(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(d)+280))
	m.StepsLeft = a - 1
	Fn8954(m, l2, l1, l3, d, l0+32, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8592(m, l0, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11735(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, d, e, f, c, g, h int32
	_ = n
	m.StepsLeft = a - 1
	i = Fn11573(m, 57628808)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		c = 0
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn11573(m, 57628812)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = 1
		goto b
	}
	n = 57628808
	d = *(*int32)(unsafe.Add(b, _consts[135]))
	if uint32(d) <= 255 {
		goto c
	}
d:
	c = 0
b:
	if c != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(b, _consts[134])) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, _consts[135])) = 257
	e = d << 3
	f = 0
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[131]))) = f
	*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[136]))) = uint8(f)
	goto d
e:
	g = 1
	*(*uint8)(unsafe.Add(b, _consts[133])) = uint8(g)
	h = g
	goto f
}
func Fn11741(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, l, d, n int32
	_ = k
	m.StepsLeft = a - 1
	e = Fn11737(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[137]))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 1 {
		goto d
	}
e:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i != 0 {
		goto f
	}
b:
	goto e
f:
	c = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, _consts[138]))
	m.StepsLeft = a - 1
	k = Fn6253(m, j, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = c + 8
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	if n != 0 {
		c = d
		goto g
	}
	goto b
	goto b
}
func Fn11860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f int32
	c = 0
	if l3 == c {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l3)))
	if d == 0 {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	Fn11763(m, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	f = 1
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
}
func Fn11874(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11763(m, d, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11763(m, f, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6280(m, c, 7637)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8498491)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 124, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	goto d
}
func Fn11969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, g, e, f, h, i, d int32
	m.StepsLeft = a - 1
	b = Fn6606(m, 57382156, l0, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
b:
	d = 0
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	e = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l0
	if l1 == e {
		d = b
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn6311(m, l1)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = f
	if f != 0 {
		d = b
		goto c
	}
	m.StepsLeft = a - 1
	Fn6656(m, b, 57382156)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11999(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, f, g, e, h, j, k, l, n int32
	m.StepsLeft = a - 1
	d = Fn24556(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5034(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	g = c + 16
	e = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l0 + e
	if uint32(h) < uint32(l0+d) {
		goto c
	}
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(g+d))) = uint8(l)
	m.StepsLeft = a - 1
	Fn757(m, l1, c)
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
	j = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(b, uint32(g+e))) = uint8(k)
	e = e + 1
	goto b
}
func Fn12028(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j, k, d int32
	_ = i
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g-8)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+744))
	if k != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, _consts[139]))
	m.StepsLeft = a - 1
	i = Fn526(m, h, 8753136, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	d = 3
	goto d
}
func Fn12099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, e, f, g, h, i, j, k, d, l, b int32
	c = 0
	if base.B2i32(l3 == -2)|base.B2i32(l2 != 6) != 0 {
		b = c
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8257(m, l1)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 6 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	i = Fn8723(m, l0, l3)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 < i {
		b = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn12044(m)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn24281(m, d, 2, 8637072, d)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = -1
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	g = Fn8257(m, l1)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 912 {
		b = c
		goto b
	}
	goto c
	goto c
}
func Fn12119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, d, f, g, h, e int32
	b = l0
	c = l1
	d = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	g = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	if f != g {
		goto c
	}
	e = 1
	b = b + e
	c = c + e
	d = d - e
	goto a
d:
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
c:
	if uint32(g) < uint32(f) {
		goto e
	}
	h = -1
f:
	goto d
e:
	h = 1
	goto f
}
func Fn12164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, e, b, g, h int32
	f = 1
	if uint32(l0) <= uint32(f) {
		d = f
	} else {
		d = l0
	}
	if 65535 <= uint32(d) {
		e = 65535
	} else {
		e = d
	}
	m.StepsLeft = a - 1
	b = Fn12113(m, e<<3+56, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if b != 0 {
		h = 0
		*(*uint8)(unsafe.Add(c, uint32(b)+49)) = uint8(h)
		*(*uint16)(unsafe.Add(c, uint32(b)+50)) = uint16(e)
		*(*int64)(unsafe.Add(c, uint32(b)+24)) = 0
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn12166(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		goto e
	}
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if g&1 != 0 {
		goto g
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, h, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12184(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = 1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b - 1
	e = Fn4565(m, a+16, a)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(c, uint32(l0))) = e
	m.G0 = a + 32
	m.StepsLeft = b
	return
}
func Fn12191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, _consts[52]))
	if f != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn12176(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = h + 1
	m.StepsLeft = a - 1
	i = Fn12192(m, c, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = k - 1
	d = i
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn12250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c + l2
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(e) <= uint32(d) {
		m.StepsLeft = a - 1
		Fn12241(m, l0, l1, l2)
		b = m.M
		a = m.StepsLeft
		f = m.ExcPending
		if f != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	if l2 == 0 {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
		if l2 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			base.MemoryCopy(m, g+c, l1, l2)
		}
	}
	m.StepsLeft = a
	return
}
func Fn12354(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	f = 514
	if e&f != f {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	if g != 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return d
b:
	if e&1 != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn12244(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn12378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, g, d, h, i, j, k, b, e int32
	var f int64
	c = 0
	if l1 == c {
		e = c
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn24556(m, l1)
	a = m.StepsLeft
	d = g + 1
	f = base.I64_extend_i32_u(d)
	if l0 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn12237(m, f)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	b = j
d:
	if b == 0 {
		e = c
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	e = b
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	h = Fn12251(m, l0, f)
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
c:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, b, l1, d)
	goto f
}
func Fn12482(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, i, g, h int32
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+10)))
	if d&512 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		e = Fn24556(m, c)
		b = m.M
		a = m.StepsLeft
		if d&4 != 0 {
			f = c + e + 1
			m.StepsLeft = a - 1
			i = Fn24556(m, f)
			b = m.M
			a = m.StepsLeft
			g = i + f
		} else {
			g = c + e
		}
		h = g + 1
	} else {
		h = 0
	}
	m.StepsLeft = a
	return h
}
func Fn12528(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if g < l1+base.I64_extend_i32_s(l2) {
		c = 0
	} else {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
		if d&2 != 0 {
			c = 0
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)+32))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 1
			f = *(*int32)(unsafe.Add(a, uint32(b)+24))
			c = f + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return 0
}
func Fn12533(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, j, g, k, l, h, i int32
	d = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(c)+456))
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+464))
	if 0 <= f {
		goto b
	}
	i = d
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+460))
	m.StepsLeft = a - 1
	g = m.T0[e].(func(*base.Module, int32, int32) int32)(m, j, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if g != 0 {
		goto e
	}
	h = -1
f:
	*(*int32)(unsafe.Add(b, uint32(c)+464)) = h
	i = g
	goto c
d:
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+464))
	h = l + 1
	goto f
}
func Fn12534(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k int32
	_ = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if e == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if i == 5 {
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(j)
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(k)
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, 1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
	m.StepsLeft = b
	return
}
func Fn12542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, h, f, i, g int32
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+32))
	if 1 < uint32(d&255-5) {
		goto c
	}
	e = 0
d:
	if e != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+20))
	if uint32(h) <= uint32(l1) {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn12314(m, b, l1, l2, 1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = f
a:
	g = *(*int32)(unsafe.Add(c, uint32(b)+48))
	if g != 0 {
		b = g
		goto b
	}
	m.StepsLeft = a
	return
c:
	e = d
	goto d
e:
	m.StepsLeft = a
	return
}
func Fn12555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, g, h, d, i, c, j, k int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(a, uint32(f)+40))
	h = base.I32_rem_u_s(e-b, g-4)
	d = b + h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if i < d {
		c = b
	} else {
		c = d
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(c)
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = j + c - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(k)
	return
}
func Fn12559(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if e&32 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12283(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	g = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = g - 1
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
}
func Fn12665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if f&2 != 0 {
		goto b
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(base.B2i32(l1 == 2))
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(base.B2i32(l1 != c))
	d = c
c:
	return d
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if g != base.B2i32(l1 != 0) {
		d = 8
		goto c
	}
	goto a
	goto a
}
func Fn12762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f int64
	var g, h int32
	e = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	c = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	d = base.I64_extend_i32_u(l2)
	if uint64(e) <= uint64(c+d) {
		m.StepsLeft = a - 1
		Fn12732(m, l0, l1, l2)
		b = m.M
		a = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	if l2 != 0 {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		base.MemoryCopy(m, h+base.I32_wrap_i64(c), l1, l2)
	} else {
	}
	f = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = f + d
	m.StepsLeft = a
	return
}
func Fn12798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	m.StepsLeft = a - 1
	b = Fn12251(m, l0, 72)
	c = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(c, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = 17179869185
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1
c:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
b:
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12232(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return b
}
func Fn12863(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, b int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if d&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if f != 0 {
		goto a
	}
	c = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if g <= 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if h != 0 {
		b = c
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn12876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if e&1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		c = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		}
	}
	return 0
}
func Fn12888(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, g, h, i, e int32
	_ = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l1 == d {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + 1
	m.StepsLeft = b - 1
	g = Fn12707(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i - e
	m.StepsLeft = b
	return e
}
func Fn13237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, i, c int32
	var j, e, k int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if 0 <= f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = i
c:
	if c == 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e = j + 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = e
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	g = Fn12387(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
	m.StepsLeft = b
	return
}
func Fn13247(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, e, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
d:
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12375(m, l0, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn12349(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn12387(m, l0, 8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto d
	}
b:
	m.StepsLeft = a
	return
}
func Fn13249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, j, e, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
c:
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = j - 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn12349(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn12387(m, l0, 8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn13252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, j, k, e, l, n int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
d:
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	e = Fn12361(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12366(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn12387(m, l0, 16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto d
	}
b:
	m.StepsLeft = a
	return
}
func Fn13299(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, g, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn24568(m, l0+8)
	c = m.M
	a = m.StepsLeft
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn12226(m, 7, 8395790, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 0
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	*(*int64)(unsafe.Add(c, uint32(d))) = base.I64_extend_i32_s(l0)
	e = d + 8
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn13304(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = 0
	base.MemoryFill(m, int32(57636936), b, int32(100))
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
	*(*int32)(unsafe.Add(a, _consts[141])) = 10
	c = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[143])) = base.B2i32(c == b)
	e = *(*int32)(unsafe.Add(a, _consts[144]))
	if c != 0 {
		d = b
	} else {
		d = e
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = d
	return 0
}
func Fn13322(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	Fn747(m, l1, 8652193, 13, 11112196)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn742(m, l1, 8554641, 13, 3055000)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn13323(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	var j int64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c-72))))
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c-68)))
	j = *(*int64)(unsafe.Add(b, uint32(i)+40))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(j)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8772038, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn13329(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c-72))))
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c-68)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+104))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8772038, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn13404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(b != 31153)&base.B2i32(b != 7247) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l1 != 0 {
		goto b
	}
c:
	if c == -4 {
		goto d
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto c
d:
	return
}
func Fn13459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h, i, j int32
	e = *(*int32)(unsafe.Add(b, _consts[146]))
	if e == 0 {
		goto c
	}
d:
	f = 1
	*(*uint8)(unsafe.Add(b, _consts[147])) = uint8(f)
	m.StepsLeft = a - 1
	c = Fn1342(m, l0, l1, 8255, l2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return c
c:
	if l2 != 0 {
		goto f
	}
	d = 16384
g:
	*(*int32)(unsafe.Add(b, _consts[146])) = d
	goto d
f:
	d = l2
	goto g
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	h = Fn13431(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1348(m, c, h, 8256)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13482(m *base.Module, l0 int32) {
	b := m.StepsLeft
	c := m.M
	var d, e, f, a, g int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
		f = *(*int32)(unsafe.Add(c, uint32(l0)))
		a = d - 1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			g = int32(*(*uint8)(unsafe.Add(c, uint32(a+(e+f)))))
			if g|base.B2i32(a == -1) != 0 {
				break
			}
			*(*int32)(unsafe.Add(c, uint32(l0)+4)) = a
			a = a - 1
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn13496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	p := m.M
	var b, c, d, e, f, g, h, i, j, q, k, l, n, o int32
	if l1 != 4 {
		c = l0
		e = l1
		g = 1
		i = 0
		b = c
		d = e
		f = g
		h = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 0 {
				o = h
				break
			}
			j = 1
			q = int32(*(*int8)(unsafe.Add(p, uint32(b))))
			c = b - j
			e = d - j
			g = f * 10
			i = f*q + h
			b = c
			d = e
			f = g
			h = i
			continue
			break
		}
	} else {
		k = *(*int32)(unsafe.Add(p, uint32(l0-3)))
		l = 983055
		n = int32(uint32(k)>>8)&l + k&l*10
		o = n&255*100 + int32(uint32(n)>>16)
	}
	m.StepsLeft = a
	return o
}
func Fn13499(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	c := m.M
	var b, d, e, f, g, h, i int32
	b = l0
	d = l1 - 1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			e = b + 4
			f = *(*int32)(unsafe.Add(c, uint32(b)))
			g = 10000
			h = base.I32_div_u_s(f, g)
			i = *(*int32)(unsafe.Add(c, uint32(e)))
			*(*int32)(unsafe.Add(c, uint32(e))) = h + i
			*(*int32)(unsafe.Add(c, uint32(b))) = f - h*g
			b = e
			d = d - 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn13518(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, c, d, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	h = e + 16
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	r = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = L
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn13565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f-8)))
	m.StepsLeft = a - 1
	h = Fn13515(m, g, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[148]))
	m.StepsLeft = a - 1
	c = Fn13518(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c-12))) = 0
	*(*int32)(unsafe.Add(b, uint32(c-8))) = h
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn13601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, d, k, l, n int32
	e = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn13594(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	d = 8491487
c:
	k = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	l = Fn5504(m, l1, c, d, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a - 1
	f = Fn13599(m, l0, 8491487, 5, 8973769, 29)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(l2)+12))
		c = f
		d = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn13602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, e, j, f, g, h, k, o, l, c, n, p, d int32
	i = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l1 == e {
		goto c
	}
	if e&1 != 0 {
		goto d
	}
	j = e
e:
	if j != 0 {
		d = i
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f == l1 {
		goto f
	}
	if f == 0 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	g = f
	h = l1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if k != o {
		goto j
	}
	l = 1
	if k != 0 {
		g = g + l
		h = h + l
		goto i
	}
	c = 1
a:
	if c == 0 {
		d = i
		goto b
	}
	n = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if p != 0 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l1
	d = n
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 1
d:
	j = 0
	goto e
f:
	c = 1
	goto a
g:
	c = 0
	goto a
h:
	c = 0
	goto a
j:
	c = 0
	goto a
}
func Fn13650(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l, n, o int32
	_ = j
	m.StepsLeft = a - 1
	Fn4415(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = l0 - 16
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	g = Fn6236(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	j = Fn6210(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4618(m, l0-72)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0-28)))
	m.StepsLeft = a - 1
	Fn4986(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn6238(m, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13680(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, f, g, k, b, e, h, i, j int32
	d = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f == d {
		b = d
	} else {
		g = *(*int32)(unsafe.Add(c, uint32(f)))
		if g == 0 {
			b = d
		} else {
			k = *(*int32)(unsafe.Add(c, uint32(g)))
			b = k
		}
	}
	if b == 0 {
		j = 0
	} else {
		e = 0
		h = b + 44
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = *(*int32)(unsafe.Add(c, uint32(h)))
			if i == 0 {
				j = e
				break
			}
			e = e + 1
			h = i + 24
			continue
			break
		}
	}
	m.StepsLeft = a
	return j
}
func Fn13681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, n, d, i, e, j, f, k, l, o int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == c {
		d = c
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(g)))
		if h == 0 {
			d = c
		} else {
			n = *(*int32)(unsafe.Add(b, uint32(h)))
			d = n
		}
	}
	i = 0
	if base.B2i32(d == i)|base.B2i32(l1 < i) != 0 {
		l = c
	} else {
		e = l1
		j = d + 44
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(j)))
			k = 0
			if base.B2i32(f == k)|base.B2i32(e <= k) != 0 {
				l = f
				break
			}
			e = e - 1
			j = f + 24
			continue
			break
		}
	}
	m.StepsLeft = a - 1
	Fn13682(m, l0, l, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn13689(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, e, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		e = d
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)+12))
		e = f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	k = Fn14706(m, c, e, g, h, i, l1, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n + 1
	m.StepsLeft = b
	return
}
func Fn13706(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var d, g, e, f, c, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = g + 12
b:
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h != 1 {
		f = c + 24
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	e = d + 24
	goto b
}
func Fn13712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, q, r, c, h, f, s, t, u, v, l, w, x, i, y, z int32
	var A, e, B, C, j, D, E, F, G, H, n, I, d, o, p, J int32
	var K, L, N, O, P, Q, R, S, T, g int32
	var U int64
	k = 0
	q = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a - 1
	r = Fn13603(m, l1, q)
	b = m.M
	a = m.StepsLeft
	if r == k {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	h = Fn24556(m, c)
	b = m.M
	a = m.StepsLeft
	switch h - 2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	}
b:
	d = 0
a:
	o = d
m:
	if o != 0 {
		g = k
		goto c
	}
	p = -1
	J = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, J, 8974062, 2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		g = p
		goto c
	}
	m.StepsLeft = a - 1
	O = Fn13711(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if O != 0 {
		g = p
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, Q, 8925157, 1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	g = S
c:
	m.StepsLeft = a
	return g
e:
	o = 1
	goto m
n:
	n = 1
	m.StepsLeft = a - 1
	I = Fn24543(m, c, 8606776, h+n)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		d = n
		goto a
	}
	goto b
k:
	U = *(*int64)(unsafe.Add(b, uint32(c)))
	if U == 28268948331128674 {
		goto e
	}
	goto b
l:
	m.StepsLeft = a - 1
	H = Fn24543(m, c, 8437186, 9)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto e
	}
	goto b
j:
	m.StepsLeft = a - 1
	G = Fn24543(m, c, 8734986, 7)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		goto n
	}
	goto e
i:
	e = 1
	m.StepsLeft = a - 1
	B = Fn24543(m, c, 8787945, 6)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn24543(m, c, 8423596, 6)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		d = e
		goto a
	}
	j = h + 1
	m.StepsLeft = a - 1
	D = Fn24543(m, c, 8631245, j)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn24543(m, c, 8700523, j)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn24543(m, c, 8616076, j)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto b
	}
	d = e
	goto a
g:
	i = 1
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	if y == 7106403 {
		d = i
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	if z == 6778217 {
		d = i
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	if A != 7496311 {
		goto b
	}
	d = i
	goto a
f:
	l = 1
	m.StepsLeft = a - 1
	w = Fn24543(m, c, 8556041, 3)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		d = l
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn24543(m, c, 8540571, 3)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto b
	}
	d = l
	goto a
h:
	f = 1
	m.StepsLeft = a - 1
	s = Fn24543(m, c, 8819044, 5)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn24543(m, c, 8683310, 5)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn24543(m, c, 8629114, 5)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn24543(m, c, 8811263, 5)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		goto b
	}
	d = f
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn13724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, b, c, d, e, h, i int32
	m.StepsLeft = a - 1
	f = Fn5312(m, l0, 1, 9076890)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto b
	}
	b = 0
	if b < l1 {
		goto c
	}
	c = b
d:
	d = c + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d - 1
	if e == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	h = Fn5312(m, l0, 2, 9035027)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if 0 <= h {
		d = e
		goto e
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
c:
	c = l1
	goto d
f:
	m.StepsLeft = a
	return 0
}
func Fn13725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, d, h, e, f, g int32
	b = l0
	c = l1
	d = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			h = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
			e = (d + h) * 1025
			f = 1
			b = b + f
			c = c - f
			d = int32(uint32(e)>>6) ^ e
			continue
		}
		break
		break
	}
	g = d * 9
	m.StepsLeft = a
	return (int32(uint32(g)>>11) ^ g) * 32769
}
func Fn13726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e int32
	if uint32(l3) < 17 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn2412(m, f, l3+1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a
	return 2
a:
	if l3 != 0 {
		goto d
	}
e:
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l3))) = uint8(e)
	m.StepsLeft = a
	return e
b:
	d = l1
	goto a
c:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, d, l2, l3)
	goto e
}
func Fn13727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, d, i, j, e, f, g int32
	b = l0
	c = l1
	d = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			i = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
			j = int32(*(*uint8)(unsafe.Add(h, uint32(i)+uint32(_consts[41]))))
			e = (d + j) * 1025
			f = 1
			b = b + f
			c = c - f
			d = int32(uint32(e)>>6) ^ e
			continue
		}
		break
		break
	}
	g = d * 9
	m.StepsLeft = a
	return (int32(uint32(g)>>11) ^ g) * 32769
}
func Fn13732(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, k, l, d, n, o int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn2398(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	i = Fn2411(m, h, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	m.StepsLeft = a - 1
	n = Fn2379(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	k = Fn2379(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto d
}
func Fn13741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, o, p, i, q, r, c, g, j, k, s, t, d, u int32
	var v, e, w, h int32
	f = 0
	if base.B2i32(l1 == f)|base.B2i32(l2 == f) != 0 {
		h = f
		goto a
	}
	l = 11149824
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l2-1))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[41]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[41]))))
	q = *(*int32)(unsafe.Add(b, _consts[150]))
	r = base.I32_rem_u_s(o*(i*i)+l2, q)
	c = r<<4 + 11149840
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j == g {
		d = g
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l2 == k {
		goto d
	}
	if uint32(l2) < uint32(k) {
		d = g
		goto b
	}
e:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = l + t<<4
	goto c
a:
	m.StepsLeft = a
	return h
f:
	if d != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, _consts[151]))
	m.StepsLeft = a - 1
	e = Fn13733(m, l0, v, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	if e == 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = e
	h = e
	goto a
b:
	goto f
d:
	m.StepsLeft = a - 1
	s = Fn2633(m, j, l1, l2)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto e
	}
	d = c
	goto b
g:
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a
	return u
h:
	m.StepsLeft = a
	return 0
}
func Fn13763(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	var j, k int64
	e = m.G0
	c = e - 16
	m.G0 = c
	j = *(*int64)(unsafe.Add(b, uint32(l0)+56))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	*(*int64)(unsafe.Add(b, uint32(c))) = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(f)+88))
	m.StepsLeft = a - 1
	Fn13776(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2624(m, c+8, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2624(m, c, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn13774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	c = Fn2413(m, e, 52)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn13775(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
	d = c
f:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	goto c
d:
	m.StepsLeft = a
	return 0
e:
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	k = *(*int32)(unsafe.Add(b, uint32(j)+76))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto f
}
func Fn13819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, h, c, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(e) < uint32(d+l2) {
		goto a
	}
	c = d
b:
	if l2 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = l2 + c
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a - 1
	f = Fn13824(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if f != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	c = h
	goto b
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, c, l1, l2)
	goto d
}
func Fn13865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = 0
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if d|32 == 120 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8611
	c = l1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a - 1
	e = Fn13819(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8610
	m.StepsLeft = a
	return l1 + 1
c:
	m.StepsLeft = a
	return 0
}
func Fn13870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if d == 45 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn13819(m, l0, 8980891, 1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn13806(m, g, l1, 18)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8594
	c = l1
d:
	m.StepsLeft = a
	return c
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8613
	m.StepsLeft = a
	return l1 + 1
a:
	m.StepsLeft = a
	return 0
c:
	c = l2
	goto d
}
func Fn13902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if d == 45 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn13819(m, l0, 8980890, 2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8631
	c = l1
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	e = Fn13819(m, l0, 8980886, 3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8637
	m.StepsLeft = a
	return l1 + 1
a:
	m.StepsLeft = a
	return 0
}
func Fn13914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, d int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	f = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[152])))
	if f != 255 {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
		h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		*(*int32)(unsafe.Add(b, uint32(l0)+100)) = g - h + 1
		c = 8649
	} else {
		c = 8644
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a - 1
	i = Fn13819(m, l0, 8976546, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	if i != 0 {
		d = l2
	} else {
		d = l1
	}
	m.StepsLeft = a
	return d
}
func Fn13922(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, c, j, k, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if e != 0 {
		goto b
	}
	c = d
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if j&2 != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn13806(m, f, g, 8)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		c = i
		goto c
	}
e:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn13806(m, k, l, 10)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn13930(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var c, h, i, e, d, f, g, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	e = c
	d = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i+g<<2)))
	if j != 57637900 {
		e = f
		d = g
		goto b
	}
	goto a
	goto a
}
func Fn13973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l int32
	_ = l
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = *(*int32)(unsafe.Add(b, uint32(e+f<<2-4)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g == 161 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	i = Fn13974(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.StepsLeft = a
	return i
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	l = Fn2393(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 1
a:
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h == 4 {
		goto d
	}
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn13980(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn2418(m, d)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h - i
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn14009(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b, i, j, k int32
	if l0 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn2378(m, 1, 152)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	d = *(*int32)(unsafe.Add(c, uint32(l0)+84))
	m.StepsLeft = a - 1
	e = Fn2413(m, d, 152)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		b = e
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	i = Fn13770(m, b, l0, 8681, 8682, 8683, 1, 2)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn13772(m, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return b
}
func Fn14011(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i int32
	_ = g
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l0 == f {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn13772(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto d
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if d == 0 {
		goto a
	}
	e = d - 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn14004(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn14022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, h, c, i, e, j, k, g int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn14023(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return -1
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if k&64 != 0 {
		goto f
	}
	g = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn13624(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto e
	}
c:
	m.StepsLeft = a
	return 0
f:
	g = 6
	goto g
}
func Fn14028(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, o, p, q, r, d, j, k, l, n, s int32
	var t int32
	_, _, _ = o, q, s
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn24556(m, c)
	b = m.M
	a = m.StepsLeft
	g = 0
	if g < f {
		goto d
	}
	h = g
e:
	i = h
f:
	m.StepsLeft = a - 1
	o = Fn6168(m, l1, c, i, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6168(m, l1, 8927040, 1, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	j = Fn24556(m, d)
	b = m.M
	a = m.StepsLeft
	k = 0
	if k < j {
		goto h
	}
	l = k
i:
	n = l
j:
	m.StepsLeft = a - 1
	s = Fn6168(m, l1, d, n, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	i = 0
	goto f
d:
	h = f
	goto e
a:
	m.StepsLeft = a
	return
g:
	n = 0
	goto j
h:
	l = j
	goto i
}
func Fn14033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, c, h, i, f int32
	d = l1
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn2399(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	if e != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i == 1 {
		goto f
	}
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = e
	goto e
f:
	f = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if f != 0 {
		d = f
		e = c
		goto b
	}
	goto a
	goto a
}
func Fn14061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, e, c, i, f, d, j, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 8 {
		goto b
	}
	f = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if d == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if j != 1 {
		f = d
		goto c
	}
	g = d
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	e = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if i != 1 {
		e = c
		goto e
	}
	g = c
	goto d
}
func Fn14121(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, e, l, n, o int32
	_, _, _ = g, j, n
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e != 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	g = Fn2415(m, f, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	j = Fn2415(m, i, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto f
g:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	n = Fn2415(m, l, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14139(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, f, i, g, c, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = h - d
	f = 52
	i = base.I32_div_s(e, f)
	g = (i + 1025) * f
	m.StepsLeft = a - 1
	c = Fn2377(m, d, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		m.StepsLeft = a
		return 2
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c + e
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c + g
	m.StepsLeft = a
	return 0
}
func Fn14180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var G, d, o, p, q, i, r, a, s, t, u, v, f, j, k, l int32
	var w, c, x, y, z, A, n, B, C, D, g, h, H, E, F int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	o = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 0 <= o {
		goto d
	}
	p = d + 12
	q = 1
	i = *(*int32)(unsafe.Add(b, uint32(p)))
	r = i + q
	a = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if uint32(a) <= 223 {
		goto e
	}
	if uint32(a) <= 239 {
		goto f
	}
	if 244 < uint32(a) {
		goto b
	}
	if a == 244 {
		goto g
	}
	u = 191
h:
	if a == 240 {
		goto i
	}
	v = 128
j:
	f = 3
	j = u
	k = v
	l = 7
c:
	w = l & a
	c = r
	x = f
	y = j
	z = k
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	A = 2097151
	if uint32(l2) <= uint32(c) {
		g = A
		h = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(uint32(n) < uint32(z))|base.B2i32(uint32(y) < uint32(n)) != 0 {
		g = A
		h = c
		goto a
	}
	B = n&63 | w<<6
	C = 1
	D = x - C
	if D != 0 {
		w = B
		c = c + C
		x = D
		y = 191
		z = 128
		goto k
	}
	g = B
	h = i + f + 1
a:
	*(*int32)(unsafe.Add(b, uint32(p))) = h
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	E = g
	F = H
l:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = E
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = 12
	m.G0 = d + 16
	m.StepsLeft = e
	return F
d:
	E = o
	F = l1 + 1
	goto l
b:
	g = 2097151
	h = r
	goto a
e:
	if uint32(a) < 194 {
		goto b
	}
	f = q
	j = 191
	k = 128
	l = 31
	goto c
f:
	if a == 237 {
		goto m
	}
	s = 191
n:
	if a == 224 {
		goto o
	}
	t = 128
p:
	f = 2
	j = s
	k = t
	l = 15
	goto c
m:
	s = 159
	goto n
o:
	t = 160
	goto p
g:
	u = 143
	goto h
i:
	v = 144
	goto j
}
func Fn14203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, h, c, i, e, j, g, k, l, n int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+8))
	g = j + 1
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = g
b:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = Fn14723(m, c, 0, l2, k+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	m.StepsLeft = a
	return l
c:
	m.StepsLeft = a - 1
	Fn13624(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn14233(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var e, d, c, f int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if l1 == e {
		*(*int32)(unsafe.Add(b, uint32(l0)+36)) = 0
	} else {
	}
	d = l0 + 44
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = *(*int32)(unsafe.Add(b, uint32(d)))
		if c != 0 {
			f = *(*int32)(unsafe.Add(b, uint32(c)+36))
			if l1 == f {
				*(*int32)(unsafe.Add(b, uint32(c)+36)) = 0
			} else {
			}
			d = c + 24
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn14296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, c, g, j, k, h, e, i, l, f int32
	b = l0
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == c {
		goto a
	}
	g = 8
	j = int32(*(*uint8)(unsafe.Add(d, uint32(b+g))))
	if j == g {
		goto e
	}
b:
	b = b + 16
	c = c + 1
	goto d
f:
	m.StepsLeft = a
	return base.B2i32(uint32(c) < uint32(l1))
a:
	goto f
e:
	k = *(*int32)(unsafe.Add(d, uint32(b)))
	h = k - 16
	e = 0
	if h == e {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(d, uint32(h)))
	if i == 0 {
		f = e
		goto c
	}
	l = *(*int32)(unsafe.Add(d, uint32(i)))
	f = l
c:
	if f == l2 {
		goto a
	}
	goto b
	goto b
}
func Fn14297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, f, g, r, h, d, s, i, j, t, k, u, c, l, n int32
	var o, v, w, p int32
	e = 7
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = q - 5
	if uint32(f) <= 13 {
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = base.B2i32(r == 0)
d:
	if h != 0 {
		c = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = s - 5
	if uint32(i) <= 13 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = base.B2i32(t == 0)
h:
	if k != 0 {
		c = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 0 {
		p = 0
		goto i
	}
	c = 8
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != 0 {
		goto j
	}
k:
	o = 11323640
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	m.StepsLeft = b - 1
	Fn13624(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto m
	}
	p = -1
i:
	m.StepsLeft = b
	return p
b:
	g = 1
	if int32(base.Ui32(int32(16035))>>(uint(f)%32))&g != 0 {
		h = g
		goto d
	}
	goto c
e:
	c = 8
	goto a
f:
	j = 1
	if int32(base.Ui32(int32(16035))>>(uint(i)%32))&j != 0 {
		k = j
		goto h
	}
	goto g
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n != 0 {
		o = n
		goto l
	}
	goto k
m:
	m.StepsLeft = b
	return 0
}
func Fn14311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, j, k, e, l, f, g int32
	if l1 == 0 {
		goto a
	}
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, h, c, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5521(m, c, l2, 8739221)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e != 0 {
		g = e
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if f != 0 {
		c = f
		goto c
	}
a:
	g = 0
d:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
}
func Fn14319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, c, h, f int32
	d = 0
	if l0 == d {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		if e == 0 {
			c = d
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(e)))
			c = g
		}
	}
	if c == 0 {
		m.StepsLeft = a - 1
		Fn13624(m, 11, 1)
		b = m.M
		a = m.StepsLeft
		h = m.ExcPending
		if h != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return -1
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f == 14 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = 10
	} else {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = f
	}
	m.StepsLeft = a
	return 0
}
func Fn14321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, i, j, g, k, l, d, n, o int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if j == 18 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = l
b:
	if d != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
h:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn13624(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
i:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn14662(m, d, l1, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	goto h
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if g != 0 {
		m.StepsLeft = a - 1
		k = Fn14655(m, g)
		b = m.M
		a = m.StepsLeft
		d = k
		goto b
	}
	d = 0
	goto b
g:
	if l2 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if n == 1 {
		goto d
	}
	goto c
	goto c
}
func Fn14347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, g, c, l, h, d, n, i, f, o int32
	_, _ = n, o
	m.StepsLeft = a - 1
	e = Fn14656(m, l0)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		c = 1
	} else {
		j = *(*int32)(unsafe.Add(b, uint32(e)+4))
		if j != 0 {
			c = 0
		} else {
			*(*int32)(unsafe.Add(b, uint32(e)+4)) = l1
			k = *(*int32)(unsafe.Add(b, uint32(l1)+20))
			g = 1
			*(*int32)(unsafe.Add(b, uint32(l1)+20)) = k + g
			c = g
		}
	}
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if l != 1 {
		} else {
			h = l0 + 44
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = *(*int32)(unsafe.Add(b, uint32(h)))
				if d == 0 {
					break
				}
				m.StepsLeft = a - 1
				n = Fn14345(m, d, l1)
				b = m.M
				a = m.StepsLeft
				i = d + 12
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					f = *(*int32)(unsafe.Add(b, uint32(i)))
					if f == 0 {
						break
					}
					m.StepsLeft = a - 1
					o = Fn14345(m, f, l1)
					b = m.M
					a = m.StepsLeft
					i = f + 24
					continue
					break
				}
				h = d + 24
				continue
				break
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn14407(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, f, k, d, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if h == 2 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn5405(m, i, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 2
		goto b
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = 2
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if k == f {
		goto e
	}
	d = 3
f:
	if uint32(d) < uint32(e) {
		goto g
	}
	g = d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	goto d
e:
	d = f
	goto f
g:
	g = e
	goto h
}
func Fn14478(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, g, f, d, h int32
	e = l0 + 44
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(c, uint32(e)))
	if b == 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn6238(m, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	f = b + 12
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(c, uint32(f)))
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6238(m, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		f = d + 24
		goto c
	}
b:
	m.StepsLeft = a
	return
d:
	e = b + 24
	goto a
}
func Fn14552(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, e, i, j, k, f int32
	g = *(*int32)(unsafe.Add(b, _consts[14]))
	if g != 0 {
		goto a
	}
	d = 9059061
b:
	e = 0
	i = *(*int32)(unsafe.Add(b, _consts[88]))
	j = *(*int32)(unsafe.Add(b, _consts[153]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, i, d, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	f = e
d:
	m.StepsLeft = a
	return f
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(h)+128))
	if c != 0 {
		f = c
		goto d
	}
	d = 9041582
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn14557(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	f = Fn730(m, e, 8851131, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h-16)))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn13679(m, i, j, 0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14682(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0-24)))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = f - 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	e = c + 16
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4685(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn14668(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4424(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn14685(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h int32
	var d int64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn5034(m, (e-int32(uint32(f^-1)>>30)&1)<<4+72)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn14699(m, l0, c+8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return c + 24
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn14689(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, l, h, E, n, o, p, q, F, r, G, H, s int32
	var i, I, c, d, t, J, j, u, v, K, w, L, x, y, f, g int32
	var z, k, A int32
	var N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (B-int32(uint32(C^-1)>>30)&1)<<4+120)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 72
	base.MemoryFill(m, e, int32(0), l)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 57640764
	h = e + l
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = e + 104
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	A = z - k
	if A != 0 {
		f = f + k
		g = g + k
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	c = i
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = L
	x = 16
	y = c + x
	if y != i+q {
		c = y
		d = d + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn14695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if c == e {
		goto c
	}
	d = c
d:
	m.StepsLeft = a - 1
	Fn6237(m, l2, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6235(m, l2, l3, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if j != k {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	d = g
	goto d
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn14664(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14696(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	if d&64 != 0 {
		goto a
	}
	c = l0 - 16
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn14702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, c, e, i, j, f, k, l int32
	_ = g
	m.StepsLeft = a - 1
	g = Fn739(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = d - 16
	e = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	if e != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn6235(m, c, l2, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
b:
	if l3 != 0 {
		goto d
	}
	f = e
e:
	m.StepsLeft = a - 1
	Fn6237(m, c, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	*(*int32)(unsafe.Add(b, uint32(d-12))) = i
	j = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	f = j
	goto e
}
func Fn14704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	e := m.M
	var a, f, g, h, c, i, d int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 == a) != 0 {
		d = a
		goto a
	}
	f = *(*int32)(unsafe.Add(e, uint32(l1)+32))
	g = *(*int32)(unsafe.Add(e, uint32(l0)+32))
	if f != g {
		d = a
		goto a
	}
	h = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	if h == 9 {
		goto b
	}
	c = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		d = a
		goto a
	}
	if c == l1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(e, uint32(c)+20))
	c = i
	goto c
a:
	m.StepsLeft = b
	return d
b:
	d = -1
	goto a
}
func Fn14708(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, d, h, i, j int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	b = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if f != 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+24))
	d = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn5486(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn14709(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = g
	goto c
f:
	m.StepsLeft = a
	return
a:
	goto f
d:
	m.StepsLeft = a - 1
	Fn5514(m, l0, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
}
func Fn14714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d, g, h, i int32
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if e != 1 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14712(m, l0, b, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+16))
	m.StepsLeft = a - 1
	Fn14714(m, l0, d, g, l3)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	if b != l2 {
		goto d
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	b = i
	goto c
}
func Fn14741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 4
	if b != -1 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(b&251658240 != 0)
		c = b&16777215 + b&1
	} else {
		c = -1
	}
	return c
}
func Fn14747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, d, e, f, g int32
	b = l0
	c = l1
	d = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	e = int32(*(*int8)(unsafe.Add(h, uint32(b))))
	f = int32(*(*uint16)(unsafe.Add(h, uint32(c))))
	if e == f {
		g = 1
		b = b + g
		c = c + 2
		d = d - g
		goto a
	}
c:
	m.StepsLeft = a
	return e&255 - f
b:
	m.StepsLeft = a
	return 0
	goto c
}
func Fn14828(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	a = l0 & 255
	if uint32(a) <= 127 {
		goto a
	}
	c = -1
b:
	return c
a:
	if uint32(a-48) <= 9 {
		goto c
	}
	if uint32(l0-97) <= 5 {
		goto d
	}
	if 6 <= uint32(l0-65) {
		goto e
	}
	b = l0 - 55
f:
	c = b
	goto b
c:
	return l0 - 48
d:
	return l0 - 87
e:
	b = -1
	goto f
}
func Fn14836(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 8 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn4986(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn4986(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	m.StepsLeft = a - 1
	Fn14812(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		c = c + 4
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn14847(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(c, _consts[154]))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	g = Fn730(m, e, 8862327, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	if g != -1 {
		*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 3
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn14858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, c, f, i, j, k, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if l1&128 != 0 {
		goto b
	}
	e = 3
c:
	c = 0
	m.StepsLeft = a - 1
	f = Fn1298(m, d+16, h, 1, e, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4702(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	k = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if k&64 != 0 {
		goto d
	}
	g = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	m.StepsLeft = a
	return 0
b:
	e = 0
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	g = 6
	goto e
}
func Fn14897(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	c = -252
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[155])))
	m.StepsLeft = a - 1
	Fn758(m, l1, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = c + 12
	goto d
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn14906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	_ = f
	if l3 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(uint32(l1) <= uint32(d)) {
		m.StepsLeft = a
		return 1
	}
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l1 != e {
		goto b
	}
c:
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn24515(m, l2, l3, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	f = Fn24517(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
e:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn14910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	if l1 <= 0 {
		if l1 != 0 {
			d = 6
		} else {
			d = 0
		}
		*(*int32)(unsafe.Add(b, uint32(l2))) = d
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 64
		m.StepsLeft = a
		return 0
	}
	if l1 != 0 {
		base.MemoryFill(m, c, int32(0), l1)
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	m.StepsLeft = a
	return c
}
func Fn14911(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	var d, e, f, g int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	d = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = g
	return
}
func Fn14928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, c, e, f, o, p, g, h, i, d, q, j, k, s, r int32
	l = 0
	if base.B2i32(l0 == l)|base.B2i32(l1 == l) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == 0 {
		goto a
	}
	c = l0 + 4
	e = n
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(f == 0)|base.B2i32(f != o) != 0 {
		j = f
		k = o
		goto b
	}
	p = 1
	g = e + p
	h = l1 + p
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if d == 0 {
		j = d
		k = i
		goto b
	}
	q = 1
	if d == i {
		g = g + q
		h = h + q
		goto d
	}
	j = d
	k = i
b:
	if j-k == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if r != 0 {
		c = c + 8
		e = r
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return s
}
func Fn14999(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, c, d, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	a = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if uint32(a+3) < uint32(g) {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		d = 16711935
		e = base.I32_rotr(c&d, int32(8)) | base.I32_rotr(c, int32(24))&d
		f = a + 4
	} else {
		e = 0
		f = a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = f
	return e
}
func Fn15011(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	var c, b, d, e int32
	var f int64
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	c = 1
	b = c << (uint(int32(uint32(48-base.I32_clz(l0))>>(uint(c)%32))) % 32)
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = base.I64_div_u_s(base.I64_extend_i32_u(l0)<<16-1, base.I64_extend_i32_u(b))
		d = 1
		e = int32(uint32(b+base.I32_wrap_i64(f)+d) >> (uint(d) % 32))
		if b != e {
			b = e
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return b
}
func Fn15015(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	f := m.M
	var b, d, g, h, c, i, j, e, k int32
	if uint32(l2) < 2 {
		e = l0
		goto a
	}
	b = l0
	d = l1
	g = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if h == 0 {
		e = b
		goto a
	}
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(h)
	c = 1
	i = b + c
	j = g - c
	if uint32(c) < uint32(j) {
		b = i
		d = d + c
		g = j
		goto b
	}
	e = i
a:
	k = 0
	*(*uint8)(unsafe.Add(f, uint32(e))) = uint8(k)
	m.StepsLeft = a
	return
}
func Fn15067(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2333
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1181116008067
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1181116007400
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1717986918900
	b = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 128849018966
	return 0
}
func Fn15194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, u, d, e, o, f, p, q, g, h, i, c, r, j, k int32
	var s, t int32
	l = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+420))
	if l < n {
		goto c
	}
a:
	t = 0
d:
	m.StepsLeft = a
	return t
c:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+424))
	d = u
	e = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(f == 0)|base.B2i32(f != p) != 0 {
		j = f
		k = p
		goto b
	}
	q = 1
	g = l1 + q
	h = o + q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if c == 0 {
		j = c
		k = i
		goto b
	}
	r = 1
	if c == i {
		g = g + r
		h = h + r
		goto f
	}
	j = c
	k = i
b:
	if j-k == 0 {
		t = e
		goto d
	}
	s = e + 1
	if n != s {
		d = d + 4
		e = s
		goto e
	}
	goto a
	goto a
}
func Fn15227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+760))
	f = *(*int32)(unsafe.Add(b, uint32(d)+1188))
	if f == 0 {
		m.StepsLeft = a
		return 163
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+3080))
	e = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if e == 0 {
		m.StepsLeft = a
		return 7
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+100))
	i = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	j = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, l0, i, 9372, 0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return j
}
func Fn15232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, r, s, l, h, f, g, n, o, i, p, t, u, v int32
	var q, c, w, x, y, z, d int32
	if 0|base.B2i32(l1 == 0) != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[156]))
	if j == 0 {
		goto c
	}
	e = 22174676
	k = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn24549(m, k, l1)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(e+4)))
	if l != 0 {
		e = e + 8
		k = l
		goto d
	}
c:
	h = 0
f:
	if h != 0 {
		d = h
		goto a
	}
	f = 0
	if l0 == f {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		d = f
		goto a
	}
	if g == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if n == 0 {
		goto h
	}
	o = g + 20
	i = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	t = *(*int32)(unsafe.Add(b, uint32(p)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+8))
	m.StepsLeft = a - 1
	v = Fn24549(m, u, 8439788)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto j
	}
	q = i + 4
	if uint32(q) < uint32(o+n<<2) {
		i = q
		goto i
	}
	c = 0
b:
	if c == 0 {
		d = f
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+32))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	d = y
a:
	m.StepsLeft = a
	return d
e:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	h = s
	goto f
g:
	c = 0
	goto b
h:
	c = 0
	goto b
j:
	c = p
	goto b
k:
	m.StepsLeft = a
	return 0
}
func Fn15242(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, f, d, g, h, e, i, n, o, p, j, c, q, r, s int32
	var t int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(k)+760))
	f = *(*int32)(unsafe.Add(b, uint32(l)+3076))
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if g == 0 {
		goto d
	}
	h = d + 20
	e = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	m.StepsLeft = a - 1
	p = Fn24549(m, o, 8543244)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto f
	}
	j = e + 4
	if uint32(j) < uint32(h+g<<2) {
		e = j
		goto e
	}
	c = 0
a:
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	*(*int32)(unsafe.Add(b, uint32(t)+36)) = r
b:
	m.StepsLeft = a
	return 0
c:
	c = 0
	goto a
d:
	c = 0
	goto a
f:
	c = i
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn15288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, p, q, r, s, j, e, f, g, k, l, n, h, o, i, b int32
	d = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		b = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != l1 {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != l2 {
		b = d
		goto a
	}
	if l2 != 0 {
		goto c
	}
d:
	b = 0
a:
	m.StepsLeft = c
	return b
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = l2 << 2
	e = 0
	if j == e {
		i = e
		goto b
	}
	f = l3
	g = s
	k = j
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == n {
		goto f
	}
	i = l - n
b:
	if i != 0 {
		b = d
		goto a
	}
	goto d
f:
	h = 1
	o = k - h
	if o != 0 {
		f = f + h
		g = g + h
		k = o
		goto e
	}
	i = e
	goto b
}
func Fn15299(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var j, i, k, u, v, b, d, w, l, x, y, z, n, A, o, g int32
	var e, p, q, r, s, t, B, C, c, h int32
	j = 3
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		h = j
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(i)+364))
		if k == 0 {
			h = j
		} else {
			u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+553)))
			if u != 0 {
				h = 160
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				b = *(*int32)(unsafe.Add(a, uint32(v)))
				d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				if d != 255 {
					if d != 30 {
						g = b + 1
						e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						switch d - 28 {
						case 0:
							if base.B2i32(uint32(e) < uint32(g))|base.B2i32(uint32(b+3) <= uint32(e)) == 0 {
								c = 0
							} else {
								p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
								q = 8
								c = base.I32_extend16_s(p<<(uint(q)%32) | int32(uint32(p)>>(uint(q)%32)))
							}
						case 1:
							if base.B2i32(uint32(e) < uint32(g))|base.B2i32(uint32(b+5) <= uint32(e)) == 0 {
								c = 0
							} else {
								r = *(*int32)(unsafe.Add(a, uint32(b)+1))
								s = 16711935
								c = base.I32_rotr(r&s, int32(8)) | base.I32_rotr(r, int32(24))&s
							}
						default:
							if uint32(d) <= 246 {
								c = d - 139
							} else {
								t = base.B2i32(uint32(e) < uint32(g)) | base.B2i32(uint32(b+2) <= uint32(e))
								if uint32(d) <= 250 {
									if t == 0 {
										c = 0
									} else {
										B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
										c = B | d<<8 - 63124
									}
								} else {
									if t == 0 {
										c = 0
									} else {
										C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
										c = 64148 - (C | d<<8)
									}
								}
							}
						}
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						l = 0
						m.StepsLeft = f - 1
						x = Fn15292(m, b, w, l, l)
						a = m.M
						f = m.StepsLeft
						c = x >> 16
					}
				} else {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
					z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
					n = 8
					A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
					o = 16
					c = ((y|(z<<(uint(n)%32)|A<<(uint(o)%32)))<<(uint(n)%32) + 32768) >> (uint(o) % 32)
				}
				*(*int32)(unsafe.Add(a, uint32(i)+360)) = c
				h = 0
			}
		}
	}
	m.StepsLeft = f
	return h
}
func Fn15333(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f int32
	var d, g, h, i, j int64
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	h = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	return 0
}
func Fn15334(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j int32
	var d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	m.StepsLeft = b - 1
	Fn14912(m, c, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	Fn14912(m, c, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(j)
		d = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+184)) = d
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn15340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	d = 6
	if base.B2i32(l1 == b)|base.B2i32(l0 == b) != 0 {
		c = d
	} else {
		e = l1 - 1
		f = *(*int32)(unsafe.Add(a, uint32(l0)+408))
		if uint32(f) <= uint32(e) {
			c = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+416))
			h = *(*int32)(unsafe.Add(a, uint32(g+e<<4)+4))
			*(*int32)(unsafe.Add(a, uint32(l2))) = h
			c = 0
		}
	}
	return c
}
func Fn15367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, L, n, d, t, u, N, e, O, P, v, w, f, Q int32
	var x, y, o, p, z, q, g, A, R, B, r, S, T int32
	var h, C, D, E, U, F, G, V, s, W, H, i, j, k, X, I int64
	var Y, J, Z, K int64
	_ = Q
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = L + 0
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	t = 32
	u = 6
	N = int32(uint32(d+t) >> (uint(u) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(N)
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(uint32(e+t) >> (uint(u) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P&1 != 0 {
		h = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
		if h == 0 {
			v = 2147483647
			if d < 0 {
				w = -2147483647
			} else {
				w = v
			}
			o = w
			p = v
			z = int32(uint32(e) >> 31)
		} else {
			f = 0
			C = int64(uint64(h) >> 1)
			D = base.I64_extend_i32_s(d)
			Q = base.B2i32(d < f)
			if d < f {
				E = 0 - D
			} else {
				E = D
			}
			U = base.I64_div_u_s(C|E<<16, h)
			x = base.I32_wrap_i64(U)
			if d < f {
				y = f - x
			} else {
				y = x
			}
			F = base.I64_extend_i32_s(e)
			if e < 0 {
				G = 0 - F
			} else {
				G = F
			}
			V = base.I64_div_u_s(C|G<<16, h)
			o = y
			p = base.I32_wrap_i64(V)
			z = int32(uint32(e) >> 31)
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
		if z != 0 {
			q = 0 - p
		} else {
			q = p
		}
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
		s = base.I64_extend_i32_s(q)
		W = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
		H = s * W
		i = 63
		j = 32768
		k = 16
		g = -64
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(H+H>>(uint(i)%64)+j)>>(uint(k)%64))) & g
		X = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
		I = X * s
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64))) + 63) & g
		Y = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
		J = Y * s
		A = 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64))) + A) & g
		Z = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
		K = Z * base.I64_extend_i32_s(o)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(K+K>>(uint(i)%64)+j)>>(uint(k)%64))) + A) & g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
		R = int32(*(*int16)(unsafe.Add(a, uint32(n))))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = R << 6
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l)+80)))
	r = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B << (uint(r) % 32)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l)+102)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S << (uint(r) % 32)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l)+96)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (B - T) << (uint(r) % 32)
	return 0
}
func Fn15371(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, k, c, d, a, e, l, g, h, i, j int32
	_ = l
	f = 1
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = k + f
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(d) < uint32(c) {
		a = c - d
		e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		l = base.B2i32(uint32(a) < uint32(e))
		if uint32(a) < uint32(e) {
			g = a + 1
		} else {
			g = 0
		}
		if uint32(a) < uint32(e) {
			h = c
		} else {
			h = 0
		}
		i = g
		j = h
	} else {
		i = f
		j = d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	return i
}
func Fn15409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, L, n, d, t, u, N, e, O, P, v, w, f, Q int32
	var x, y, o, p, z, q, g, A, R, S, r, T, B, U int32
	var h, C, D, E, V, F, G, W, s, X, H, i, j, k, Y, I int64
	var Z, J, aa, K int64
	_ = Q
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = L + l1<<4
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	t = 32
	u = 6
	N = int32(uint32(d+t) >> (uint(u) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(N)
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(uint32(e+t) >> (uint(u) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P&1 != 0 {
		h = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
		if h == 0 {
			v = 2147483647
			if d < 0 {
				w = -2147483647
			} else {
				w = v
			}
			o = w
			p = v
			z = int32(uint32(e) >> 31)
		} else {
			f = 0
			C = int64(uint64(h) >> 1)
			D = base.I64_extend_i32_s(d)
			Q = base.B2i32(d < f)
			if d < f {
				E = 0 - D
			} else {
				E = D
			}
			V = base.I64_div_u_s(C|E<<16, h)
			x = base.I32_wrap_i64(V)
			if d < f {
				y = f - x
			} else {
				y = x
			}
			F = base.I64_extend_i32_s(e)
			if e < 0 {
				G = 0 - F
			} else {
				G = F
			}
			W = base.I64_div_u_s(C|G<<16, h)
			o = y
			p = base.I32_wrap_i64(W)
			z = int32(uint32(e) >> 31)
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
		if z != 0 {
			q = 0 - p
		} else {
			q = p
		}
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
		s = base.I64_extend_i32_s(q)
		X = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
		H = s * X
		i = 63
		j = 32768
		k = 16
		g = -64
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(H+H>>(uint(i)%64)+j)>>(uint(k)%64))) & g
		Y = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
		I = Y * s
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(I+I>>(uint(i)%64)+j)>>(uint(k)%64))) + 63) & g
		Z = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
		J = Z * s
		A = 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(J+J>>(uint(i)%64)+j)>>(uint(k)%64))) + A) & g
		aa = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
		K = aa * base.I64_extend_i32_s(o)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(K+K>>(uint(i)%64)+j)>>(uint(k)%64))) + A) & g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
		R = int32(*(*int16)(unsafe.Add(a, uint32(n))))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = R << 6
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+36))
	r = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S << (uint(r) % 32)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T << (uint(r) % 32)
	B = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B - U<<(uint(r)%32)
	return B
}
func Fn15557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, h, c, d, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = c + 1
	if 255 < uint32(d) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c+(g+7)))))
	if f == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return f
b:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return e
}
func Fn15572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, d, i, j, e, k, l, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	c = 8
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	d = l1 - (g<<(uint(c)%32) | h)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if uint32(d) < uint32(i|j<<(uint(c)%32)) {
		e = b + d<<1
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
		f = k<<8 | l
	} else {
		f = 0
	}
	return f
}
func Fn15618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, j, f, k, l, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if d != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = k
e:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != -1 {
		g = e
		goto e
	}
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return -1
}
func Fn15619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, f, l, n, g, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = *(*int32)(unsafe.Add(b, uint32(i)+28))
	if d != 0 {
		goto b
	}
	e = 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(h)+28))
	if f != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = a - 1
	o = Fn15620(m, l0, e, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32) int32)(m, c, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn15621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, f, l, n, g, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = *(*int32)(unsafe.Add(b, uint32(i)+32))
	if d != 0 {
		goto b
	}
	e = 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(h)+32))
	if f != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = a - 1
	o = Fn15620(m, l0, e, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn15622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, f, l, n, g, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if d != 0 {
		goto b
	}
	e = 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if f != 0 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = a - 1
	o = Fn15620(m, l0, e, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn15659(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+928))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+588))
	g = *(*int32)(unsafe.Add(b, uint32(d)+64))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, c+68)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+60))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, c+40)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14994(m, f, c+80)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14912(m, e, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn15702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var T, U, l, r, n, s, d, t, u, o, p, e, f, h, v, w int32
	var c, x, V, y, z, W, A, X, B, Y, C, Z, D, aa, E, ab int32
	var F, ac, G, H, I, g, J, ad, K, ae, L, q int32
	var af, ag, ah, ai, N, O, i, j, k, P, Q, R, S int64
	T = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T != U {
		q = 6
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	o = 0
	if l3 == o {
		q = o
		goto c
	}
	p = l1 + 108
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if h == 0 {
		goto a
	}
	v = h & 3
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 4 <= uint32(h) {
		goto f
	}
	I = w
g:
	g = I
	J = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + e
	K = g + 4
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + f
	L = J + 1
	if L&65535 != v {
		g = g + 8
		J = L
		goto h
	}
a:
	q = o
c:
	m.StepsLeft = b
	return q
d:
	l = l1 + 108
	r = 0
	if base.B2i32(l == r)|base.B2i32(l2 == r) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if s == 0 {
		goto b
	}
	af = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	ag = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	ah = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	ai = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	d = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = d + 4
	N = int64(*(*int32)(unsafe.Add(a, uint32(t))))
	O = af * N
	i = 63
	j = 32768
	k = 16
	P = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	Q = ag * P
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(int64(uint64(O+O>>(uint(i)%64)+j)>>(uint(k)%64))) + base.I32_wrap_i64(int64(uint64(Q+Q>>(uint(i)%64)+j)>>(uint(k)%64)))
	R = N * ah
	S = P * ai
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_wrap_i64(int64(uint64(R+R>>(uint(i)%64)+j)>>(uint(k)%64))) + base.I32_wrap_i64(int64(uint64(S+S>>(uint(i)%64)+j)>>(uint(k)%64)))
	u = d + 8
	if uint32(u) < uint32(n+s<<3) {
		d = u
		goto i
	}
b:
	goto e
f:
	c = w
	x = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + e
	y = 4
	z = c + y
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W + f
	A = c + 8
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = X + e
	B = c + 12
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + f
	C = c + 16
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + e
	D = c + 20
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + f
	E = c + 24
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + e
	F = c + 28
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + f
	G = c + 32
	H = x + y
	if H&65535 != h&65532 {
		c = G
		x = H
		goto j
	}
	if v == 0 {
		goto a
	}
	I = G
	goto g
}
func Fn15751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_ = g
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+65)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if e == 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l0+84)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 158
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0+84)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 1
		*(*uint8)(unsafe.Add(b, uint32(l0)+64)) = uint8(i)
		goto c
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn15755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, a, d, e, b int32
	c = 0
	if l0|l1|l2 < c {
		return 1
	}
	a = 0
	if base.B2i32(l2 == a)|(base.B2i32(l0 == a)|base.B2i32(l1 == a)) != 0 {
		b = c
	} else {
		d = base.I32_div_u_s(int32(2147483647), l1)
		if d < l0 {
			b = 1
		} else {
			e = base.I32_div_u_s(d, l2)
			b = base.B2i32(e < l0)
		}
	}
	return b
}
func Fn15821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b == 0 {
		goto a
	}
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(c) < uint32(l1) {
		goto c
	}
	if l1 != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + l1
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f - l1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, d, l0, l1)
	goto e
}
func Fn15831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var b, c, a int32
	if base.B2i32(l2 == 65534)|base.B2i32(65535 < uint32(l2))|base.B2i32(l2&63488 == 55296) != 0 {
		a = -1
	} else {
		if uint32(l3) < 2 {
			a = -2
		} else {
			b = 8
			c = l2<<(uint(b)%32) | int32(uint32(l2&65280)>>(uint(b)%32))
			*(*uint16)(unsafe.Add(d, uint32(l1))) = uint16(c)
			a = 2
		}
	}
	return a
}
func Fn15851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, d, e, f, c int32
	a = l2
	if base.B2i32(a&2095104 == 55296)|base.B2i32(1114111 < uint32(a)) != 0 {
		c = -1
	} else {
		if uint32(l3) < 4 {
			c = -2
		} else {
			*(*uint8)(unsafe.Add(b, uint32(l1)+3)) = uint8(a)
			d = 0
			*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(d)
			e = int32(uint32(a) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(e)
			f = int32(uint32(a) >> 16)
			*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(f)
			c = 4
		}
	}
	return c
}
func Fn15852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, g, d, b int32
	if uint32(l3) < 4 {
		b = -2
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
		c = e | f<<16
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
		d = c | g<<24
		if base.B2i32(1114111 < uint32(d))|base.B2i32(c&2095104 == 55296) != 0 {
			b = -1
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
			b = 4
		}
	}
	return b
}
func Fn15853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, d, e, f, c int32
	a = l2
	if base.B2i32(a&2095104 == 55296)|base.B2i32(1114111 < uint32(a)) != 0 {
		c = -1
	} else {
		if uint32(l3) < 4 {
			c = -2
		} else {
			d = 0
			*(*uint8)(unsafe.Add(b, uint32(l1)+3)) = uint8(d)
			*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
			e = int32(uint32(a) >> 16)
			*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(e)
			f = int32(uint32(a) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(f)
			c = 4
		}
	}
	return c
}
func Fn15928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, b, e, c int32
	a = int32(*(*int8)(unsafe.Add(d, uint32(l2))))
	b = a & 255
	if 0 <= a {
		c = b
	} else {
		if uint32(a) <= 4294967215 {
			c = b + 912
		} else {
			e = int32(*(*uint16)(unsafe.Add(d, uint32(b<<1)+uint32(_consts[157]))))
			c = e
		}
	}
	*(*int32)(unsafe.Add(d, uint32(l1))) = c
	return 1
}
func Fn15968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, b, e, c int32
	a = int32(*(*int8)(unsafe.Add(d, uint32(l2))))
	b = a & 255
	if 0 <= a {
		c = b
	} else {
		if 4294967232 <= uint32(a) {
			c = b + 848
		} else {
			e = int32(*(*uint16)(unsafe.Add(d, uint32(b<<1)+uint32(_consts[158]))))
			c = e
		}
	}
	*(*int32)(unsafe.Add(d, uint32(l1))) = c
	return 1
}
func Fn15976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var a, b, c, d, e, f int32
	a = int32(*(*uint8)(unsafe.Add(g, uint32(l2))))
	b = base.I32_extend8_s(a)
	if b < 0 {
		goto a
	}
	e = a
b:
	*(*int32)(unsafe.Add(g, uint32(l1))) = e
	f = 1
c:
	return f
a:
	c = 4
	d = 255
	if base.B2i32(uint32((b+c)&d) < 165)|base.B2i32(uint32((b+37)&d) < uint32(c)) != 0 {
		f = -1
		goto c
	}
	e = a + 3424
	goto b
}
func Fn16019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, j, P, e, c, g, k, s, t, l, u, v, w, h, n, x int32
	var y, z, A, f, B, C, o, D, E, i, F, G, H, d, I, p int32
	var J, K, L, N, O, b, q int32
	r = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	j = r & 255
	if 0 <= r {
		goto g
	}
	if base.B2i32(j == 128)|base.B2i32(j == 255) != 0 {
		q = -1
		goto f
	}
	if uint32(l3) < 2 {
		q = -2
		goto f
	}
	P = m.G0
	e = P - 16
	m.G0 = e
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 125 < uint32((c+127)&255) {
		goto h
	}
	if uint32((c+95)&255) <= 86 {
		goto i
	}
	if 160 < uint32(c) {
		goto e
	}
	h = -1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	x = base.I32_extend8_s(n)
	if base.B2i32(h <= x)&base.B2i32(62 < uint32((n+-64)&255)) != 0 {
		b = h
		goto a
	}
	if x < 0 {
		goto j
	}
	y = -64
k:
	z = c*190 + n + y - 24510
	if 6079 < uint32(z) {
		b = h
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[160]))))
	if A == 65533 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
b:
	b = 2
a:
	m.G0 = e + 16
	q = b
f:
	return q
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	return 1
h:
	b = -1
	goto a
e:
	if 168 <= uint32(c) {
		goto l
	}
	if c != 162 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if uint32((O+85)&255) < 246 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 8399
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(c)
	f = -1
	B = e + 14
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch C - 166 {
	case 0, 2:
		goto n
	default:
		d = f
	}
c:
	if d != -1 {
		b = d
		goto a
	}
	goto e
i:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if c != 161 {
		goto o
	}
	switch g - 164 {
	case 0:
		goto p
	default:
	case 6:
		goto q
	}
o:
	if 93 < uint32((g+95)&255) {
		goto e
	}
	k = c & 127
	s = 255
	if base.B2i32(8 < uint32((k-33)&s))&base.B2i32(71 < uint32((k-48)&s)) != 0 {
		goto d
	}
	t = g & 127
	if 93 < uint32((t-33)&255) {
		goto d
	}
	l = k*94 + t
	if 4544 < uint32(l) {
		goto r
	}
	if 3965 < uint32(l) {
		goto d
	}
	u = 22359600
	v = -6270
s:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v+(u+l<<1)))))
	if w == 65533 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8212
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 183
	goto b
r:
	u = 22361264
	v = -9090
	goto s
j:
	y = -65
	goto k
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	D = base.I32_extend8_s(o)
	if base.B2i32(-1 <= D)&base.B2i32(62 < uint32((o+-64)&255)) != 0 {
		d = f
		goto c
	}
	if D < 0 {
		goto t
	}
	E = -64
u:
	i = C*190 + o + E - 24510
	if uint32(i) <= 7409 {
		goto v
	}
	if 5 < uint32(i-7532) {
		d = f
		goto c
	}
	F = 22455932
	G = -15064
w:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G+(F+i<<1)))))
	if H == 65533 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	d = 2
	goto c
t:
	E = -65
	goto u
v:
	if 22 <= uint32(i-7189) {
		d = f
		goto c
	}
	F = 22455888
	G = -14378
	goto w
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 86 < uint32((I+88)&255) {
		goto x
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	J = base.I32_extend8_s(p)
	if base.B2i32(J < -95)|base.B2i32(uint32((p+-64)&255) <= 62) == 0 {
		goto y
	}
	if J < 0 {
		goto z
	}
	K = -64
A:
	L = I*96 + p + K - 12384
	if 12015 < uint32(L) {
		goto B
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[159]))))
	if N == 65533 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto b
x:
	b = -1
	goto a
y:
	b = -1
	goto a
z:
	K = -65
	goto A
B:
	b = -1
	goto a
m:
	b = -1
	goto a
}
func Fn16078(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, p, q, r, b, h, s, c, i, e, t, j, u, k, v, w int32
	var l, x, y, z, f, n, A, B, C, D, g int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if o != 1869968492 {
		g = 18
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	b = l0 + 20
	m.StepsLeft = d - 1
	h = Fn14977(m, p, q, r, b)
	a = m.M
	d = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if h != 0 {
		g = h
		goto b
	}
	c = l1 + 108
	i = 0
	if base.B2i32(c == i)|base.B2i32(b == i) != 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if e != t {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if base.B2i32(c == b)|base.B2i32(j != u) != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	f = j
f:
	if f == 0 {
		goto c
	}
	n = f << 1
	if n == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, A, B, n)
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C&-2 | D&1
a:
	g = 0
b:
	m.StepsLeft = d
	return g
d:
	m.StepsLeft = d
	return 0
e:
	k = e << 3
	if k != 0 {
		goto g
	}
h:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if l != 0 {
		goto i
	}
j:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	f = z
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, v, w, k)
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, x, y, l)
	goto j
}
func Fn16105(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32, int32))(m, l1, int32(uint32(l0)>>24))
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, l1, int32(uint32(l0)>>16)&255)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l1, int32(uint32(l0)>>8)&255)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l1, l0&255)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn16108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, e, h, i, f, j, k, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	e = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == -1 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e << 8
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == -1 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = k + f
	c = 1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn16118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, b, h int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+756))
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn24568(m, l1)
	c = m.M
	a = m.StepsLeft
	b = g
c:
	if b != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16123(m, l0, 8395776)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		b = e
		goto c
	}
e:
	m.StepsLeft = a
	return 0
d:
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return b
f:
	base.MemoryFill(m, b, int32(0), l1)
	goto g
}
func Fn16119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, i, e int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+756))
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn24568(m, l1)
	b = m.M
	a = m.StepsLeft
	c = h
d:
	if c != 0 {
		e = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn16123(m, l0, 8395776)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return e
b:
	e = 0
	goto a
c:
	m.StepsLeft = a - 1
	f = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		c = f
		goto d
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn16130(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, b, I, d, j, J, K, L, v, g, p, w, k, N, O, x int32
	var P, Q, h, q, y, l, R, S, z, T, U, i, A, n, V, W int32
	var B, X, C, Y, f, r, Z, aa, e, s, D, t, E, F, u, o int32
	var ab, G, ac, ad int32
	H = m.G0
	b = H - 224
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	j = int32(uint32(d) >> 24)
	if base.B2i32(4294967238 <= uint32(j-123))&base.B2i32(5 < uint32(j-91)) == 0 {
		goto e
	}
	v = j
	g = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	p = int32(uint32(d) >> 16)
	w = p & 255
	if base.B2i32(uint32(w-123) < 4294967238)|base.B2i32(uint32(w-91) < 6) == 0 {
		goto g
	}
	k = b + g
	N = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(N)
	O = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(O)
	x = 15
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p&x)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&x)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(Q)
	h = g + 4
h:
	q = int32(uint32(d) >> 8)
	y = q & 255
	if base.B2i32(uint32(y-123) < 4294967238)|base.B2i32(uint32(y-91) < 6) == 0 {
		goto i
	}
	l = h + b
	R = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(R)
	S = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(S)
	z = 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q&z)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&z)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(U)
	i = h + 4
j:
	A = d & 255
	if base.B2i32(uint32(A-123) < 4294967238)|base.B2i32(uint32(A-91) < 6) == 0 {
		goto k
	}
	n = i + b
	V = 91
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(W)
	B = 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d&B)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(X)
	C = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(C)%32))&B)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(Y)
	f = i + C
l:
	r = f + b
	if l1 == 0 {
		goto m
	}
	aa = 8250
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aa)
	e = -195
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = e + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s+195))))
	if D == 0 {
		goto o
	}
	t = e + r
	*(*uint8)(unsafe.Add(a, uint32(t+197))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+196))))
	if E == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(t+198))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+197))))
	if F == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(t+199))) = uint8(F)
	u = e + 3
	if u != 0 {
		e = u
		goto n
	}
	o = u + f + 197
a:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(ab)
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if G != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn16126(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
b:
	m.G0 = b + 224
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	Fn16126(m, l1)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
e:
	J = 93
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(L)
	v = 91
	g = 4
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(p)
	h = g + 1
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(q)
	i = h + 1
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(i+b))) = uint8(d)
	f = i + 1
	goto l
m:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(Z)
	goto r
o:
	o = e + f + 197
	goto a
q:
	o = e + f + 199
	goto a
p:
	o = e + f + 198
	goto a
s:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn16138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+196)) = l1
	if l3 != 0 {
		goto b
	}
	c = 10127
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+480)) = c
	if l2 != 0 {
		goto d
	}
	d = 10128
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+188)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+192)) = 0
	m.StepsLeft = a - 1
	Fn16125(m, l0, 8683842)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	c = l3
	goto c
d:
	d = l2
	goto e
f:
	m.StepsLeft = a
	return
}
func Fn16220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	p := m.M
	var i, b, j, c, d, e, f, k, l, n, g, o, h int32
	i = 8
	if uint32(i) < uint32(l2) {
		b = i
		goto a
	}
	if l2 != 0 {
		b = l2
		goto a
	}
	m.StepsLeft = a
	return -1
a:
	if 7 < uint32(l1) {
		goto c
	}
	j = 8
	if uint32(j) < uint32(l1+b) {
		goto d
	}
	c = b
e:
	d = 0
	if c == d {
		h = d
		goto b
	}
	e = l0 + l1
	f = l1 + 23086336
	k = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(p, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(p, uint32(f))))
	if l == n {
		goto g
	}
	h = l - n
b:
	m.StepsLeft = a
	return h
c:
	m.StepsLeft = a
	return -1
d:
	c = j - l1
	goto e
g:
	g = 1
	o = k - g
	if o != 0 {
		e = e + g
		f = f + g
		k = o
		goto f
	}
	h = d
	goto b
}
func Fn16224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g, h int32
	if l2 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+220))
		d = 768
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
		if f&32 != 0 {
			e = base.B2i32(c&d != d)
		} else {
			e = base.B2i32(c&2048 == 0)
		}
		if e == 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l0)+416))
			m.StepsLeft = a - 1
			h = Fn2141(m, g, l1, l2)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+416)) = h
		}
	}
	m.StepsLeft = a
	return
}
func Fn16240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d float64
	var c int32
	if uint32(l0-1) <= 253 {
		b = float64(255)
		m.StepsLeft = a - 1
		d = Fn24475(m, base.F64_div(base.F64_convert_i32_u(l0), b), base.F64_mul(base.F64_convert_i32_s(l1), float64(1e-05)))
		a = m.StepsLeft
		c = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(d, b), float64(0.5))))
	} else {
		c = l0
	}
	m.StepsLeft = a
	return c & 255
}
func Fn16262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, o, f, g, p, q, r, h, s, t, i, j, k, u, v int32
	var w, l, x, n, y, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn24556(m, l2)
	b = m.M
	a = m.StepsLeft
	o = e + 17
	if uint32(l1) <= uint32(o) {
		c = d
		goto a
	}
	f = l0
	g = 23086416
	p = 17
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q == r {
		goto d
	}
	t = q - r
e:
	if t != 0 {
		c = d
		goto a
	}
	i = 0
	if e == i {
		n = i
		goto b
	}
	j = l0 + 17
	k = l2
	u = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if v == w {
		goto g
	}
	n = v - w
b:
	if n != 0 {
		c = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0+o))))
	c = base.B2i32(y == 0)
a:
	m.StepsLeft = a
	return c
d:
	h = 1
	s = p - h
	if s != 0 {
		f = f + h
		g = g + h
		p = s
		goto c
	}
	t = 0
	goto e
g:
	l = 1
	x = u - l
	if x != 0 {
		j = j + l
		k = k + l
		u = x
		goto f
	}
	n = i
	goto b
}
func Fn16272(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[162]))) = c
	d = c
	e = c
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[163])))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g <= d {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(f+e)))
	m.StepsLeft = a - 1
	Fn4986(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	d = d + 1
	e = e + 4
	goto a
b:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[163]))) = 0
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
}
func Fn16273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, i float64
	d = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(d, base.F64_add(base.F64_mul(b, e), base.F64_mul(c, f)))
	g = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	h = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(g, base.F64_add(base.F64_mul(b, h), base.F64_mul(c, i)))
	return 1
}
func Fn16296(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_lt(a, float64(1)) != 0 {
		b = base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_add(a, a), float64(-3)))), float64(1))
	} else {
		b = float64(0)
	}
	return b
}
func Fn16306(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, q, i, j, r, s, t, u, c, f, v, k, l, w, x float64
	var y, z, d, A float64
	var B, g, n, C, D, h, o, E int32
	p = base.F64_div(l0, l1)
	e = base.F64_mul(p, float64(6.283185307179586))
	B = m.G0
	g = B - 16
	m.G0 = g
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(n) <= 1072243195 {
		if uint32(n) < 1044816030 {
			c = float64(1)
		} else {
			m.StepsLeft = a - 1
			q = Fn24455(m, e, float64(0))
			b = m.M
			a = m.StepsLeft
			c = q
		}
	} else {
		if 2146435072 <= uint32(n) {
			c = base.F64_sub(e, e)
		} else {
			m.StepsLeft = a - 1
			C = Fn24456(m, e, g)
			b = m.M
			a = m.StepsLeft
			i = *(*float64)(unsafe.Add(b, uint32(g)+8))
			j = *(*float64)(unsafe.Add(b, uint32(g)))
			switch C&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				s = Fn24457(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(s)
			case 1:
				m.StepsLeft = a - 1
				t = Fn24455(m, j, i)
				b = m.M
				a = m.StepsLeft
				c = base.F64_neg(t)
			case 2:
				m.StepsLeft = a - 1
				u = Fn24457(m, j, i, 1)
				b = m.M
				a = m.StepsLeft
				c = u
			default:
				m.StepsLeft = a - 1
				r = Fn24455(m, j, i)
				b = m.M
				a = m.StepsLeft
				c = r
			}
		}
	}
	m.G0 = g + 16
	f = base.F64_mul(p, float64(3.141592653589793))
	D = m.G0
	h = D - 16
	m.G0 = h
	o = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(o) <= 1072243195 {
		if uint32(o) < 1044816030 {
			d = float64(1)
		} else {
			m.StepsLeft = a - 1
			v = Fn24455(m, f, float64(0))
			b = m.M
			a = m.StepsLeft
			d = v
		}
	} else {
		if 2146435072 <= uint32(o) {
			d = base.F64_sub(f, f)
		} else {
			m.StepsLeft = a - 1
			E = Fn24456(m, f, h)
			b = m.M
			a = m.StepsLeft
			k = *(*float64)(unsafe.Add(b, uint32(h)+8))
			l = *(*float64)(unsafe.Add(b, uint32(h)))
			switch E&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				x = Fn24457(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(x)
			case 1:
				m.StepsLeft = a - 1
				y = Fn24455(m, l, k)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(y)
			case 2:
				m.StepsLeft = a - 1
				z = Fn24457(m, l, k, 1)
				b = m.M
				a = m.StepsLeft
				d = z
			default:
				m.StepsLeft = a - 1
				w = Fn24455(m, l, k)
				b = m.M
				a = m.StepsLeft
				d = w
			}
		}
	}
	m.G0 = h + 16
	m.StepsLeft = a - 1
	A = Fn16289(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.07999999821186066)), base.F64_add(base.F64_mul(d, float64(0.5)), float64(0.41999998688697815))), A)
}
func Fn16312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, j, k, l, n, o, p, f, q, g, r, h, s, i, b int32
	var c int32
	if l4 != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[164])))
	if l2 < l {
		b = l3
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[165])))
	if n < l2 {
		b = l3
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[166])))
	if l1 < o {
		b = l3
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[167])))
	if p < l1 {
		b = l3
		goto a
	}
	if l3 == -1 {
		goto e
	}
	f = l3
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[163])))
	g = 2
	r = *(*int32)(unsafe.Add(a, uint32(q+l2<<(uint(g)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(r+l1<<(uint(g)%32))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[168])))
	if h == s {
		goto g
	}
	i = h
h:
	b = i
a:
	c = b
b:
	return c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l1 < d {
		c = l3
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if l2 < e {
		c = l3
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j+d <= l1 {
		c = l3
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if k+e <= l2 {
		c = l3
		goto b
	}
	goto d
e:
	f = 2130706432
	goto f
g:
	i = f
	goto h
}
func Fn16313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, j, k, l, n, o, p, q, r, g, s, h, d, t, u int32
	var v, w, b, i, c int32
	if l4 != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[164])))
	if l2 < l {
		b = l3
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[165])))
	if n < l2 {
		b = l3
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[166])))
	if l1 < o {
		b = l3
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[167])))
	if p < l1 {
		b = l3
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q+l2<<2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r+l1))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[168])))
	if g == s {
		goto e
	}
	d = l0 + g<<2
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	v = *(*int32)(unsafe.Add(a, uint32(d)+1040))
	w = *(*int32)(unsafe.Add(a, uint32(d)+2064))
	b = t<<16 + u<<24 + v<<8 + w
a:
	i = b
f:
	c = i
b:
	return c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l1 < e {
		c = l3
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if l2 < f {
		c = l3
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j+e <= l1 {
		c = l3
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if k+f <= l2 {
		c = l3
		goto b
	}
	goto d
e:
	if l3 == -1 {
		goto g
	}
	h = l3
h:
	i = h
	goto f
g:
	h = 2130706432
	goto h
}
func Fn16343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, k, d, b, h, e, f, i, l, j, g int32
	c = 0
	if l1 == c {
		g = c
	} else {
		m.StepsLeft = a - 1
		k = Fn16353(m, l1)
		a = m.StepsLeft
		d = int32(uint32(l1) >> (uint(k) % 32))
		b = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d&1 != 0 {
				h = 1
				d = int32(uint32(d) >> (uint(h) % 32))
				b = b + h
				continue
			}
			break
			break
		}
		e = l1
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if e&1 == 0 {
				i = 1
				e = int32(uint32(e) >> (uint(i) % 32))
				f = f + i
				continue
			}
			break
			break
		}
		if b <= 0 {
			g = c
		} else {
			l = base.I32_div_u_s(l0<<(uint(b)%32)-l0+127, int32(255))
			if 32 <= uint32(b) {
				j = l0 << 24
			} else {
				j = l
			}
			g = j << (uint(f) % 32) & l1
		}
	}
	m.StepsLeft = a
	return g
}
func Fn16348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var d, f, g, b, h, i, c int32
	d = 1
	m.StepsLeft = a - 1
	f = Fn15754(m, l0, l1)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if f != 0 {
		c = d
	} else {
		b = l0 * l1
		if 2147483616 < b {
			c = d
		} else {
			h = base.I32_div_s(b+7, int32(-8))
			i = base.I32_div_s(b+31, int32(32))
			*(*int32)(unsafe.Add(e, uint32(l2))) = h + i<<2
			c = 0
		}
	}
	m.StepsLeft = a
	return c
}
func Fn16355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	_ = i
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	e = Fn4499(m, c+12, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4986(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn16369(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_ = h
	c = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[170])))
	if 0 < c {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[171])))
	m.StepsLeft = a - 1
	Fn16103(m, c&255, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[170])))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[171])))
	m.StepsLeft = a - 1
	h = Fn16112(m, l0+30104, f, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[170]))) = 0
		goto b
	}
c:
	m.StepsLeft = a
	return
}
func Fn16373(m *base.Module, l0 float32) int32 {
	var a int32
	if 2139095040 <= uint32(base.I32_reinterpret_f32(l0)&2147483647) {
		if base.F32_gt(l0, float32(0)) != 0 {
			a = 255
		} else {
			a = 0
		}
		return a
	}
	if base.F32_gt(l0, float32(255)) != 0 {
		return 255
	}
	if base.F32_lt(l0, float32(0)) != 0 {
		return 0
	}
	return base.I32_trunc_sat_f32_s(l0)
}
func Fn16381(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, e, C, h, D, l, n, o, p, E, q, F, G, r, i int32
	var H, c, d, s, I, j, t, u, J, v, K, w, x, f, g, y int32
	var k, z int32
	var L, N int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	h = e + 8
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 40
	p = n << 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if E&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F+q)))
	r = G
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 57643704
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	I = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	K = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = K
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	goto i
}
func Fn16518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn24571(m, l0, l2)
	c = m.M
	a = m.StepsLeft
	if d == 0 {
		*(*int32)(unsafe.Add(c, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(c, uint32(b))) = l1
		f = *(*int32)(unsafe.Add(c, _consts[89]))
		m.StepsLeft = a - 1
		Fn24512(m, f, 9071308, b)
		c = m.M
		a = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = a
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = b + 16
		m.StepsLeft = a
		return d
	}
}
func Fn16597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	switch l2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn16596(m, l0, f, g, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn16594(m, l0, l1, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn16526(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn16595(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn16630(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, d, c, e, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h <= 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = k
b:
	c = 0
	e = base.B2i32(l1 != c)
	if l1 < c {
		goto c
	}
	f = e
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	g = l1 >> 31
	*(*int32)(unsafe.Add(b, uint32(d))) = l1 ^ g - g
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	i = Fn16525(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto b
	}
	m.StepsLeft = a
	return
c:
	f = c - e
	goto d
}
func Fn16653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch b {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	if b <= 0 {
		goto c
	}
	f = 1
d:
	g = f
e:
	return g
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(l1) < uint32(d) {
		g = 1
		goto e
	}
	if uint32(d) < uint32(l1) {
		goto f
	}
	e = 0
g:
	return e
a:
	if l1 != 0 {
		goto h
	}
	c = 0
i:
	return c
h:
	c = -1
	goto i
f:
	e = -1
	goto g
c:
	f = -1
	goto d
}
func Fn16655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var l, f, ac, c, ad, ae, C, af, ag, n, g, ah, D, ai, E, aj int32
	var h, o, p, ak, q, al, am, an, ao, ap, aq, F, ar, as, at, G int32
	var r, au, H, av, aw, ax, ay, az, aA, I, aB, aC, aD, aE, aF, J int32
	var K, aG, L, s, N, by, t, aH, u, aI, aJ, O, bz, aK, aL, i int32
	var a, aM, aN, v, j, aO, P, aP, Q, aQ, k, w, x, aR, aS, y int32
	var aT, aU, aV, aW, aX, aY, z, aZ, R, S, T, A, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, U, a8, a9, ba, V, bb, bc, bd, be, W, X, bf int32
	var B, Y, Z, bg, bh, bi, bj, bk, bl, bm, aa, bn, bo, bp, bq, br int32
	var bs, bt, ab, bu, bv, e, bw, bx, bA int32
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn16524(m)
	d = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if l == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	ac = l >> 31
	c = l ^ ac - ac
	if c == 0 {
		goto h
	}
	if l1 < 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(d, uint32(f+c<<2-4)))
	if uint32(l1) <= uint32(s) {
		goto j
	}
	N = c - 1
	if N == 0 {
		bv = s
		goto k
	}
	by = *(*int32)(unsafe.Add(d, uint32(f+N<<2-4)))
	t = N
	aH = s
	u = by
l:
	if uint32(l1) < 256 {
		goto m
	}
	aI = 9
n:
	if uint32(l1) < 16777216 {
		goto o
	}
	aJ = 25
p:
	if uint32(l1) < 65536 {
		goto q
	}
	O = aJ
r:
	bz = int32(*(*uint8)(unsafe.Add(d, uint32(int32(uint32(l1)>>(uint(O)%32)))+uint32(_consts[172]))))
	aK = O + bz
	aL = aK - 1
	i = 33 - aK
	a = l1 << (uint(i) % 32)
	aM = int32(int64(a) ^ int64(int32(-1)))
	aN = 16
	v = int32(uint32(a) >> (uint(aN) % 32))
	j = base.I32_div_u_s(aM, v)
	aO = 65535
	P = (aM-v*j)<<(uint(aN)%32) | aO
	aP = a & aO
	Q = aP * j
	if uint32(Q) <= uint32(P) {
		w = j
		x = P
		goto a
	}
	aQ = j - 1
	k = int32(int64(P) + int64(a))
	if uint32(k) < uint32(a) {
		goto s
	}
	if uint32(Q) <= uint32(k) {
		goto t
	}
	w = j - 2
	x = int32(int64(k) + int64(a))
a:
	aR = int32(int64(aH<<(uint(i)%32)) | int64(int32(uint32(u)>>(uint(aL)%32))))
	aS = x - Q
	y = base.I32_div_u_s(aS, v)
	aT = (aS-y*v)<<16 | 65535
	aU = y * aP
	if uint32(aT) < uint32(aU) {
		goto u
	}
	z = y
v:
	aZ = z | w<<16
	if t <= 1 {
		goto w
	}
	R = int32(uint32(aZ) >> 16)
	S = z & 65535
	T = t<<2 + f - 8
	A = aR
	a0 = u
	a1 = t - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 16
	a3 = int32(uint32(A) >> (uint(a2) % 32))
	a4 = a3 * R
	a5 = a3 * S
	a6 = A & 65535
	a7 = a6 * S
	U = a5 + a6*R + int32(uint32(a7)>>(uint(a2)%32))
	if uint32(U) < uint32(a5) {
		goto y
	}
	a8 = a4
z:
	a9 = 16
	ba = a7&65535 | U<<(uint(a9)%32)
	V = *(*int32)(unsafe.Add(d, uint32(T)))
	bb = int32(int64(a0<<(uint(i)%32)) | int64(int32(uint32(V)>>(uint(aL)%32))))
	bc = ba + bb
	bd = (A+(a8+int32(uint32(U)>>(uint(a9)%32)))^-1-base.B2i32(uint32(bc) < uint32(ba)))*a + bb
	if uint32(bc) < uint32(bd) {
		goto A
	}
	be = 0
B:
	W = be + bd
	if uint32(a) <= uint32(W) {
		goto C
	}
	X = W
D:
	bf = a1 - 1
	if 0 < bf {
		T = T - 4
		A = X
		a0 = V
		a1 = bf
		goto x
	}
	B = X
	Y = R
	Z = S
	bg = V
E:
	bh = 16
	bi = int32(uint32(B) >> (uint(bh) % 32))
	bj = bi * Y
	bk = bi * Z
	bl = B & 65535
	bm = bl * Z
	aa = bk + bl*Y + int32(uint32(bm)>>(uint(bh)%32))
	if uint32(aa) < uint32(bk) {
		goto F
	}
	bn = bj
G:
	bo = 16
	bp = bm&65535 | aa<<(uint(bo)%32)
	bq = bg << (uint(i) % 32)
	br = int32(int64(bp) + int64(bq))
	bs = int32(int64((B+(bn+int32(uint32(aa)>>(uint(bo)%32)))^-1-base.B2i32(uint32(br) < uint32(bp)))*a) + int64(bq))
	if uint32(br) < uint32(bs) {
		goto H
	}
	bt = 0
I:
	ab = bt + bs
	if uint32(a) <= uint32(ab) {
		goto J
	}
	bu = ab
K:
	bv = int32(uint32(bu) >> (uint(i) % 32))
k:
	e = bv
c:
	if e != 0 {
		goto L
	}
	bw = e
M:
	if 0 <= l {
		goto N
	}
	bx = e
O:
	m.StepsLeft = b
	return bx
g:
	m.StepsLeft = b
	return 0
h:
	e = 0
	goto c
i:
	ad = *(*int32)(unsafe.Add(d, uint32(f+c<<2-4)))
	if uint32(l1) <= uint32(ad) {
		goto P
	}
	ae = 0
Q:
	C = ad - ae
	if c == 1 {
		L = C
		goto d
	}
	af = l1 ^ -1
	ag = 16
	n = int32(uint32(l1) >> (uint(ag) % 32))
	g = base.I32_div_u_s(af, n)
	ah = 65535
	D = (af-g*n)<<(uint(ag)%32) | ah
	ai = l1 & ah
	E = g * ai
	if uint32(E) <= uint32(D) {
		o = g
		p = D
		goto b
	}
	aj = g - 1
	h = l1 + D
	if uint32(h) < uint32(l1) {
		goto R
	}
	if uint32(E) <= uint32(h) {
		goto S
	}
	o = g - 2
	p = l1 + h
b:
	ak = p - E
	q = base.I32_div_u_s(ak, n)
	al = (ak-q*n)<<16 | 65535
	am = q * ai
	if uint32(al) < uint32(am) {
		goto T
	}
	F = q
U:
	if c < 2 {
		L = C
		goto d
	}
	ar = F & 65535
	as = 16
	at = int32(uint32(F|o<<(uint(as)%32)) >> (uint(as) % 32))
	G = c<<2 + f - 8
	r = C
	au = c - 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(d, uint32(G)))
	av = 16
	aw = int32(uint32(r) >> (uint(av) % 32))
	ax = aw * at
	ay = aw * ar
	az = r & 65535
	aA = az * ar
	I = ay + az*at + int32(uint32(aA)>>(uint(av)%32))
	if uint32(I) < uint32(ay) {
		goto W
	}
	aB = ax
X:
	aC = 16
	aD = H + (aA&65535 | I<<(uint(aC)%32))
	aE = H - (r+(aB+int32(uint32(I)>>(uint(aC)%32)))+base.B2i32(uint32(aD) < uint32(H))+1)*l1
	if uint32(aD) < uint32(aE) {
		goto Y
	}
	aF = 0
Z:
	J = aF + aE
	if uint32(l1) <= uint32(J) {
		goto aa
	}
	K = J
ab:
	aG = au - 1
	if 0 < aG {
		G = G - 4
		r = K
		au = aG
		goto V
	}
	L = K
d:
	e = L
	goto c
P:
	ae = l1
	goto Q
R:
	o = aj
	p = h
	goto b
S:
	o = aj
	p = h
	goto b
T:
	an = -1
	ao = l1 + al
	if uint32(ao) < uint32(am) {
		goto ac
	}
	ap = an
ad:
	if uint32(ao) < uint32(l1) {
		goto ae
	}
	aq = ap
af:
	F = q + aq
	goto U
ac:
	ap = -2
	goto ad
ae:
	aq = an
	goto af
W:
	aB = ax + 65536
	goto X
Y:
	aF = l1
	goto Z
aa:
	K = J - l1
	goto ab
j:
	t = c
	aH = 0
	u = s
	goto l
m:
	aI = 1
	goto n
o:
	aJ = 17
	goto p
q:
	O = aI
	goto r
s:
	w = aQ
	x = k
	goto a
t:
	w = aQ
	x = k
	goto a
u:
	aV = -1
	aW = int32(int64(aT) + int64(a))
	if uint32(aW) < uint32(aU) {
		goto ag
	}
	aX = aV
ah:
	if uint32(aW) < uint32(a) {
		goto ai
	}
	aY = aX
aj:
	z = y + aY
	goto v
ag:
	aX = -2
	goto ah
ai:
	aY = aV
	goto aj
w:
	B = aR
	Y = int32(uint32(aZ) >> 16)
	Z = z & 65535
	bg = u
	goto E
y:
	a8 = a4 + 65536
	goto z
A:
	be = a
	goto B
C:
	X = W - a
	goto D
F:
	bn = bj + 65536
	goto G
H:
	bt = a
	goto I
J:
	bu = ab - a
	goto K
L:
	bw = l1 - e
	goto M
N:
	bx = bw
	goto O
f:
	m.StepsLeft = b
	return 0
}
func Fn16681(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 23102336
	d = *(*int32)(unsafe.Add(b, _consts[173]))
	m.StepsLeft = a - 1
	c = m.T0[d].(func(*base.Module, int32) int32)(m, 2500)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 625
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	base.MemoryCopy(m, c, int32(23102352), int32(2496))
	*(*int32)(unsafe.Add(b, uint32(c)+2496)) = 128
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 23104848
	m.StepsLeft = a
	return
}
func Fn16694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var c, b, d, g, e, h int32
	if l4 <= 0 {
		goto a
	}
	c = l3 + l4<<2
	b = l4
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = c - 4
	g = *(*int32)(unsafe.Add(f, uint32(d)))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn16687(m, l0, l3, b, l5, c)
	f = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	e = 1
	if e < b {
		c = d
		b = b - e
		goto b
	}
	goto a
d:
	m.StepsLeft = a
	return
}
func Fn16751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k int32
	_ = j
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn4440(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	d = Fn4588(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16762(m, c, l0-16, 10)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4599(m, d, 8610631, 3, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn16835(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var k, v, l, c, w, x, n, g, o, h, p, y, O, P, z, Q int32
	var d, A, B, R, S, T, C, q, D, U, V, E, e, F, G, r int32
	var i, s, j, t, H, W, X, I, Y, f, J, K, Z, aa, ab, L int32
	var u, N, ac, ad int32
	var ae, af int64
	k = l1 - -64
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+80)))
	l = 16 - v
	if l != 0 {
		base.MemoryFill(m, k+v, l, l)
	} else {
	}
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == 16 {
			break
		}
		q = l1 + c
		D = int32(*(*uint8)(unsafe.Add(b, uint32(k+c))))
		*(*uint8)(unsafe.Add(b, uint32(q+16))) = uint8(D)
		U = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
		V = D ^ U
		*(*uint8)(unsafe.Add(b, uint32(q+32))) = uint8(V)
		c = c + 1
		continue
		break
	}
	w = 0
	n = w
	o = w
	x = n
	g = o
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(g&255) <= 17 {
			h = 0
			p = x
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if h != 48 {
					y = l1 + h
					O = int32(*(*uint8)(unsafe.Add(b, uint32(p&255)+uint32(_consts[174]))))
					P = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
					z = O ^ P
					*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(z)
					h = h + 1
					p = z
					continue
				}
				break
				break
			}
			n = p + g
			o = g + 1
			x = n
			g = o
			continue
		}
		break
		break
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+63)))
	d = 0
	A = Q
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 16 {
			B = d + (l1 + 48)
			R = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
			S = int32(*(*uint8)(unsafe.Add(b, uint32(k+d))))
			T = int32(*(*uint8)(unsafe.Add(b, uint32(S^A&255)+uint32(_consts[174]))))
			C = R ^ T
			*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(C)
			d = d + 1
			A = C
			continue
		}
		break
		break
	}
	E = l1 + 48
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e == 16 {
			break
		}
		u = l1 + e
		N = int32(*(*uint8)(unsafe.Add(b, uint32(E+e))))
		*(*uint8)(unsafe.Add(b, uint32(u+16))) = uint8(N)
		ac = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
		ad = N ^ ac
		*(*uint8)(unsafe.Add(b, uint32(u+32))) = uint8(ad)
		e = e + 1
		continue
		break
	}
	F = 0
	r = F
	s = F
	G = r
	i = s
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(i&255) <= 17 {
			j = 0
			t = G
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if j != 48 {
					H = l1 + j
					W = int32(*(*uint8)(unsafe.Add(b, uint32(t&255)+uint32(_consts[174]))))
					X = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
					I = W ^ X
					*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(I)
					j = j + 1
					t = I
					continue
				}
				break
				break
			}
			r = t + i
			s = i + 1
			G = r
			i = s
			continue
		}
		break
		break
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+63)))
	f = 0
	J = Y
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f != 16 {
			K = f + (l1 + 48)
			Z = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
			aa = int32(*(*uint8)(unsafe.Add(b, uint32(E+f))))
			ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa^J&255)+uint32(_consts[174]))))
			L = Z ^ ab
			*(*uint8)(unsafe.Add(b, uint32(K))) = uint8(L)
			f = f + 1
			J = L
			continue
		}
		break
		break
	}
	ae = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = af
	m.StepsLeft = a
	return
}
func Fn16837(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	return
}
func Fn16841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3926247204440088280
	return
}
func Fn16851(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b int32
	var e, f, g, h int64
	d = m.G0
	b = d + -64
	m.G0 = b
	m.StepsLeft = c - 1
	Fn24720(m, b, l1, 64)
	a = m.M
	c = m.StepsLeft
	e = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn16852(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e int32
	var f, g, h int64
	d = m.G0
	b = d + -64
	m.G0 = b
	m.StepsLeft = c - 1
	Fn24720(m, b, l1, 64)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn16866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, f, c int32
	if l1 != 101 {
		c = -1
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		m.StepsLeft = a - 1
		e = Fn17009(m, l0, l2, 8903021)
		b = m.M
		a = m.StepsLeft
		if e != 0 {
			c = e
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(d)+204))
			h = *(*int32)(unsafe.Add(b, uint32(d)+200))
			if uint32(int32(uint32(h)>>3)) <= uint32(g) {
				f = -2000
			} else {
				f = 0
			}
			c = f
		}
	}
	m.StepsLeft = a
	return c
}
func Fn16877(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 81985529216486895
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn16892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	base.MemoryFill(m, l0+24, int32(0), int32(80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -1110518062304271993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0))) = 81985529216486895
	b = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(b)
	return
}
func Fn16920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn16921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn16977(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var g, p, q, d, r, s, e, b, h, i, f, j, k, l, n, o int64
	var t int64
	var u, c int32
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = p ^ (q - l2)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = r ^ (s + l2)
	b = 32
	h = int64(uint64(e) >> (uint(b) % 64))
	i = int64(uint64(d) >> (uint(b) % 64))
	f = 4294967295
	j = e & f
	k = d & f
	l = j * k
	n = int64(uint64(l)>>(uint(b)%64)) + j*i
	o = k*h + n&f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d*g + g*e + h*i + int64(uint64(n)>>(uint(b)%64)) + int64(uint64(o)>>(uint(b)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = l&f | o<<(uint(b)%64)
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	return t ^ e*d
}
func Fn17014(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, i, f, g, h, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn5042(m, 1, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a - 1
	e = Fn5042(m, 1, c+d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		f = 1
		g = c - e&(c-f)
		h = e + g
		*(*uint8)(unsafe.Add(b, uint32(h-f))) = uint8(g)
		m.StepsLeft = a
		return h
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn17039(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, c, d, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	h = e + 16
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	r = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 57644028
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = L
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn17099(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d int32
	b = 0
	e = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if e == b {
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 1 {
		d = b
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[176])) = 10665
	f = 1
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(f)
	goto c
a:
	return d
d:
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	d = c
	goto a
}
func Fn17103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c, j, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 < b {
		d = l2
	} else {
		d = b
	}
	e = 0
	if e <= l2 {
		c = d
	} else {
		c = e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + j
	f = b - c
	if l3 < f {
		g = l3
	} else {
		g = f
	}
	h = 0
	if h <= l3 {
		i = g
	} else {
		i = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	return l0
}
func Fn17132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, i, j, d, e, f, g int32
	if 0 < l2 {
		goto b
	}
a:
	g = 0
c:
	m.StepsLeft = a
	return g
b:
	b = l0
	c = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint16)(unsafe.Add(h, uint32(b))))
	j = int32(*(*uint16)(unsafe.Add(h, uint32(c))))
	d = i - j
	if d != 0 {
		g = d
		goto c
	}
	e = 2
	f = b + e
	if uint32(f) < uint32(l0+l2<<1) {
		b = f
		c = c + e
		goto d
	}
	goto a
	goto a
}
func Fn17137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	l := m.M
	var a, d, e, j, c, f, k, g, h, i int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 <= a) == a {
		d = 1
		e = 32
		j = base.I32_div_s(l1-e, e)
		c = l0
		f = a
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = int32(*(*uint16)(unsafe.Add(l, uint32(c))))
			g = k + f*37
			h = c + (j<<(uint(d)%32) + 2)
			if uint32(h) < uint32(l0+l1<<(uint(d)%32)) {
				c = h
				f = g
				continue
			}
			break
			break
		}
		i = g
	} else {
		i = a
	}
	m.StepsLeft = b
	return i
}
func Fn17138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	k := m.M
	var a, d, i, c, e, j, f, g, h int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 <= a) == a {
		d = 32
		i = base.I32_div_s(l1-d, d)
		c = l0
		e = a
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = int32(*(*uint8)(unsafe.Add(k, uint32(c))))
			f = j + e*37
			g = c + i + 1
			if uint32(g) < uint32(l0+l1) {
				c = g
				e = f
				continue
			}
			break
			break
		}
		h = f
	} else {
		h = a
	}
	m.StepsLeft = b
	return h
}
func Fn17141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, c, i, j, f, k, d int32
	e = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e < g {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a - 1
	c = Fn17080(m, h+1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	f = j + 1
	if f == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, c, k, f)
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 7
	m.StepsLeft = a
	return 0
}
func Fn17148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i, j, k int32
	d = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	f = Fn17144(m, l0, e+2, 0, l2)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	if f != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 1
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(d)
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		k = 0
		*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(k)
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn17177(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, e, h, i, j int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f&4 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = g - 4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d - e
	if d != e {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn17082(m, h-4)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn17194(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, e, h, i int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 23198628
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&4 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = g - 4
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d - e
	if d != e {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn17082(m, h-4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a
	return 0
}
func Fn17195(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, e, h, i, j int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 23198628
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&4 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = g - 4
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d - e
	if d != e {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn17082(m, h-4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn17095(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn17198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, f, j, k, g, c int32
	d = 0
	if l1 < -1 {
		c = d
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	h = Fn17183(m, l0, l1, -1, 1, e, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	j = f&15 | 16
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(j)
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f&2 != 0 {
		goto c
	}
	g = k
d:
	c = g
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	g = l0 + 6
	goto d
}
func Fn17234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, d, e, j, f, b, g, h, k, l int32
	_ = k
	i = *(*int32)(unsafe.Add(c, uint32(l3)+16))
	d = int32(*(*uint16)(unsafe.Add(c, uint32(l3)+4)))
	if d&2 != 0 {
		e = l3 + 6
	} else {
		e = i
	}
	j = *(*int32)(unsafe.Add(c, uint32(l3)+8))
	f = base.I32_extend16_s(d)
	if f < 0 {
		b = j
	} else {
		b = f >> 5
	}
	g = 0
	if g < b {
		h = b
	} else {
		h = g
	}
	m.StepsLeft = a - 1
	k = Fn17191(m, l0, l1, l2-l1, e, b>>31&b, h)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn17244(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, q, g, e, r, f, c, j, k, s, h, l, t, n, o, i int32
	var p int32
	b = *(*int32)(unsafe.Add(d, uint32(l0)))
	if b == 0 {
		m.StepsLeft = a
		return 0
	}
	q = *(*int32)(unsafe.Add(d, uint32(b)+16))
	g = int32(*(*int16)(unsafe.Add(d, uint32(b)+4)))
	if g&2 != 0 {
		e = b + 6
	} else {
		e = q
	}
	r = *(*int32)(unsafe.Add(d, uint32(b)+8))
	if g < 0 {
		f = r
	} else {
		f = g >> 5
	}
	c = 0
	if base.B2i32(e == c)|base.B2i32(f <= c) == c {
		j = 1
		k = 32
		s = base.I32_div_s(f-k, k)
		h = e
		l = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			t = int32(*(*uint16)(unsafe.Add(d, uint32(h))))
			n = t + l*37
			o = h + (s<<(uint(j)%32) + 2)
			if uint32(o) < uint32(e+f<<(uint(j)%32)) {
				h = o
				l = n
				continue
			}
			break
			break
		}
		i = n
	} else {
		i = c
	}
	if uint32(i) <= 1 {
		p = 1
	} else {
		p = i
	}
	m.StepsLeft = a
	return p
}
func Fn17269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h int32
	b = 0
	if base.B2i32(l1 <= l4)&base.B2i32(b < l1) == b {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l5))) = c
		return c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = e - f
	if l1 <= d {
		*(*int32)(unsafe.Add(a, uint32(l5))) = d
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		return g + h
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	return l3
}
func Fn17272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, e, h, i, j, k, c int32
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l5)))
	if f < g {
		c = f
		goto a
	}
	d = 1
	e = l1 - l0
	if e <= 0 {
		c = d
		goto a
	}
	if l4 != 0 {
		goto b
	}
c:
	if l3&16384 != 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l2, l0, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = d
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	Fn17262(m, l4, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn17287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var g, d, b, c, h, e int32
	_ = h
	if l1 < 0 {
		goto b
	}
	d = l1
c:
	if d == 4 {
		goto d
	}
e:
	e = 0
f:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	g = Fn24556(m, l0)
	f = m.M
	a = m.StepsLeft
	d = g
	goto c
d:
	b = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*int8)(unsafe.Add(f, uint32(l0+b))))
	h = base.B2i32(uint32((c&223-65)&255) < 26)
	if uint32((c&223-65)&255) < 26 {
		goto h
	}
a:
	if uint32((c&223-65)&255) < 26 {
		e = 1
		goto f
	}
	goto e
h:
	if b != 3 {
		b = b + 1
		goto g
	}
	goto a
	goto a
}
func Fn17352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if e <= 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17276(m, f, g, 4, 10697, c+12, 0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn17353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, d, e, g, h, i int32
	f = m.G0
	a = f - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	m.StepsLeft = c - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, a+4, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = a + 16
	m.StepsLeft = c
	return h
}
func Fn17362(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, i, f int32
	var d int64
	e = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g <= e {
		goto a
	}
	f = e
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	c = Fn17080(m, 28)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = -1
	i = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+12)) = uint8(i)
	f = c
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 7
	m.StepsLeft = a
	return 0
}
func Fn17370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	if l2 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if e <= 0 {
		goto b
	}
	d = 0
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	m.StepsLeft = a
	return 0
f:
	c = 0
	m.StepsLeft = a - 1
	g = Fn17371(m, 8528561, l0, l1, c, c, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	d = g
	goto c
d:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f != 0 {
		goto f
	}
	goto e
g:
	m.StepsLeft = a
	return 0
}
func Fn17374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d int32
	if l5 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l5)))
	if e <= 0 {
		goto b
	}
	d = 0
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	c = 0
	if base.B2i32(l2 == c)|base.B2i32(l3 == c) == c {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	g = Fn17371(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	d = g
	goto c
d:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if f != 0 {
		goto f
	}
	goto e
g:
	m.StepsLeft = a
	return 0
}
func Fn17466(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, g, c, l, x, h, n, y, o, p, q, f, i, d, r int32
	var z, j, s, A, t, u, v, k, B, C int32
	w = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if w == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		g = Fn24556(m, e)
		b = m.M
		a = m.StepsLeft
		c = 0
		if base.B2i32(e == c)|base.B2i32(g <= c) == c {
			l = 32
			x = base.I32_div_s(g-l, l)
			h = e
			n = c
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
				o = y + n*37
				p = h + x + 1
				if uint32(p) < uint32(e+g) {
					h = p
					n = o
					continue
				}
				break
				break
			}
			q = o
		} else {
			q = c
		}
		f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		m.StepsLeft = a - 1
		i = Fn24556(m, f)
		b = m.M
		a = m.StepsLeft
		d = 0
		if base.B2i32(f == d)|base.B2i32(i <= d) == d {
			r = 32
			z = base.I32_div_s(i-r, r)
			j = f
			s = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
				t = A + s*37
				u = j + z + 1
				if uint32(u) < uint32(f+i) {
					j = u
					s = t
					continue
				}
				break
				break
			}
			v = t
		} else {
			v = d
		}
		k = 37
		B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = ((v+q*k)*k+B)*k + C
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn17504(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h, i int32
	_ = h
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55116816
	e = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	Fn17279(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55116764
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = 0
	if base.B2i32(c == d)|base.B2i32(c == l0+68) == d {
		goto c
	}
b:
	m.StepsLeft = a - 1
	h = Fn17194(m, l0+4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn17082(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17505(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h, i, j int32
	_ = h
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55116816
	e = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	Fn17279(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55116764
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = 0
	if base.B2i32(c == d)|base.B2i32(c == l0+68) == d {
		goto c
	}
b:
	m.StepsLeft = a - 1
	h = Fn17194(m, l0+4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn17082(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, e, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(d)+4))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if i == 0 {
		e = 0
		g = e
		h = e
	} else {
		m.StepsLeft = a - 1
		f = Fn24556(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(d)+4)) = c + f + 1
		g = c
		h = f
	}
	if l1 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1))) = h
	} else {
	}
	m.StepsLeft = a
	return g
}
func Fn17606(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f int32
	a = l0 + 1
	b = 18
	c = base.I32_div_s(a, b)
	d = base.I32_rem_s(c, int32(254))
	e = base.I32_div_s(a, int32(4572))
	f = base.I32_rem_s(e, int32(251))
	return (a-c*b)*14 + 2 | (d<<8 + 512) | (f<<16 + 262144) | -33554432
}
func Fn17625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, f, c, r, s, B, P, t, p, Q, u, v, R, C, D int32
	var E, F, g, G, h, i, j, k, d, w, x, H, S, y, q, T int32
	var z, A, U, I, J, K, L, l, N, n, O int32
	if 65536 <= l1 {
		goto m
	}
	i = l1
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto o
	}
	k = j + 2
	d = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= w {
		goto p
	}
	if uint32(d) < 48 {
		goto q
	}
	if uint32(d) < 64 {
		goto r
	}
	if base.I32_extend16_s(d) < 0 {
		goto e
	}
	y = d & 63
	if uint32(d) < 16448 {
		q = k
		goto g
	}
	if 32704 <= uint32(d) {
		goto s
	}
	q = j + 4
g:
	if 47 < uint32(y) {
		z = q
		A = y
		goto h
	}
	m.StepsLeft = b - 1
	T = Fn17623(m, l0, q, y, i)
	a = m.M
	b = m.StepsLeft
	n = T
c:
	O = n
t:
	m.StepsLeft = b
	return O
m:
	o = (int32(uint32(l1)>>10) + 55232) & 65535
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto u
	}
	f = e + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= r {
		goto v
	}
	if uint32(c) < 48 {
		goto w
	}
	if uint32(c) < 64 {
		goto x
	}
	if base.I32_extend16_s(c) < 0 {
		goto f
	}
	t = c & 63
	if uint32(c) < 16448 {
		p = f
		goto i
	}
	if 32704 <= uint32(c) {
		goto y
	}
	p = e + 4
i:
	if 47 < uint32(t) {
		u = p
		v = t
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn17623(m, l0, p, t, o)
	a = m.M
	b = m.StepsLeft
	h = Q
d:
	if h&1 == 0 {
		O = 0
		goto t
	}
	i = l1&1023 | 56320
	goto n
u:
	h = 0
	goto d
k:
	h = int32(uint32(G)>>15) ^ 3
	goto d
a:
	h = g
	goto d
f:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	g = F
	goto a
v:
	if o != c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r - s
	if r != 0 {
		g = s
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(B) < 64 {
		g = s
		goto a
	}
	G = B
	goto k
w:
	m.StepsLeft = b - 1
	P = Fn17623(m, l0, f, c, o)
	a = m.M
	b = m.StepsLeft
	h = P
	goto d
j:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if o != R {
		goto f
	}
	C = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v - 49
	D = 1
	if v != 48 {
		g = D
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(E) < 64 {
		g = D
		goto a
	}
	G = E
	goto k
x:
	u = f
	v = c
	goto j
y:
	p = e + 6
	goto i
o:
	n = 0
	goto c
l:
	n = int32(uint32(N)>>15) ^ 3
	goto c
b:
	n = l
	goto c
e:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	l = L
	goto b
p:
	if i != d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w - x
	if w != 0 {
		l = x
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(H) < 64 {
		l = x
		goto b
	}
	N = H
	goto l
q:
	m.StepsLeft = b - 1
	S = Fn17623(m, l0, k, d, i)
	a = m.M
	b = m.StepsLeft
	n = S
	goto c
h:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if i != U {
		goto e
	}
	I = z + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A - 49
	J = 1
	if A != 48 {
		l = J
		goto b
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(K) < 64 {
		l = J
		goto b
	}
	N = K
	goto l
r:
	z = k
	A = d
	goto h
s:
	q = j + 6
	goto g
}
func Fn17705(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if e|f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17335(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17082(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+36)) = 0
a:
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a
	return 0
}
func Fn17714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, c, e, k, l, n int32
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if d&1 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = base.I32_extend16_s(d)
	if c < 0 {
		goto c
	}
	e = c >> 5
d:
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	l = Fn17712(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if f&1 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	h = Fn17712(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
g:
	g = 2
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(g)
	goto h
a:
	m.StepsLeft = a
	return 0
c:
	e = j
	goto d
e:
	k = c & 30
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(k)
	goto f
}
func Fn17715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, e, i, j, k int32
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if d&1 != 0 {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
		if f&1 != 0 {
			g = 2
			*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(g)
		} else {
		}
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
		c = base.I32_extend16_s(d)
		if c < 0 {
			e = h
		} else {
			e = c >> 5
		}
		if e == 0 {
		} else {
			i = c & 30
			*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(i)
		}
	}
	m.StepsLeft = a - 1
	j = Fn17712(m, l0-4, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return j
}
func Fn17756(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_, _ = d, f
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55131016
	c = *(*int32)(unsafe.Add(b, uint32(l0)+364))
	if c != 0 {
		goto c
	}
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if i != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return l0
c:
	m.StepsLeft = a - 1
	d = Fn17194(m, c+68)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn17194(m, c+4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn17082(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p int32
	_, _ = g, j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+36))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 47
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(i)
	m.StepsLeft = a - 1
	j = Fn17175(m, l1, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+20))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return o
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn17924(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k, l int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn17082(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn17082(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto e
f:
	c = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	if g != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn17082(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto h
	}
	goto g
i:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn17082(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto j
	}
a:
	m.StepsLeft = a
	return
}
func Fn17926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, f, g, j, h, e, k, c int32
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < i {
		c = d
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if f == 0 {
			c = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			if g == 0 {
				c = d
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(g)+4))
				*(*int32)(unsafe.Add(a, uint32(f))) = j
				h = 0
				e = *(*int32)(unsafe.Add(a, uint32(g)))
				if base.B2i32(l1 == h)|base.B2i32(e == h) != 0 {
					c = e
				} else {
					m.StepsLeft = b - 1
					k = Fn24556(m, e)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l1))) = k
					c = e
				}
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn17937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, j, k, l, n, o, f, g int32
	_ = l
	c = 0
	h = m.G0
	d = h - 208
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn17529(m, d+4, l0, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn17997(m, e, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn17525(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.G0 = d + 208
	f = 0
	if o <= f {
		goto b
	}
	g = f
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	g = j
	goto c
}
func Fn17964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l, n, o int32
	_, _ = g, n
	e = m.G0
	c = e - 208
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn17527(m, c+4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn17816(m, l2, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+84))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, d, -1, base.B2i32(l3 == 0), l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn17525(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 208
		m.StepsLeft = a
		return k
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18098(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, i, e, j, k, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+380))
	if c <= 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+388))
	if c != 2 {
		goto b
	}
	f = e
c:
	m.StepsLeft = a
	return f
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+376))
	g = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, d, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return h
	}
	m.StepsLeft = a
	return 0
b:
	if e != 0 {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+392))
		f = k
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+384))
	m.StepsLeft = a
	return j
}
func Fn18139(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, g, d, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f < 2 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn17080(m, 824)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn17611(m, e, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17593(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = j + 1
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn18146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, d, h, f, i, j int32
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	c = base.I32_extend16_s(e)
	if e&17 != 0 {
		d = 0
	} else {
		if c&2 != 0 {
			d = l1 + 6
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
			d = g
		}
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c < 0 {
		f = h
	} else {
		f = c >> 5
	}
	m.StepsLeft = a - 1
	i = Fn18143(m, l0, d, f, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return i
}
func Fn18163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, d, h, f, i, j int32
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	c = base.I32_extend16_s(e)
	if e&17 != 0 {
		d = 0
	} else {
		if c&2 != 0 {
			d = l1 + 6
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
			d = g
		}
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c < 0 {
		f = h
	} else {
		f = c >> 5
	}
	m.StepsLeft = a - 1
	i = Fn18164(m, l0, d, f, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return i
}
func Fn18211(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_, _, _ = c, f, h
	c = 57650888
	d = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(e)
	f = 57650884
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	*(*int32)(unsafe.Add(b, _consts[178])) = 0
	m.StepsLeft = a - 1
	h = Fn18210(m, l0, l0+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[178])) = g
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(d)
	m.StepsLeft = a
	return
}
func Fn18261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, c, E, l, h, F, n, o, p, q, G, r, H, I, s int32
	var i, J, d, e, t, K, j, u, v, L, w, N, x, y, f, g int32
	var z, k, A int32
	var B, O, P int64
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5034(m, (C-int32(uint32(D^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	if c != 0 {
		goto d
	}
	l = 57650876
e:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	h = c + 16
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = c + 48
	q = o << 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if G&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(H+r)))
	s = I
f:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 1 {
		goto g
	}
	f = i
	g = p
	z = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	k = 16
	A = z - k
	if A != 0 {
		f = f + k
		g = g + k
		z = A
		goto h
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
d:
	l = c
	goto e
c:
	s = l0 + 32
	goto f
g:
	d = i
	e = p
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	K = *(*int32)(unsafe.Add(a, uint32(d+t)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	N = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = N
	x = 16
	y = d + x
	if y != i+q {
		d = y
		e = e + x
		goto i
	}
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	goto k
}
func Fn18296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, e int32
	d = 0
	m.StepsLeft = a - 1
	c = Fn18293(m, -1, l1, l3, l4, l5, d, d, l6, l7, l8)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l8)))
	if 0 < g {
		goto a
	}
	if l4 < c {
		goto c
	}
	if l7 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l8)))
	if 0 < h {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l7)+20))
	if e <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l8))) = e
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 15
	m.StepsLeft = a
	return c
}
func Fn18310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+11)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	return base.B2i32(b|c == 0) & base.B2i32(d == 69) & base.B2i32(19 < uint32(e)) & base.B2i32(f == 109) & base.B2i32(g == 111) & base.B2i32(h == 106) & base.B2i32(i == 1)
}
func Fn18351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, e, h, i, j, k, l, n, f int32
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	e = Fn18321(m, l2-35, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i <= 0 {
		goto b
	}
	f = d
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+68))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = base.B2i32(l != 0)
	goto c
}
func Fn18367(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a int32
	switch l1 - 4096 {
	case 0:
		b = 22
		goto b
	default:
	case 6:
		goto c
	case 7:
		goto d
	case 21:
		goto e
	}
	b = -1
b:
	a = b
a:
	return a
e:
	a = 2
	goto a
d:
	a = 5
	goto a
c:
	a = 104
	goto a
}
func Fn18375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l1-1568) < 683 {
		goto a
	}
	if 1028 < uint32(l1-68288) {
		c = 0
		goto b
	}
	a = -68288
	b = 55357952
c:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l1+b+a))))
	c = d
b:
	return c
a:
	a = -1568
	b = 55357264
	goto c
}
func Fn18393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, d, b, h, n, f, o, i, j, p, q, r, s, e, g, k int32
	var t, u, v, w int32
	_ = u
	l = m.G0
	d = l - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	b = d + 16
	h = int32(uint32(l2) >> 31)
	n = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23198628
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if f == 0 {
		goto e
	}
	i = -1
	j = base.B2i32(l2 == i)
	if j&base.B2i32(h == 0)|base.B2i32(l2 < i) != 0 {
		goto a
	}
	if j|base.B2i32(h == 0) != 0 {
		goto f
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f+l2<<1))))
	if p != 0 {
		goto a
	}
	e = l2
	g = 8
b:
	if e <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = g | -32
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + base.B2i32(h != 0)
c:
	m.StepsLeft = c - 1
	Fn17698(m, l0, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	u = Fn17194(m, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	m.G0 = d + 80
	m.StepsLeft = c
	return
e:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(o)
	goto c
f:
	if l2 != -1 {
		e = l2
		g = 8
		goto b
	}
	m.StepsLeft = c - 1
	r = Fn17121(m, f)
	a = m.M
	c = m.StepsLeft
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = r
	g = s
	goto b
a:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
g:
	k = g&31 | e<<5
	goto h
d:
	m.StepsLeft = c
	return
}
func Fn18402(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d int32
	c = *(*int32)(unsafe.Add(b, _consts[179]))
	if c != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[180]))
	if f != 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(b, _consts[181])) = d
	*(*int32)(unsafe.Add(b, _consts[182])) = d
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a - 1
	Fn17363(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[179])) = 0
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, _consts[180])) = 0
	goto d
}
func Fn18416(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, d, h, f, i int32
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	c = base.I32_extend16_s(e)
	if e&17 != 0 {
		d = 0
	} else {
		if c&2 != 0 {
			d = l1 + 6
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
			d = g
		}
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c < 0 {
		f = h
	} else {
		f = c >> 5
	}
	m.StepsLeft = a - 1
	Fn17665(m, l0, d, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn18441(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, f, g, h, e, i int32
	if 0 < l1 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn17082(m, l0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a
	return
a:
	d = l1
	b = l0 + 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if f&1 != 0 {
		goto e
	}
f:
	e = d - 1
	if e != 0 {
		d = e
		b = b + 16
		goto d
	}
	goto b
e:
	g = *(*int32)(unsafe.Add(c, uint32(b-8)))
	m.StepsLeft = a - 1
	Fn17082(m, g)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto f
	}
c:
	m.StepsLeft = a
	return
}
func Fn18476(m *base.Module, l0 int32, l1 int64) {
	a := m.StepsLeft
	e := m.M
	var b, c, f, g int32
	var d, h int64
	b = 0
	*(*int32)(unsafe.Add(e, uint32(l0))) = b
	if base.B2i32(l1 == 0) == b {
		d = l1
		c = l0 + 4
		f = b
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*int32)(unsafe.Add(e, uint32(c))) = base.I32_wrap_i64(d) & 268435455
			g = f + 1
			h = int64(uint64(d) >> 28)
			if base.B2i32(h == 0) == 0 {
				d = h
				c = c + 4
				f = g
				continue
			}
			break
			break
		}
		*(*uint16)(unsafe.Add(e, uint32(l0))) = uint16(g)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn18503(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(c)
	return l0
}
func Fn18558(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e int32
	var d int64
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55390980
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 23198628
	m.StepsLeft = b - 1
	Fn17177(m, l0+28)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	m.StepsLeft = b
	return l0
}
func Fn18559(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e int32
	var d int64
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55390980
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 23198628
	m.StepsLeft = b - 1
	Fn17177(m, l0+28)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 5
	m.StepsLeft = b
	return l0
}
func Fn18562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g int32
	var d int64
	c = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+32)) = uint16(c)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55390980
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 23198628
	m.StepsLeft = a - 1
	Fn17177(m, l0+28)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn18561(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 3 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if e <= 0 {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 3
		} else {
		}
		return l0 + 28
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		c = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if f <= 0 {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 7
		} else {
		}
		c = l0 + 28
	}
	return c
}
func Fn18614(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, h, c int32
	e = *(*int32)(unsafe.Add(b, _consts[183]))
	m.StepsLeft = a - 1
	Fn17082(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(b, _consts[184])) = d
	*(*int32)(unsafe.Add(b, _consts[183])) = d
	g = *(*int32)(unsafe.Add(b, _consts[185]))
	m.StepsLeft = a - 1
	Fn17082(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int32)(unsafe.Add(b, _consts[186])) = c
		*(*int32)(unsafe.Add(b, _consts[185])) = c
		*(*int32)(unsafe.Add(b, _consts[187])) = c
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	return
}
func Fn18657(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, F, o, p, G, q, d, i, r, s, t, u, H, j int32
	var e, k, I, l, J, v, w, K, x, f, y, z, n, A, B, C int32
	var D, L, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c <= 0 {
		j = 0
	} else {
		g = l0 + 4
		h = 2
		F = *(*int32)(unsafe.Add(a, uint32(g)+16))
		o = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
		if o&h != 0 {
			p = l0 + 10
		} else {
			p = F
		}
		G = *(*int32)(unsafe.Add(a, uint32(g)+8))
		q = base.I32_extend16_s(o)
		if q < 0 {
			d = G
		} else {
			d = q >> 5
		}
		if h < d {
			i = h
		} else {
			i = d
		}
		r = d - i
		if c < r {
			s = c
		} else {
			s = r
		}
		t = 0
		if t <= c {
			u = s
		} else {
			u = t
		}
		m.StepsLeft = b - 1
		H = Fn17130(m, p+i<<1, u)
		a = m.M
		b = m.StepsLeft
		j = H
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < e {
		k = l0 + 4
		I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		l = I + 1
		J = *(*int32)(unsafe.Add(a, uint32(k)+16))
		v = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
		if v&2 != 0 {
			w = l0 + 10
		} else {
			w = J
		}
		K = *(*int32)(unsafe.Add(a, uint32(k)+8))
		x = base.I32_extend16_s(v)
		if x < 0 {
			f = K
		} else {
			f = x >> 5
		}
		if l < f {
			y = l
		} else {
			y = f
		}
		z = 0
		if z <= l {
			n = y
		} else {
			n = z
		}
		A = f - n
		if e < A {
			B = e
		} else {
			B = A
		}
		C = 0
		if C <= e {
			D = B
		} else {
			D = C
		}
		m.StepsLeft = b - 1
		L = Fn17130(m, w+n<<1, D)
		a = m.M
		b = m.StepsLeft
		E = L + j
	} else {
		E = j
	}
	m.StepsLeft = b
	return E
}
func Fn18692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, b, i, c, e, j, f, k, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = h + l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if c < 0 {
		e = i
	} else {
		e = c >> 5
	}
	if uint32(d) < uint32(e) {
		j = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if c&2 != 0 {
			f = b + 6
		} else {
			f = j
		}
		k = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+f))))
		g = k
	} else {
		g = 65535
	}
	return g
}
func Fn18720(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55394524
	c = l0 + 4
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 20
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+148)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = l0 + 152
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(b)
	return l0
}
func Fn18747(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55395024
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return l0
c:
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if h != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn17095(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn17082(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18748(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55395024
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn17095(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if h != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn17095(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn17082(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18766(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55395112
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	m.StepsLeft = b
	return l0
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
e:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn18769(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55395128
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return l0
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
e:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn18850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, b int32
	c = 0
	if l0 == l1 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	f = *(*int32)(unsafe.Add(a, uint32(e-d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h-d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != j {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if k != l {
			b = c
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			b = base.B2i32(n == o)
		}
	}
	return b
}
func Fn18861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, d, l, n, e, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto a
	}
	f = l1
b:
	m.StepsLeft = b
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, j-1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		f = e
		goto b
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn18865(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55397364
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto e
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn17082(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn18842(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
c:
	m.StepsLeft = a - 1
	Fn17562(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn17095(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18866(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55397364
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto e
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn17082(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn18842(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn17562(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn17095(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, d, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(e+l1<<3)))
	if 0 <= b {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
		return g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b^-1)))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d-b))))
	return h<<8 | i
}
func Fn18901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, g, h, i, j int32
	var e int64
	_ = i
	f = m.G0
	b = f - 48
	m.G0 = b
	e = *(*int64)(unsafe.Add(c, uint32(l1)))
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(c, uint32(b))) = e
	d = b + 16
	m.StepsLeft = a - 1
	Fn18895(m, d, b, l2)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18896(m, l0, d, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17467(m, b+28)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 48
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn18982(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_, _ = h, j
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55399060
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return l0
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+140))
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	h = Fn18963(m, c+72)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn18963(m, c+4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18992(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	_, _, _, _ = c, e, g, i
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55399376
	m.StepsLeft = a - 1
	c = Fn18963(m, l0+212)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn18963(m, l0+144)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55399516
	m.StepsLeft = a - 1
	g = Fn18963(m, l0+72)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn18963(m, l0+4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18993(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_, _, _, _ = c, e, g, i
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55399376
	m.StepsLeft = a - 1
	c = Fn18963(m, l0+212)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn18963(m, l0+144)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55399516
	m.StepsLeft = a - 1
	g = Fn18963(m, l0+72)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn18963(m, l0+4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, l0)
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
}
func Fn19044(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d <= 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	if l1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto e
	}
c:
	m.StepsLeft = a
	return
}
func Fn19115(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, j, e, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		goto c
	}
d:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+30)))
	if g != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	if e != 0 {
		goto i
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn17082(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn17082(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn19254(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn17082(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19145(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	a = d & 15
	if l1 <= 1 {
		goto b
	}
	if a != 1 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = 1
a:
	return
b:
	if a != 0 {
		goto d
	}
	c = 8
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = c
	if l1 == 1 {
		goto a
	}
	if a == 1 {
		goto c
	}
	goto a
d:
	c = 0
	goto e
}
func Fn19155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = c & 15
	if uint32(b) <= 2 {
		if b != 2 {
		} else {
			d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
			if d != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 55404948
				e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				*(*int32)(unsafe.Add(a, uint32(e))) = 65023
			}
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4294967296
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn19188(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, h, g, i, j, k int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == d {
		goto a
	}
	c = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c+e)))
	if f != 0 {
		goto c
	}
d:
	g = c + 4
	if g != 80 {
		c = g
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+34)))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17082(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn19255(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
}
func Fn19224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d <= 0 {
		goto a
	}
	c = 0
b:
	return c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != 0 {
		b = l1 + 260
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		base.MemoryCopy(m, b, f, int32(84))
		g = 1
		*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 344
	return 0
}
func Fn19273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, C, g, aI, c, aJ, U, V, k, x, D, W, X, aK, E, F int32
	var aL, Y, aM, aN, Z, aa, aO, ab, ac, G, aP, aQ, aR, aS, ad, p int32
	var h, u, aT, d, aU, ae, af, l, y, H, ag, ah, aV, I, J, aW int32
	var ai, aX, aY, aj, ak, aZ, al, am, K, a0, a1, a2, a3, an, q, i int32
	var v, a4, e, a5, ao, ap, n, z, L, aq, ar, a6, N, O, a7, as int32
	var a8, a9, at, au, ba, av, aw, P, bb, bc, bd, be, ax, r, j, w int32
	var bf, f, bg, ay, az, o, A, Q, aA, aB, bh, R, S, bi, aC, bj int32
	var bk, aD, aE, bl, aF, aG, T, bm, bn, bo, bp, aH, s, B int32
	var bq, br, bs, bt, bu, bv, bw, bx int64
	t = 0
	C = 1
	g = l0 + 4
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if U < t {
		goto j
	}
	V = U >> 5
k:
	if V == 0 {
		p = t
		goto a
	}
	k = 0
	x = t
	D = t
	W = t
	X = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k < 0 {
		p = x
		goto a
	}
	if k != 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ab < 0 {
		goto n
	}
	ac = ab >> 5
o:
	if ac <= 0 {
		p = x
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	bq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = br
	m.StepsLeft = b - 1
	Fn18682(m, c+32, c, g, l2)
	a = m.M
	b = m.StepsLeft
	G = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < aP {
		p = G
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ad != l1 {
		k = aS
		x = G
		D = aQ
		W = aR
		X = ad
		goto l
	}
	p = 1
a:
	m.G0 = c + 48
	if p != 0 {
		B = C
		goto i
	}
	h = l0 + 68
	u = 0
	aT = m.G0
	d = aT - 48
	m.G0 = d
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if ae < u {
		goto p
	}
	af = ae >> 5
q:
	if af == 0 {
		q = u
		goto b
	}
	l = 0
	y = u
	H = u
	ag = u
	ah = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l < 0 {
		q = y
		goto b
	}
	if l != 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if al < 0 {
		goto t
	}
	am = al >> 5
u:
	if am <= 0 {
		q = y
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	bs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bt
	m.StepsLeft = b - 1
	Fn18682(m, d+32, d, h, l2)
	a = m.M
	b = m.StepsLeft
	K = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K < a0 {
		q = K
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if an != l1 {
		l = a3
		y = K
		H = a1
		ag = a2
		ah = an
		goto r
	}
	q = 1
b:
	m.G0 = d + 48
	if q != 0 {
		B = C
		goto i
	}
	i = l0 + 132
	v = 0
	a4 = m.G0
	e = a4 - 48
	m.G0 = e
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if ao < v {
		goto v
	}
	ap = ao >> 5
w:
	if ap == 0 {
		r = v
		goto c
	}
	n = 0
	z = v
	L = v
	aq = v
	ar = v
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n < 0 {
		r = z
		goto c
	}
	if n != 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if av < 0 {
		goto z
	}
	aw = av >> 5
A:
	if aw <= 0 {
		r = z
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	bu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bv
	m.StepsLeft = b - 1
	Fn18682(m, e+32, e, i, l2)
	a = m.M
	b = m.StepsLeft
	P = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P < bb {
		r = P
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	be = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ax != l1 {
		n = be
		z = P
		L = bc
		aq = bd
		ar = ax
		goto x
	}
	r = 1
c:
	m.G0 = e + 48
	if r != 0 {
		B = C
		goto i
	}
	j = l0 + 196
	w = 0
	bf = m.G0
	f = bf - 48
	m.G0 = f
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if ay < w {
		goto B
	}
	az = ay >> 5
C:
	if az == 0 {
		s = w
		goto d
	}
	o = 0
	A = w
	Q = w
	aA = w
	aB = w
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o < 0 {
		s = A
		goto d
	}
	if o != 0 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aF < 0 {
		goto F
	}
	aG = aF >> 5
G:
	if aG <= 0 {
		s = A
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	bw = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bx
	m.StepsLeft = b - 1
	Fn18682(m, f+32, f, j, l2)
	a = m.M
	b = m.StepsLeft
	T = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T < bm {
		s = T
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if aH != l1 {
		o = bp
		A = T
		Q = bn
		aA = bo
		aB = aH
		goto D
	}
	s = 1
d:
	m.G0 = f + 48
	B = s
i:
	m.StepsLeft = b
	return B
j:
	V = aJ
	goto k
m:
	switch D {
	case 0:
	default:
		goto e
	case 2:
		goto H
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if Z < 0 {
		goto I
	}
	aa = Z >> 5
J:
	if k < aa {
		goto e
	}
	p = x
	goto a
H:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if E < 0 {
		goto K
	}
	F = E >> 5
L:
	if base.B2i32(uint32(F) <= uint32(k))|base.B2i32(k != F-1) != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if E&2 != 0 {
		goto M
	}
	Y = aL
N:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+Y))))
	if aM != 39 {
		goto e
	}
	p = 0
	goto a
K:
	F = aK
	goto L
M:
	Y = l0 + 10
	goto N
I:
	aa = aN
	goto J
n:
	ac = aO
	goto o
p:
	af = aU
	goto q
s:
	switch H {
	case 0:
	default:
		goto f
	case 2:
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if aj < 0 {
		goto P
	}
	ak = aj >> 5
Q:
	if l < ak {
		goto f
	}
	q = y
	goto b
O:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if I < 0 {
		goto R
	}
	J = I >> 5
S:
	if base.B2i32(uint32(J) <= uint32(l))|base.B2i32(l != J-1) != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if I&2 != 0 {
		goto T
	}
	ai = aW
U:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1+ai))))
	if aX != 39 {
		goto f
	}
	q = 0
	goto b
R:
	J = aV
	goto S
T:
	ai = l0 + 74
	goto U
P:
	ak = aY
	goto Q
t:
	am = aZ
	goto u
v:
	ap = a5
	goto w
y:
	switch L {
	case 0:
	default:
		goto g
	case 2:
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if at < 0 {
		goto W
	}
	au = at >> 5
X:
	if n < au {
		goto g
	}
	r = z
	goto c
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if N < 0 {
		goto Y
	}
	O = N >> 5
Z:
	if base.B2i32(uint32(O) <= uint32(n))|base.B2i32(n != O-1) != 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if N&2 != 0 {
		goto aa
	}
	as = a7
ab:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+as))))
	if a8 != 39 {
		goto g
	}
	r = 0
	goto c
Y:
	O = a6
	goto Z
aa:
	as = l0 + 138
	goto ab
W:
	au = a9
	goto X
z:
	aw = ba
	goto A
B:
	az = bg
	goto C
E:
	switch Q {
	case 0:
	default:
		goto h
	case 2:
		goto ac
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aD < 0 {
		goto ad
	}
	aE = aD >> 5
ae:
	if o < aE {
		goto h
	}
	s = A
	goto d
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if R < 0 {
		goto af
	}
	S = R >> 5
ag:
	if base.B2i32(uint32(S) <= uint32(o))|base.B2i32(o != S-1) != 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if R&2 != 0 {
		goto ah
	}
	aC = bi
ai:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1+aC))))
	if bj != 39 {
		goto h
	}
	s = 0
	goto d
af:
	S = bh
	goto ag
ah:
	aC = l0 + 202
	goto ai
ad:
	aE = bk
	goto ae
F:
	aG = bl
	goto G
}
func Fn19313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != d {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if e != 0 {
		goto c
	}
b:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(g)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + l2
a:
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19341(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	var g int64
	d = m.G0
	a = d - 16
	m.G0 = a
	e = 2
	*(*uint16)(unsafe.Add(c, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 8
	*(*int32)(unsafe.Add(c, uint32(l0))) = 23198628
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 55421884
	g = *(*int64)(unsafe.Add(c, uint32(a)+8))
	*(*int64)(unsafe.Add(c, uint32(a))) = g
	m.StepsLeft = b - 1
	Fn17233(m, l0, a)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn19368(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, k, l, e, n, c, f, o, p, q, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+28))
	m.StepsLeft = a - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+32))
	m.StepsLeft = a - 1
	e = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != e {
		goto c
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	c = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+20))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, f, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c + 4
	if g != e {
		c = g
		goto d
	}
	goto b
	goto b
}
func Fn19385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i, j, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		m.StepsLeft = a
		return 1
	}
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return k
	}
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn19407(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55423908
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[188]))) = 55421216
	m.StepsLeft = a - 1
	Fn18834(m, l0+4224)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn19408(m, l0+68)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if e != 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn17082(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19409(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55423908
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[188]))) = 55421216
	m.StepsLeft = a - 1
	Fn18834(m, l0+4224)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn19408(m, l0+68)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if e != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn17095(m, l0)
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
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn17082(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < d {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if c == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+44)))
	if e == 0 {
		goto c
	}
d:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+44)) = uint8(g)
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l1
	m.StepsLeft = a - 1
	Fn19416(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if l1 == f {
		goto a
	}
	goto d
e:
	m.StepsLeft = a
	return
}
func Fn19462(m *base.Module, l0 int32, l1 float64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f int32
	var g float64
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(d)+720))
	if base.F64_eq(l1, g) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(d)+720)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn19416(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn19466(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+60))
	if l1 == f {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn19416(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn19472(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	e = -1
c:
	g = *(*int32)(unsafe.Add(b, uint32(d)+88))
	if e == g {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+88)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn19416(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	e = 1
	goto c
d:
	m.StepsLeft = a
	return
}
func Fn19474(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+88))
	if f == l1 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+88)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn19416(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn19476(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+54)))
	if g == l1&255 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+54)) = uint8(base.B2i32(l1 != e))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	Fn19416(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn19477(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if l1 == f {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn19416(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn19478(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+736))
	if l1 == f {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+736)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn19416(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn19479(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+53)))
	if g == l1&255 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+53)) = uint8(base.B2i32(l1 != e))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	Fn19416(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn19480(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+52)))
	if g == l1&255 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+52)) = uint8(base.B2i32(l1 != e))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	Fn19416(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn19514(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, e, k, l, f, n, o, c int32
	m.StepsLeft = a - 1
	g = Fn17523(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn19515(m, g, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 0 < j {
		c = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+16))
	m.StepsLeft = a - 1
	f = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17593(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 7
	c = 0
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn19518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, f, j, k, g, l, n, c int32
	m.StepsLeft = a - 1
	d = Fn19515(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e < i {
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+16))
	m.StepsLeft = a - 1
	g = m.T0[k].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17593(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 7
	c = 0
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn19535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, f, k, g, h, l int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if c < 0 {
		d = i
	} else {
		d = c >> 5
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if e < 0 {
		f = j
	} else {
		f = e >> 5
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(l2)+4)))
	if g < 0 {
		h = k
	} else {
		h = g >> 5
	}
	m.StepsLeft = a - 1
	Fn17224(m, l0, d, l1, f, l2, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn19560(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	var j int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+32))
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32, int64) int64)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn19644(m, g, j, l2, h+l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn19552(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn19561(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	var k float64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+36))
	m.StepsLeft = a - 1
	k = m.T0[f].(func(*base.Module, int32, float64) float64)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn19645(m, h, k, l2, i+l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn19553(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn19616(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, b, c, f, g, h int32
	var i, d float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b = e + l1<<4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c&-2 == 12 {
		goto a
	}
	d = float64(0)
b:
	return d
a:
	if c != 12 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		h = int32(*(*int16)(unsafe.Add(a, uint32(b)+10)))
		i = *(*float64)(unsafe.Add(a, uint32(g+h<<3)))
		d = i
		goto b
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(b)+10)))
	return base.F64_convert_i32_s(f)
}
func Fn19633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a - 1
	c = Fn17188(m, l0+16, l2)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = l1
	*(*int64)(unsafe.Add(b, uint32(l0)+80)) = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+20)))
	if 32 <= uint32(e) {
		goto c
	}
b:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn19634(m, l0, c, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19662(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	var e, b, c, f, g, h, i, j int64
	var k, d, l int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = base.I64_extend_i32_u(l0)
	if l1&1 != 0 {
		b = e
	} else {
		b = 1
	}
	k = int32(uint32(l1) >> 1)
	if k != 0 {
		d = k
		c = e
		f = b
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = c * c
			if d&1 != 0 {
				h = g
			} else {
				h = 1
			}
			i = h * f
			l = int32(uint32(d)>>1) & 32767
			if l != 0 {
				d = l
				c = g
				f = i
				continue
			}
			break
			break
		}
		j = i
	} else {
		j = b
	}
	m.StepsLeft = a
	return j
}
func Fn19672(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, e int32
	var f, g int64
	m.StepsLeft = c - 1
	b = Fn17080(m, 24)
	a = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 55426940
		f = *(*int64)(unsafe.Add(a, uint32(l0)+4))
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = f
		g = *(*int64)(unsafe.Add(a, uint32(l0)+12))
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(b))) = 55427148
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	} else {
	}
	m.StepsLeft = c
	return b
}
func Fn19706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < e {
		d = l0
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	g = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	c = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < i {
		d = c
		goto a
	}
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j & -9
	d = c
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return 0
}
func Fn19754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, e int32
	c = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f <= 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if l2 == g {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d != 0 {
		goto g
	}
a:
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		c = e
		goto b
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn17339(m, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto f
	}
h:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn19754(m, d, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn19755(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c, j, k, l, n, o, p int32
	_ = n
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if e != 0 {
		goto d
	}
	c = d
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	j = Fn19749(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn17194(m, l0+4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	f = Fn19749(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
		c = i
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn19758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, c, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	d = Fn17310(m, e, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+68))
	c = *(*int32)(unsafe.Add(b, uint32(g)+8))
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(c)+8))
		j = *(*int32)(unsafe.Add(b, uint32(i)+16))
		*(*int32)(unsafe.Add(b, uint32(l0)+80)) = j
		m.StepsLeft = a
		return l0 + 16
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	m.StepsLeft = a
	return c + 24
}
func Fn19779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, i, j, e int32
	if l2 == 0 {
		goto a
	}
	c = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if 0 < f {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+105)))
	if g != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn19779(m, l0, l1, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		c = e
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn17339(m, l1, c, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
}
func Fn19858(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, D, f, d, g, e, s, t, h, u, v, i, j, w, x, y int32
	var z, A, n, E, k, o, B, C, p, F, q, G, H, I, l, J int32
	var r, K, L, N int32
	_, _ = E, H
	c = 0
	D = m.G0
	f = D - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	g = d + 24
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = g + e<<2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if c < t {
		q = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = g + h<<2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < c {
		q = c
		goto a
	}
	if c == t {
		goto c
	}
	if c != v {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	p = u
b:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	q = 1
a:
	if q == 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	J = 0
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+600)) = K
	*(*uint8)(unsafe.Add(a, uint32(r)+656)) = uint8(J)
	L = *(*int32)(unsafe.Add(a, uint32(l)+20))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l+L<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(r)+604)) = N
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	p = s
	goto b
d:
	if e != h {
		goto g
	}
	B = e
h:
	C = (B - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	p = g + C<<2
	goto b
g:
	i = e
	j = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j < i {
		goto j
	}
	w = 0
k:
	x = 2
	y = base.I32_div_s(i+j+w, x)
	z = 127
	A = y & z
	n = *(*int32)(unsafe.Add(a, uint32(g+A<<(uint(x)%32))))
	E = base.B2i32(c < n)
	if c < n {
		goto l
	}
	k = (y + 1) & z
m:
	if c < n {
		goto n
	}
	o = j
o:
	if k != o {
		i = k
		j = o
		goto i
	}
	B = k
	goto h
j:
	w = 128
	goto k
l:
	k = i
	goto m
n:
	o = A
	goto o
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	m.StepsLeft = b - 1
	H = Fn19744(m, G, 0, f+12)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
}
func Fn19883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, b, d, i, e, j, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(g+l1<<3)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if b < 0 {
		d = h
	} else {
		d = b >> 5
	}
	if uint32(c) < uint32(d) {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if b&2 != 0 {
			e = l0 + 14
		} else {
			e = i
		}
		j = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+e))))
		f = j
	} else {
		f = 65535
	}
	return f
}
func Fn19938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aN, s, t, R, aO, S, aP, aQ, T, aR, U, aS, aT, V, aU, W int32
	var aV, aW, X, aX, c, l, d, u, bX, Y, B, C, Z, aY, aa, aZ int32
	var a0, ab, D, ac, E, a1, a2, a3, ad, ae, F, a4, af, a5, a6, ag int32
	var e, n, a7, v, w, ah, a8, ai, a9, ba, aj, bb, ak, bc, bd, al int32
	var be, am, bf, bg, an, bh, f, o, g, x, bY, ao, G, H, ap, bi int32
	var aq, bj, bk, ar, I, as, J, bl, bm, bn, at, au, K, bo, av, bp int32
	var bq, aw, h, p, br, y, z, ax, bs, ay, bt, bu, az, bv, aA, bw int32
	var bx, aB, by, aC, bz, bA, aD, bB, i, q, j, A, bZ, aE, L, N int32
	var aF, bC, aG, bD, bE, aH, O, aI, P, bF, bG, bH, aJ, aK, Q, bI int32
	var aL, bJ, bK, aM, k, r, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55432668
	aN = 4
	s = l0 + aN
	t = l1 + aN
	R = 157
	if (s^t)&3 != 0 {
		goto m
	}
	if t&3 == 0 {
		goto n
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aO)
	if aO == 0 {
		goto o
	}
	bL = 5
	S = l0 + bL
	aP = 156
	aQ = 0
	T = l1 + bL
	if base.B2i32(T&3 == aQ)|0 == aQ {
		goto p
	}
	c = aP
	l = T
	d = S
	u = 1
d:
	if u == 0 {
		ag = d
		goto g
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bX == 0 {
		goto q
	}
	if uint32(c) < 4 {
		D = c
		ac = l
		E = d
		goto h
	}
	Y = c
	B = l
	C = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	aY = -2139062144
	if (16843008-Z|Z)&aY != aY {
		a1 = Y
		a2 = B
		a3 = C
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	aa = 4
	aZ = C + aa
	a0 = B + aa
	ab = Y - aa
	if 3 < uint32(ab) {
		Y = ab
		B = a0
		C = aZ
		goto r
	}
	D = ab
	ac = a0
	E = aZ
h:
	if D == 0 {
		ag = E
		goto g
	}
	a1 = D
	a2 = ac
	a3 = E
s:
	ad = a1
	ae = a2
	F = a3
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a4)
	if a4 == 0 {
		goto u
	}
	af = 1
	a5 = F + af
	a6 = ad - af
	if a6 != 0 {
		ad = a6
		ae = ae + af
		F = a5
		goto t
	}
	ag = a5
g:
	e = 0
	n = ag
a:
	if e != 0 {
		goto v
	}
w:
	a7 = 161
	v = l0 + a7
	w = l1 + a7
	ah = 157
	if (v^w)&3 != 0 {
		goto x
	}
	if w&3 == 0 {
		goto y
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a8)
	if a8 == 0 {
		goto z
	}
	bP = 162
	ai = l0 + bP
	a9 = 156
	ba = 0
	aj = l1 + bP
	if base.B2i32(aj&3 == ba)|0 == ba {
		goto A
	}
	f = a9
	o = aj
	g = ai
	x = 1
e:
	if x == 0 {
		aw = g
		goto i
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bY == 0 {
		goto B
	}
	if uint32(f) < 4 {
		I = f
		as = o
		J = g
		goto j
	}
	ao = f
	G = o
	H = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	bi = -2139062144
	if (16843008-ap|ap)&bi != bi {
		bl = ao
		bm = G
		bn = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap
	aq = 4
	bj = H + aq
	bk = G + aq
	ar = ao - aq
	if 3 < uint32(ar) {
		ao = ar
		G = bk
		H = bj
		goto C
	}
	I = ar
	as = bk
	J = bj
j:
	if I == 0 {
		aw = J
		goto i
	}
	bl = I
	bm = as
	bn = J
D:
	at = bl
	au = bm
	K = bn
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bo)
	if bo == 0 {
		goto F
	}
	av = 1
	bp = K + av
	bq = at - av
	if bq != 0 {
		at = bq
		au = au + av
		K = bp
		goto E
	}
	aw = bp
i:
	h = 0
	p = aw
b:
	if h != 0 {
		goto G
	}
H:
	br = 318
	y = l0 + br
	z = l1 + br
	ax = 157
	if (y^z)&3 != 0 {
		goto I
	}
	if z&3 == 0 {
		goto J
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bs)
	if bs == 0 {
		goto K
	}
	bT = 319
	ay = l0 + bT
	bt = 156
	bu = 0
	az = l1 + bT
	if base.B2i32(az&3 == bu)|0 == bu {
		goto L
	}
	i = bt
	q = az
	j = ay
	A = 1
f:
	if A == 0 {
		aM = j
		goto k
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bZ == 0 {
		goto M
	}
	if uint32(i) < 4 {
		O = i
		aI = q
		P = j
		goto l
	}
	aE = i
	L = q
	N = j
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	bC = -2139062144
	if (16843008-aF|aF)&bC != bC {
		bF = aE
		bG = L
		bH = N
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF
	aG = 4
	bD = N + aG
	bE = L + aG
	aH = aE - aG
	if 3 < uint32(aH) {
		aE = aH
		L = bE
		N = bD
		goto N
	}
	O = aH
	aI = bE
	P = bD
l:
	if O == 0 {
		aM = P
		goto k
	}
	bF = O
	bG = aI
	bH = P
O:
	aJ = bF
	aK = bG
	Q = bH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bI)
	if bI == 0 {
		goto Q
	}
	aL = 1
	bJ = Q + aL
	bK = aJ - aL
	if bK != 0 {
		aJ = bK
		aK = aK + aL
		Q = bJ
		goto P
	}
	aM = bJ
k:
	k = 0
	r = aM
c:
	if k != 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return l0
m:
	D = R
	ac = t
	E = s
	goto h
n:
	c = R
	l = t
	d = s
	u = 1
	goto d
o:
	e = R
	n = s
	goto a
p:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aR)
	if aR == 0 {
		e = aP
		n = S
		goto a
	}
	bM = 6
	U = l0 + bM
	aS = 155
	aT = 0
	V = l1 + bM
	if base.B2i32(V&3 == aT)|0 != aT {
		c = aS
		l = V
		d = U
		u = 1
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aU)
	if aU == 0 {
		e = aS
		n = U
		goto a
	}
	bN = 7
	W = l0 + bN
	aV = 154
	aW = 0
	X = l1 + bN
	if base.B2i32(X&3 == aW)|0 != aW {
		c = aV
		l = X
		d = W
		u = 1
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aX)
	if aX == 0 {
		e = aV
		n = W
		goto a
	}
	bO = 8
	c = 153
	l = l1 + bO
	d = l0 + bO
	u = 1
	goto d
q:
	e = c
	n = d
	goto a
u:
	e = ad
	n = F
	goto a
v:
	base.MemoryFill(m, n, int32(0), e)
	goto w
x:
	I = ah
	as = w
	J = v
	goto j
y:
	f = ah
	o = w
	g = v
	x = 1
	goto e
z:
	h = ah
	p = v
	goto b
A:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bb)
	if bb == 0 {
		h = a9
		p = ai
		goto b
	}
	bQ = 163
	ak = l0 + bQ
	bc = 155
	bd = 0
	al = l1 + bQ
	if base.B2i32(al&3 == bd)|0 != bd {
		f = bc
		o = al
		g = ak
		x = 1
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(be)
	if be == 0 {
		h = bc
		p = ak
		goto b
	}
	bR = 164
	am = l0 + bR
	bf = 154
	bg = 0
	an = l1 + bR
	if base.B2i32(an&3 == bg)|0 != bg {
		f = bf
		o = an
		g = am
		x = 1
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bh)
	if bh == 0 {
		h = bf
		p = am
		goto b
	}
	bS = 165
	f = 153
	o = l1 + bS
	g = l0 + bS
	x = 1
	goto e
B:
	h = f
	p = g
	goto b
F:
	h = at
	p = K
	goto b
G:
	base.MemoryFill(m, p, int32(0), h)
	goto H
I:
	O = ax
	aI = z
	P = y
	goto l
J:
	i = ax
	q = z
	j = y
	A = 1
	goto f
K:
	k = ax
	r = y
	goto c
L:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bv)
	if bv == 0 {
		k = bt
		r = ay
		goto c
	}
	bU = 320
	aA = l0 + bU
	bw = 155
	bx = 0
	aB = l1 + bU
	if base.B2i32(aB&3 == bx)|0 != bx {
		i = bw
		q = aB
		j = aA
		A = 1
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(by)
	if by == 0 {
		k = bw
		r = aA
		goto c
	}
	bV = 321
	aC = l0 + bV
	bz = 154
	bA = 0
	aD = l1 + bV
	if base.B2i32(aD&3 == bA)|0 != bA {
		i = bz
		q = aD
		j = aC
		A = 1
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bB)
	if bB == 0 {
		k = bz
		r = aC
		goto c
	}
	bW = 322
	i = 153
	q = l1 + bW
	j = l0 + bW
	A = 1
	goto f
M:
	k = i
	r = j
	goto c
Q:
	k = aJ
	r = Q
	goto c
R:
	base.MemoryFill(m, r, int32(0), k)
	goto S
}
func Fn19959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, d, k, e, f, l, n int32
	g = l1
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(g)
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if i&1 != 0 {
		j = 2
		*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(j)
	} else {
	}
	d = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if e < d {
		f = k
	} else {
		f = e >> 5
	}
	m.StepsLeft = a - 1
	l = Fn17191(m, l0, d, f, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return l
}
func Fn20022(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_, _, _ = g, i, k
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55434292
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn18109(m, l0+472)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17598(m, l0+452)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn17666(m, l0+44)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn20023(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	_, _, _ = g, i, k
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55434292
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn18109(m, l0+472)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17598(m, l0+452)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn17666(m, l0+44)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn20086(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_, _, _ = c, f, h
	c = 57650888
	d = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(e)
	f = 57650884
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	*(*int32)(unsafe.Add(b, _consts[178])) = 0
	m.StepsLeft = a - 1
	h = Fn20085(m, l0, l0+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[178])) = g
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(d)
	m.StepsLeft = a
	return
}
func Fn20106(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, E, h, F, l, n, o, p, G, q, H, I, r int32
	var i, J, c, d, s, K, j, t, u, L, v, N, w, x, f, g int32
	var y, k, z int32
	var A, O, P int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	m.StepsLeft = b - 1
	Fn18262(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = e + 16
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = e + 48
	p = n << 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if G&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(H+q)))
	r = I
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	c = i
	d = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+s)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	N = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = N
	w = 16
	x = c + w
	if x != i+p {
		c = x
		d = d + w
		goto g
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	goto i
}
func Fn20130(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k int32
	_, _, _ = b, h, j
	m.StepsLeft = a - 1
	b = Fn17525(m, l0+184)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18936(m, l0+160)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18936(m, l0+148)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18834(m, l0+136)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18827(m, l0+112)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn18591(m, l0+28)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn18591(m, l0+16)
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn20201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55441916
	if l4 != 0 {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	return l0
}
func Fn20215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, b int32
	c = 0
	if l0 == l1 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	f = *(*int32)(unsafe.Add(a, uint32(e-d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h-d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != j {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		if k != l {
			b = c
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
			b = base.B2i32(n == o)
		}
	}
	return b
}
func Fn20221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l int32
	if l0 == l1 {
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 4
	d = *(*int32)(unsafe.Add(a, uint32(c-b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f-b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != h {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	return base.B2i32(i == j) & base.B2i32(k == l)
}
func Fn20224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d int32
	_ = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55442048
	m.StepsLeft = b - 1
	c = Fn17188(m, l0+4, l1)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55442156
	m.StepsLeft = b
	return l0
}
func Fn20241(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	_ = f
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55442208
	c = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if base.B2i32(c == d)|base.B2i32(c == l0+88) == d {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55442048
	m.StepsLeft = a - 1
	f = Fn17194(m, l0+4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn17082(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn20245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, e, f, c int32
	var g, d, h float64
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i <= b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if e == 0 {
			c = b
		} else {
			g = *(*float64)(unsafe.Add(a, uint32(e)))
			f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if f == 2 {
				d = g
			} else {
				d = base.F64_sub(g, base.F64_convert_i32_s(l1))
			}
			if f != 0 {
				h = d
			} else {
				h = base.F64_sub(d, base.F64_convert_i32_s(l2))
			}
			*(*float64)(unsafe.Add(a, uint32(l3))) = h
			c = 1
		}
	}
	return c
}
func Fn20309(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, k, l, d, n, e, o, f, p, q, g int32
	_ = i
	h = *(*int32)(unsafe.Add(b, _consts[189]))
	if h == 2 {
		goto a
	}
	i = 57648384
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, _consts[175])))
	if j == c {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(b, _consts[189]))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, _consts[189]))
	if n != 1 {
		e = c
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = *(*int32)(unsafe.Add(b, _consts[190]))
	if f != 0 {
		goto g
	}
	g = 0
h:
	m.StepsLeft = a
	return g
i:
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20308(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, _consts[189])) = 2
	goto a
d:
	m.StepsLeft = a - 1
	Fn17101(m, 28, 10665)
	b = m.M
	a = m.StepsLeft
	k = 1
	*(*uint8)(unsafe.Add(b, _consts[175])) = uint8(k)
	goto e
b:
	goto i
f:
	d = 1
	*(*int32)(unsafe.Add(b, _consts[189])) = d
	e = d
	goto b
c:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	p = Fn17310(m, f, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = p
	goto h
}
func Fn20397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, j, k, d, l, n, o, e int32
	_ = n
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if f&1 != 0 {
		goto c
	}
	g = f & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(g)
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < c {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i <= l1 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j+l1<<2)))
	d = k
a:
	if d == 0 {
		e = c
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if l == 0 {
		e = c
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn17176(m, l2, d+4, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	e = 1
b:
	m.StepsLeft = b
	return e
c:
	g = 2
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn20398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, j, k, d, l, n, o, e int32
	_ = n
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if f&1 != 0 {
		goto c
	}
	g = f & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(g)
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < c {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i <= l1 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j+l1<<2)))
	d = k
a:
	if d == 0 {
		e = c
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if l != 0 {
		e = c
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn17176(m, l2, d+4, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	e = 1
b:
	m.StepsLeft = b
	return e
c:
	g = 2
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn20437(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, b, g, h, i, j, k, e int32
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(c, uint32(l2)))
	if g <= d {
		goto a
	}
	e = d
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	h = *(*int32)(unsafe.Add(c, uint32(l0)))
	i = *(*int32)(unsafe.Add(c, uint32(h)+24))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l1, 0, b+12, b+8, l2)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(c, uint32(b)+8))
		e = base.B2i32(k != 0)
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn20448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		return 1
	}
	f = 0
	if base.B2i32(b == f)|base.B2i32(c == f) != 0 {
		d = e
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if g != h {
			d = e
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)+4))
			j = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if i != j {
				d = e
			} else {
				k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
				l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
				d = base.B2i32(k == l)
			}
		}
	}
	return d
}
func Fn20449(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l, n, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+356))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if d != 0 {
		goto e
	}
b:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	m.StepsLeft = a - 1
	Fn17305(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	m.StepsLeft = a - 1
	Fn17305(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, i, c, d, j, g, k, l, n, e, h, o, b int32
	f = 0
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < i {
		b = f
		goto a
	}
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if j != 0 {
		goto b
	}
	h = d
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 <= o {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	b = c
a:
	return b
b:
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k <= g {
		e = g
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+0)))
	e = n
d:
	if e == 0 {
		b = c
		goto a
	}
	h = e
	goto c
}
func Fn20569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, F, G, H, I, J, o, h, p, K, e, i, q, r int32
	var s, t, u, j, L, N, c, k, l, v, w, O, x, d, y, P int32
	var z, Q, f, n, R, A int32
	var S float64
	var B, T, U, C int64
	D = m.G0
	g = D - 16
	m.G0 = g
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= 0 {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+624))
		if F <= l1 {
			G = *(*int32)(unsafe.Add(a, uint32(l0)+280))
			H = *(*int32)(unsafe.Add(a, uint32(l0)+288))
			I = *(*int32)(unsafe.Add(a, uint32(l0)+292))
			J = *(*int32)(unsafe.Add(a, uint32(l0)+284))
			c = G
			k = H
			l = J
			v = I
			w = 0
		} else {
			o = l1 - 1721424
			m.StepsLeft = b - 1
			S = Fn20206(m, base.F64_add(base.F64_mul(base.F64_convert_i32_s(o), float64(4)), float64(1464)), 1461, g+12)
			a = m.M
			b = m.StepsLeft
			h = base.I32_trunc_sat_f64_s(S)
			p = h - 1
			m.StepsLeft = b - 1
			K = Fn20203(m, p, 4)
			a = m.M
			b = m.StepsLeft
			e = o - K + p*-365
			i = h & 3
			if i != 0 {
				q = 55461184
			} else {
				q = 55461152
			}
			if i != 0 {
				r = 2
			} else {
				r = 1
			}
			if i != 0 {
				s = 59
			} else {
				s = 60
			}
			if s <= e {
				t = r
			} else {
				t = 0
			}
			u = base.I32_div_s((e+t)*12+6, int32(367))
			j = 1
			L = int32(*(*int16)(unsafe.Add(a, uint32(q+u<<(uint(j)%32)))))
			N = *(*int32)(unsafe.Add(a, uint32(l0)+624))
			c = h
			k = e + j
			l = u
			v = e - L + j
			w = base.B2i32(l1 < N)
		}
		O = *(*int32)(unsafe.Add(a, uint32(l0)+640))
		if w|base.B2i32(c != O) == 0 {
			B = base.I64_extend_i32_s(c) - 1
			m.StepsLeft = b - 1
			T = Fn20204(m, B, 400)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			U = Fn20204(m, B, 100)
			a = m.M
			b = m.StepsLeft
			x = k + base.I32_wrap_i64(T-U) + 2
		} else {
			x = k
		}
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
		*(*uint8)(unsafe.Add(a, uint32(l0)+106)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l
		*(*uint8)(unsafe.Add(a, uint32(l0)+127)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
		C = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+148)) = C
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
		y = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+109)) = uint16(y)
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(d)
		*(*int64)(unsafe.Add(a, uint32(l0)+128)) = C
		*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(y)
		P = base.B2i32(0 < c)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
		if 0 < c {
			z = c
		} else {
			z = d - c
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	} else {
	}
	m.G0 = g + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 4294967297
	Q = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(Q)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = 1911
	R = base.B2i32(n < f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	if n < f {
		A = f - n
	} else {
		A = 1912 - f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	m.StepsLeft = b
	return
}
func Fn20580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g, h, e, i, j, k, l, b int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < f {
		b = d
		goto a
	}
	c = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+204)))
	if g <= h {
		goto b
	}
	e = c
c:
	if e == 19 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if k <= 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = l
a:
	return b
b:
	e = 19
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if i <= 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	return j
}
func Fn20634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, i, j, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	g = *(*int32)(unsafe.Add(c, uint32(f)+236))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, b+12)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.G0 = b + 16
	if 0 < j {
		d = 355
	} else {
		d = h
	}
	m.StepsLeft = a
	return d
}
func Fn20653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, g, h, i, j, k, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	d = b + 12
	m.StepsLeft = a - 1
	g = Fn20652(m, l1+1, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn20652(m, l1, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.G0 = b + 16
	if 0 < k {
		goto b
	}
	e = g - i
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	e = 12
	goto c
}
func Fn20696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, O, P, t, Q, R, u, h, i, v, w, e, c, f, j, k int32
	var x, y, l, z, n, o, p, A, d, S, B, C, D, E, F, G int32
	var H, g, q, I, J, K, L, N, T, U, V, W, X, Y, r int32
	_ = S
	s = 0
	O = *(*int32)(unsafe.Add(b, uint32(l2)))
	if s < O {
		r = s
		goto a
	}
	P = 55458704
	t = *(*int32)(unsafe.Add(b, _consts[191]))
	if t == -1 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	u = t
	h = 55458708
	i = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = P + i*384
	w = 0
	e = 24
	c = w
	f = u
	j = h
	k = w
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = base.B2i32(31 < f) << 2
	y = *(*int32)(unsafe.Add(b, uint32(x+(v+k<<5))))
	if y == -1 {
		goto f
	}
	l = 0
	z = y
	n = x + j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0+128+z<<2)))
	if o == 0 {
		goto h
	}
	if l < o {
		goto i
	}
	p = l
j:
	A = *(*int32)(unsafe.Add(b, uint32(n)))
	if A != -1 {
		l = p
		z = A
		n = n + 4
		goto g
	}
	d = p
k:
	S = base.B2i32(c < d)
	if c < d {
		goto l
	}
	B = e
m:
	if c < d {
		goto n
	}
	C = c
o:
	if base.B2i32(f < 32)|base.B2i32(d <= c) != 0 {
		g = B
		q = C
		goto b
	}
	if e == 5 {
		goto p
	}
	D = c
q:
	E = f & 31
	F = base.B2i32(E != 5) | base.B2i32(Q < R)
	if F != 0 {
		goto r
	}
	G = D
s:
	if F != 0 {
		goto t
	}
	H = e
u:
	g = H
	q = G
b:
	I = k + 1
	J = *(*int32)(unsafe.Add(b, uint32(v+I<<5)))
	if J != -1 {
		e = g
		c = q
		f = J
		j = j + 32
		k = I
		goto e
	}
	K = i + 1
	L = *(*int32)(unsafe.Add(b, uint32(K*384)+uint32(_consts[191])))
	if L != -1 {
		goto v
	}
w:
	N = g
x:
	if N == 2 {
		goto y
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	W = *(*int32)(unsafe.Add(b, uint32(V)+136))
	m.StepsLeft = a - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto z
	}
	r = X
a:
	m.StepsLeft = a
	return r
c:
	N = 24
	goto x
f:
	d = 0
	goto k
h:
	g = e
	q = c
	goto b
i:
	p = o
	goto j
l:
	B = f
	goto m
n:
	C = d
	goto o
p:
	D = d
	goto q
r:
	G = d
	goto s
t:
	H = E
	goto u
v:
	if g == 24 {
		u = L
		h = h + 384
		i = K
		goto d
	}
	goto w
y:
	T = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	if T <= 0 {
		r = l1
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a
	return U
z:
	m.StepsLeft = a
	return 0
}
func Fn20833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d, h, i, j, g int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if b < c {
		goto a
	}
	f = b
b:
	d = 0
	if base.B2i32(base.B2i32(e == b)|base.B2i32(e <= f) == d)|base.B2i32(c <= d) == d {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = j
d:
	return g
a:
	f = c
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if h <= 0 {
		g = l1
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	return i
}
func Fn20884(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = d
	c = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+160)) = uint16(c)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55461688
	*(*int32)(unsafe.Add(b, uint32(l0)+156)) = 23198628
	m.StepsLeft = a - 1
	d = Fn17527(m, l0+308)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+516)) = uint16(f)
	*(*int32)(unsafe.Add(b, uint32(l0)+512)) = 23198628
	m.StepsLeft = a - 1
	Fn20878(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn20891(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, f, g, h int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = l0 - 4
	e = *(*int32)(unsafe.Add(c, uint32(d)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn17095(m, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	b = e<<6 + l0 + -64
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	f = Fn17194(m, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l0 != f {
		b = b + -64
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn20907(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l int32
	_ = k
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55463140
	c = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if d != 0 {
		goto e
	}
a:
	m.StepsLeft = a - 1
	k = Fn17194(m, l0+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return l0
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20908(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l, n int32
	_ = k
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55463140
	c = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	k = Fn17194(m, l0+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20947(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, i, j, f, k int32
	c = *(*int32)(unsafe.Add(b, _consts[192]))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto c
	}
	e = c
d:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn17305(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[192]))
	if f != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(b, _consts[192])) = 0
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn17095(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, _consts[192]))
		e = h
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn17095(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20992(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, k, l, n, o, p, e, f, q, g int32
	_ = o
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = 57649444
	i = *(*int32)(unsafe.Add(a, _consts[193]))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[193]))
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if k == 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[193]))
	if n != 0 {
		goto a
	}
	o = 57644176
	p = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, _consts[194])) = d
	*(*int32)(unsafe.Add(a, _consts[195])) = p
	*(*int32)(unsafe.Add(a, _consts[193])) = d
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if e == 0 {
		goto d
	}
	g = e
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(l)
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn20480(m, l0+528, c+12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+736)) = f
		g = f
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn21022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g int32
	var h, c float64
	d = *(*int32)(unsafe.Add(b, uint32(l4)))
	if d <= 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return l2
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	switch e {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a - 1
	Fn21023(m, l0, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	goto c
d:
	h = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	c = h
	goto a
e:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = base.F64_convert_i32_s(f)
	goto a
f:
	m.StepsLeft = a
	return 0
}
func Fn21058(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, d, i, e, j, f, k, g, l, n int32
	_, _, _ = i, j, l
	m.StepsLeft = a - 1
	b = Fn17080(m, 936)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(c, uint32(b))) = 55388472
	if b != l0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(c, uint32(b))) = 55467652
	f = 320
	m.StepsLeft = a - 1
	Fn19053(m, b+f, l0+f)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 728
	m.StepsLeft = a - 1
	l = Fn17530(m, b+g, l0+g)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
d:
	d = 161
	m.StepsLeft = a - 1
	i = Fn24550(m, b+d, l0+d)
	c = m.M
	a = m.StepsLeft
	e = 4
	m.StepsLeft = a - 1
	j = Fn24550(m, b+e, l0+e)
	c = m.M
	a = m.StepsLeft
	goto e
}
func Fn21107(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_, _, _ = c, f, h
	c = 57650888
	d = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(e)
	f = 57650884
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	*(*int32)(unsafe.Add(b, _consts[178])) = 0
	m.StepsLeft = a - 1
	h = Fn21106(m, l0, l0+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[178])) = g
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(d)
	m.StepsLeft = a
	return
}
func Fn21122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, e, c, f, j, k, l, n int32
	_, _ = g, j
	if l2 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = i - 8
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l + 1
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a
	return n
a:
	d = 0
	m.StepsLeft = a - 1
	g = Fn526(m, d, 8759509, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 0
b:
	f = 0
	m.StepsLeft = a - 1
	j = Fn526(m, f, 8763633, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
}
func Fn21123(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e, g, h, i int32
	d = l0 - 8
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4685(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4424(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
}
func Fn21162(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	d = l0 - 8
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0-4))))
	if e != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
a:
	m.StepsLeft = a - 1
	Fn18197(m, l0-16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4415(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn21215(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	_, _ = d, f
	d = 57650888
	e = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	c = 1
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(c)
	f = 57650884
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	*(*int32)(unsafe.Add(b, _consts[178])) = 0
	m.StepsLeft = a - 1
	Fn21213(m, l0, l0+16, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[178])) = g
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(e)
	m.StepsLeft = a
	return
}
func Fn21255(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_, _, _ = c, f, h
	c = 57650888
	d = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(e)
	f = 57650884
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	*(*int32)(unsafe.Add(b, _consts[178])) = 0
	m.StepsLeft = a - 1
	h = Fn21254(m, l0, l0+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[178])) = g
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(d)
	m.StepsLeft = a
	return
}
func Fn21273(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var h, i, b, c, f, g, j, d int32
	h = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+8)))
	if h != 4 {
		d = 0
		goto a
	}
	i = *(*int32)(unsafe.Add(e, uint32(l0)))
	b = -40
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b + 4
	f = 0
	g = base.B2i32(c != f)
	if c == f {
		d = g
		goto a
	}
	j = *(*int32)(unsafe.Add(e, uint32(b)+uint32(_consts[196])))
	if j != i {
		b = c
		goto b
	}
	d = g
a:
	m.StepsLeft = a
	return d
}
func Fn21286(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_, _, _ = c, f, h
	c = 57650888
	d = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(e)
	f = 57650884
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	*(*int32)(unsafe.Add(b, _consts[178])) = 0
	m.StepsLeft = a - 1
	h = Fn21285(m, l0, l0+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[178])) = g
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(d)
	m.StepsLeft = a
	return
}
func Fn21301(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_, _, _ = c, f, h
	c = 57650888
	d = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(e)
	f = 57650884
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	*(*int32)(unsafe.Add(b, _consts[178])) = 0
	m.StepsLeft = a - 1
	h = Fn21302(m, l0, l0+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[178])) = g
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(d)
	m.StepsLeft = a
	return
}
func Fn21343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17340(m, d, l1, l2)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f <= 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+1040))
	if j < c {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17082(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+1040)) = c
	goto e
}
func Fn21349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, e, h, i, f, j, k, l, n, d int32
	c = 0
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+1110)))
	e = l1 - g
	if e < c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+1112))
	if h <= e {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+1104))
	f = *(*int32)(unsafe.Add(b, uint32(i+e<<2)))
	if f == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+16))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = l
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn21350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, e, h, i, f, j, k, l, n, d int32
	c = 0
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+1110)))
	e = l1 - g
	if e < c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+1112))
	if h <= e {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+1104))
	f = *(*int32)(unsafe.Add(b, uint32(i+e<<2)))
	if f == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+20))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = l
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn21391(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h, i int32
	var j int64
	m.StepsLeft = b - 1
	c = Fn17080(m, 20)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55477980
	*(*int32)(unsafe.Add(a, uint32(c))) = 55477928
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	j = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	goto c
}
func Fn21402(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55478116
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55478068
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return l0
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
e:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn21403(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, d, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55478116
	e = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 55478068
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
e:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn21404(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 55478116
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55478068
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto e
	}
a:
	m.StepsLeft = a - 1
	Fn17095(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, j, k, l, e, n, o, p, q int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+16))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l1, l2, l2+k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return p - l2
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn21408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, j, k, l, e, n, o, p, q int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+16))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l1, l2, l2+k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return p - l2
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn21411(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, h, d, b, f, i, j, k, l, n, o, p, q int32
	var e int64
	_, _ = n, p
	g = 0
	h = m.G0
	d = h - 160
	m.G0 = d
	b = d + 8
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(b))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 60
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	m.StepsLeft = c - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, f, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	n = Fn17690(m, l1, k)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	p = Fn17666(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = d + 160
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn21412(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, h, d, b, f, i, j, k, l, n, o, p, q int32
	var e int64
	_, _ = n, p
	g = 0
	h = m.G0
	d = h - 160
	m.G0 = d
	b = d + 8
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(b))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 60
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	m.StepsLeft = c - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, f, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	n = Fn17690(m, l1, k)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	p = Fn17666(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = d + 160
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn21477(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d, j, k, l, n, o int32
	_ = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55479928
	m.StepsLeft = a - 1
	e = Fn17194(m, l0+84)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	n = Fn21521(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return n
	}
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
e:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21496(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	_, _ = g, i
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55480396
	c = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn17194(m, l0+140)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17194(m, l0+76)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn21521(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn21506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, g, d, h int32
	m.StepsLeft = a - 1
	c = Fn17080(m, 80)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	e = Fn21520(m, c, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 55480728
	m.StepsLeft = a - 1
	d = Fn17080(m, 96)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(e)+76)) = d
	goto c
d:
	base.MemoryCopy(m, d, int32(55481008), int32(96))
	goto e
}
func Fn21559(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, c, E, h, F, l, n, o, p, G, q, H, I, r, i int32
	var J, d, e, s, K, j, t, u, L, v, N, w, x, f, g, y int32
	var k, z, A int32
	var B, O, P int64
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5034(m, (C-int32(uint32(D^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	h = c + 16
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = c + 48
	p = n << 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if G&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(H+q)))
	r = I
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 1 {
		goto e
	}
	f = i
	g = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	k = 16
	z = y - k
	if z != 0 {
		f = f + k
		g = g + k
		y = z
		goto f
	}
b:
	if c != 0 {
		goto g
	}
	A = 57650876
h:
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = i
	e = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	K = *(*int32)(unsafe.Add(a, uint32(d+s)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	N = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = N
	w = 16
	x = d + w
	if x != i+p {
		d = x
		e = e + w
		goto i
	}
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	goto k
g:
	A = c
	goto h
}
func Fn21651(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, d, k int32
	m.StepsLeft = a - 1
	c = Fn21652(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+52))
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 4
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = d
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn21721(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i, j int32
	c = l0 - 8
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = f + 1
	d = *(*int32)(unsafe.Add(b, uint32(l0+-64)))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0-60)))
	if e != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn18197(m, l0-16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4415(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn19126(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn19126(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21737(m *base.Module, l0 int32, l1 int32) {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	e := m.M
	var B, j, C, D, E, d, F, n, G, H, I, k, g, b, a, h int32
	var o, J, p, q, r int32
	var s, t, u, v, w, x, y, z, A, c, l, f float64
	B = m.G0
	j = B - 16
	m.G0 = j
	m.StepsLeft = i - 1
	Fn18197(m, 0)
	e = m.M
	i = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = i - 1
	D = Fn21730(m, l0, j+12)
	e = m.M
	i = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if D == -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(e, uint32(j)+12))
	s = float64(-1.23456789e+08)
	if uint32(d) <= 55295 {
		goto g
	}
	if uint32(d) <= 65535 {
		goto h
	}
	if 1114111 < uint32(d) {
		k = 4876
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(e, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[197]))))
	I = int32(*(*uint16)(unsafe.Add(e, uint32(int32(uint32(d)>>4)&126+H<<1)+uint32(_consts[198]))))
	k = d&31 + I<<2
c:
	g = int32(*(*uint16)(unsafe.Add(e, uint32(k<<1)+uint32(_consts[198]))))
	b = int32(uint32(g) >> 6)
	if b == 0 {
		l = s
		goto d
	}
	if uint32(g) <= 703 {
		goto i
	}
	if uint32(g) <= 1343 {
		goto j
	}
	if uint32(g) <= 11263 {
		goto k
	}
	if uint32(g) <= 30719 {
		goto l
	}
	if uint32(g) <= 49151 {
		goto m
	}
	if uint32(g) <= 51455 {
		goto n
	}
	if uint32(g) <= 52991 {
		goto o
	}
	if 54015 < uint32(g) {
		l = s
		goto d
	}
	q = 1
	l = base.F64_div(base.F64_convert_i32_u(b<<(uint(q)%32)&6|q), base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(b-828)>>2))%32)))
d:
	f = l
a:
	*(*float64)(unsafe.Add(e, uint32(l1))) = f
	r = 5
p:
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = r
	m.G0 = j + 16
	m.StepsLeft = i
	return
e:
	m.StepsLeft = i
	return
f:
	r = 1
	goto p
g:
	F = int32(*(*uint16)(unsafe.Add(e, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[198]))))
	k = d&31 + F<<2
	goto c
h:
	if uint32(d) < 56320 {
		goto q
	}
	n = 0
r:
	G = int32(*(*uint16)(unsafe.Add(e, uint32(int32(uint32(d)>>4)&268435454+n)+uint32(_consts[198]))))
	k = d&31 + G<<2
	goto c
q:
	n = 640
	goto r
i:
	f = base.F64_convert_i32_u(b - 1)
	goto a
j:
	f = base.F64_convert_i32_u(b - 11)
	goto a
k:
	f = base.F64_convert_i32_u(b - 21)
	goto a
l:
	f = base.F64_div(base.F64_convert_i32_s(int32(uint32(b)>>4)-12), base.F64_convert_i32_u(b&15+1))
	goto a
m:
	t = base.F64_convert_i32_u(int32(uint32(b)>>5) - 14)
	a = b & 31
	if uint32(a) < 2 {
		goto s
	}
	u = base.F64_mul(t, float64(10000))
	if uint32(a) < 6 {
		c = u
		h = a - 2
		goto b
	}
	v = base.F64_mul(u, float64(10000))
	if uint32(a) < 10 {
		c = v
		h = a - 6
		goto b
	}
	w = base.F64_mul(v, float64(10000))
	if uint32(a) < 14 {
		c = w
		h = a - 10
		goto b
	}
	x = base.F64_mul(w, float64(10000))
	if uint32(a) < 18 {
		c = x
		h = a - 14
		goto b
	}
	y = base.F64_mul(x, float64(10000))
	if uint32(a) < 22 {
		c = y
		h = a - 18
		goto b
	}
	z = base.F64_mul(y, float64(10000))
	if uint32(a) < 26 {
		c = z
		h = a - 22
		goto b
	}
	A = base.F64_mul(z, float64(10000))
	if uint32(a) < 30 {
		c = A
		h = a - 26
		goto b
	}
	c = base.F64_mul(A, float64(10000))
	h = a - 30
b:
	switch h - 1 {
	case 0:
	case 1:
		goto t
	case 2:
		goto u
	default:
		l = c
		goto d
	}
	f = base.F64_mul(c, float64(10))
	goto a
t:
	f = base.F64_mul(c, float64(100))
	goto a
u:
	f = base.F64_mul(c, float64(1000))
	goto a
s:
	c = t
	h = a + 2
	goto b
n:
	o = 2
	J = *(*int32)(unsafe.Add(e, uint32(b&3<<(uint(o)%32))+uint32(_consts[199])))
	f = base.F64_convert_i32_u(J * (int32(uint32(b)>>(uint(o)%32)) - 191))
	goto a
o:
	p = 1
	f = base.F64_div(base.F64_convert_i32_u(b<<(uint(p)%32)&6|p), base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(b-804)>>2))%32)))
	goto a
}
func Fn21740(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, e, k, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn18197(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn21730(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(d) < 1114112 {
		goto c
	}
	e = d
d:
	m.StepsLeft = a - 1
	k = Fn17631(m, 55202028, e)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	f = 4
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	f = 1
	goto e
c:
	e = int32(uint32(d) >> 4)
	goto d
}
func Fn21774(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, j, d, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	Fn18197(m, 0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn21730(m, l0, b+12)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if base.B2i32(uint32(d) < 160)&base.B2i32(uint32(d-127) < 4294967201) != 0 {
		goto c
	}
	e = 2
d:
	f = e
e:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = f
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	f = 1
	goto e
c:
	e = 3
	goto d
}
func Fn21783(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, d, i, j, k, a, l, f, n, o, p, e, q, g int32
	h = m.G0
	d = h - 16
	m.G0 = d
	m.StepsLeft = c - 1
	Fn18197(m, 0)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	j = Fn21730(m, l0, d+12)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		e = 3796
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[200]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[201]))))
	e = a&31 + p<<2
a:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[201]))))
	*(*int32)(unsafe.Add(b, uint32(l1))) = q & 31
	g = 4
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	g = 1
	goto f
d:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[201]))))
	e = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto g
	}
	f = 0
h:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+f)+uint32(_consts[201]))))
	e = a&31 + n<<2
	goto a
g:
	f = 640
	goto h
}
func Fn21784(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, d, i, j, k, a, l, f, n, o, p, e, q, g int32
	h = m.G0
	d = h - 16
	m.G0 = d
	m.StepsLeft = c - 1
	Fn18197(m, 0)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	j = Fn21730(m, l0, d+12)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(d)+12))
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
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[197]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[198]))))
	e = a&31 + p<<2
a:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[198]))))
	*(*int32)(unsafe.Add(b, uint32(l1))) = q & 31
	g = 4
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	g = 1
	goto f
d:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[198]))))
	e = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto g
	}
	f = 0
h:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+f)+uint32(_consts[198]))))
	e = a&31 + n<<2
	goto a
g:
	f = 640
	goto h
}
func Fn21785(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn18197(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn21730(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	j = Fn17855(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	d = 4
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	d = 1
	goto c
}
func Fn21786(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, d, l, n, o, a, p, f, q, r, s, e, g, h, i, j int32
	k = m.G0
	d = k - 16
	m.G0 = d
	m.StepsLeft = c - 1
	Fn18197(m, 0)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	n = Fn21730(m, l0, d+12)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(d)+12))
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
	r = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[197]))))
	s = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+r<<1)+uint32(_consts[198]))))
	e = a&31 + s<<2
a:
	g = 1
	h = int32(*(*uint16)(unsafe.Add(b, uint32(e<<(uint(g)%32))+uint32(_consts[198]))))
	if 704 <= uint32(h) {
		goto f
	}
	i = int32(uint32(h)>>6) - g
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	j = 4
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	j = 1
	goto h
d:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[198]))))
	e = a&31 + p<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	f = 0
j:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+f)+uint32(_consts[198]))))
	e = a&31 + q<<2
	goto a
i:
	f = 640
	goto j
f:
	i = -1
	goto g
}
func Fn21817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, d, e, h, i int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	m.StepsLeft = a - 1
	Fn21601(m, l0, l1, l2, b+12)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = -1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d + 1
	m.StepsLeft = a - 1
	h = Fn21604(m, l0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		d = e
		goto b
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn21860(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, h, b, f, i, j, d, k, l, n, g int32
	e = 0
	h = m.G0
	b = h - 176
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	f = b + 16
	m.StepsLeft = a - 1
	i = Fn17584(m, l0, f, 157, b+12)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	k = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if base.B2i32(i <= d)|base.B2i32(d < k) == d {
		goto b
	}
	g = e
c:
	m.G0 = b + 176
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	l = Fn5043(m, f)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto c
}
func Fn21922(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j int32
	_ = i
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 0
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+30)))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = g << 16
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	i = m.T0[c].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var b, c, d, e, f int32
	b = l2
	c = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b <= c {
		goto b
	}
	d = (b + c) >> 1
	e = l1 + d<<2
	f = int32(*(*uint16)(unsafe.Add(g, uint32(e))))
	if uint32(l0) < uint32(f) {
		goto c
	}
	if uint32(f) < uint32(l0) {
		goto d
	}
	m.StepsLeft = a
	return e + 2
b:
	m.StepsLeft = a
	return 0
c:
	b = d
	goto a
d:
	c = d + 1
	goto a
}
func Fn22023(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, k, c, f, l, n, o, d int32
	_ = n
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if g&15 != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == c {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	n = m.T0[f].(func(*base.Module, int32) int32)(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = c
a:
	m.StepsLeft = a
	return d
c:
	e = -1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		d = e
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn22032(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, k, c, f, l, n, o, d int32
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if g&15 != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == c {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	n = m.T0[f].(func(*base.Module, int32) int32)(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
a:
	m.StepsLeft = a
	return d
c:
	e = -1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		d = e
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn22038(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, e, f, g, h, i, k, l, j, n, o, d, p, q, r, s int32
	_ = p
	a = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if a != 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	r = Fn22025(m, l0)
	b = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = c
	return r
c:
	e = 0
	f = 1
	g = 92
	if base.B2i32(f|(base.B2i32(a == g)|base.B2i32(a == 39)|(base.B2i32(a == 34)|base.B2i32(uint32(g) < uint32(a-33)))) == e)|(base.B2i32(f|base.B2i32(25 < uint32(a&-33-65)) == e)|base.B2i32(f|base.B2i32(9 < uint32(a-48)) == e)) == e {
		goto e
	}
	d = a + 65248
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 14055
	m.StepsLeft = c - 1
	p = Fn22037(m, d, l0)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 14056
	goto d
e:
	if 1|base.B2i32(a != 32) == 0 {
		goto f
	}
	h = a - 65377
	i = base.B2i32(62 < uint32(h))
	if i|0 == 0 {
		goto g
	}
	if i|1 == 0 {
		goto h
	}
	j = base.B2i32(62 < uint32(h))
	if j|0 == 0 {
		goto i
	}
	if j|1 != 0 {
		goto j
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))))
	d = o | 12288
	goto a
f:
	d = 12288
	goto a
j:
	d = a
	goto a
g:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a-65376)+uint32(_consts[202]))))
	d = k | 12288
	goto a
h:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a-65376)+uint32(_consts[203]))))
	d = l | 12288
	goto a
i:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))))
	d = n | 12288
	goto a
b:
	m.StepsLeft = c
	return 0
}
func Fn22048(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, j, k, c, f, l, n, o, d int32
	_ = n
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 17 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == c {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	n = m.T0[f].(func(*base.Module, int32) int32)(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = c
a:
	m.StepsLeft = a
	return d
c:
	e = -1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		d = e
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn22050(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, i, j, k, l, n, o, e, c int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+29)))
	if f != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = e
	c = e
a:
	m.StepsLeft = a
	return c
c:
	d = -1
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 126, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i < 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 125, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n < 0 {
		c = d
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn22072(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	a = l0 - 33
	if int32(1)<<(uint(a)%32)&-1140850113 != 0 {
		goto a
	}
	b = 0
b:
	if b != 0 {
		goto c
	}
	c = l0 - 91
	if base.B2i32(uint32(c) <= 5)&base.B2i32(c != 1)|base.B2i32(uint32(l0-123) < 3) == 0 {
		return 0
	}
c:
	return 1
a:
	b = base.B2i32(uint32(a) <= 31)
	goto b
}
func Fn22158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, d, g, e int32
	c = l0&16777215<<2 + 56234436
	b = l1
	d = int32(uint32(l0) >> 24)
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			g = *(*int32)(unsafe.Add(f, uint32(c)))
			*(*int32)(unsafe.Add(f, uint32(b))) = g
			e = 4
			c = c + e
			b = b + e
			d = d - 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return b
}
func Fn22159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, n, o, e, f, k, i, p, q, r, s, g, h, l, j int32
	var t, u int32
	if l1 == 0 {
		goto a
	}
	c = l1 - 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(l0) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	n = int32(*(*uint16)(unsafe.Add(b, _consts[206])))
	o = int32(*(*uint16)(unsafe.Add(b, _consts[207])))
	e = n - 1
	f = o
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e < f {
		goto c
	}
	k = int32(uint32(e+f) >> 1)
	i = k & 2147483646
	p = *(*int32)(unsafe.Add(b, uint32(k<<2|4)+uint32(_consts[208])))
	if uint32(p) < uint32(d) {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[208])))
	if uint32(q) <= uint32(d) {
		goto c
	}
	e = i - 2
	goto b
a:
	m.StepsLeft = a
	return 0
h:
	if f <= e {
		goto i
	}
	r = int32(*(*uint16)(unsafe.Add(b, _consts[209])))
	s = int32(*(*uint16)(unsafe.Add(b, _consts[206])))
	g = r - 1
	h = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < h {
		goto e
	}
	l = int32(uint32(g+h) >> 1)
	j = l & 2147483646
	t = *(*int32)(unsafe.Add(b, uint32(l<<2|4)+uint32(_consts[208])))
	if uint32(t) < uint32(d) {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[208])))
	if uint32(u) <= uint32(d) {
		goto e
	}
	g = j - 2
	goto d
c:
	goto h
g:
	f = i + 2
	goto b
i:
	m.StepsLeft = a
	return 1
k:
	if h <= g {
		c = c - 4
		goto f
	}
	goto a
e:
	goto k
j:
	h = j + 2
	goto d
}
func Fn22182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, e, f, b int32
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto c
	}
	d = 2
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e&d != 0 {
		b = d
		goto b
	}
	f = 4
	if e&f != 0 {
		b = f
		goto b
	}
a:
	b = 1
b:
	return b
c:
	if l0 == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	return h
}
func Fn22205(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	switch l0 + 4 {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3:
		goto d
	default:
	}
	if l0 == -16 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn4529(m, 8536127, 0)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn700(m, 3, 8987776, 0)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	b = 0
	m.StepsLeft = a - 1
	Fn24281(m, b, 2, 8536578, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn22227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k int32
	if l4 == 1 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[210])))
	m.StepsLeft = a - 1
	c = Fn22228(m, l0, l1, l3, l4, g, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		e = c
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	Fn24281(m, d, 2, 8655489, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	j = Fn22226(m, l0, l1, l2, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
c:
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	e = f
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn22285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, e, j, k, f int32
	g = *(*int32)(unsafe.Add(b, _consts[211]))
	if l2 != 0 {
		goto a
	}
	c = g
b:
	h = *(*int32)(unsafe.Add(b, _consts[212]))
	if l2 != 0 {
		goto c
	}
	d = h
d:
	if d == 1 {
		goto e
	}
f:
	e = 0
	m.StepsLeft = a - 1
	j = Fn22228(m, l0, l1, c, d, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	f = j
h:
	m.StepsLeft = a
	return f
a:
	c = l2
	goto b
c:
	d = l3
	goto d
e:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i == 56190080 {
		f = 0
		goto h
	}
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn22290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, k, e, l int32
	_ = h
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	c = Fn4822(m, d+16, f, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn4592(m, l3, c, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn22302(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, d, f, i, j, g, k, l, n, o int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = e - 56
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if f&33554432 != 0 {
		goto b
	}
	if f&16777216 != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	g = base.B2i32(j == 8)
d:
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn22304(m, e, 0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	d = i - 56
	goto a
c:
	g = 1
	goto d
e:
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4525(m, 0, 8793731, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
f:
	m.StepsLeft = a
	return
}
func Fn22306(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn730(m, e, 8389957, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn22307(m, 0, h, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22317(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	g = Fn730(m, f, 8627461, a)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*uint16)(unsafe.Add(c, uint32(e-32))) = uint16(i)
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn22390(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = i - 88
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn22391(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	n = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if n&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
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
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8777378, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 6
	goto e
}
func Fn22395(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, j, e, k, c, l, n, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = i - 88
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+80))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto e
	}
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
g:
	m.StepsLeft = b
	return
b:
	e = 0
	m.StepsLeft = b - 1
	Fn4525(m, e, 8777378, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	goto d
e:
	f = 6
	goto f
}
func Fn22404(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn22405(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn22406(m, e, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8777378, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22411(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn22412(m, e, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn22406(m, e, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8777378, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22412(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, e, h, c, i, j, k, l int32
	if l1 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d != 0 {
		c = d
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4525(m, e, 8737442, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	i = *(*int32)(unsafe.Add(b, uint32(c)+64))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = l + 1
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn22407(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		c = g
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn22413(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, e, j, f, k, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	c = l0 + 16
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if i == -1 {
		goto c
	}
	f = d - 120
	m.StepsLeft = a - 1
	Fn22405(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn22414(m, c, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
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
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4525(m, e, 8777378, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22415(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, e, j, f, k, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	c = l0 + 16
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if i == -1 {
		goto c
	}
	f = d - 120
	m.StepsLeft = a - 1
	Fn22412(m, f, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn22414(m, c, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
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
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4525(m, e, 8777378, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22436(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn22405(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c-40)))
	m.StepsLeft = a - 1
	Fn22437(m, e, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8777378, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22443(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn22405(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c-16)))
	m.StepsLeft = a - 1
	Fn4621(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn22444(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8777378, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22445(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c-40)))
	if j&65536 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8777378, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	e = 3
	goto d
}
func Fn22461(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if i == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c-96)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+64))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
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
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8777378, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 2
	goto e
}
func Fn22464(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if h == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c-96)))
	j = *(*int32)(unsafe.Add(b, uint32(e)+64))
	k = *(*int32)(unsafe.Add(b, uint32(j)+16))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8777378, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22473(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i, j, k, l, n, o, p int32
	_ = o
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	i = *(*int32)(unsafe.Add(b, uint32(d)+64))
	j = *(*int32)(unsafe.Add(b, uint32(i)+16))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn22472(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
e:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	o = Fn22406(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)+64))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn22482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, j, d, k, l, n, o, e int32
	_ = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if i|base.B2i32(c == 0) != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	n = Fn4606(m, l, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
e:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
b:
	e = 2
	goto e
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	goto d
}
func Fn22495(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, l, h, E, n, o, p, q, F, r, G, H, s int32
	var i, I, c, d, t, J, j, u, v, K, w, L, x, y, f, g int32
	var z, k, A int32
	var N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (B-int32(uint32(C^-1)>>30)&1)<<4+168)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 120
	base.MemoryFill(m, e, int32(0), l)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = -1
	h = e + l
	m.StepsLeft = b - 1
	Fn4411(m, h, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = e + 152
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = i
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	k = 16
	A = z - k
	if A != 0 {
		f = f + k
		g = g + k
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	c = i
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = L
	x = 16
	y = c + x
	if y != i+q {
		c = y
		d = d + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn22501(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, d, h, e, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(c-88)))
	g = *(*int32)(unsafe.Add(a, uint32(c-84)))
	d = *(*int32)(unsafe.Add(a, uint32(f+g*40)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e != 0 {
		m.StepsLeft = b - 1
		m.T0[e].(func(*base.Module, int32, int32))(m, d, l1)
		a = m.M
		b = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b
	return
}
func Fn22508(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, f, i, d, j, k, l int32
	_ = j
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if e == 0 {
		goto c
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c-4120))) = d
	m.StepsLeft = a - 1
	j = Fn3193(m, e, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn22509(m, c-4168)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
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
c:
	f = 0
	m.StepsLeft = a - 1
	Fn4525(m, f, 8754959, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22510(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c-4120)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8754959, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn22511(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8754959, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn22532(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn730(m, e, 8861141, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn22533(m, h-4168, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, f, n, c, d, h, o, i, p, q, r, e, g, j, s int32
	var t, u int32
	m.StepsLeft = a - 1
	k = Fn22581(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+24)))
	if base.B2i32(n&4 == 0)|f != 0 {
		goto e
	}
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h == c {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	i = 9
	if o&i != i {
		e = c
		goto b
	}
	switch h - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		e = c
	}
b:
	g = e
c:
	if g != 0 {
		goto i
	}
	j = 0
j:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn22573(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn22581(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto d
e:
	j = f
	goto j
f:
	g = 1
	goto c
h:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if q != 13 {
		e = c
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	e = base.B2i32(r == 10)
	goto b
g:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	g = base.B2i32(p == 10)
	goto c
}
func Fn22654(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 1
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn730(m, e, 8617561, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f != -1 {
		h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
		i = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*int32)(unsafe.Add(c, uint32(h-12))) = i
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn22680(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	f = Fn730(m, e, 8389957, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h-24)))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn22681(m, i, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e int32
	c = -1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	if l1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
b:
	e = 0
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	d = Fn5048(m, l1, 16, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d == 0 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn22743(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn730(m, e, 8389957, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn22744(m, h-16, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5015(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn117(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 56310704
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4525(m, e, 8736461, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn22747(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, f, h, d, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[213]))
	if c == e {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+248))
	f = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if e == h {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn3260(m, f, l0, c, d, 1, l1, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn22744(m, l0-16, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn22765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, e, h, i, j, f int32
	_ = i
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if d&1 != 0 {
		goto a
	}
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(d&2 == c) != 0 {
		f = c
		goto b
	}
	e = 8979475
c:
	h = *(*int32)(unsafe.Add(b, _consts[214]))
	m.StepsLeft = a - 1
	i = Fn526(m, h, e, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	f = -1
b:
	m.StepsLeft = a
	return f
a:
	e = 8979270
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn22809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	m.StepsLeft = a - 1
	c = Fn5010(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	e = Fn5042(m, 64, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = 64
		*(*int32)(unsafe.Add(b, uint32(c))) = e
		*(*int32)(unsafe.Add(b, uint32(c)+28)) = l3
		*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn22816(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, i, j, h, k, e, l, n, o, p, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	g = f - 16
	m.StepsLeft = a - 1
	i = Fn22765(m, g, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	k = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if k == 0 {
		c = d
		goto a
	}
	e = l0 + 80
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if l != 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	o = *(*int32)(unsafe.Add(b, uint32(f-12)))
	m.StepsLeft = a - 1
	Fn22775(m, e, n, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = e
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn22819(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i int32
	_ = h
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if f&64 != 0 {
		d = 6
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l1)))
		*(*int32)(unsafe.Add(b, uint32(l1))) = g + 1
		d = 262
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	h = Fn4591(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn22880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, f, g, h, e, i, j, n, k, o, p, q int32
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if l != 11 {
		goto a
	}
	c = l1 + 16
	d = 8651989
	f = 11
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if g == h {
		goto d
	}
	j = g - h
e:
	if j != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if n == 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn4525(m, k, 8400155, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a - 1
	p = Fn4463(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a
	return p
d:
	e = 1
	i = f - e
	if i != 0 {
		c = c + e
		d = d + e
		f = i
		goto c
	}
	j = 0
	goto e
b:
	m.StepsLeft = a
	return 0
}
func Fn22981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_, _ = f, j
	m.StepsLeft = a - 1
	c = Fn4556(m, 57530296, 8571243, 3)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	d = *(*int32)(unsafe.Add(b, _consts[215]))
	e = *(*int32)(unsafe.Add(b, _consts[216]))
	m.StepsLeft = a - 1
	f = Fn4616(m, 57652848, d, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, _consts[215]))
	i = *(*int32)(unsafe.Add(b, _consts[216]))
	m.StepsLeft = a - 1
	j = Fn4616(m, 57652804, h, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn23002(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, e, c int32
	d = -1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	if f != 0 {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+237)))
	if g&1 != 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn4614(m, 57653052, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		c = d
		goto a
	}
	*(*int64)(unsafe.Add(b, _consts[217])) = 0
	e = 0
	*(*int32)(unsafe.Add(b, _consts[218])) = e
	c = e
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn23086(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, i, c, j, e, k, l, n, o int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(d)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	c = *(*int32)(unsafe.Add(b, uint32(d-i)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c)+236)))
	o = n | 16
	*(*uint16)(unsafe.Add(b, uint32(c)+236)) = uint16(o)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, _consts[219]))
	e = 0
	m.StepsLeft = a - 1
	k = Fn547(m, j, e, 8461540, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn23244(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l int32
	_ = i
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f-32)))
	c = *(*int32)(unsafe.Add(b, uint32(g)+48))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, _consts[220]))
	m.StepsLeft = a - 1
	i = Fn526(m, h, 8534179, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn23253(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var q, r, j, b, s, k, l, n, d, e, f, g, t, u, o, p int32
	var h, i int32
	q = *(*int32)(unsafe.Add(a, _consts[221]))
	if l0 != q {
		i = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	j = *(*int32)(unsafe.Add(a, uint32(r)+100))
	b = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != s {
		i = 0
		goto a
	}
	k = 16
	l = l1 + k
	n = j + k
	if l == n {
		goto c
	}
	d = l
	e = n
	f = b
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f == 0 {
		goto e
	}
	g = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))))
	if o == p {
		d = d + g
		e = e + g
		f = f - g
		goto d
	}
	h = o - p
b:
	i = base.B2i32(h == 0)
a:
	m.StepsLeft = c
	return i
c:
	h = 0
	goto b
e:
	h = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto b
}
func Fn23255(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i int32
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+6)))
	if e&4 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	d = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn4477(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
}
func Fn23549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, d, j, f, u, v, w, x, k, i, y, z, A, l, B int32
	var n, c, g, C, D, E, o, F, G, p, H, I, h, q, J, r int32
	var s int32
	e = 0
	t = m.G0
	d = t - 4240
	m.G0 = d
	j = 144
	base.MemoryFill(m, d, e, j)
	f = d + j
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(v) {
		h = e
	} else {
		m.StepsLeft = b - 1
		w = Fn23567(m, l1)
		a = m.M
		b = m.StepsLeft
		if w == -1 {
			h = e
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			i = *(*int32)(unsafe.Add(a, uint32(k)+12))
			y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(x+(i+y<<1)-4086) < 4294963199 {
				h = e
			} else {
				if i != 0 {
					base.MemoryCopy(m, f, k+16, i)
				} else {
				}
				z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				l = f + A
				B = 47
				*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(B)
				n = l1 + 16
				c = l + 6
				g = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					if g < C {
						D = int32(*(*uint8)(unsafe.Add(a, uint32(g+n))))
						E = 47
						*(*uint8)(unsafe.Add(a, uint32(c-4))) = uint8(E)
						*(*uint8)(unsafe.Add(a, uint32(c-5))) = uint8(D)
						c = c + 2
						g = g + 1
						continue
					}
					break
					break
				}
				o = c - 5
				F = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
				*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(F)
				G = *(*int32)(unsafe.Add(a, _consts[223]))
				*(*int32)(unsafe.Add(a, uint32(o))) = G
				p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				if p != 0 {
					base.MemoryCopy(m, c, n, p)
				} else {
				}
				H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				I = 0
				*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(I)
				h = f
			}
		}
	}
	if h != 0 {
		q = 0
		m.StepsLeft = b - 1
		J = Fn24833(m, f, d, q)
		a = m.M
		b = m.StepsLeft
		if J != 0 {
			r = -1
		} else {
			r = q
		}
		s = r
	} else {
		s = -1
	}
	m.G0 = d + 4240
	m.StepsLeft = b
	return s
}
func Fn23577(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, l, i, n, j, c, d, k, s, t, o, p, q, f, g int32
	var u, v, w, r int32
	e = -128
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[224])))
	if h != 0 {
		goto g
	}
h:
	e = e + 4
	goto e
i:
	m.StepsLeft = a
	return r
b:
	goto i
f:
	r = 0
	goto b
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	i = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if n == i {
		f = l
		g = i
		goto a
	}
	j = l0 + 1
	c = l
	d = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 0 {
		goto k
	}
	if d == k {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn24442(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn24442(m, k)
	b = m.M
	a = m.StepsLeft
	if s == t {
		goto c
	}
	f = c
	g = d
a:
	m.StepsLeft = a - 1
	u = Fn24442(m, g)
	b = m.M
	a = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	w = Fn24442(m, v)
	b = m.M
	a = m.StepsLeft
	if u-w == 0 {
		r = h
		goto b
	}
	goto h
d:
	f = p
	g = i
	goto a
k:
	f = c
	g = d
	goto a
c:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q != 0 {
		j = j + o
		c = p
		d = q
		goto j
	}
	goto d
	goto d
}
func Fn23621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c int32
	m.StepsLeft = a - 1
	Fn335(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[225])) = 0
	e = *(*int32)(unsafe.Add(b, _consts[226]))
	if e == 15318 {
		*(*int32)(unsafe.Add(b, _consts[226])) = 0
	} else {
	}
	c = 0
	*(*int32)(unsafe.Add(b, _consts[227])) = c
	base.MemoryFill(m, int32(57526344), c, int32(120))
	m.StepsLeft = a
	return c
}
func Fn23635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, f, g, k, t, c, u, l, n, h, i, o, p, v, w, q int32
	var d, r, e, s int32
	j = -1
	f = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = j + 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if uint32(k) <= uint32(g) {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	c = *(*int32)(unsafe.Add(b, uint32(t+f)))
	if c == l1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if u&1 != 0 {
		goto d
	}
	q = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(d == l1)
	if d == l1 {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto e
	}
	e = r
a:
	s = e
f:
	if s == 0 {
		j = g
		f = f + 4
		goto c
	}
b:
	m.StepsLeft = a
	return base.B2i32(uint32(g) < uint32(k))
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+272))
	if l == 0 {
		goto g
	}
	n = l + 1
	h = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = n - 1
	o = 0
	p = base.B2i32(i != o)
	if i == o {
		e = p
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+288))
	w = *(*int32)(unsafe.Add(b, uint32(v+h)))
	if w != l1 {
		n = i
		h = h + 4
		goto h
	}
	e = p
	goto a
g:
	s = 0
	goto f
}
func Fn23660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, k, l, E, n, o, p, q, F, r, G, H, s int32
	var h, I, c, d, t, J, i, u, v, K, w, L, x, y, f, g int32
	var z, j, A int32
	var N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn5034(m, (B-int32(uint32(C^-1)>>30)&1)<<4+120)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 72
	base.MemoryFill(m, e, int32(0), k)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l1
	l = e + k
	m.StepsLeft = b - 1
	Fn4411(m, l, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = e + 104
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = h
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	j = 16
	A = z - j
	if A != 0 {
		f = f + j
		g = g + j
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	c = h
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+t)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = L
	x = 16
	y = c + x
	if y != h+q {
		c = y
		d = d + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	goto i
}
func Fn23710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, i, d, e, f, j, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	i = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if i&64 != 0 {
		d = 6
	} else {
		d = 262
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	e = 0
	m.StepsLeft = a - 1
	f = Fn23720(m, l0, b, l2, e, e)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	if f == 57623520 {
		g = 57623504
	} else {
		g = f
	}
	m.StepsLeft = a
	return g
}
func Fn23713(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	m.StepsLeft = a - 1
	Fn4415(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23696(m, l0-72)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+-64)))
	if c == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4620(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn23721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, r, h, s, e, l, t, n, u, o, v, f, i, j, k int32
	var p, w, q, d, x int32
	g = l2 + 16
	c = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if h == 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
h:
	if s != 0 {
		goto i
	}
	n = 8
j:
	u = *(*int32)(unsafe.Add(b, uint32(e+n)))
	if h != 0 {
		goto k
	}
	o = 0
l:
	m.StepsLeft = a - 1
	v = Fn5081(m, u, o)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		f = 1
		goto b
	}
g:
	f = 0
b:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if i == g {
		goto m
	}
	if i == 0 {
		goto n
	}
	if g == 0 {
		goto o
	}
	j = i
	k = g
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if p != w {
		goto q
	}
	q = 1
	if p != 0 {
		j = j + q
		k = k + q
		goto p
	}
	d = 1
a:
	if d != 0 {
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = x
	goto e
r:
	m.StepsLeft = a
	return c
c:
	goto r
f:
	l = 1
	if e == 0 {
		f = l
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if t != 0 {
		goto h
	}
	f = l
	goto b
i:
	n = 12
	goto j
k:
	o = h + 16
	goto l
m:
	d = 1
	goto a
n:
	d = 0
	goto a
o:
	d = 0
	goto a
q:
	d = 0
	goto a
}
func Fn23745(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn23742(m, l0+16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c))) = h + 1
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
}
func Fn23826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, g, h, d int32
	m.StepsLeft = a - 1
	b = Fn4483(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(b)+4)))
	if f&16 == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if g != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	switch h - 3 {
	case 0:
		d = 57654464
		goto c
	case 1:
		goto d
	default:
	}
a:
	d = b
c:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 57654372
}
func Fn23833(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn5317(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5830(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn5720(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto g
}
func Fn23849(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, e, k, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn5806(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == -1 {
		goto d
	}
	if e != 0 {
		goto e
	}
	f = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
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
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8656964, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	f = 3
	goto f
}
func Fn23875(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l int32
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = f
d:
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
c:
	c = 0
	goto d
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e != 0 {
		goto i
	}
a:
	k = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto f
g:
	g = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto h
	}
b:
	m.StepsLeft = a
	return
i:
	i = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var f, c, g, e, a, h, i int32
	_ = h
	f = m.G0
	c = f - 16
	m.G0 = c
	if l0 != 0 {
		g = *(*int32)(unsafe.Add(d, uint32(l0)+32))
		e = g
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(d, uint32(c))) = l2
	a = 0
	m.StepsLeft = b - 1
	h = Fn5546(m, a, a, a, e, a, 25, l1, 3, a, a, a, a, a, 8527715, c)
	d = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn23957(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e, i, j, k int32
	_ = j
	m.StepsLeft = a - 1
	c = Fn5007(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	d = Fn5329(m, 15596, 15597, c, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn23872(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	j = Fn5319(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn23958(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a - 1
	Fn4986(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn23981(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	d := m.M
	var h, e, b, f int32
	var c, g int64
	h = m.G0
	e = h - 16
	*(*int32)(unsafe.Add(d, uint32(e)+12)) = l1
	b = l1
	c = int64(1) << (uint(base.I64_extend_i32_u(l0)) % 64)
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = b + 4
		*(*int32)(unsafe.Add(d, uint32(e)+12)) = f
		g = int64(*(*int32)(unsafe.Add(d, uint32(b))))
		if 0 <= g {
			b = f
			c = c | int64(1)<<(uint(g)%64)
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return c
}
func Fn24124(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var f, e, g, h, i, j int32
	c = 4294967295
	if uint64(c) <= uint64(l2) {
		goto b
	}
	d = l2
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	e = Fn24515(m, l1, base.I32_wrap_i64(d), f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if e != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if int32(uint32(i)>>5)&1 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[16]))
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return base.I64_extend_i32_u(e)
b:
	d = c
	goto c
d:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(l0))) = 5
	goto f
}
func Fn24134(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e & -49
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.StepsLeft = b - 1
	g = Fn24520(m, l1, 1, base.I32_wrap_i64(l2), f)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.I64_extend_i32_u(g) == l2 {
		goto b
	}
c:
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if l0 != 0 {
		goto d
	}
e:
	d = -1
f:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if int32(uint32(j)>>5)&1 == 0 {
		d = l2
		goto f
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto e
}
func Fn24181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, u, v, f, g, w, n, h, o, c, d, x, p, y, z int32
	var q, i, r, j, k, A, s, B, t, C, D int32
	_ = u
	e = *(*int32)(unsafe.Add(b, uint32(l0-28)))
	if e == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if l == 0 {
		goto f
	}
	f = l
g:
	g = *(*int32)(unsafe.Add(b, uint32(e)+16))
	w = *(*int32)(unsafe.Add(b, uint32(e)+12))
	n = *(*int32)(unsafe.Add(b, uint32(g+(w|f)<<2)))
	if n == -1 {
		goto b
	}
	h = n + g
	o = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if o == l1 {
		j = h
		goto c
	}
	c = h
	d = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(x != f) != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if p != y {
		goto d
	}
	m.StepsLeft = a - 1
	z = Fn24543(m, d+16, l1+16, p)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		j = c
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q == -1 {
		goto b
	}
	i = q + g
	r = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if r != l1 {
		c = i
		d = r
		goto h
	}
	j = i
c:
	k = j
i:
	if k == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	s = Fn24274(m, l0-32, A, l4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	if s != 0 {
		goto j
	}
	t = 57623504
k:
	m.StepsLeft = a
	return t
a:
	m.StepsLeft = a - 1
	C = Fn4454(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	m.StepsLeft = a
	return C
f:
	m.StepsLeft = a - 1
	u = Fn4540(m, l1)
	b = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = v
	goto g
b:
	k = 0
	goto i
e:
	m.StepsLeft = a
	return 0
j:
	t = s
	goto k
}
func Fn24190(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, i, j, f, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto e
	}
	f = c
f:
	m.StepsLeft = a - 1
	Fn4986(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto d
e:
	m.StepsLeft = a - 1
	g = Fn24111(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = j
	goto f
a:
	m.StepsLeft = a
	return
g:
	e = 0
	m.StepsLeft = a - 1
	Fn24281(m, e, 2, 8421268, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, c, f, o, p, q, Q, r, s, t, u, v, g, w, x, y int32
	var z, R, A, h, B, S, i, d, j, C, D, E, T, F, G, H int32
	var I, J, k, K, L, N, O, U, P, l, n, V int32
	if l5 == 1 {
		goto c
	}
	S = 0
	*(*uint8)(unsafe.Add(b, _consts[49])) = uint8(S)
	i = l1 + 16
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = i + 1
	j = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	C = j & 255
	if base.B2i32(C == 32)|base.B2i32(4294967290 < uint32(j-14)) != 0 {
		i = d
		goto d
	}
	D = 1
	switch C - 43 {
	case 0:
		E = D
		goto a
	default:
	case 2:
		goto e
	}
	F = d - 1
	G = j
	H = D
f:
	I = 0
	J = G - 48
	if uint32(J) <= 9 {
		goto g
	}
	l = I
h:
	if H != 0 {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(b, _consts[50])) = n
	if l5 != 8 {
		V = 0
		*(*uint8)(unsafe.Add(b, _consts[49])) = uint8(V)
		*(*int32)(unsafe.Add(b, _consts[50])) = n
	}
k:
	m.StepsLeft = a
	return 0
c:
	e = l1 + 16
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e + 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	o = f & 255
	if base.B2i32(o == 32)|base.B2i32(4294967290 < uint32(f-14)) != 0 {
		e = c
		goto l
	}
	p = 1
	switch o - 43 {
	case 0:
		q = p
		goto b
	default:
	case 2:
		goto m
	}
	r = c - 1
	s = f
	t = p
n:
	u = 0
	v = s - 48
	if uint32(v) <= 9 {
		goto o
	}
	h = u
p:
	if t != 0 {
		goto q
	}
	B = h
r:
	*(*int32)(unsafe.Add(b, _consts[50])) = B
	goto k
b:
	Q = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	r = c
	s = Q
	t = q
	goto n
m:
	q = 0
	goto b
o:
	g = r + 1
	w = v
	x = u
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 10
	z = x*y - w
	R = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	A = R - 48
	if uint32(A) < uint32(y) {
		g = g + 1
		w = A
		x = z
		goto s
	}
	h = z
	goto p
q:
	B = 0 - h
	goto r
a:
	T = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	F = d
	G = T
	H = E
	goto f
e:
	E = 0
	goto a
g:
	k = F + 1
	K = J
	L = I
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 10
	O = L*N - K
	U = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	P = U - 48
	if uint32(P) < uint32(N) {
		k = k + 1
		K = P
		L = O
		goto t
	}
	l = O
	goto h
i:
	n = 0 - l
	goto j
}
func Fn24328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, c, b, f, g, d, i, j int32
	h = *(*int32)(unsafe.Add(e, _consts[228]))
	c = l0
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		m.StepsLeft = a
		return l1
	}
	f = 16384
	if uint32(f) <= uint32(b) {
		goto d
	}
	g = b
e:
	m.StepsLeft = a - 1
	d = Fn24520(m, c, 1, g, h)
	e = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
b:
	c = c + d
	b = b - d
	goto c
d:
	g = f
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn24300(m)
	e = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24335(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, h, i, f, j, g, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 57655288
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn24549(m, d+4, c+16)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		e = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(e))) = i
	m.StepsLeft = a - 1
	Fn24569(m, d)
	b = m.M
	a = m.StepsLeft
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	g = j - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
}
func Fn24357(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g int32
	var d, h, e int64
	_ = g
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = 0
	d = 1000000000
	m.StepsLeft = a - 1
	g = Fn24364(m, 0, d, b+8)
	c = m.M
	a = m.StepsLeft
	h = *(*int64)(unsafe.Add(c, uint32(b)+8))
	e = base.I64_div_u_s(h, d)
	if l0 != 0 {
		*(*int64)(unsafe.Add(c, uint32(l0))) = e
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn24372(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, b, h, c, e int32
	var i, f int64
	g = m.G0
	b = g - 16
	m.G0 = b
	m.StepsLeft = a - 1
	h = m.Wasi_snapshot_preview1.Fd_tell(m, l0, b+8)
	d = m.M
	a = m.StepsLeft
	c = h & 65535
	if c != 0 {
		if c == 76 {
			e = 70
		} else {
			e = c
		}
		*(*int32)(unsafe.Add(d, _consts[16])) = e
		f = -1
	} else {
		i = *(*int64)(unsafe.Add(d, uint32(b)+8))
		f = i
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn24406(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[229]))
	if c == 0 {
		d = 74433188
		*(*int32)(unsafe.Add(b, _consts[229])) = d
		e = d
	} else {
		e = c
	}
	if uint32(l0) <= 76 {
		f = l0
	} else {
		f = 0
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[230]))))
	h = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	i = Fn24447(m, g+56375288, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn24476(m *base.Module, l0 int64) int32 {
	var b, c, a int32
	var d, e int64
	b = base.I32_wrap_i64(int64(uint64(l0)>>52)) & 2047
	if uint32(b) < 1023 {
		a = 0
	} else {
		if 1075 < uint32(b) {
			a = 2
		} else {
			d = 1
			e = d << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (e-d)&l0 != 0 {
				a = 0
			} else {
				if l0&e == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn24538(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, g int64
	var h, a, e, f, i int32
	d = 0
	h = m.G0
	a = h - 112
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l0
	e = -1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(c, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(c, uint32(a)+96)) = base.I64_extend_i32_s(l0 - l0)
	if 1|base.B2i32(base.I64_extend_i32_s(e-l0) <= d) != 0 {
		f = e
	} else {
		f = l0 + base.I32_wrap_i64(d)
	}
	*(*int32)(unsafe.Add(c, uint32(a)+84)) = f
	m.StepsLeft = b - 1
	g = Fn24529(m, a, 10, 1, int64(-9223372036854775807-1))
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 112
	m.StepsLeft = b
	return g
}
func Fn24543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var b, c, d, g, h, i, e, j, f int32
	b = 0
	if l2 == b {
		f = b
		goto a
	}
	c = l0
	d = l1
	g = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(k, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(k, uint32(d))))
	if h == i {
		goto c
	}
	f = h - i
a:
	m.StepsLeft = a
	return f
c:
	e = 1
	j = g - e
	if j != 0 {
		c = c + e
		d = d + e
		g = j
		goto b
	}
	f = b
	goto a
}
func Fn24588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, j, e, f, g, k, l, h, n, o, p, q, r, i int32
	_ = q
	c = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if c != 0 {
		goto b
	}
	f = 0
c:
	g = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	h = Fn8376(m, g, l1, l2, l, l3, f, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = a
	return i
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+40))
	e = j
g:
	f = e
	goto c
f:
	e = 0
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	q = Fn8250(m, l0, p, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 1
	goto e
}
func Fn24600(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, g, e, h, i, d, j, k, l, n, o, f int32
	m.StepsLeft = c - 1
	a = Fn11760(m, 384, 9076941, 0)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		e = 0
		if base.B2i32(l0&512 == 0) == e {
			h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
			i = h | 64
			*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(i)
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = e
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		d = 3
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = int32(uint32(l1) >> (uint(d) % 32))
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = int32(uint32(l2) >> (uint(d) % 32))
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8
		j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		k = j | int32(uint32(base.I32_wrap_i64(l0))>>(uint(d)%32))&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(k)
		l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		n = *(*int32)(unsafe.Add(b, uint32(a)+64))
		o = l&254 | base.B2i32(n == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(o)
		f = a
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn24607(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, g, h, e, d, i, f int32
	var j int64
	m.StepsLeft = c - 1
	a = Fn11760(m, 400, 9076941, 0)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		h = 31
		e = 1600 - l0<<1
		if uint32(e) <= 1351 {
			d = 0
			base.MemoryFill(m, a, d, int32(200))
			*(*int32)(unsafe.Add(b, uint32(a)+396)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+376)) = d
			*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(h)
			*(*int32)(unsafe.Add(b, uint32(a)+368)) = int32(uint32(e) >> 3)
			*(*int32)(unsafe.Add(b, uint32(a)+372)) = d
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = -1
		j = *(*int64)(unsafe.Add(b, _consts[231]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = j
		i = *(*int32)(unsafe.Add(b, _consts[232]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = i
		f = a
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn24608(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, h, i, e, d, f, j, g int32
	var k int64
	m.StepsLeft = c - 1
	a = Fn11760(m, 400, 9076941, 0)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		i = 4
		e = 1600 - l1<<1
		if uint32(e) <= 1351 {
			d = 0
			base.MemoryFill(m, a, d, int32(200))
			*(*int32)(unsafe.Add(b, uint32(a)+396)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+376)) = d
			*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(i)
			f = 3
			*(*int32)(unsafe.Add(b, uint32(a)+368)) = int32(uint32(e) >> (uint(f) % 32))
			*(*int32)(unsafe.Add(b, uint32(a)+372)) = int32(uint32(l0) >> (uint(f) % 32))
		} else {
		}
		j = *(*int32)(unsafe.Add(b, _consts[233]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = j
		k = *(*int64)(unsafe.Add(b, _consts[234]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = k
		g = a
	} else {
		g = 0
	}
	m.StepsLeft = c
	return g
}
func Fn24621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn10500(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+76))
	if h != l6 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+268)) = l5
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	j = i&l4 | l3
	*(*uint8)(unsafe.Add(b, uint32(l0)+272)) = uint8(j)
	m.StepsLeft = a - 1
	k = Fn10501(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn24662(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, e, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
d:
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12375(m, l0, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn12349(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn12387(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto d
	}
b:
	m.StepsLeft = a
	return
}
func Fn24679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if b == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return l1
}
func Fn24680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, i, j, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[152])))
	if f != 255 {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
		g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g + (h ^ -1)
		c = l4
	} else {
		c = l3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.StepsLeft = b - 1
	i = Fn13819(m, l0, 8976546, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	if i != 0 {
		d = l2
	} else {
		d = l1
	}
	m.StepsLeft = b
	return d
}
func Fn24684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, i, g, d, j, k int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
a:
	if c == 0 {
		goto c
	}
	g = l3 + c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if j == 1 {
		goto b
	}
	g = l2 + d
	goto d
c:
	m.StepsLeft = a - 1
	Fn13624(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn14701(m, d, l1, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
b:
	goto f
}
func Fn24701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if uint32(l1) <= 159 {
		d = l1
		goto a
	}
	if uint32(l1) < 384 {
		goto b
	}
	if l1&l5 != l4 {
		goto c
	}
	a = l3
	b = l2
d:
	c = int32(*(*uint8)(unsafe.Add(e, uint32(b+(l1+a)))))
	if c != 0 {
		d = c
		goto a
	}
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l0))) = uint8(d)
	return 1
b:
	a = l6
	b = -160
	goto d
c:
	return -1
}
func Fn24719(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = l8
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l7
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l6
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l5
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn24723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = l1
	e = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = l3
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn24757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	var g int64
	d = m.G0
	a = d - 16
	m.G0 = a
	e = 2
	*(*uint16)(unsafe.Add(c, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(c, uint32(l0))) = 23198628
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
	g = *(*int64)(unsafe.Add(c, uint32(a)+8))
	*(*int64)(unsafe.Add(c, uint32(a))) = g
	m.StepsLeft = b - 1
	Fn17233(m, l0, a)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn24774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, l, i, f, g, n, h, c, o, p, q, j, e, r, s, t int32
	var k int32
	_ = s
	b = 0
	l = m.G0
	i = 16
	f = l - i
	m.G0 = f
	g = l0 + i
	n = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	h = g + n
	if base.B2i32(g == b)|base.B2i32(h == b) != 0 {
		e = b
		goto a
	}
	c = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(c) {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	switch o - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		j = c
		goto b
	default:
		e = b
	case 4:
		goto e
	}
a:
	if e == 0 {
		goto f
	}
	k = b
g:
	m.G0 = f + 16
	m.StepsLeft = a
	return k
d:
	e = 1
	goto a
b:
	c = j + 1
	goto c
e:
	if h-c < 3 {
		e = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	switch p - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = b
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	switch q - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		j = c + 2
		goto b
	default:
		e = b
		goto a
	}
f:
	*(*int32)(unsafe.Add(d, uint32(f))) = l1
	r = *(*int32)(unsafe.Add(d, _consts[236]))
	m.StepsLeft = a - 1
	s = Fn547(m, r, 0, 8776936, f)
	d = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = -1
		goto g
	}
	m.StepsLeft = a
	return 0
}
func Fn24782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, c, h int32
	var i, j int64
	m.StepsLeft = a - 1
	d = Fn17080(m, 80)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	e = Fn21520(m, d, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 55480728
	m.StepsLeft = a - 1
	c = Fn17080(m, 16)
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
	*(*int32)(unsafe.Add(b, uint32(e)+76)) = c
	goto c
d:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(c))) = j
	goto e
}
func Fn24808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c-l2)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8777378, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn24837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h int32
	d = m.G0
	b = d - 32
	m.G0 = b
	m.StepsLeft = a - 1
	Fn1417(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l2
	m.StepsLeft = a - 1
	Fn1420(m, 2, b+16)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn1420(m, 2, b)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1419(m)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn24846(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(c, uint32(e)+4))
	g = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	h = Fn4823(m, g, b+12, b+8, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = f
	j = *(*int32)(unsafe.Add(c, uint32(b)+8))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = j
	m.StepsLeft = a - 1
	Fn4525(m, 0, l1, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn24871(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, d, e, l, y, n, z, o, p, f, q, A, r, g, B int32
	var h, i, s, C, j, D, t, u, v, E, k, w, F int32
	x = m.G0
	c = x - 16
	m.G0 = c
	d = c + 12
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	if e == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 1 {
		goto g
	}
	p = l
h:
	f = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d != 0 {
		goto i
	}
j:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = A + 16
b:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	if i == h {
		k = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if C == 1 {
		v = s
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn3244(m, i)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch D - 1 {
	case 0:
		v = j
		goto d
	case 1:
		goto k
	default:
		k = h
	}
c:
	w = k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn4528(m, l0, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	g = 9076941
	goto b
e:
	r = 9076941
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	g = r
	goto b
f:
	if d != 0 {
		goto e
	}
	goto a
n:
	if d == 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = b - 1
	n = Fn3244(m, e)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = 1
	if uint32(o) < uint32((z-o)&255) {
		goto n
	}
	p = n
	goto h
i:
	if f != 0 {
		goto o
	}
	q = 9076941
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto j
o:
	q = 8926920
	goto p
d:
	E = *(*int32)(unsafe.Add(a, uint32(v)+8))
	k = E + 16
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t != 0 {
		goto q
	}
	u = 8597803
r:
	w = u
	goto l
q:
	u = t + 16
	goto r
m:
	m.StepsLeft = b
	return
}
func Fn24874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, g, k, e, l, h, n, o, p, q, f, i, r, s int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != 1 {
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if l == 1 {
			f = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
			if n&252 != 204 {
				f = e
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[15]))
				p = *(*int32)(unsafe.Add(a, uint32(h)+16))
				q = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
				f = q
			}
		}
		i = f
	} else {
		i = g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn701(m, r, i, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
