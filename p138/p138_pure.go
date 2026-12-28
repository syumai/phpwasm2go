package p138

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p132"
	"math"
	"unsafe"
)

func Fn54(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, c, n, o, f, g, p, i, d, h int32
	var j, e, q, k, r int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) <= uint32(n) {
		h = 0
		goto a
	}
	f = c + 8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	e = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 63 < uint64(e) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	q = *(*int64)(unsafe.Add(a, uint32(f)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(f))) = q | base.I64_extend_i32_u(i&127)<<(uint(e)%64)
	if i < 0 {
		e = e + 7
		goto c
	}
	d = 1
d:
	if d == 0 {
		h = d
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	r = int64(uint64(k) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_wrap_i64(k) & 7
	h = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	d = 0
	goto d
}
func Fn58(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, g, p, h, i, j, k, q, r, l, s, t, d, u, n int32
	var v, c, w, x, y int32
	var e int64
	_ = u
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if f < 0 {
		g = o
	} else {
		g = f
	}
	if g != 0 {
		m.StepsLeft = b - 1
		Fn63(m, l0, base.I64_extend_i32_u(int32(2))|base.I64_extend_i32_u(int32(1))<<3)
		a = m.M
		b = m.StepsLeft
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		if h < 0 {
			i = p
		} else {
			i = h
		}
		m.StepsLeft = b - 1
		Fn71(m, l0, 10)
		a = m.M
		b = m.StepsLeft
		e = base.I64_extend_i32_u(i)
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = base.I32_wrap_i64(e)
			if 128 <= uint64(e) {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 1
				q = *(*int32)(unsafe.Add(a, uint32(l0)))
				r = j | 128
				*(*uint8)(unsafe.Add(a, uint32(k+q))) = uint8(r)
				e = int64(uint64(e) >> 7)
				continue
			}
			break
			break
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(l+s))) = uint8(j)
		t = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		u = base.B2i32(d < 0)
		if d < 0 {
			n = t
		} else {
			n = l1
		}
		v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if d < 0 {
			c = v
		} else {
			c = d
		}
		m.StepsLeft = b - 1
		Fn71(m, l0, c)
		a = m.M
		b = m.StepsLeft
		if c != 0 {
			w = *(*int32)(unsafe.Add(a, uint32(l0)))
			x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			base.MemoryCopy(m, w+x, n, c)
		} else {
		}
		y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y + c
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn59(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	var f int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	f = base.I64_extend_i32_u(d) | base.I64_extend_i32_u(c)<<32
b:
	m.StepsLeft = a
	return f
a:
	if c == 0 {
		f = 0
		goto b
	}
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a
	return 0
}
func Fn80(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k int32
	m.StepsLeft = a - 1
	Fn82(m, l0, l1, l2, l4, l5)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, l2, l3)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, l0, l1)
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
func Fn123(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, h, p, i, q, r, s, c, t, e, f, j, u, v int32
	var w, x, k, d, g, y int32
	m.StepsLeft = b - 1
	Fn4700(m, l0+48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, l0+80)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if o == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	i = p - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4699(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4700(m, l0+128)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	e = t + c*12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 4294967293 < uint32(f-1) {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if j == 255 {
		goto c
	}
	u = j - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(u)
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c != v {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w-1 == c {
		goto g
	}
h:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	k = 12
	d = c
	g = x + c*k - k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != 0 {
		goto d
	}
	d = d - 1
	g = g - 12
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	goto h
d:
	goto j
}
func Fn165(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, e, l, f, n, o int32
	_ = g
	g = 57623836
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	*(*int32)(unsafe.Add(b, _consts[2])) = 0
	i = *(*int32)(unsafe.Add(b, _consts[3]))
	c = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, _consts[3])) = i
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, _consts[3])) = c
	m.StepsLeft = a - 1
	Fn164(m, c, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if k == 1 {
		goto c
	}
	e = d + 60
d:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	f = 4
	n = *(*int32)(unsafe.Add(b, uint32(d)+44))
	o = *(*int32)(unsafe.Add(b, uint32(c+l<<(uint(f)%32)+n<<(uint(f)%32)+32)))
	c = o
	goto a
b:
	m.StepsLeft = a
	return
c:
	e = c + 28
	goto d
}
func Fn176(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, f, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c == 0 {
		goto a
	}
	if c&1 != 0 {
		goto b
	}
	e = c
c:
	m.StepsLeft = a - 1
	Fn4618(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = 0
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, _consts[4]))
	d = *(*int32)(unsafe.Add(b, uint32(g+c)))
	if d == 0 {
		goto a
	}
	e = d
	goto c
d:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, _consts[4]))
	*(*int32)(unsafe.Add(b, uint32(i+f))) = 0
	m.StepsLeft = a
	return
}
func Fn209(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn190(m, c, l0+48, e, f, g, int32(uint32(h&8388608)>>23), i&805306368)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.G0 = c + 16
	m.StepsLeft = a
	return k
}
func Fn212(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, e, h, i, j int32
	_ = i
	f = *(*int32)(unsafe.Add(b, _consts[3]))
	d = l0
	c = f + 48
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.StepsLeft = a
		return
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c+9))))
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	i = Fn4605(m, l1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	d = d - 1
	c = c + 16
	goto a
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = h + 1
	goto c
d:
	m.StepsLeft = a
	return
}
func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, e, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(f)+68))
	if c != d {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if g != 0 {
		goto d
	}
e:
	e = base.I32_div_s(c-d, int32(28))
	m.StepsLeft = a - 1
	Fn3338(m, l1, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3339(m, l1, e, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = l1
	m.StepsLeft = a - 1
	Fn214(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+48)) = h
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn229(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, e, p, d, f, g, h, i, q, r, s, t int32
	var j int32
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn228(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if o == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if e != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if f != 0 {
		d = f
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if g != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	i = d
h:
	q = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn222(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if t != 0 {
		goto i
	}
	j = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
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
	i = e
	goto h
f:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
	goto g
i:
	j = 3
	goto j
}
func Fn256(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		m.StepsLeft = b - 1
		Fn689(m)
		a = m.M
		b = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if e&65280 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, k, c, d, l, e, n, g, o, p, h, i int32
	f = 0
	if l0 == f {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = k
	d = j << 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if l == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if n != f {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	o = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if o != l2 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn24540(m, g+16, l1, l2)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		i = e
		goto c
	}
a:
	h = 16
	c = c + h
	d = d - h
	goto d
e:
	m.StepsLeft = a
	return i
c:
	goto e
b:
	i = 0
	goto c
}
func Fn316(m *base.Module, l0 int32, l1 int32) float64 {
	e := m.M
	var c, f, d int32
	var a, b float64
	c = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	a = base.F64_reinterpret_i64(base.I64_extend_i32_u(c&2146435072-54525952) << 32)
	f = *(*int32)(unsafe.Add(e, uint32(l1)+36))
	if f == 0 {
		b = a
	} else {
		d = int32(uint32(c)>>20) & 2047
		if 106 < uint32(d) {
			b = a
		} else {
			b = base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-d<<20)<<32))
		}
	}
	return b
}
func Fn325(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, c, b, g, h, j, i int32
	e = 536870927
	if uint32(e) <= uint32(l0) {
		f = e
	} else {
		f = l0
	}
	c = 4
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(c+16) <= uint32(f) {
			g = 1
			c = c << (uint(g) % 32)
			b = b + g
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	h = Fn306(m, b)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(d, uint32(h))) = b
	i = h + 4
	*(*int32)(unsafe.Add(d, _consts[5])) = i
	m.StepsLeft = a
	return i
}
func Fn387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, d int32
	var k, l int64
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f&33554431 != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	i = Fn365(m, h, c+8, g, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if c&2 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if d&64 != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e | 16
		} else {
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if f != 2 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h | 16384
			}
		}
	}
	return
}
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i int32
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(c, uint32(b))) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3&255 | l4<<8
	e = *(*int32)(unsafe.Add(c, _consts[6]))
	m.StepsLeft = a - 1
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3&1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = f
	m.StepsLeft = a - 1
	h = Fn420(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return h
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn428(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, B, C, j, k, D, u, l, v, h, i, E, w, F, G int32
	var x, n, y, o, p, H, c, I, z, J, A, e, f, K, L, N int32
	var O, P, Q, R, S, g, T, U, V, W, X, d, q, r int32
	_ = B
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto i
	}
	j = t
j:
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	D = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(D|j)<<2)))
	if u == -1 {
		goto d
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == l0 {
		o = l
		goto e
	}
	h = l
	i = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(E != j) != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != F {
		goto f
	}
	m.StepsLeft = b - 1
	G = Fn24540(m, i+16, l0+16, w)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		o = h
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == -1 {
		goto d
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != l0 {
		h = n
		i = y
		goto k
	}
	o = n
e:
	p = o
l:
	if p != 0 {
		goto m
	}
	c = l0 + 16
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	z = Fn427(m, c, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	if z != 0 {
		r = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A&-2 != 4 {
		r = 0
		goto g
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A == 4 {
		goto o
	}
	g = 0
	if e|32 != 102 {
		d = g
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if T|32 != 97 {
		d = g
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if U|32 != 108 {
		d = g
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if V|32 != 115 {
		d = g
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W|32 != 101 {
		d = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	d = X
a:
	q = d
h:
	r = q
g:
	m.StepsLeft = b
	return r
i:
	m.StepsLeft = b - 1
	B = Fn4538(m, l0)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = C
	goto j
d:
	p = 0
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b
	return H
n:
	m.StepsLeft = b
	return 0
o:
	f = 0
	if e != 78 {
		goto p
	}
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if K|32 != 117 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if L|32 != 108 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if N|32 != 108 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	q = O
	goto h
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if P|32 != 114 {
		d = f
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Q|32 != 117 {
		d = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if R|32 != 101 {
		d = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	q = S
	goto h
p:
	if base.B2i32(e == 84)|base.B2i32(e == 116) != 0 {
		goto c
	}
	if e != 110 {
		d = f
		goto a
	}
	goto q
b:
	if e != 84 {
		d = f
		goto a
	}
	goto c
	goto c
}
func Fn440(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, e, j int32
	d = 0
	if l1 == d {
		goto a
	}
	c = d
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f <= c {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32))(m, g+h*c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = c + 1
	goto c
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	goto e
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, h, c, i, j int32
	var k int64
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(b, uint32(d)+280))
	if f != 0 {
		goto b
	}
	c = l1 + l2<<4
	m.StepsLeft = a - 1
	Fn4701(m, c+32)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(l4)))
	j = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = k
	m.StepsLeft = a
	return
b:
	if l0 != 0 {
		goto c
	}
	e = d
d:
	m.StepsLeft = a - 1
	Fn807(m, e, l1, l3, l4)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4700(m, l4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = l0
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn568(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, k, f, l, n, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[11]))
	if e != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	f = m.T0[k].(func(*base.Module, int32, int32) int32)(m, j, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f == 0 {
		d = -1
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+28)) = uint8(n)
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	h = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn572(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, j, f, a, g, h, i, k, l, n, d int32
	e = 0
	j = m.G0
	f = 144
	a = j - f
	m.G0 = a
	base.MemoryFill(m, a, e, f)
	g = -1
	if l0 == e {
		d = g
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(l0)+56))
		if h < 0 {
			*(*int32)(unsafe.Add(c, _consts[13])) = 8
			i = -1
		} else {
			i = h
		}
		m.StepsLeft = b - 1
		k = Fn24349(m, i, a)
		c = m.M
		b = m.StepsLeft
		if k != 0 {
			d = g
		} else {
			l = *(*int32)(unsafe.Add(c, uint32(a)+24))
			if l&61440 != 32768 {
				d = 0
			} else {
				n = *(*int32)(unsafe.Add(c, uint32(a)+48))
				d = n
			}
		}
	}
	m.G0 = a + 144
	m.StepsLeft = b
	return d
}
func Fn681(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var d, a, e, g, f, h int32
	d = l0
	a = l0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if e != 95 {
		goto b
	}
	g = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(l1))) = g - 1
	f = a
c:
	d = d + 1
	a = f
	goto a
d:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(h)
	m.StepsLeft = b
	return
b:
	if e == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(e)
	f = a + 1
	goto c
}
func Fn705(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e int32
	a = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	if a&2 != 0 {
		if l1 != 0 {
			b = 8453291
		} else {
			b = 8452709
		}
		return b
	}
	if a&1 != 0 {
		if l1 != 0 {
			c = 8740647
		} else {
			c = 8740431
		}
		return c
	}
	if a&268435456 != 0 {
		if l1 != 0 {
			d = 8610617
		} else {
			d = 8608636
		}
		return d
	}
	if l1 != 0 {
		e = 8481156
	} else {
		e = 8480689
	}
	return e
}
func Fn718(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d, h, i int32
	var j float64
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if e == 4 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[3]))
	c = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if 0 <= h {
		goto a
	}
	m.StepsLeft = a
	return math.Float64frombits(uint64(0x7ff8000000000000))
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return base.F64_convert_i32_s(f)
a:
	m.StepsLeft = a - 1
	j = Fn717(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return j
	}
	m.StepsLeft = a
	return float64(0)
}
func Fn844(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k int32
	var e, f, g, l, n, h, o, p, d int64
	_ = j
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		m.StepsLeft = b - 1
		j = Fn24361(m, 0, 1000, c+8)
		a = m.M
		b = m.StepsLeft
		e = *(*int64)(unsafe.Add(a, uint32(c)+8))
		f = 1000000000
		g = base.I64_div_u_s(e, f)
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		k = base.I32_div_u_s(base.I32_wrap_i64(e-g*f), int32(1000))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(k)
	} else {
	}
	m.G0 = c + 16
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = l + n
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = o + p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	if 1000000 <= d {
		*(*int64)(unsafe.Add(a, uint32(l0))) = h + 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d - 1000000
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, g, c, h, i, z, A, j, B, C, D, E, F, G, am int32
	var H, I, k, d, l, n, J, K, o, L, N, O, P, Q, R, an int32
	var S, T, p, e, q, r, U, V, s, W, X, Y, Z, aa, ab, ao int32
	var ac, ad, t, f, u, v, ae, af, w, ag, ah, ai, aj, ak, al, ap int32
	if uint32(l1) < 7 {
		goto a
	}
	x = 8980619
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if y == 0 {
		goto c
	}
	g = l0 + 1
	c = x
	h = 6
	i = y
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 0
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(h == z)|(base.B2i32(i != A)|base.B2i32(A == z)) != 0 {
		D = c
		E = i
		goto e
	}
	j = 1
	B = c + j
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C != 0 {
		g = g + j
		c = B
		h = h - j
		i = C
		goto d
	}
	D = B
	E = 0
e:
	F = D
	G = E
f:
	am = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G-am == 0 {
		goto g
	}
h:
	if uint32(l1) < 9 {
		goto a
	}
	S = 8980681
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if T == 0 {
		goto i
	}
	p = l0 + 1
	e = S
	q = 8
	r = T
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 0
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(q == U)|(base.B2i32(r != V)|base.B2i32(V == U)) != 0 {
		Y = e
		Z = r
		goto k
	}
	s = 1
	W = e + s
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if X != 0 {
		p = p + s
		e = W
		q = q - s
		r = X
		goto j
	}
	Y = W
	Z = 0
k:
	aa = Y
	ab = Z
l:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if ab-ao != 0 {
		goto a
	}
	ac = 8980681
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if ad == 0 {
		goto m
	}
	t = l2 + 1
	f = ac
	u = 8
	v = ad
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 0
	af = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(u == ae)|(base.B2i32(v != af)|base.B2i32(af == ae)) != 0 {
		ai = f
		aj = v
		goto o
	}
	w = 1
	ag = f + w
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ah != 0 {
		t = t + w
		f = ag
		u = u - w
		v = ah
		goto n
	}
	ai = ag
	aj = 0
o:
	ak = ai
	al = aj
p:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if al-ap != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 1
c:
	F = x
	G = 0
	goto f
g:
	H = 8980619
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if I == 0 {
		goto q
	}
	k = l2 + 1
	d = H
	l = 6
	n = I
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 0
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(l == J)|(base.B2i32(n != K)|base.B2i32(K == J)) != 0 {
		O = d
		P = n
		goto s
	}
	o = 1
	L = d + o
	N = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if N != 0 {
		k = k + o
		d = L
		l = l - o
		n = N
		goto r
	}
	O = L
	P = 0
s:
	Q = O
	R = P
t:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if R-an != 0 {
		goto b
	}
	goto h
q:
	Q = H
	R = 0
	goto t
i:
	aa = S
	ab = 0
	goto l
m:
	ak = ac
	al = 0
	goto p
}
func Fn894(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i int32
	_ = g
	d = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	if d == 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	g = Fn4590(m, 57623672, l0, 57655152)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[15]))
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i + 1
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	e = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, _consts[14])) = 775
		*(*int32)(unsafe.Add(b, _consts[15])) = e
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, g, f, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	f = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn943(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, i, f, g, d, j, k int32
	m.StepsLeft = a - 1
	c = Fn5006(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	i = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if l0 == 4 {
		goto b
	}
	f = 8810693
c:
	if l0 == 1 {
		goto d
	}
	g = f
e:
	m.StepsLeft = a - 1
	d = Fn3170(m, 9146080, c, e, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(b, uint32(d)+84))
		*(*int32)(unsafe.Add(b, uint32(d)+84)) = k | 2
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
b:
	f = 8810701
	goto c
d:
	g = 8808670
	goto e
}
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		e = -1
		*(*int32)(unsafe.Add(a, uint32(l3))) = e
		m.StepsLeft = b
		return e
	}
	m.StepsLeft = b - 1
	f = Fn3191(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+104))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+64)))
	n = j&65527 | l&8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(n)
	m.StepsLeft = b
	return f
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	e := m.M
	var a, b, c, d float64
	a = base.F64_div(base.F64_convert_i32_s(l1), float64(60))
	b = base.F64_div(base.F64_convert_i32_s(l2), float64(3600))
	c = base.F64_div(base.F64_convert_i32_s(l3), float64(3.6e+09))
	if 0 <= l0 {
		d = base.F64_add(base.F64_add(base.F64_add(a, base.F64_convert_i32_u(l0)), b), c)
	} else {
		d = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(l0), a), b), c)
	}
	*(*float64)(unsafe.Add(e, uint32(l4))) = d
	return
}
func Fn1044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, o, p, g, q, r, s, t, h, c, d, i, j, u int32
	var v, w, e, k int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 8 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 8 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if p == r {
		goto c
	}
a:
	m.StepsLeft = b - 1
	s = Fn4487(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = b
	return s
c:
	h = 16
	c = f - h
	d = g - h
	i = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if u == i {
		goto e
	}
	if j&1 != 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn1019(m, c, d)
	a = m.M
	b = m.StepsLeft
	e = w
b:
	k = e
f:
	m.StepsLeft = b
	return k
d:
	m.StepsLeft = b
	return 0
e:
	if j&1 == 0 {
		e = -1
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn1019(m, d, c)
	a = m.M
	b = m.StepsLeft
	k = v
	goto f
}
func Fn1046(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, d, e, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z, N int32
	var A, O, P int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5032(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	h = c + 16
	m.StepsLeft = b - 1
	Fn4409(m, h, l0)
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
	o = c + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(N)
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
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+s)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L
	w = 16
	x = d + w
	if x != i+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn1083(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4519(m, 1, 8503433, 0)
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
func Fn1100(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, e, j, f, k, d, l, g int32
	m.StepsLeft = a - 1
	c = Fn4438(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0-8))))
	if i == 1 {
		goto b
	}
	g = c
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if 2 <= uint32(e) {
		goto d
	}
	d = c
e:
	m.StepsLeft = a - 1
	Fn1232(m, l0-16, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = d
	goto c
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	f = Fn4586(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = f
	d = f
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = e - 1
	goto g
}
func Fn1105(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, i, E, n, o, p, q, F, r, G, H, s, j int32
	var I, d, e, t, J, k, u, v, K, w, L, x, y, f, g, z int32
	var l, A int32
	var h, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5032(m, (B-int32(uint32(C^-1)>>30)&1)<<4+80)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	i = c + 32
	m.StepsLeft = b - 1
	Fn4409(m, i, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = c + 64
	q = o << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	s = H
d:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto e
	}
	f = j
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
	l = 16
	A = z - l
	if A != 0 {
		f = f + l
		g = g + l
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	d = j
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+t)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = L
	x = 16
	y = d + x
	if y != j+q {
		d = y
		e = e + x
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	goto i
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4471(m, l0, l1, l2)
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
	p = Fn24540(m, l1+16, 8677350, 18)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(p == 0)
	goto c
i:
	g = 16
	m.StepsLeft = a - 1
	o = Fn24540(m, l1+g, 8677382, g)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(o == 0)
	goto a
h:
	m.StepsLeft = a - 1
	n = Fn24540(m, l1+16, 8510508, 11)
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
	l = Fn24540(m, l1+16, 8747366, 3)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	k = Fn24540(m, l1+16, 8441852, 7)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto b
	}
	c = d
	goto a
e:
	m.StepsLeft = a - 1
	j = Fn24540(m, l1+16, 8433670, 5)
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
	Fn4523(m, 0, 8838274, e)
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
func Fn1122(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, o, e, c, p, i, q, r, s, t, f, j, k, l int32
	var n, u, v, w int32
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if g != 0 {
		goto e
	}
	h = 9507956
f:
	d = *(*int32)(unsafe.Add(a, _consts[20]))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, _consts[21]))
	if e == 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 0 {
		f = e
		goto b
	}
a:
	f = 8899732
b:
	j = f
j:
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	if k != 0 {
		goto k
	}
	l = 9507956
l:
	m.StepsLeft = b - 1
	n = Fn1123(m, j, l)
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
	c = Fn4554(m, 57536124, 8696212, 14)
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
	r = Fn964(m, i+16, h)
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
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	Fn4523(m, v, 8605018, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn1146(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, _consts[23]))
	if d != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1005(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[23])) = 0
		goto c
	}
f:
	m.StepsLeft = a
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f == 0 {
		goto g
	}
a:
	*(*int32)(unsafe.Add(b, _consts[23])) = c
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn1005(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto e
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn1163(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1164(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1165(m, d, c)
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
	Fn689(m)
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
	Fn1154(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1218(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, o, e, p int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d - 24
	i = *(*int32)(unsafe.Add(b, uint32(d)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)+56))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn1217(m, c+12, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8462576, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn1219(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1220(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1165(m, d, c)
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
	Fn689(m)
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
	Fn1154(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1231(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d, j, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c-8))))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1232(m, c-16, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1165(m, d, c)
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
	Fn689(m)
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
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn1154(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1259(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a - 1
	Fn1260(m, e, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1165(m, d, c)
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
	Fn689(m)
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
	Fn1154(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1343(m *base.Module, l0 int32) {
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
func Fn1368(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j int32
	_ = h
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 1
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn728(m, e, 8807533, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	if f != -1 {
		h = 57531168
		i = *(*int32)(unsafe.Add(c, _consts[24]))
		j = *(*int32)(unsafe.Add(c, uint32(a)+12))
		*(*int32)(unsafe.Add(c, _consts[24])) = i&-2 | base.B2i32(j != 0)
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn1372(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, i, e, j, k int32
	c = *(*int32)(unsafe.Add(b, _consts[25]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[26]))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, d, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[26]))
	m.StepsLeft = a - 1
	Fn4984(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, _consts[26])) = e
	j = *(*int32)(unsafe.Add(b, _consts[27]))
	if j == e {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5061(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn1379(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	e = *(*int32)(unsafe.Add(b, _consts[28]))
	if e != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, _consts[29]))
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn1380(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	*(*uint16)(unsafe.Add(b, _consts[30])) = uint16(d)
	*(*int64)(unsafe.Add(b, _consts[31])) = 0
	*(*uint8)(unsafe.Add(b, _consts[32])) = uint8(d)
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn904(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[29])) = 0
	goto e
}
func Fn1407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l0
	return
}
func Fn1436(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g int32
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 1024 {
			e = c << 2
			f = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[33])))
			d = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if d != 0 {
					g = *(*int32)(unsafe.Add(b, uint32(d)+12))
					m.StepsLeft = a - 1
					Fn24566(m, d)
					b = m.M
					a = m.StepsLeft
					d = g
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[33]))) = 0
			c = c + 1
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, _consts[34])) = 0
	m.StepsLeft = a
	return
}
func Fn1453(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h int32
	m.StepsLeft = a - 1
	Fn436(m, 57536084)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[35]))
	if c == 0 {
		goto a
	}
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
		goto c
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1473(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, d, e int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	switch f - 6 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn24566(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	e = c
	goto b
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4616(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = i
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn1563(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, f, d, b, g, e int64
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	d = c ^ f
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d ^ b
	g = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	e = b ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(e, int64(45))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d ^ b<<17
	*(*int64)(unsafe.Add(a, uint32(l0))) = c ^ e
	return base.I64_rotl(b*5, int64(7)) * 9
}
func Fn1565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, e, h, i, f, j, k int32
	_ = j
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 32 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn1721(m, l0+d, 8)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	i = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if i&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = f
	m.StepsLeft = a - 1
	j = Fn4604(m, l1, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = d + 8
	goto b
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
d:
	f = 6
	goto e
}
func Fn1716(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn5032(m, (A-int32(uint32(B^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = c + 8
	m.StepsLeft = b - 1
	Fn4409(m, k, l0)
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
	F = *(*int32)(unsafe.Add(a, _consts[4]))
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
	L = Fn1715(m, l1)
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
func Fn1914(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1915(m, l0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if e&65280 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn1988(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn728(m, e, 8621130, a)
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
func Fn2008(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn2004(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if g&2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
e:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if i&2 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	goto c
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn24566(m, d)
	b = m.M
	a = m.StepsLeft
	goto e
f:
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn2033(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, d, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if c != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn2060(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, d, e, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z, N int32
	var A, O, P int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5032(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	h = c + 16
	m.StepsLeft = b - 1
	Fn4409(m, h, l0)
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
	o = c + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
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
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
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
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+s)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L
	w = 16
	x = d + w
	if x != i+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn2068(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	f := m.M
	var i, b, c, d, e, g, h int32
	i = *(*int32)(unsafe.Add(f, uint32(l1)+8))
	if i != l0 {
		*(*int32)(unsafe.Add(f, uint32(l1)+8)) = l0
		b = 8388608
		c = 24
		d = 1
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c != 0 {
				if l0&d != 0 {
					g = b
				} else {
					g = 0
				}
				h = 1
				b = int32(uint32(b) >> (uint(h) % 32))
				c = c - 1
				d = d << (uint(h) % 32)
				e = g | e
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(f, uint32(l1)+4)) = e
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2184(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, i, j, c, k, f, l, g int32
	if l0 == 0 {
		goto b
	}
	c = l0
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+84)))
	if k&64 == 0 {
		goto d
	}
	g = c
e:
	m.StepsLeft = a
	return g
b:
	d = 0
	m.StepsLeft = a - 1
	Fn24279(m, d, 8192, 8786597, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[36]))
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	c = j
	goto c
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn4525(m, 8783534, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 0
	m.StepsLeft = a - 1
	Fn697(m, 1, 8734531, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = f
	goto e
}
func Fn2205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, g, f, c int32
	if uint32(l1) < 2 {
		c = l1
	} else {
		b = l0 + l1
		d = b - 1
		e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if 9 < uint32((e-48)&255) {
			c = l1
		} else {
			g = int32(*(*int8)(unsafe.Add(a, uint32(b-2))))
			if 0 <= g {
				c = l1
			} else {
				f = 39
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
				*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(e)
				c = l1 + 2
			}
		}
	}
	return c
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, e, h, f, i, j int32
	m.StepsLeft = a - 1
	g = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn24541(m, l1, 47, g+1)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		goto a
	}
	c = l1
b:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	if l2 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	c = d + 1
	goto b
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if e != 0 {
		goto e
	}
f:
	f = c - base.B2i32(1 < c-l1) - l1
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = f
	m.StepsLeft = a - 1
	i = Fn5042(m, l1, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = i
	goto d
e:
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
}
func Fn2244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, o, p, d, e, q, r, s, i, f, g, j, t, u, k int32
	var v, l, w, n, x, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if h != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if s != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if k != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if l != 0 {
		goto j
	}
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if n == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4984(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn4984(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h + o<<2
	e = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		r = *(*int32)(unsafe.Add(b, uint32(c)+16))
		m.StepsLeft = a - 1
		Fn24566(m, r)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn24566(m, q)
	b = m.M
	a = m.StepsLeft
	d = d + 4
	e = e - 1
	goto k
f:
	i = 0
	f = i
	g = i
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	if !(uint32(t) <= uint32(g)) {
		u = *(*int32)(unsafe.Add(b, uint32(f+j)))
		m.StepsLeft = a - 1
		Fn24566(m, u)
		b = m.M
		a = m.StepsLeft
		f = f + 4
		g = g + 1
		goto l
	}
	m.StepsLeft = a - 1
	Fn24566(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4984(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn4984(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, B, l, C, f, D, n, d, c, g, t, u, o, h int32
	var p, E, q, v, w, F, G, x, y, z, H, I, A, J, K, r int32
	var s, i int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == e {
		i = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		i = e
		goto a
	}
	if j != k {
		goto c
	}
d:
	i = 1
a:
	m.StepsLeft = a
	return i
c:
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	l = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l2, k-j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if l == 0 {
		i = e
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = D - f
	d = 0
	c = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = d + 2
	if uint32(n) <= uint32(g) {
		goto g
	}
	v = f + d
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if w != 37 {
		goto h
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(f+g))))
	G = int32(*(*int8)(unsafe.Add(b, uint32(v+1))))
	m.StepsLeft = a - 1
	x = Fn2259(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn2259(m, F)
	b = m.M
	a = m.StepsLeft
	z = x<<4 + y
	m.StepsLeft = a - 1
	H = Fn2267(m, z)
	b = m.M
	a = m.StepsLeft
	if H != 0 {
		goto i
	}
	I = 37
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(I)
	A = 1
	m.StepsLeft = a - 1
	J = Fn2260(m, x, A)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(J)
	m.StepsLeft = a - 1
	K = Fn2260(m, y, A)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(c)+2)) = uint8(K)
	r = g
	s = c + 3
b:
	d = r + 1
	c = s
	goto f
e:
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	goto d
k:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	goto j
g:
	t = n - d
	if uint32(t) <= uint32(n) {
		goto l
	}
	u = 0
m:
	o = f + d
	h = c
	p = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(E)
	q = 1
	o = o + q
	h = h + q
	p = p - q
	goto n
l:
	u = t
	goto m
h:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(w)
	r = d
	s = c + 1
	goto b
i:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(z)
	r = g
	s = c + 1
	goto b
}
func Fn2284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, c, d, g, e int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch l1 - 1 {
	case 0:
		e = a
		goto a
	case 1:
		goto b
	default:
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	c = f*10 + a*100
	d = 2
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d+l0))))
	e = g + c
a:
	return e & 255
b:
	c = a * 10
	d = 1
	goto c
}
func Fn2285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, b, j int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch c - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(b)
	goto e
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = g + (h*10 + i*100)
	goto a
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = e + f*10
	goto a
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = d
	goto a
}
func Fn2337(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, h, d, e, l, i, n, f, o, g, p, q, r, j int32
	_ = q
	c = 0
	k = m.G0
	h = 16
	d = k - h
	m.G0 = d
	e = l0 + h
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = e + l
	if base.B2i32(e == c)|base.B2i32(uint32(i) <= uint32(e)) != 0 {
		g = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch n - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto b
	default:
		g = c
	}
a:
	if g != 1 {
		goto c
	}
	j = c
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
b:
	f = l0 + 17
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(f) {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch o - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto g
	default:
		g = c
		goto a
	}
f:
	g = 1
	goto a
g:
	f = f + 1
	goto e
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8700356
	p = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	q = Fn545(m, p, 0, 8776923, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = -1
		goto d
	}
	m.StepsLeft = a
	return 0
}
func Fn2338(m *base.Module, l0 int32) int32 {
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
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		j = c
		goto b
	default:
		e = b
	case 4:
		goto e
	}
a:
	if e != 1 {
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
	*(*int32)(unsafe.Add(d, uint32(f))) = 8567278
	r = *(*int32)(unsafe.Add(d, _consts[37]))
	m.StepsLeft = a - 1
	s = Fn545(m, r, 0, 8776923, f)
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
func Fn2341(m *base.Module, l0 int32) int32 {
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
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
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
	*(*int32)(unsafe.Add(d, uint32(f))) = 8639131
	r = *(*int32)(unsafe.Add(d, _consts[37]))
	m.StepsLeft = a - 1
	s = Fn545(m, r, 0, 8776923, f)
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
func Fn2359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, g, c, e, i, j, f int32
	m.StepsLeft = a - 1
	d = Fn2330(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	g = 1
	c = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if c == 0 {
		f = g
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if base.B2i32(e == 0)|base.B2i32(c == e) != 0 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn2335(m, c, e-c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	f = 4
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = f
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
}
func Fn2382(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, k, e, l int32
	_ = j
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d == 0 {
		e = 0
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 1
		l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		*(*int32)(unsafe.Add(b, uint32(l0))) = l
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	h = Fn2377(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	j = Fn2377(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = d
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn2393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, h, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) < uint32(b) {
		c = l1 + 1
		if uint32(c) < uint32(b) {
			d = (b - c) << 2
			if d != 0 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)))
				f = 2
				base.MemoryCopy(m, e+l1<<(uint(f)%32), e+c<<(uint(f)%32), d)
			} else {
			}
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			g = h - 1
		} else {
			g = l1
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	} else {
	}
	return
}
func Fn2416(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, j, c, k, d, f int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) <= uint32(e) {
		goto a
	}
	c = e
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c + 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = k + d*c
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	h = Fn2415(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = j
	goto b
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryFill(m, f, int32(0), d)
	goto d
}
func Fn2493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, g, d, e, f int32
	b = l2
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		g = int32(uint32(b) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
		e = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
		e = int32(uint32(b) >> 8)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e)
	return
}
func Fn2596(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	b := m.M
	var a, d, f, g, e int32
	var h, i int64
	a = l0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(l1) < uint32(a) {
			d = a - 8
			f = int32(*(*uint8)(unsafe.Add(b, uint32(a-4))))
			g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
			if uint32(f) <= uint32(g) {
				a = d
				continue
			}
			h = *(*int64)(unsafe.Add(b, uint32(a)))
			i = *(*int64)(unsafe.Add(b, uint32(d)))
			*(*int64)(unsafe.Add(b, uint32(a))) = i
			*(*int64)(unsafe.Add(b, uint32(d))) = h
			if uint32(a) < uint32(l0) {
				e = a + 8
			} else {
				e = d
			}
			a = e
			continue
			continue
		}
		break
		break
	}
	m.StepsLeft = c
	return
}
func Fn2605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	var e, c, f, a, d, g, h int32
	e = base.I32_div_u_s(l0, int32(700))
	if l2 != 0 {
		c = e
	} else {
		c = int32(uint32(l0) >> 1)
	}
	f = base.I32_div_u_s(c, l1)
	a = c + f
	d = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 456 <= uint32(a) {
			g = base.I32_div_u_s(a, int32(35))
			a = g
			d = d + 36
			continue
		}
		break
		break
	}
	h = base.I32_div_u_s(a*36&65532, (a+38)&65535)
	m.StepsLeft = b
	return d + h
}
func Fn2639(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e, p, q int32
	_, _, _ = f, g, k
	f = 57618164
	c = *(*int32)(unsafe.Add(b, _consts[38]))
	if c != 0 {
		goto b
	}
	d = 0
c:
	*(*int32)(unsafe.Add(b, _consts[38])) = d
	k = 57618168
	l = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	n = Fn2609(m, l, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[39])) = n
	e = *(*int32)(unsafe.Add(b, _consts[40]))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn2388(m, c, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2377(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	p = Fn2377(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[40])) = p
	goto e
}
func Fn2817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, g, h, f int32
	d = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	b = Fn24561(m, d, l1)
	c = m.M
	a = m.StepsLeft
	e = 0
	if base.B2i32(b == e)|base.B2i32(l0 == b) != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b-1))))
	if g != 10 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b-2))))
	if h != 13 {
		goto a
	}
	f = 1
d:
	m.StepsLeft = a
	return f
a:
	d = b + 1
	goto b
c:
	f = base.B2i32(b != e)
	goto d
}
func Fn2859(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, c, i, e, j, k int32
	var l, n, f float64
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 1 {
		goto b
	}
	e = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if j == 5 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn4724(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = n
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn690(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	l = *(*float64)(unsafe.Add(b, uint32(e)))
	f = l
	goto d
}
func Fn2863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, c, i, j, k, l, e, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 1 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if j == l2 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	d = 1
	m.StepsLeft = a - 1
	Fn690(m, d, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	if l2 != 9 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	e = Fn4628(m, 57527752, l)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	f = o
f:
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
e:
	f = 0
	goto f
}
func Fn2873(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, i, c, j, k, e int32
	f = 3
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	switch g - 4 {
	case 0, 1:
		e = f
		goto a
	case 2:
		goto c
	default:
	}
b:
	e = 2
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(d)+16)))
	if 57 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = 0
	m.StepsLeft = a - 1
	j = Fn4706(m, d+16, i, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j != 0 {
		e = f
		goto a
	}
	goto b
d:
	m.StepsLeft = a
	return
}
func Fn2889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, e, i, d, j, k, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn24537(m, h, c+12, 10)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l1)))
		k = *(*int32)(unsafe.Add(b, uint32(l0)))
		*(*int32)(unsafe.Add(b, uint32(l1))) = j + (k - d)
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
	} else {
	}
	m.G0 = c + 16
	if 2147483646 < uint32(e) {
		f = -1
	} else {
		f = e
	}
	m.StepsLeft = a
	return f
}
func Fn2950(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, f, l, n, d, o, g, h, i, p, q, c int32
	j = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	e = Fn101(m, l0, 0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	f = 0
	l = *(*int32)(unsafe.Add(b, _consts[42]))
	n = *(*int32)(unsafe.Add(b, _consts[43]))
	m.StepsLeft = a - 1
	d = Fn102(m, l0, f, l, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if g != 0 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	i = Fn3215(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(i)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+100)) = q
	c = i
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if h != 0 {
		c = h
		goto b
	}
	goto c
	goto c
}
func Fn3001(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, h, i, c, j, k int32
	_ = g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[44]))
	if d == 0 {
		goto b
	}
	c = d
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = k + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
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
	m.StepsLeft = a - 1
	g = Fn1391(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, _consts[16]))
	c = i
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
}
func Fn3026(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, d, k, f, l, n, g, c, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		m.StepsLeft = b - 1
		Fn689(m)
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
	j = m.G0
	e = 16
	d = j - e
	m.G0 = d
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(k)
	m.StepsLeft = b - 1
	f = Fn340(m, 8638773, 12, d+15)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	m.G0 = d + e
	if f != 0 {
		g = f
	} else {
		g = l
	}
	if n != 0 {
		c = g
	} else {
		c = 0
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		m.StepsLeft = b
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
}
func Fn3077(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, n, i, j, o, k, l int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(l1 == c)|d&16 != 0 {
		e = d & 4
	} else {
		e = c
	}
	if e == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		if f != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(f)+56))
			if g < 0 {
				*(*int32)(unsafe.Add(a, _consts[13])) = 8
				h = -1
			} else {
				h = g
			}
			i = h
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			i = n
		}
		m.StepsLeft = b - 1
		j = Fn24349(m, i, l0+32)
		a = m.M
		b = m.StepsLeft
		o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if j != 0 {
			k = 0
		} else {
			k = 4
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o&-5 | k
		l = j
	} else {
		l = c
	}
	m.StepsLeft = b
	return l
}
func Fn3078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, f, g, h, d, j, k int32
	m.StepsLeft = b - 1
	c = Fn5018(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	base.MemoryFill(m, c+16, e, int32(160))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738371
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f < e {
		goto b
	}
	g = f
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	m.StepsLeft = b - 1
	d = Fn3170(m, 57120476, c, h, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(d)+84))
		*(*int32)(unsafe.Add(a, uint32(d)+84)) = k | 1
		m.StepsLeft = b
		return d
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8
	g = -1
	goto c
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, e, c, f, d, g, o, w, x, h, p, q, r, i, j int32
	var y, z, A, s, t, u, B, C, k, D, E, v int32
	if l2&4 == 0 {
		goto b
	}
	k = l1
c:
	if l2&1 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	E = Fn24830(m, k, l3, 0)
	b = m.M
	a = m.StepsLeft
	v = E
e:
	m.StepsLeft = a
	return v
b:
	l = 8975445
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if n != 0 {
		goto f
	}
	r = l
g:
	i = r
	j = 0
a:
	m.StepsLeft = a - 1
	y = Fn24439(m, j)
	b = m.M
	a = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	A = Fn24439(m, z)
	b = m.M
	a = m.StepsLeft
	if y-A != 0 {
		goto h
	}
	s = 7
i:
	t = l1 + s
	u = 1
	m.StepsLeft = a - 1
	B = Fn1444(m, t, int32(uint32(l2^-1)>>(uint(u)%32))&u)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	if B != 0 {
		v = -1
		goto e
	}
	k = t
	goto c
f:
	e = l1 + 1
	c = l
	f = 6
	d = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = 0
	if base.B2i32(g == o)|base.B2i32(f == o) != 0 {
		i = c
		j = d
		goto a
	}
	if d != g {
		goto l
	}
m:
	h = 1
	p = c + h
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if q != 0 {
		e = e + h
		c = p
		f = f - h
		d = q
		goto k
	}
	r = p
	goto g
l:
	m.StepsLeft = a - 1
	w = Fn24439(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn24439(m, g)
	b = m.M
	a = m.StepsLeft
	if w != x {
		i = c
		j = d
		goto a
	}
	goto m
h:
	s = 0
	goto i
j:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	D = Fn24830(m, k, l3, 1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return D
}
func Fn3109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	if l2&8 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l7
	m.StepsLeft = a - 1
	f = Fn4499(m, 0, l6, l7)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
	d = 8817004
e:
	m.StepsLeft = a - 1
	Fn3107(m, d, l1, 0, l3, l4, l5, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	d = i
	goto e
}
func Fn3154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e int32
	if l0 != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn24279(m, d, 8192, 8717023, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[45]))
	if i != 0 {
		goto c
	}
	e = 92
d:
	m.StepsLeft = a
	return e
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 2 <= uint32(c) {
		goto e
	}
	if c == 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a - 1
	Fn698(m, l1, 8545419, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return -500
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return -1
c:
	e = -500
	goto d
}
func Fn3180(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, e, k, l, f, g, c, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	if i <= j {
		goto b
	}
	h = 0
c:
	m.StepsLeft = a
	return h
b:
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+64)))
	if d&8 != 0 {
		c = d
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	k = Fn3181(m, l0, 12, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+64)))
	if k != -1 {
		c = f
		goto a
	}
	g = f | 8
	*(*uint16)(unsafe.Add(b, uint32(l0)+64)) = uint16(g)
	c = g
a:
	h = int32(uint32(c&8) >> 3)
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn3185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, g, e, h, i, j, f, k, l int32
	d = 0
	base.MemoryFill(m, l1, d, int32(144))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c == d {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return h
a:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(j)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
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
	return -1
}
func Fn3213(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d, g, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto a
	}
	c = 0
b:
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
d:
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = f
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn94(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto f
	}
	m.StepsLeft = b
	return
}
func Fn3244(m *base.Module) int32 {
	a := m.M
	var d, c, g, l, e, n, h, o, p, q, r, b, s, i, j, k int32
	var t, f int32
	d = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if c == d {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == 1 {
		k = g
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n == 1 {
		b = e
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if o&252 != 204 {
		b = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	b = r
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s - 1 {
	case 0:
		k = b
		goto b
	case 1:
		goto d
	default:
		f = d
	}
a:
	return f
b:
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = t + 16
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 0 {
		goto e
	}
	j = 8597790
f:
	return j
e:
	j = i + 16
	goto f
}
func Fn3250(m *base.Module) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, c, d, h, i, g int32
	e = *(*int32)(unsafe.Add(b, _consts[47]))
	if e != 0 {
		goto b
	}
	f = 57623824
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		goto e
	}
a:
	f = c + 32
	goto c
b:
	g = e
f:
	m.StepsLeft = a
	return g
g:
	i = *(*int32)(unsafe.Add(b, uint32(d)+104))
	g = i
	goto f
d:
	m.StepsLeft = a
	return 0
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h != 1 {
		goto g
	}
	goto a
	goto a
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, b, f, g, h, i int32
	var j, k int64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = c - 1
	Fn3258(m, l0, l1, h, d, 2, b, d, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn3344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	d = *(*int32)(unsafe.Add(a, _consts[45]))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)+12))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if f == 1 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
			if g == 149 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[48])) = c
				*(*int32)(unsafe.Add(a, uint32(b))) = 57624192
			}
		}
	}
	return
}
func Fn3609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, e, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + g
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	} else {
	}
	return l1 + 28
}
func Fn3641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 4 {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		e = d + 1
		if e < d {
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = 5
			*(*int64)(unsafe.Add(b, uint32(c))) = 4746794007248502784
		} else {
			*(*int32)(unsafe.Add(b, uint32(c))) = e
		}
		m.StepsLeft = a
		return l1 + 28
	}
	m.StepsLeft = a - 1
	h = Fn3642(m, l0, l1)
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
func Fn3647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, h, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + f
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 4 {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		e = d - 1
		if d <= e {
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = 5
			*(*int64)(unsafe.Add(b, uint32(c))) = -4476578029604175872
		} else {
			*(*int32)(unsafe.Add(b, uint32(c))) = e
		}
		m.StepsLeft = a
		return l1 + 28
	}
	m.StepsLeft = a - 1
	h = Fn3648(m, l0, l1)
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
func Fn3720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, e, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = g + h
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	} else {
	}
	return l1 + 28
}
func Fn3887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e, j, k, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+f)+8)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4699(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return l + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, d int32
	e = *(*int32)(unsafe.Add(b, _consts[49]))
	if e <= 0 {
		goto a
	}
	d = l1 + 28
b:
	m.StepsLeft = a
	return d
a:
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if f != 0 {
		goto c
	}
d:
	h = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	if h != 1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn3346(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	m.StepsLeft = a
	return i
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+g)+8)) = 3
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn4186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + h
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	} else {
	}
	return l1 + 28
}
func Fn4243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, p, f, g, q, h, e, r, s, t, u int32
	var i, d, v int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 0 {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	if p == 0 {
		goto h
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3317(m, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn3316(m, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto g
h:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f == 10 {
		goto j
	}
	h = l0
	e = f
k:
	switch e {
	case 0:
		i = 8620802
		goto c
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	u = Fn686(m, e)
	a = m.M
	b = m.StepsLeft
	d = u
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4525(m, 8599481, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto i
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	e = q
	goto k
c:
	d = i
	goto a
m:
	i = 8667596
	goto c
l:
	d = 8681743
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = t + 16
	goto a
}
func Fn4281(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, d, k, l, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn3342(m, l0+4, h, c+12, i+j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return 0
	}
	if d == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = l
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 20
		e = l1 + 28
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn4290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d + c
	if base.B2i32(c < 0) != base.B2i32(e < d) {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	e = d - c
	if base.B2i32(0 < c) != base.B2i32(e < d) {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = d - c
	if base.B2i32(0 < c) != base.B2i32(e < d) {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_convert_i32_s(d), base.F64_convert_i32_s(c))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, k, d, l, e, n int32
	var o int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(g)>>(uint(h<<1+6)%32))&3 != 0 {
		m.StepsLeft = b - 1
		i = Fn3730(m, l0, l1)
		a = m.M
		b = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	o = *(*int64)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = c + l
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	m.StepsLeft = b
	return l1 + 28
}
func Fn4445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var e, f, b, g, h, c, i, d int32
	if l1 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = 1
	if l0 == l1 {
		d = e
	} else {
		f = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = *(*int32)(unsafe.Add(j, uint32(f)+8))
			if l1 != b {
				g = b
			} else {
				g = 0
			}
			if g != 0 {
				f = b
				continue
			}
			break
			break
		}
		if b != 0 {
			d = e
		} else {
			h = l1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = *(*int32)(unsafe.Add(j, uint32(h)+8))
				if c != 0 {
					i = base.B2i32(l0 != c)
				} else {
					i = 0
				}
				if i != 0 {
					h = c
					continue
				}
				break
				break
			}
			d = base.B2i32(c != 0)
		}
	}
	m.StepsLeft = a
	return d
}
func Fn4459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, l, n, e, j, o, c, p, q, r, s, k, f int32
	d = 0
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if g == d {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if i == 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	e = base.B2i32(l == n)
a:
	if e == 0 {
		f = 1
		goto b
	}
	j = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	c = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c == l1 {
		f = j
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p&-1073741824 == 1073741824 {
		goto c
	}
d:
	f = 1
b:
	m.StepsLeft = b
	return f
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if q&64 != 0 {
		goto e
	}
	k = c
f:
	if k == l1 {
		f = j
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	r = Fn4425(m, c)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	k = s
	goto f
}
func Fn4516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, e, i int32
	m.StepsLeft = a - 1
	c = Fn4499(m, 0, l3, l4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4512(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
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
c:
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, e, h int32
	d = l2 + l3
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn347(m, l1, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if 4294967293 < uint32(l5-3) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if base.B2i32(e == c)|base.B2i32(0 <= c|e) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4517(m, 2, 8633255, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	m.StepsLeft = a
	return 0
}
func Fn4555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, w, o, x, y, f, g, z, p, h, q, d, e, A, r int32
	var B, C, s, i, t, j, k, D, l, u, E, v, F int32
	_ = x
	n = 0
	m.StepsLeft = a - 1
	c = Fn4783(m, l1, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o == 0 {
		goto f
	}
	f = o
g:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(b, uint32(g+(z|f)<<2)))
	if p == -1 {
		goto b
	}
	h = p + g
	q = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if q == c {
		j = h
		goto c
	}
	d = h
	e = q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(A != f) != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != B {
		goto d
	}
	m.StepsLeft = a - 1
	C = Fn24540(m, e+16, c+16, r)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		j = d
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if s == -1 {
		goto b
	}
	i = s + g
	t = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if t != c {
		d = i
		e = t
		goto h
	}
	j = i
c:
	k = j
i:
	if k != 0 {
		goto j
	}
	l = n
k:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	v = E - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		goto e
	}
	if u&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	x = Fn4538(m, c)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = y
	goto g
b:
	k = 0
	goto i
j:
	D = *(*int32)(unsafe.Add(b, uint32(k)))
	l = D
	goto k
l:
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
}
func Fn4559(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d int32
	m.StepsLeft = c - 1
	a = Fn5044(m, 44)
	b = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = 131
		*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
		*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+16)) = 10715036
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
		*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
		*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn4574(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var g, h, c, d, i, e, j, f int32
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	c = h
	d = g * 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			i = *(*int32)(unsafe.Add(b, uint32(c)))
			if i != l0 {
			} else {
				e = c + 4
				j = *(*int32)(unsafe.Add(b, uint32(e)))
				if j != l1 {
				} else {
					*(*int32)(unsafe.Add(b, uint32(e))) = l2
				}
			}
			f = 12
			c = c + f
			d = d - f
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn4580(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var h, i, j, b, d, e, k, l, n, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = j
	d = i
	e = h * 24
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if e != 0 {
			k = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
			if k != 12 {
				f = b
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(d)))
				n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
				if n != 0 {
					f = b
				} else {
					f = b - 1
				}
			}
			g = 24
			b = f
			d = d + g
			e = e - g
			continue
		}
		break
		break
	}
	m.StepsLeft = c
	return b
}
func Fn4629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, h, e, f, c, i, j, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = d + (h|l1)<<2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == -1 {
		goto d
	}
	c = f + d
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if l1 == i {
		goto e
	}
a:
	e = c + 12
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
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if j == 0 {
		g = c
		goto b
	}
	goto a
	goto a
}
func Fn4638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int64
	var g, h int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn4660(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j, k int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn728(m, e, 8389582, a)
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
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(a)+12))
	j = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn4661(m, h, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4665(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, r, i, j, s, c, k, d, t, u, v, l, w, n, x int32
	var o, p, e, y, z, f, q, A int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		goto d
	}
	i = l1
	j = g
e:
	if j != 8 {
		goto f
	}
	c = l0 - 48
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	d = int32(uint32(k) >> 3)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t&4 != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = n + (x|d)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto a
	}
	e = p + n
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == y {
		goto i
	}
j:
	o = e + 12
	goto h
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = r
	goto e
f:
	m.StepsLeft = b - 1
	Fn4525(m, 8462422, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
k:
	m.StepsLeft = b
	return
l:
	if f != 0 {
		goto m
	}
c:
	m.StepsLeft = b
	return
b:
	goto l
a:
	f = 0
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(u) <= uint32(d) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = v + d<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if w != 0 {
		f = l
		goto b
	}
	goto a
i:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z == 0 {
		f = e
		goto b
	}
	goto j
m:
	q = 1
	m.StepsLeft = b - 1
	Fn4649(m, k, c|q, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	goto c
	goto c
}
func Fn4740(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, k, l, n, o, e int32
	f = m.G0
	c = f - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	h = *(*int32)(unsafe.Add(b, uint32(g)+72))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, c+16, 18)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn4517(m, 4096, 8619145, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	e = base.B2i32(k == 3)
	goto c
}
func Fn4772(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var c, e, a, g, d int32
	c = l0 + 16
	e = *(*int32)(unsafe.Add(f, uint32(l0)+12))
	a = c
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = base.B2i32(uint32(c+e) <= uint32(a))
	if uint32(c+e) <= uint32(a) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if base.B2i32(uint32((d-123)&255) < 181)|base.B2i32(uint32(d-58) < 7) != 0 {
		goto a
	}
	if 5 < uint32(d-91) {
		a = a + 1
		goto b
	}
a:
	m.StepsLeft = b
	return g
}
func Fn4785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	s := m.M
	var c, d, e, f, g, j, k, l, h, n, b, i, o, p, q, r int32
	if l0 == l2 {
		goto b
	}
	if uint32(l1) < uint32(l3) {
		goto c
	}
	c = l3
d:
	if uint32(l4) < uint32(c) {
		goto e
	}
	d = c
f:
	e = 0
	if d == e {
		b = e
		goto a
	}
	f = l0
	g = l2
	j = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(s, uint32(f))))
	l = int32(*(*uint8)(unsafe.Add(s, uint32(g))))
	if k == l {
		goto h
	}
	b = k - l
a:
	if b != 0 {
		goto i
	}
	if uint32(l4) < uint32(l3) {
		goto j
	}
	i = l3
k:
	if uint32(l1) < uint32(i) {
		goto l
	}
	o = 1
m:
	if uint32(l4) < uint32(l1) {
		goto n
	}
	p = l1
o:
	if p != i {
		goto p
	}
	q = 0
q:
	r = q
r:
	m.StepsLeft = a
	return r
b:
	m.StepsLeft = a
	return 0
c:
	c = l1
	goto d
e:
	d = l4
	goto f
h:
	h = 1
	n = j - h
	if n != 0 {
		f = f + h
		g = g + h
		j = n
		goto g
	}
	b = e
	goto a
i:
	r = b
	goto r
j:
	i = l4
	goto k
l:
	o = -1
	goto m
n:
	p = l4
	goto o
p:
	q = o
	goto q
}
func Fn4796(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[51]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[52]))
	if d != 0 {
		goto d
	}
e:
	base.MemoryCopy(m, int32(57623164), l0, int32(56))
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(b, _consts[51])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4616(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[52]))
	m.StepsLeft = a - 1
	Fn5029(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[52])) = 0
	goto e
}
func Fn4799(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i int32
	e = 0
	*(*uint8)(unsafe.Add(b, _consts[53])) = uint8(e)
	m.StepsLeft = a - 1
	Fn4800(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[54]))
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
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, _consts[54])) = 0
	goto d
}
func Fn4803(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = *(*int32)(unsafe.Add(b, _consts[55]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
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
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(b, _consts[55])) = l0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn4811(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, b, g, h int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 2 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if c != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		} else {
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	} else {
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		if g&64 != 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
	}
	return
}
func Fn4835(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var p, x, c, q, d, e, f, g, y, z, r, s, h, A, t, i int32
	var j, k, l, B, C, u, v, n, w, o int32
	p = -1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if x != 3 {
		o = p
		goto a
	}
	c = l0 + 16
	q = 8458254
	if c == q {
		goto d
	}
	d = c
	e = q
	f = 3
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto f
	}
	g = 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[56]))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[56]))))
	if r == s {
		d = d + g
		e = e + g
		f = f - g
		goto e
	}
	h = r - s
b:
	if h == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if A != 3 {
		o = p
		goto a
	}
	t = 8457042
	if c == t {
		goto h
	}
	i = c
	j = t
	k = 3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto j
	}
	l = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[56]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[56]))))
	if u == v {
		i = i + l
		j = j + l
		k = k - l
		goto i
	}
	n = u - v
c:
	if n != 0 {
		goto k
	}
	w = 1
l:
	o = w
a:
	m.StepsLeft = a
	return o
d:
	h = 0
	goto b
f:
	h = 0
	goto b
g:
	m.StepsLeft = a
	return 0
h:
	n = 0
	goto c
j:
	n = 0
	goto c
k:
	w = -1
	goto l
}
func Fn4860(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, l, u, v, g, h, w, n, i, o, d, e, x, p int32
	var y, z, q, j, r, k, f, A, B, C int32
	_, _, _ = t, u, B
	s = m.G0
	c = s - 16
	m.G0 = c
	t = 57623244
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto d
	}
	g = l
e:
	h = *(*int32)(unsafe.Add(a, _consts[57]))
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	n = *(*int32)(unsafe.Add(a, uint32(h+(w|g)<<2)))
	if n == -1 {
		goto a
	}
	i = n + h
	o = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if o == l0 {
		k = i
		goto b
	}
	d = i
	e = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(x != g) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != y {
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn24540(m, e+16, l0+16, p)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		k = d
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == -1 {
		goto a
	}
	j = q + h
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r != l0 {
		d = j
		e = r
		goto f
	}
	k = j
b:
	f = k
g:
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	B = Fn4592(m, 57623244, l0, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto i
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	u = Fn4538(m, l0)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = v
	goto e
a:
	f = 0
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A | l1
	goto j
i:
	m.StepsLeft = b
	return
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, f, d, h, i, j, k int32
	e = 3
	if base.B2i32(l2&e == 0)|base.B2i32(l2 == e) != 0 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(uint32(c-768) < 3)|base.B2i32(c == 516)|base.B2i32(c == 550) == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if g != 4 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	d = Fn4830(m, f, 156, l0, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 4
	*(*uint8)(unsafe.Add(b, uint32(d)+27)) = uint8(i)
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4519(m, 64, 8421690, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a
	return
}
func Fn4906(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, h, d, i, j, k int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn4868(m, b+8, f)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
	switch h - 1 {
	case 0:
		goto c
	case 1, 3:
		goto d
	default:
	}
b:
	m.G0 = b + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4897(m, b+8)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	d = 0
	m.StepsLeft = a - 1
	i = Fn4830(m, d, 70, b+8, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(i)+16)) = 4
	goto b
}
func Fn4942(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, p, e, q, r, i, s, f, g, j, k, l, h, n, o, b int32
	d = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if p != 256 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if q != 64 {
		b = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if r != 6 {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if s != 7 {
		b = d
		goto a
	}
	f = i + 16
	g = 8847971
	j = 7
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k == l {
		goto c
	}
	o = k - l
d:
	b = base.B2i32(o == 0)
a:
	m.StepsLeft = c
	return b
c:
	h = 1
	n = j - h
	if n != 0 {
		f = f + h
		g = g + h
		j = n
		goto b
	}
	o = 0
	goto d
}
func Fn4955(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c == 1 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+25)) = uint8(c)
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if h == 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = k
	m.StepsLeft = a
	return
a:
	d = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+25)) = uint8(d)
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = Fn4916(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	i = Fn4832(m, l1+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	m.StepsLeft = a
	return
}
func Fn4960(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, c, g, f int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	b = 0
	c = l0 + 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == e {
			break
		}
		g = *(*int32)(unsafe.Add(d, uint32(c)))
		f = int32(*(*uint16)(unsafe.Add(d, uint32(g))))
		if base.B2i32(f == 258)|base.B2i32(f == 549) != 0 {
			break
		}
		b = b + 1
		c = c + 4
		continue
		break
	}
	m.StepsLeft = a
	return base.B2i32(uint32(b) < uint32(e))
}
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, l, n, f, g int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if i == 1 {
		goto b
	}
	g = -1
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return g
b:
	d = c + 8
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn4868(m, d, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	l = Fn4885(m, l0, 123, d, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l2 == 18 {
		goto d
	}
	f = int32(1) << (uint(l2) % 32)
e:
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = f
	g = e
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	f = 12
	goto e
}
func Fn4990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[59])) = uint8(e)
	f = *(*int32)(unsafe.Add(b, _consts[27]))
	if f == 0 {
		goto a
	}
b:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+164)))
	m.G0 = c + 16
	m.StepsLeft = a
	return 0 - i
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4989(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn5058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, h, i, j, k, f, d, l int32
	c = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	e = Fn5001(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+232)))
	m.StepsLeft = a - 1
	i = Fn5002(m, c, l0-h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+232)))
	f = i - k<<1
	if uint32(f) < uint32(l1) {
		goto d
	}
	d = l1
e:
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn5059(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	d = f
	goto e
f:
	base.MemoryCopy(m, e, l0, d)
	goto g
}
func Fn5076(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, b, g, c, h, i, f int32
	e = 0
	if l0 == e {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn24553(m, l0)
	d = m.M
	a = m.StepsLeft
	if b < 0 {
		f = e
		goto a
	}
	g = *(*int32)(unsafe.Add(d, _consts[61]))
	m.StepsLeft = a - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, b+1)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if c == 0 {
		f = e
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	i = 0
	*(*uint8)(unsafe.Add(d, uint32(b+c))) = uint8(i)
	f = c
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, c, l0, b)
	goto e
}
func Fn5082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, i, j, e, k, f, g, h int32
	if l0 != l1 {
		goto a
	}
b:
	h = 0
c:
	m.StepsLeft = a
	return h
a:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	c = l0
	d = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[62]))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[62]))))
	f = j - k
	if f != 0 {
		h = f
		goto c
	}
	g = 1
	if e != 0 {
		c = c + g
		d = d + g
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
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, e, i int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c)|base.B2i32(l3 < c) != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5106(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = h
f:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn5112(m, l0, l1, 0, l2, l3, -1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return l2
c:
	e = 0
	goto f
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
	m.StepsLeft = a - 1
	Fn5112(m, l0, l1, 0, d, l3, -1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, h, e, i int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c)|base.B2i32(l3 < c) != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5106(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = h
f:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn5112(m, l0, l1, 0, l2, -1, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return l2
c:
	e = 0
	goto f
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
	m.StepsLeft = a - 1
	Fn5112(m, l0, l1, 0, d, -1, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aw, f, ax, F, G, H, I, J, k, K, L, l, N, O, P int32
	var Q, g, n, R, S, o, T, U, p, V, W, X, Y, Z, aa, h int32
	var q, ab, ac, r, ad, ae, s, af, ag, ah, ai, aj, i, t, u, ak int32
	var al, am, an, ay, v, ao, w, ap, x, aq, c, az, ar, aA, aB, aC int32
	var y, z, aD, A, B, aE, as, at, e, C, au, D, E, av, aF, aG int32
	var j int32
	d = 0
	aw = m.G0
	f = aw - 16
	m.G0 = f
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		j = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ax == 0 {
		j = d
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	G = base.I32_rotl(F, int32(15))
	H = F ^ 15104
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if I == 0 {
		goto f
	}
	J = H
	k = 0
	K = G
	L = I
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = (J + L) * 9
	N = base.I32_rotl(l+K, int32(7)) * 5
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k+(l1+1)))))
	if O != 0 {
		J = l
		k = k + 1
		K = N
		L = O
		goto g
	}
	P = l
	Q = N
h:
	g = P * 9
	n = base.I32_rotl(Q+g, int32(7)) * 5
	if l2 == 0 {
		Z = g
		aa = n
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if R == 0 {
		goto j
	}
	S = g
	o = 0
	T = n
	U = R
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = (S + U) * 9
	V = base.I32_rotl(p+T, int32(7)) * 5
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o+(l2+1)))))
	if W != 0 {
		S = p
		o = o + 1
		T = V
		U = W
		goto k
	}
	X = p
	Y = V
l:
	Z = X
	aa = Y
i:
	h = Z * 9
	q = base.I32_rotl(aa+h, int32(7)) * 5
	if l3 == 0 {
		aj = h
		i = q
		goto m
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if ab == 0 {
		goto n
	}
	ac = h
	r = 0
	ad = q
	ae = ab
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = (ac + ae) * 9
	af = base.I32_rotl(s+ad, int32(7)) * 5
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(r+(l3+1)))))
	if ag != 0 {
		ac = s
		r = r + 1
		ad = af
		ae = ag
		goto o
	}
	ah = s
	ai = af
p:
	aj = ah
	i = ai
m:
	t = aj ^ i + base.I32_rotl(i, int32(14))
	u = t ^ i + base.I32_rotl(t, int32(26))
	ak = u ^ t + base.I32_rotl(u, int32(5))
	al = ak ^ u + base.I32_rotl(ak, int32(24))
	am = f + 12
	an = *(*int32)(unsafe.Add(b, uint32(l0)))
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	v = ay - 1
	ao = v & al
	w = an + ao*20
	ap = *(*int32)(unsafe.Add(b, uint32(w)))
	if ap == 0 {
		goto q
	}
	x = 0
	aq = ap
	c = w
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq != al|-2147483648 {
		goto a
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if base.B2i32(az == 0)|base.B2i32(ar != l1) != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if aA != l2 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aB == l3 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	aC = Fn24546(m, ar, l1)
	b = m.M
	a = m.StepsLeft
	if aC != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if base.B2i32(l2 == y)|base.B2i32(z == y) == y {
		goto s
	}
	if l2|z != 0 {
		goto a
	}
t:
	A = 0
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if base.B2i32(l3 == A)|base.B2i32(B == A) == A {
		goto u
	}
	if l3|B != 0 {
		goto a
	}
d:
	D = c
	E = 1
e:
	*(*int32)(unsafe.Add(b, uint32(am))) = E
	av = D
v:
	aF = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if aF == 0 {
		j = d
		goto b
	}
	aG = *(*int32)(unsafe.Add(b, uint32(av)+16))
	j = aG
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
f:
	P = H
	Q = G
	goto h
j:
	X = g
	Y = n
	goto l
n:
	ah = h
	ai = q
	goto p
q:
	*(*int32)(unsafe.Add(b, uint32(am))) = 0
	av = w
	goto v
a:
	as = 0
	at = x + (ao + 1)
	if at&v != 0 {
		goto w
	}
	e = an
x:
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	if C == 0 {
		D = e
		E = as
		goto e
	}
	au = x + 1
	if uint32(au) <= uint32((at-C)&v) {
		x = au
		aq = C
		c = e
		goto r
	}
	D = e
	E = as
	goto e
s:
	m.StepsLeft = a - 1
	aD = Fn24546(m, z, l2)
	b = m.M
	a = m.StepsLeft
	if aD == 0 {
		goto t
	}
	goto a
u:
	m.StepsLeft = a - 1
	aE = Fn24546(m, B, l3)
	b = m.M
	a = m.StepsLeft
	if aE != 0 {
		goto a
	}
	goto d
w:
	e = c + 20
	goto x
}
func Fn5175(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, f, j, k, l, n, o, p, g, d int32
	var h int64
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i&7 != 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != f {
		goto b
	}
	g = f
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	d = g
a:
	m.StepsLeft = b
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	k = Fn5075(m, e, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		g = k
		goto c
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn5177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if e&3 != 0 {
			c = b
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(d) < uint32(l1) {
				c = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d - l1
				f = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(l0))) = f + l1
				g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g - l1
				c = l1
			}
		}
	}
	return c
}
func Fn5252(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, l, n, o, p, q, c, e, f, g, r, h int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	o = Fn5423(m, l0+108, d, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = o & q
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c <= 0 {
		goto b
	}
	e = 1
	f = c - e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c != e {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(g+f<<2))) = 0
b:
	goto d
e:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(g+c<<2-8)))
	h = r
	goto g
}
func Fn5256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, k, l, n, o, p, c, e, f, g, q, h int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	n = Fn5423(m, l0+108, d, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n & p
a:
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c <= 0 {
		goto b
	}
	e = 1
	f = c - e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c != e {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(g+f<<2))) = 0
b:
	goto d
e:
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(g+c<<2-8)))
	h = q
	goto g
}
func Fn5291(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, c, i, j, d, e, y, z, k, A, l, n, o, p, q, f int32
	var g, B, C, r, D, s, t, u, v, w, E, F, G, h int32
	_ = E
	x = m.G0
	c = x - 16
	m.G0 = c
	i = 10768316
	j = 8932481
	if l0 != j {
		goto b
	}
c:
	o = 0
d:
	p = o
e:
	if p == 0 {
		h = i
		goto a
	}
	q = 8930026
	if l0 != q {
		goto f
	}
g:
	u = 0
h:
	v = u
i:
	if v == 0 {
		h = i
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	E = Fn5289(m, l0, 3, w, w, c+12)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = G
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	if l0 == 0 {
		goto k
	}
	d = l0
	e = j
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[62]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[62]))))
	l = z - A
	if l != 0 {
		o = l
		goto d
	}
	n = 1
	if k != 0 {
		d = d + n
		e = e + n
		goto l
	}
	goto c
k:
	p = -1
	goto e
f:
	if l0 == 0 {
		goto m
	}
	f = l0
	g = q
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[62]))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[62]))))
	s = C - D
	if s != 0 {
		u = s
		goto h
	}
	t = 1
	if r != 0 {
		f = f + t
		g = g + t
		goto n
	}
	goto g
m:
	v = -1
	goto i
j:
	m.StepsLeft = a
	return 0
}
func Fn5295(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l, n, o int32
	if l0 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if d&1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, d, b, g, c, f int32
	_ = g
	if l3 == 0 {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l4))) = e
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		return e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = base.B2i32(d < b)
	if d < b {
		c = d
	} else {
		c = b
	}
	if c != 0 {
		base.MemoryCopy(m, l1, l3, c)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	if d < b {
		f = -3
	} else {
		f = b
	}
	return f
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, h, e, f, p, c, g, i, q, d, r, j, s, k, l, n int32
	if l2 <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = 0
	e = l1
	f = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	g = Fn24365(m, o, c+8, 1, c+4)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = q
d:
	m.G0 = c + 16
	if d < 0 {
		goto e
	}
	l = h + d
	n = f - d
	if 0 < n {
		h = l
		e = e + d
		f = n
		goto b
	}
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
c:
	if g == 76 {
		goto f
	}
	i = g
g:
	*(*int32)(unsafe.Add(b, _consts[13])) = i
	d = -1
	goto d
f:
	i = 8
	goto g
e:
	r = *(*int32)(unsafe.Add(b, _consts[13]))
	j = r - 2
	if uint32(j) <= 73 {
		goto h
	}
	k = 1500
i:
	m.StepsLeft = a
	return 0 - k
h:
	s = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[64])))
	k = s
	goto i
}
func Fn5359(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, j, d, e, f, k, l int32
	_ = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c&512 != 0 {
		goto a
	}
	if c&1024 == 0 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = j + 1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if d < e {
		goto d
	}
	f = e
e:
	m.StepsLeft = a - 1
	k = Fn5310(m, h, i*f, l0+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, _consts[65]))
	if g == 0 {
		goto a
	}
	goto c
d:
	f = d
	goto e
f:
	m.StepsLeft = a
	return
}
func Fn5362(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, e, i, j, f, k, l, n, o int32
	_ = k
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto d
	}
	d = -1
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto h
	}
b:
	n = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	g = Fn5318(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = g
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	i = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	k = Fn5317(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5372(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn5373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, h, e, f int32
	if l0 == 0 {
		m.StepsLeft = b
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		f = 1
	} else {
		f = 0
	}
	m.StepsLeft = b
	return f
}
func Fn5394(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e, j, k, l, n int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto i
	}
b:
	l = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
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
	h = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	j = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5442(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, h, f, i, j, k, l int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto h
	}
a:
	k = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d != 0 {
		c = d
		goto e
	}
	goto d
f:
	g = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto g
	}
b:
	m.StepsLeft = a
	return
h:
	i = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, e, h, i, j, k, d int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(f == 18)|base.B2i32(l0 == l1) != 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g == 18 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	j = Fn5478(m, h, l1, i, l0, e, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return l1
c:
	m.StepsLeft = a
	return 0
}
func Fn5480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, e, h, i, j, k, d int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(f == 18)|base.B2i32(l0 == l1) != 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g == 18 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	j = Fn5478(m, h, l1, i, e, l0, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = j
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return l1
c:
	m.StepsLeft = a
	return 0
}
func Fn5552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var f, b, g, c, j, h, i, e int32
	f = -1
	if l1 == 0 {
		e = f
		goto a
	}
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(b)+16))
	if g != 0 {
		goto d
	}
b:
	i = *(*int32)(unsafe.Add(d, uint32(b)+20))
	if i != 0 {
		b = i
		goto c
	}
	e = 0
a:
	m.StepsLeft = a
	return e
d:
	c = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) < uint32(c+20) {
		goto f
	}
	j = *(*int32)(unsafe.Add(d, uint32(c)+4))
	if !(uint32(j) < uint32(l1)) {
		m.StepsLeft = a
		return 1
	}
f:
	h = *(*int32)(unsafe.Add(d, uint32(c)))
	if h != 0 {
		c = h
		goto e
	}
	goto b
	goto b
}
func Fn5562(m *base.Module) int32 {
	b := m.M
	var d, e, a, f, c int32
	_, _ = d, e
	d = 57625620
	e = 57625616
	a = *(*int32)(unsafe.Add(b, _consts[66]))
	f = *(*int32)(unsafe.Add(b, _consts[67]))
	c = a ^ f
	*(*int32)(unsafe.Add(b, _consts[67])) = base.I32_rotl(c, int32(13))
	*(*int32)(unsafe.Add(b, _consts[66])) = c<<9 ^ base.I32_rotl(a, int32(26)) ^ c
	return (a*-957401248 | int32(uint32(a*-1640531525)>>27)) * 5
}
func Fn5594(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d int32
	var e int64
	f = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = c - 1
	a = m.T0[f].(func(*base.Module, int32) int32)(m, 216)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		d = 0
		base.MemoryFill(m, a+8, d, int32(208))
		*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
		*(*int32)(unsafe.Add(b, uint32(a))) = l0
		e = 0
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
		*(*int64)(unsafe.Add(b, uint32(a)+68)) = -1
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn5616(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, f, h, g, i, e, j, k, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, uint32(l0)+12))
		if d == 0 {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, uint32(d)+4))
			h = *(*int32)(unsafe.Add(c, uint32(f)+4))
			g = h - 2
			if base.B2i32(g == 0)|base.B2i32(g == 16) != 0 {
				b = a
			} else {
				i = *(*int32)(unsafe.Add(c, uint32(d)))
				if l1 == i {
					b = a
				} else {
					if l1 != 0 {
						e = l1
					} else {
						e = f
					}
					j = *(*int32)(unsafe.Add(c, uint32(e)+4))
					if j == 9 {
						b = a
					} else {
						k = *(*int32)(unsafe.Add(c, uint32(e)+24))
						b = k
					}
				}
			}
		}
	}
	return b
}
func Fn5719(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, f, j, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f != 0 {
		goto i
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, l0)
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
	Fn5719(m, c)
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
	Fn5719(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn5152(m, e, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn5152(m, f, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, h, e, i, f int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 <= d) == d {
		goto b
	}
	f = d
c:
	m.StepsLeft = a
	return f
b:
	g = *(*int32)(unsafe.Add(c, _consts[61]))
	m.StepsLeft = a - 1
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 160)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	base.MemoryFill(m, b, int32(0), int32(160))
	*(*int32)(unsafe.Add(c, uint32(b)+92)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+88)) = l0
	f = b
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	e = 0
	m.StepsLeft = a - 1
	Fn5534(m, e, e, e, 18, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var a, f, d, g, h, c, i int32
	a = 0
	f = m.G0
	d = f - 16
	m.G0 = d
	*(*int32)(unsafe.Add(e, uint32(d)+12)) = l2
	m.StepsLeft = b - 1
	g = Fn5537(m, a, a, a, a, a, 1, l0, 3, a, a, a, a, a, a, a, l1, l2)
	e = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g < 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	c = 0
	m.StepsLeft = b - 1
	Fn5534(m, c, c, c, 1, c)
	e = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, f, i, g, j, c, k, d int32
	e = 0
	if l2 == e {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	f = Fn5560(m, h, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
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
	Fn5534(m, c, c, c, 1, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	Fn6063(m, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5844(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, d, g int32
	if l0 == 0 {
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		f = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = f - 2
		if base.B2i32(d == 0)|base.B2i32(d == 16) != 0 {
			return c + 1
		}
		return c + 2
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	return g
}
func Fn5852(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, d int32
	b = 0
	if l0 == b {
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch e - 2 {
	case 0:
		f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		return base.B2i32(f == 0)
	default:
		c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if c == 0 {
			d = b
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)+104))
			if h != 1 {
				d = b
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)+100))
				d = i
			}
		}
		return d
	case 2:
		g = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		return base.B2i32(g == 0)
	}
}
func Fn5971(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i, j, k int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != -599541215 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn5940(m, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	if c != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	goto d
}
func Fn6005(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, i, f, d, j, k, p, l, q, g, n, o, r, h int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if b == e {
		h = e
		goto a
	}
	if l0 == b {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i&512 != 0 {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i | 512
	f = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if d == f {
		g = f
		goto b
	}
	if l0 == d {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j&512 != 0 {
		g = f
		goto b
	}
	k = 512
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j | k
	m.StepsLeft = c - 1
	p = Fn6005(m, l0, d)
	a = m.M
	c = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = *(*int32)(unsafe.Add(a, uint32(l)+48))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = q ^ k
	g = p
b:
	n = g
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	r = *(*int32)(unsafe.Add(a, uint32(o)+48))
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = r ^ 512
	h = n
a:
	m.StepsLeft = c
	return h
c:
	m.StepsLeft = c
	return l1
d:
	n = b
	goto e
}
func Fn6034(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, uint32(l0)))
		switch d - 1 {
		case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
			e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			b = e
		default:
			b = a
		}
	}
	return b
}
func Fn6035(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f int32
	var d int64
	e = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = c - 1
	a = m.T0[e].(func(*base.Module, int32) int32)(m, 32)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if a == 0 {
	} else {
		d = 0
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(a))) = d
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
		*(*int32)(unsafe.Add(b, uint32(a))) = 28
		if l1 == 0 {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
		}
	}
	m.StepsLeft = c
	return a
}
func Fn6195(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j int32
	c = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if c != 0 {
		goto a
	}
b:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if d != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	i = Fn4615(m, 57617976, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	m.StepsLeft = b
	return i
a:
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = 2908
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	goto b
c:
	m.StepsLeft = b - 1
	Fn4616(m, 57626064)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		f = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, _consts[75])) = f
		g = 0
		*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(g)
		goto d
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn6204(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, K, L, N, O, P, Q, R, o, S, p, T, U int32
	var q, V, W, X, Y, r, s, t, u, Z, aa, v, ab, ac, ad, c int32
	var w, ae, aF, af, aG, aH, aI, aJ, aK, ag, x, y, ah, aL, g, aM int32
	var aN, aO, aP, l, n, f, ai, aj, ak, al, am, an, ao, z, ap, A int32
	var aq, ar, B, as, at, au, av, C, D, E, F, aw, ax, G, ay, az int32
	var aA, d, H, aB, aQ, aC, aR, aS, aT, aU, aV, aD, I, J, aE, aW int32
	var h, aX, aY, aZ, a0 int32
	_, _ = aO, aZ
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 0
	if base.B2i32(j == e)|base.B2i32(k == e) != 0 {
		g = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if K == 0 {
		g = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	N = base.I32_rotl(L, int32(15))
	O = L ^ 15104
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if P != 0 {
		goto j
	}
	q = O
	V = N
k:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = q * 81
	Y = 7
	r = 5
	s = base.I32_rotl(X+base.I32_rotl(V+q*9, Y)*r, Y) * r
	t = s ^ X + base.I32_rotl(s, int32(14))
	u = t ^ s + base.I32_rotl(t, int32(26))
	Z = u ^ t + base.I32_rotl(u, r)
	aa = Z ^ u + base.I32_rotl(Z, int32(24))
	v = K - 1
	ab = aa & v
	ac = W + ab*20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		g = e
		goto a
	}
	c = ac
	w = 0
	ae = ad
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != aa|-2147483648 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(aF == 0)|base.B2i32(af != k) != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH == 0 {
		goto g
	}
f:
	m.StepsLeft = b - 1
	aI = Fn24546(m, af, k)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aK == 0 {
		goto g
	}
c:
	ag = w + (ab + 1)
	if ag&v != 0 {
		goto m
	}
	x = W
n:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		g = e
		goto a
	}
	ah = w + 1
	if uint32(ah) <= uint32((ag-y)&v) {
		c = x
		w = ah
		ae = y
		goto l
	}
	g = e
a:
	if g == l0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(i)+60))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	if base.B2i32(l == f)|base.B2i32(n == f) != 0 {
		h = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ai == 0 {
		h = f
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ak = base.I32_rotl(aj, int32(15))
	al = aj ^ 15104
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if am != 0 {
		goto q
	}
	B = al
	as = ak
r:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = B * 81
	av = 7
	C = 5
	D = base.I32_rotl(au+base.I32_rotl(as+B*9, av)*C, av) * C
	E = D ^ au + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	aw = F ^ E + base.I32_rotl(F, C)
	ax = aw ^ F + base.I32_rotl(aw, int32(24))
	G = ai - 1
	ay = ax & G
	az = at + ay*20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		h = f
		goto b
	}
	d = az
	H = 0
	aB = aA
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != ax|-2147483648 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aQ == 0)|base.B2i32(aC != n) != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aS == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	aT = Fn24546(m, aC, n)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV == 0 {
		goto i
	}
d:
	aD = H + (ay + 1)
	if aD&G != 0 {
		goto t
	}
	I = at
u:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		h = f
		goto b
	}
	aE = H + 1
	if uint32(aE) <= uint32((aD-J)&G) {
		d = I
		H = aE
		aB = J
		goto s
	}
	h = f
b:
	if h != l0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+60))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aZ = Fn5170(m, aX, aY, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto v
	}
e:
	m.StepsLeft = b
	return
j:
	Q = P
	R = O
	o = k + 1
	S = N
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = (R + Q&255) * 9
	T = base.I32_rotl(p+S, int32(7)) * 5
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if U != 0 {
		Q = U
		R = p
		o = o + 1
		S = T
		goto w
	}
	q = p
	V = T
	goto k
x:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = aL
	goto a
g:
	goto x
m:
	x = c + 20
	goto n
o:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aO = Fn5170(m, aM, aN, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		goto p
	}
v:
	m.StepsLeft = b
	return
q:
	an = am
	ao = al
	z = n + 1
	ap = ak
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = (ao + an&255) * 9
	aq = base.I32_rotl(A+ap, int32(7)) * 5
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ar != 0 {
		an = ar
		ao = A
		z = z + 1
		ap = aq
		goto y
	}
	B = A
	as = aq
	goto r
z:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = aW
	goto b
i:
	goto z
t:
	I = d + 20
	goto u
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, e, f, c, l, g, n, h, i int32
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l4
	m.StepsLeft = a - 1
	Fn6212(m, 1, 0, l3, l4, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return
	}
	e = *(*int32)(unsafe.Add(b, _consts[77]))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(e)+4))
		*(*int32)(unsafe.Add(b, uint32(e+24))) = f
		if f != 0 {
			c = f + 8
		} else {
			c = 0
		}
		if c == 0 {
		} else {
			l = *(*int32)(unsafe.Add(b, uint32(c)+16))
			if l != 0 {
			} else {
				g = 0
				m.StepsLeft = a - 1
				n = Fn24553(m, l0)
				b = m.M
				a = m.StepsLeft
				h = n + 1
				m.StepsLeft = a - 1
				i = Fn24565(m, h)
				b = m.M
				a = m.StepsLeft
				if base.B2i32(i == g)|base.B2i32(h == g) == g {
					base.MemoryCopy(m, i, l0, h)
				} else {
				}
				*(*int32)(unsafe.Add(b, uint32(c)+16)) = i
			}
		}
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
}
func Fn6237(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_ = j
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn6208(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	e = Fn6207(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l0 != h {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto e
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn6236(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, j, k, g, h, i, l, n, d int32
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(e)
	f = 9076928
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == e {
		d = f
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if j != 3 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if k != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if g != 0 {
		goto c
	}
	h = 9076928
d:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	i = Fn5491(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if i == 0 {
		d = f
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(n)
	d = i
	goto a
c:
	h = g
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn6265(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d, f, g, h, i, j int32
	m.StepsLeft = a - 1
	b = Fn11758(m, 20, 9076928, 0)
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
	d = 0
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = d
	if l0 <= d {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn6266(m, b, l0, 1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+4))
	m.StepsLeft = a - 1
	Fn11761(m, h, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, b, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
func Fn6276(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, i, f, g, j, h, d int32
	b = 0
	if l0 == b {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e == 0 {
			d = b
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			f = e - 1
			if f != 0 {
				g = f << 2
				if g != 0 {
					base.MemoryCopy(m, c, c+4, g)
				} else {
				}
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				h = j - 1
			} else {
				h = 0
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = h
			d = i
		}
	}
	return d
}
func Fn6326(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var f, b, n, i, j, c, g, o, k, l, h, d int32
	f = 0
	m.StepsLeft = a - 1
	b = Fn11741(m)
	e = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if b == 0 {
		d = f
		goto a
	}
	i = *(*int32)(unsafe.Add(e, uint32(b)+580))
	j = *(*int32)(unsafe.Add(e, uint32(b)+576))
	if i == j {
		d = f
		goto a
	}
	c = j
	g = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(e, uint32(b - -64 + c<<2)))
	if o != 0 {
		d = g
		goto a
	}
	k = 1
	l = g + k
	if c <= 0 {
		goto d
	}
	h = c - k
e:
	if i != h {
		c = h
		g = l
		goto c
	}
	d = l
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	h = 15
	goto e
}
func Fn6381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, g, c, f, h, i, j, k, e int32
	b = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	if base.B2i32(l0 == b)|base.B2i32(l2 == b) != 0 {
		e = b
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn6303(m, l1, l2, 0)
	d = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(d, uint32(c)+12)) = f
	if f == 0 {
		e = b
		goto a
	}
	i = *(*int32)(unsafe.Add(d, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn6260(m, c+12, l0+8, i, 24, 3081, 0)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = j
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn6394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, e int32
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	if l0 == d {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if base.B2i32(h == 1) == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6376(m, i, 3091, c+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn6412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, q, c, e, f, y, z, A, g, B, C, D, E, h, i int32
	var r, j, k, l, n, s, t, u, o, v, p, w, F int32
	d = *(*int32)(unsafe.Add(a, _consts[78]))
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	q = x
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q <= c {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	f = 0
	if base.B2i32(e == f)|base.B2i32(c < f) != 0 {
		g = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y <= c {
		g = 0
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+c<<2)))
	g = A
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	w = D
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w ^ F
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = 0
	if h == i {
		p = i
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r == 0 {
		p = i
		goto c
	}
	j = 0
	k = r
	l = h + 1
	n = 256
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = k & 223
	t = (k ^ int32(uint32(s)>>2)) & 15
	u = n | base.I32_extend8_s(s)
	o = int32(int64(j<<(uint(t)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(j))>>(uint(base.I64_extend_i32_u(32-t))%64))))) ^ u*u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != 0 {
		j = o
		k = v
		l = l + 1
		n = n + 256
		goto h
	}
	p = int32(uint32(o)>>16) ^ o
c:
	w = p
	goto g
d:
	q = -1
	goto e
f:
	m.StepsLeft = b
	return 0
}
func Fn6428(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, k, e, l, d int32
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	i = Fn6429(m, l0, g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = k & 128
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l&-129 | e
	d = 1
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
}
func Fn6485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k int32
	if l0 == l3 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6479(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if i == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn6476(m, l0, l0, l3)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8630390)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 3, 524550, c, c)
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
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
}
func Fn6532(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var c, i, d, e, j, g, f, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 < c {
		goto a
	}
	h = c
b:
	if h == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = c
	e = i + c<<2 - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if j != 0 {
		f = d
		goto f
	}
	g = 1
	if g < d {
		d = d - g
		e = e - 4
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	h = f
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	goto d
}
func Fn6534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, g, d, h, e int32
	if l1 < 0 {
		goto a
	}
	b = int32(uint32(l1) >> 5)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= b {
		goto a
	}
	c = l1 & 31
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = g + b<<2
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	e = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h & int32(int64(e<<(uint(c)%32))^int64(e))
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	return
}
func Fn6653(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, e, a, g, d, h, i, j int32
	_ = i
	f = m.G0
	e = 16
	a = f - e
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = 0
	*(*int32)(unsafe.Add(c, uint32(a))) = 9076928
	g = m.G0
	d = g - e
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = a
	h = *(*int32)(unsafe.Add(c, _consts[79]))
	m.StepsLeft = b - 1
	i = Fn36(m, h, 9047556, a)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = d + 16
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6660(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if e&1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11763(m, c, d, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn6441(m, c, d, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn6665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, e, l int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn6675(m, 0, c+12, h, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8631252)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 110, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, e, l int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn6674(m, 0, c+12, h, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8413182)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 110, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, h, e, i, f int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l2 == c) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(h)
	m.StepsLeft = b - 1
	e = Fn11758(m, 20, 9076928, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	f = base.B2i32(e != 0)
c:
	m.StepsLeft = b
	return f
a:
	f = 0
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn6761(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11763(m, d, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn6441(m, d, c, 9076928, 0)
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
func Fn6774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, j, k, f, l, c, n, o, p, q, g, r, s int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+56))
	if e != 0 {
		goto c
	}
	f = d
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = 0
	n = *(*int32)(unsafe.Add(b, uint32(f)+32))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l, c, c, c, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(q)+60))
	if g != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return o
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	i = m.T0[e].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = k
	goto d
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
e:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, i, v, w, j, k, l, c, x, n, o, y, d, e, z int32
	var p, A, B, q, r, s, f, C, t, u, D int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != h {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(p == 0)|base.B2i32(p != A) != 0 {
		t = p
		u = A
		goto a
	}
	B = 1
	q = e + B
	r = d + B
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if f == 0 {
		t = f
		u = s
		goto a
	}
	C = 1
	if f == s {
		q = q + C
		r = r + C
		goto g
	}
	t = f
	u = s
a:
	D = t - u
h:
	m.StepsLeft = b
	return D
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(i == 0)|base.B2i32(i != v) != 0 {
		n = i
		o = v
		goto b
	}
	w = 1
	j = g + w
	k = h + w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c == 0 {
		n = c
		o = l
		goto b
	}
	x = 1
	if c == l {
		j = j + x
		k = k + x
		goto i
	}
	n = c
	o = l
b:
	y = n - o
	if y != 0 {
		D = y
		goto h
	}
	goto d
e:
	if e != d {
		goto j
	}
	z = 0
k:
	m.StepsLeft = b
	return z
j:
	z = -1
	goto k
f:
	m.StepsLeft = b
	return 1
}
func Fn6787(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn6255(m, d, 3162, 3163, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn6254(m, h, 3164)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn6249(m, j)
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
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, i, d, r, j, k, c, f, s, t, u, g, l, h, v int32
	var n, w, x, y, o, p int32
	m.StepsLeft = a - 1
	e = Fn6573(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	if l2 < 0 {
		goto e
	}
	i = l2
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	j = r
h:
	k = i
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = k + 1
	if j <= c {
		goto j
	}
	f = 0
	if base.B2i32(d == f)|base.B2i32(c < f) != 0 {
		g = f
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if s <= c {
		g = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+c<<2)))
	g = u
a:
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	h = *(*int32)(unsafe.Add(b, uint32(l)+12))
	v = *(*int32)(unsafe.Add(b, uint32(e)+12))
	n = h - v
	if n != 0 {
		goto k
	}
	if h == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(l)+16))
	x = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	y = Fn24540(m, w, x, h)
	b = m.M
	a = m.StepsLeft
	o = y
m:
	p = o
n:
	if p != 0 {
		k = c
		goto i
	}
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -2
d:
	m.StepsLeft = a
	return -1
e:
	i = -1
	goto f
g:
	j = -1
	goto h
j:
	m.StepsLeft = a
	return -1
k:
	o = n
	goto m
l:
	p = 0
	goto n
}
func Fn6900(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	c = l0 - 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = c + 20
	e = *(*int32)(unsafe.Add(b, uint32(c+16)))
	if e != 0 {
		c = d
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f == 127 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(b, uint32(c+24)))
	h = *(*int32)(unsafe.Add(b, uint32(c+28)))
	m.StepsLeft = a - 1
	Fn6441(m, g, h, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
}
func Fn6910(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8451232)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 150, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return -2
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn8427(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 8
		m.StepsLeft = a
		return 1
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, h, d, i, g, j, k, f int32
	b = 0
	m.StepsLeft = a - 1
	e = Fn6942(m, l0, l1, l2, b, b, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		f = b
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn11757(m, e, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		f = b
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6942(m, l0, l1, l2, d, e, l4)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l3))) = d
	f = g
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11761(m, d, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn6965(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, d, k, l, n, o, p, q, e int32
	m.StepsLeft = a - 1
	f = Fn6267(m, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = f
	m.StepsLeft = a - 1
	h = Fn6267(m, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = h
	m.StepsLeft = a - 1
	c = Fn6267(m, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if k == 0 {
		goto b
	}
	if c != 0 {
		e = 1
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn6513(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn6513(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn6513(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn6973(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, d, k, l, n, o, p, q, e int32
	m.StepsLeft = a - 1
	f = Fn6267(m, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	m.StepsLeft = a - 1
	h = Fn6267(m, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = h
	m.StepsLeft = a - 1
	c = Fn6267(m, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if k == 0 {
		goto b
	}
	if c != 0 {
		e = 1
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn6513(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6513(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6513(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn6976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, c int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	g = Fn6516(m, e, f)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	k = Fn6516(m, i, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	p = Fn6516(m, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	c = 1
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
}
func Fn6982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, k, d, l, f, n, o, g, p, q, r, c int32
	e = 1
	m.StepsLeft = a - 1
	h = Fn8087(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		c = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if k == 0 {
		c = e
		goto a
	}
	d = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l)+108))
	if f == d {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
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
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	q = Fn6934(m, g, p, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn7023(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, k, b, g, f, h, l, i, j, e int32
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	if l0 == d {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if g == 0 {
		e = d
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(g)+8))
	if f == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = f
	m.StepsLeft = a - 1
	h = Fn7021(m, b+8, 0)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	i = 0
	if i < h {
		goto c
	}
	j = i
d:
	e = j
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
c:
	j = h
	goto d
}
func Fn7098(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b int32
	var d, e, f, g, h, i int64
	m.StepsLeft = c - 1
	b = Fn24417(m, l0, 74433324)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		m.StepsLeft = c
		return 0
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = d
	e = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = i
	m.StepsLeft = c
	return l1
}
func Fn7100(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, d, e, b, r, s, k, P, Q, R, f, l, g, n int32
	var S, t, u, v, T, w, U, x, V, W, X, y, z, A, B, C int32
	var D, E, F, Y, G, H, I, J, Z, o, K, aa, L, N, O, ab int32
	var p, ac, ad, q int32
	var ae, af, ag, ah, ai, aj int64
	h = 0
	i = m.G0
	j = i + -64
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = l1
	d = i + -56
	m.StepsLeft = c - 1
	e = Fn24414(m, i+-8)
	a = m.M
	c = m.StepsLeft
	if e == h {
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	b = d
e:
	if b == 0 {
		q = h
		goto a
	}
	if l2|l3 != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	ac = Fn7105(m, l0, b, 24)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto h
	}
	q = ac
a:
	m.G0 = j - -64
	m.StepsLeft = c
	return q
d:
	b = 0
	goto e
f:
	r = 86400
	s = base.I32_div_s(l3, r)
	k = s + l2
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = P + (s*-86400 + l3 + Q*3600 + R*60)
	if r <= f {
		goto i
	}
	if 0 <= f {
		l = k
		g = f
		goto b
	}
	l = k - 1
	g = f + 86400
b:
	n = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = 12
	v = base.I32_div_s(t-13, u)
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = v + T
	U = base.I32_div_s(w*1461+9788700, int32(4))
	x = 367
	V = base.I32_div_s((t+v*-12)*x-x, u)
	W = base.I32_div_s(w+6800, int32(100))
	X = base.I32_div_s(W*3, int32(-4))
	y = l + S + U + V + X - 32075
	if y < n {
		p = n
		goto c
	}
	z = y + 68569
	A = 2
	B = 146097
	C = base.I32_div_u_s(z<<(uint(A)%32), B)
	D = z - int32(uint32(C*B+3)>>(uint(A)%32))
	E = 4000
	F = base.I32_div_s(D*E+E, int32(1461001))
	Y = base.I32_div_s(F*1461, int32(-4))
	G = D + Y + 31
	H = G * 80
	I = base.I32_div_s(H, int32(26917))
	J = C*100 + F + I
	if uint32(J-14900) < 4294959196 {
		p = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J - 6800
	Z = base.I32_div_s(g, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	o = 60
	K = base.I32_div_s(g, o)
	aa = base.I32_rem_s(K, o)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	L = 1
	N = 2447
	O = base.I32_div_s(H, N)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + I*-12 + L
	*(*int32)(unsafe.Add(a, uint32(b))) = g - K*o
	ab = base.I32_div_s(O*N, int32(-80))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + G
	p = L
c:
	if p == 0 {
		q = h
		goto a
	}
	goto g
i:
	l = k + 1
	g = f - 86400
	goto b
h:
	m.StepsLeft = c
	return 0
}
func Fn7141(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if c&2 != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6278(m, h, 3342)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6291(m, 11, l0, l0+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11771(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn7186(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 1 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11763(m, h, i, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn11763(m, e, f, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
}
func Fn7255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, e int32
	c = 0
	if l0 == c {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch f - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		e = c
	}
e:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 1
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
	goto e
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32))(m, l1, l2, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
}
func Fn7277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, v, p, c, T, d, w, e, x, y, U, z, V, A, B, f int32
	var q, C, D, r, g, W, h, E, i, F, G, X, H, Y, I, J int32
	var j, s, Z, aa, ab, K, t, k, ac, l, L, n, N, O, ad, P int32
	var ae, Q, R, o, u, af int32
	_, _ = S, ab
	S = 57121464
	if l4 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if p != 0 {
		goto j
	}
	c = 1
k:
	T = *(*int32)(unsafe.Add(a, _consts[80]))
	if p != T {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	w = *(*int32)(unsafe.Add(a, _consts[81]))
	if w < d {
		f = c
		goto a
	}
	if w <= d {
		goto l
	}
m:
	if p != 0 {
		goto n
	}
	B = -1
o:
	f = B
a:
	q = f
e:
	if q <= 0 {
		goto b
	}
	if l2 != 0 {
		goto p
	}
	C = 0
q:
	if C == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if r != 0 {
		goto s
	}
	g = 1
t:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if r != W {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E < h {
		j = g
		goto c
	}
	if E <= h {
		goto u
	}
v:
	if r != 0 {
		goto w
	}
	J = -1
x:
	j = J
c:
	s = j
f:
	if 0 <= s {
		goto b
	}
	m.StepsLeft = b - 1
	Z = Fn6929(m, l5, l4, l3, l2, l0, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto y
	}
	if Z == 0 {
		goto g
	}
	ab = 57121464
	if l5 == 0 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if t != 0 {
		goto A
	}
	k = 1
B:
	ac = *(*int32)(unsafe.Add(a, _consts[80]))
	if t != ac {
		o = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	if L < l {
		o = k
		goto d
	}
	if L <= l {
		goto C
	}
D:
	if t != 0 {
		goto E
	}
	R = -1
F:
	o = R
d:
	u = o
h:
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b
	return 0
b:
	af = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = af | 8
	goto g
i:
	if l4 != 0 {
		goto G
	}
	v = 1
H:
	q = v
	goto e
G:
	v = -1
	goto H
j:
	c = -1
	goto k
l:
	e = d<<2 - 4
	x = d + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x - 1
	if y <= 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = *(*int32)(unsafe.Add(a, uint32(U+e)))
	V = *(*int32)(unsafe.Add(a, _consts[82]))
	A = *(*int32)(unsafe.Add(a, uint32(V+e)))
	if uint32(A) < uint32(z) {
		f = c
		goto a
	}
	if uint32(A) <= uint32(z) {
		e = e - 4
		x = y
		goto I
	}
	goto m
J:
	q = 0
	goto e
n:
	B = 1
	goto o
p:
	C = l4
	goto q
r:
	if l4 != 0 {
		goto K
	}
	D = base.B2i32(l2 != 0)
L:
	s = D
	goto f
K:
	D = -1
	goto L
s:
	g = -1
	goto t
u:
	i = h<<2 - 4
	F = h + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F - 1
	if G <= 0 {
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	H = *(*int32)(unsafe.Add(a, uint32(X+i)))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(Y+i)))
	if uint32(I) < uint32(H) {
		j = g
		goto c
	}
	if uint32(I) <= uint32(H) {
		i = i - 4
		F = G
		goto M
	}
	goto v
N:
	s = 0
	goto f
w:
	J = 1
	goto x
y:
	m.StepsLeft = b
	return 0
z:
	if l5 != 0 {
		goto O
	}
	K = 1
P:
	u = K
	goto h
O:
	K = -1
	goto P
A:
	k = -1
	goto B
C:
	n = l<<2 - 4
	N = l + 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = N - 1
	if O <= 0 {
		goto R
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)))
	P = *(*int32)(unsafe.Add(a, uint32(ad+n)))
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	Q = *(*int32)(unsafe.Add(a, uint32(ae+n)))
	if uint32(Q) < uint32(P) {
		o = k
		goto d
	}
	if uint32(Q) <= uint32(P) {
		n = n - 4
		N = O
		goto Q
	}
	goto D
R:
	u = 0
	goto h
E:
	R = 1
	goto F
}
func Fn7373(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn6441(m, g, h, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7412(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11761(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn7405(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn7413(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k, l, n, o int32
	m.StepsLeft = a - 1
	c = Fn11567(m, l0, 20)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if base.B2i32(g == 1) == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6254(m, k, 3417)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6250(m, n)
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
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8639479)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 60, 524348, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn7426(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, d, k, e, l, f, n, g int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	g = d
d:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8968715)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 11, 786690, c, c)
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
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, e, 8968715)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 114, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = e
	goto d
}
func Fn7434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, e, j, k int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if l4 != 0 {
		d = l4
	} else {
		d = 57164684
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if h&1 != 0 {
		e = 0
	} else {
		i = *(*int32)(unsafe.Add(b, _consts[83]))
		e = i
	}
	m.StepsLeft = a - 1
	j = Fn7376(m, l0, c+12, l2, 57164852, 0, e, 0, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return j
}
func Fn7443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, h, i, e, j, k, f, l int32
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	h = Fn7442(m, l0, l1, d, c+12)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8949526)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, e, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, h, q, i, j, c, e, r, s, t, f, k, g, u, l int32
	var v, w, x, n, o int32
	m.StepsLeft = a - 1
	d = Fn6573(m, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	if l2 < 0 {
		goto e
	}
	h = l2
f:
	if l0 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = q
h:
	j = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = j + 1
	if i <= c {
		goto j
	}
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(c < e) != 0 {
		f = e
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r <= c {
		f = 0
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(b, uint32(s+c<<2)))
	f = t
a:
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	g = *(*int32)(unsafe.Add(b, uint32(k)+12))
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	l = g - u
	if l != 0 {
		goto k
	}
	if g == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(k)+16))
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	x = Fn24540(m, v, w, g)
	b = m.M
	a = m.StepsLeft
	n = x
m:
	o = n
n:
	if o != 0 {
		j = c
		goto i
	}
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -2
d:
	m.StepsLeft = a
	return -1
e:
	h = -1
	goto f
g:
	i = -1
	goto h
j:
	m.StepsLeft = a
	return -1
k:
	n = l
	goto m
l:
	o = 0
	goto n
}
func Fn7459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, f, i, j, e int32
	c = 0
	if l1 == c {
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g <= 0 {
		e = c
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn11757(m, g+1, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f != 0 {
		goto c
	}
d:
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(f+d))) = uint8(j)
	e = d
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	base.MemoryCopy(m, d, i, f)
	goto d
}
func Fn7485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, f, g, d, h, c, i, j, k, l, n int32
	m.StepsLeft = a - 1
	b = Fn6573(m, l1)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn7484(m, b, l2, l3, l4)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn7482(m, l0, c)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6897(m, c)
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return k
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8896245)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 11, 109, d, d)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6563(m, b)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7593(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn6278(m, c, 3480)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6278(m, e, 3539)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a - 1
	Fn11761(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	Fn11761(m, k, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn7630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, l, f, g, h, i, n, d, o, p, j, q, r, s int32
	var t, u int32
	c = l0 + 44
	e = l0 + 4
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	f = Fn6557(m, k, l)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		d = f
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if h|i == g {
		d = g
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6669(m, h, i)
	b = m.M
	a = m.StepsLeft
	d = n
b:
	if d != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	m.StepsLeft = a - 1
	t = Fn7619(m, 57171484, c, l0+52, l0, 0, l1, r, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return t
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8401549)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 11, 147, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn7633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, h, g, i, j, k, l, n, o, p, q, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	g = f - h
	if g != 0 {
		e = g
		goto a
	}
	switch f - 1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		e = 0
	}
a:
	m.StepsLeft = a
	return e
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	p = Fn8475(m, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = p
	goto a
b:
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	k = Fn8474(m, i, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return k
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn7719(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn11761(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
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
func Fn7722(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d + 1 {
	case 0:
		b = c
		goto a
	case 1:
		goto b
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = base.B2i32(j != 0)
a:
	return b
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 4 {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if g&253 != 1 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return base.B2i32(i != 0)
}
func Fn7773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, g, h, i, j, k, l, d int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 9076928
	e = 0
	m.StepsLeft = a - 1
	g = Fn6356(m, l2, 8514615, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn7500(m, l2, l1)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn6344(m, l2, 9076877)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = base.B2i32(0 < k)
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn7787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d int32
	if l0 != 0 {
		d = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
		*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l3
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l2
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(b, uint32(l0))) = l4
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8410030)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 786690, c, c)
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
func Fn7791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, h, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8581744)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 148, f, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	j = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, l1)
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
}
func Fn7842(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	Fn11761(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
func Fn7927(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, f, i, c, g, j, k, d int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(f)+12))
		d = i
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if c == 0 {
			d = e
		} else {
			g = b + 12
			if c == 0 {
			} else {
				if g != 0 {
					j = *(*int32)(unsafe.Add(a, uint32(c)+12))
					*(*int32)(unsafe.Add(a, uint32(g))) = j
				} else {
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			d = k
		}
	}
	m.G0 = b + 16
	return d
}
func Fn7939(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var i, b, e, f, g, j, h, c int32
	i = m.G0
	b = i - 32
	m.G0 = b
	e = l0 - 1
	if uint32(e) < 10 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(d, _consts[84]))
	if f == 0 {
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(d, uint32(b)+4)) = l0
	m.StepsLeft = a - 1
	g = Fn6272(m, f, b+4)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g < 0 {
		goto c
	}
	h = g + 10
d:
	c = h
a:
	m.G0 = b + 32
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	h = -1
	goto d
}
func Fn7953(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, e, c, k, f, l, n, g, d int32
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn6640(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 2 {
		d = 1
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn6434(m, 2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c != 0 {
		f = c
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	l = Fn6639(m, f, 2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = 0
		goto b
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = g
	d = g
	goto b
}
func Fn7975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, k, d, e, l, n, i, o, p, q, j, r, s, t int32
	var f int32
	c = 0
	if l1 == c {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = 0
	if l0 == h {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = k
e:
	if base.B2i32(g == h)|base.B2i32(d == 0) != 0 {
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6337(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = 0
	if base.B2i32(n == i)|base.B2i32(e <= i) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn8457(m, g, l1, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if 0 < o {
		goto c
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return f
d:
	d = 0
	goto e
b:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q & -16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s | t&15
	f = e
	goto a
}
func Fn8054(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, v, g, w, l, n, x, o, y, d, h, z, i, A, p int32
	var q, B, r, C, e, j, D, k, E, s, t, F, u, G int32
	if l0 == 0 {
		goto a
	}
	c = l0
	f = 8770550
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	g = Fn6296(m, v)
	b = m.M
	a = m.StepsLeft
	w = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	l = Fn6296(m, w)
	b = m.M
	a = m.StepsLeft
	if g != l {
		o = l
		goto c
	}
	n = 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if x != 0 {
		c = c + n
		f = f + n
		goto b
	}
	o = g
c:
	if g-o == 0 {
		goto d
	}
	d = l0
	h = 8770827
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	i = Fn6296(m, z)
	b = m.M
	a = m.StepsLeft
	A = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	p = Fn6296(m, A)
	b = m.M
	a = m.StepsLeft
	if i != p {
		r = p
		goto f
	}
	q = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if B != 0 {
		d = d + q
		h = h + q
		goto e
	}
	r = i
f:
	if i-r == 0 {
		goto g
	}
	e = l0
	j = 8751830
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	k = Fn6296(m, D)
	b = m.M
	a = m.StepsLeft
	E = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	s = Fn6296(m, E)
	b = m.M
	a = m.StepsLeft
	if k != s {
		u = s
		goto i
	}
	t = 1
	F = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if F != 0 {
		e = e + t
		j = j + t
		goto h
	}
	u = k
i:
	if k-u == 0 {
		goto j
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return 4
d:
	y = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a
	return y
g:
	C = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a
	return C
j:
	G = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a
	return G
}
func Fn8165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, v, e, w, x, f, l, n, o, p, c, g, y, z, A, B int32
	var C, D, q, d, E, F, G, H, I, r, h, s, J, t, u, i int32
	var K, L, N, O, j int32
	k = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	m.StepsLeft = a - 1
	w = Fn7317(m, l0+8, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == 0 {
		j = k
		goto d
	}
	f = 0
	if l0 == f {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = l
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if n == l {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = f
	g = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[88])))
	m.StepsLeft = a - 1
	z = Fn6530(m, n, y)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[89])))
	m.StepsLeft = a - 1
	B = Fn6530(m, o, A)
	b = m.M
	a = m.StepsLeft
	if B != 0 {
		goto b
	}
	if p == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[90])))
	m.StepsLeft = a - 1
	D = Fn6530(m, p, C)
	b = m.M
	a = m.StepsLeft
	if D != 0 {
		goto b
	}
	d = g*28 + 57164144
e:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if E == 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	G = Fn5192(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = G
	m.StepsLeft = a - 1
	H = Fn6590(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = H
	I = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = I + 1
a:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto f
	}
	h = l1
	s = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn24546(m, 8606211, s)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto m
	}
	t = h + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		h = t
		s = u
		goto l
	}
f:
	i = 0
n:
	if i != 0 {
		goto o
	}
g:
	j = 1
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return j
c:
	m.StepsLeft = a
	return 0
i:
	d = c + 57164144
	goto e
p:
	d = 0
	goto e
b:
	q = c + 28
	if q != 392 {
		c = q
		g = g + 1
		goto h
	}
	goto p
j:
	m.StepsLeft = a - 1
	F = Fn5127(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = F
	goto k
m:
	i = h
	goto n
o:
	m.StepsLeft = a - 1
	K = Fn6719(m, i, e+12)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K == 0 {
		j = k
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = N
	O = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = O + 1
	goto g
	goto g
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, n, o, p, q, i, d, j, r, k, l, e, s, t, f int32
	var g int32
	h = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	n = Fn7211(m, l0+8, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		g = h
		goto b
	}
	if 0 < c {
		goto e
	}
f:
	g = 1
b:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
e:
	if l1 != 0 {
		goto g
	}
	if base.B2i32(l2 == 0)|0 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if i == 0 {
		goto c
	}
	d = l2
	j = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn24546(m, 8606211, j)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto i
	}
	k = d + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		d = k
		j = l
		goto h
	}
c:
	e = 0
j:
	if e == 0 {
		f = 1
		goto d
	}
	m.StepsLeft = a - 1
	s = Fn6721(m, e, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
d:
	if f == 0 {
		g = h
		goto b
	}
	goto f
g:
	m.StepsLeft = a - 1
	p = Fn7073(m, l1, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
	goto d
i:
	e = d
	goto j
}
func Fn8200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, e, p, q, r, s, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	g = Fn8255(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 6 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	n = Fn7249(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if e == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if q != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	r = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8255(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 912 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, e, p, q, r, s, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	g = Fn8255(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 6 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	n = Fn7249(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+24))
	if e == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if q != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	r = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8255(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 912 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn8202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, e, p, q, r, s, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	g = Fn8255(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 6 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	n = Fn7249(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+28))
	if e == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if q != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	r = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8255(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 912 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, e, p, q, r, s, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	g = Fn8255(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 6 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	n = Fn7249(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+32))
	if e == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if q != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	r = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8255(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 912 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, e, p, q, r, s, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	g = Fn8255(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 6 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	n = Fn7249(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+36))
	if e == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if q != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	r = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8255(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 912 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, e, p, q, r, s, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	g = Fn8255(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 6 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	n = Fn7249(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+40))
	if e == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if q != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	r = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8255(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 912 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, e, p, q, r, s, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	g = Fn8255(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 6 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	n = Fn7249(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+44))
	if e == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if q != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	r = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8255(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 912 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn8223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, e, p, q, r, s, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	g = Fn8255(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 6 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	n = Fn7249(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+48))
	if e == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if q != 2 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = e
	m.StepsLeft = a - 1
	r = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	j = Fn8255(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 912 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn8246(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = c - d
	if d < c {
		goto b
	}
	m.StepsLeft = a - 1
	Fn8241(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6291(m, 17, l0, l0+48)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11771(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn6278(m, i, 3454)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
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
func Fn8263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, l, d, n int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if c != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn8175(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < i)
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8494521)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 163, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	f = Fn8282(m, c, e, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return base.B2i32(0 < f)
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, f, d, g, c int32
	b = 1
	switch l1 - b {
	case 0:
		goto c
	default:
	case 6:
		c = b
		goto a
	}
	c = -2
a:
	m.StepsLeft = a
	return c
c:
	if base.B2i32(l3 == 0)|base.B2i32(l3 == 57192088) != 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8618181)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 138, d, d)
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn8481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, e, j, k, l, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8482(m, c+12, l1, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, d, 8470665)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 11, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn8500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, g, c, h, d, i, j, e, k, f, l int32
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn6642(m, l1, 0)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	d = 524301
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8857420)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, d, e, e)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
e:
	m.StepsLeft = a - 1
	Fn6513(m, b)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	c = Fn8499(m, b)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		f = c
		goto e
	}
	d = 524322
	goto d
}
func Fn8536(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, f, g, k, l, d, h, n, i, o, p, q, e int32
	m.StepsLeft = a - 1
	c = Fn8533(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(c == 57158168) == f {
		goto c
	}
	d = 0
	m.StepsLeft = a - 1
	h = Fn11567(m, d, 5)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn8534(m, 0, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn6777(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p == 1)
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = m.T0[g].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
d:
	m.StepsLeft = a
	return 0
}
func Fn8611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, b, d, e int32
	f = l1
	c = 1600 - l2<<1
	if uint32(c) <= 1351 {
		b = 0
		base.MemoryFill(m, l0, b, int32(200))
		*(*int32)(unsafe.Add(a, uint32(l0)+396)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+376)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+380)) = uint8(f)
		d = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+372)) = int32(uint32(l2) >> (uint(d) % 32))
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = int32(uint32(c) >> (uint(d) % 32))
		e = 1
	} else {
		e = 0
	}
	return e
}
func Fn8620(m *base.Module, l0 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 28
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3926247204440088280
	return 1
}
func Fn8621(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	b = 32
	base.MemoryFill(m, l0+b, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	return 1
}
func Fn8692(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, n, i, c, d, e, o, p, q, f, r, s, j, k, t int32
	var l, u, v, w, x, y, z int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if h == g {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	i = n
d:
	if 0 < i {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	Fn6505(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn6505(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	Fn6505(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
c:
	i = -1
	goto d
e:
	c = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	e = 0
	if base.B2i32(d == e)|base.B2i32(c < e) != 0 {
		f = e
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	if o <= c {
		f = 0
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+4))
	q = *(*int32)(unsafe.Add(b, uint32(p+c<<2)))
	f = q
b:
	r = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn6505(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = c + 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if k == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(k)))
	l = t
i:
	if j < l {
		c = j
		goto g
	}
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	l = -1
	goto i
}
func Fn8739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, R, S, w, x, T, U, y, z, V, c, W, d, A, B int32
	var q, g, X, h, C, i, D, E, Y, F, Z, G, H, j, r, aa int32
	var e, ab, f, I, J, s, k, ac, l, K, n, L, N, ad, O, ae int32
	var P, Q, o, t, p int32
	u = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+36))
	w = S
g:
	if w&1 != 0 {
		p = u
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	y = U
i:
	if y&1 != 0 {
		p = u
		goto a
	}
	z = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(V)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if d != 0 {
		goto j
	}
	A = z
k:
	if A == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto m
	}
	g = 1
n:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != X {
		j = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C < h {
		j = g
		goto b
	}
	if C <= h {
		goto o
	}
p:
	if q != 0 {
		goto q
	}
	H = -1
r:
	j = H
b:
	r = j
d:
	if r != 0 {
		p = z
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if f != 0 {
		goto s
	}
	I = 0
t:
	if I == 0 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s != 0 {
		goto v
	}
	k = 1
w:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s != ac {
		o = k
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K < l {
		o = k
		goto c
	}
	if K <= l {
		goto x
	}
y:
	if s != 0 {
		goto z
	}
	Q = -1
A:
	o = Q
c:
	t = o
e:
	p = base.B2i32(t == 0)
a:
	m.StepsLeft = b
	return p
f:
	w = 0
	goto g
h:
	y = 0
	goto i
j:
	A = c
	goto k
l:
	if c != 0 {
		goto B
	}
	B = base.B2i32(d != 0)
C:
	r = B
	goto d
B:
	B = -1
	goto C
m:
	g = -1
	goto n
o:
	i = h<<2 - 4
	D = h + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D - 1
	if E <= 0 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(Y+i)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(Z+i)))
	if uint32(G) < uint32(F) {
		j = g
		goto b
	}
	if uint32(G) <= uint32(F) {
		i = i - 4
		D = E
		goto D
	}
	goto p
E:
	r = 0
	goto d
q:
	H = 1
	goto r
s:
	I = e
	goto t
u:
	if e != 0 {
		goto F
	}
	J = base.B2i32(f != 0)
G:
	t = J
	goto e
F:
	J = -1
	goto G
v:
	k = -1
	goto w
x:
	n = l<<2 - 4
	L = l + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = L - 1
	if N <= 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(ad+n)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(ae+n)))
	if uint32(P) < uint32(O) {
		o = k
		goto c
	}
	if uint32(P) <= uint32(O) {
		n = n - 4
		L = N
		goto H
	}
	goto y
I:
	t = 0
	goto e
z:
	Q = 1
	goto A
}
func Fn8775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k, l, n int32
	_ = l
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 57197040 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn8159(m, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
c:
	if c == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+112))
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = i + 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	l = Fn8248(m, l0, k, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	e = Fn8161(m, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		c = e
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn8830(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, f, g int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(c, uint32(d)+12))
	m.StepsLeft = a - 1
	b = Fn8073(m, e)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if 511 < b {
		m.StepsLeft = a
		return 256
	}
	if 383 < b {
		m.StepsLeft = a
		return 192
	}
	if 255 < b {
		m.StepsLeft = a
		return 128
	}
	if 223 < b {
		m.StepsLeft = a
		return 112
	}
	if 159 < b {
		m.StepsLeft = a
		return 80
	}
	g = base.I32_div_s(b, int32(2))
	m.StepsLeft = a
	return g
}
func Fn8834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, d, k, f, l, n, g, o int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	c = Fn8071(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto c
	}
	f = e
d:
	m.StepsLeft = a - 1
	l = Fn8146(m, f, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		g = 1
		goto e
	}
f:
	g = 0
e:
	m.StepsLeft = a - 1
	Fn8065(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return g
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn8130(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	if d == 0 {
		goto f
	}
	f = d
	goto d
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8950(m, l2, l1, l3, g, l0+32, c+12, int32(uint32(h)>>(uint(d)%32))&d, i)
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
func Fn9027(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, e, j, k, l, n, d int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+624))
	if f != l0+128 {
		goto c
	}
	g = c
d:
	if g != 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+628))
	if h != l0+376 {
		goto e
	}
	i = 0
f:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn11757(m, 648, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	l = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, e, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = e
a:
	m.StepsLeft = a
	return d
c:
	g = f
	goto d
e:
	i = h
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aA, e, c, P, Q, f, n, o, p, R, u, S, v, T, w int32
	var x, y, U, g, aB, l, z, aC, aD, V, aE, aF, A, aG, W, aH int32
	var X, Y, Z, q, aa, ab, ac, ad, r, i, ae, af, ag, ah, B, h int32
	var aI, C, aJ, aK, aL, aM, D, E, F, G, aN, ai, aj, ak, s, al int32
	var am, an, ao, t, j, ap, aq, ar, as, H, d, aO, I, aP, aQ, aR int32
	var aS, J, K, L, k, aT, aU, N, aV, aW, aX, at, aY, au, aZ, av int32
	var aw, ax, a0, a1, a2, a3, ay, a4, az int32
	_ = a0
	O = l0 + 624
	m.StepsLeft = b - 1
	Fn9042(m, O)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	e = l2 << 3
	c = l0 + 128
	P = 0
	if base.B2i32(l1 == P)|base.B2i32(c == P) != 0 {
		goto a
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto c
	}
	if e == 128 {
		goto f
	}
	if e == 192 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(Q&f, n) | base.I32_rotr(Q, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = base.I32_rotr(R&f, n) | base.I32_rotr(R, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = base.I32_rotr(S&f, n) | base.I32_rotr(S, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = base.I32_rotr(T&f, n) | base.I32_rotr(T, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if e == 128 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	aa = 8
	ab = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(Z&q, aa) | base.I32_rotr(Z, ab)&q
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = base.I32_rotr(ac&q, aa) | base.I32_rotr(ac, ab)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	if e == 192 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	al = 8
	am = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(ak&s, al) | base.I32_rotr(ak, am)&s
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = base.I32_rotr(an&s, al) | base.I32_rotr(an, am)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao
	if e != 256 {
		goto a
	}
	t = -192
	j = ao
	ap = u
	aq = v
	ar = p
	as = w
	H = 10911104
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1020
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&I)+uint32(_consts[94]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&I)+uint32(_consts[91]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&I)+uint32(_consts[92]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[93]))))
	J = aO ^ (aP ^ (aQ<<24 ^ ar ^ aR<<16 ^ aS<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = J
	K = ap ^ J
	*(*int32)(unsafe.Add(a, uint32(d+228))) = K
	L = K ^ aq
	*(*int32)(unsafe.Add(a, uint32(d+232))) = L
	k = L ^ as
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[94]))))
	aU = *(*int32)(unsafe.Add(a, uint32(d+208)))
	N = 1020
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&N)+uint32(_consts[91]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&N)+uint32(_consts[92]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&N)+uint32(_consts[93]))))
	at = aT ^ (aU ^ aV<<24 ^ aW<<16 ^ aX<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = at
	aY = *(*int32)(unsafe.Add(a, uint32(d+212)))
	au = aY ^ at
	*(*int32)(unsafe.Add(a, uint32(d+244))) = au
	aZ = *(*int32)(unsafe.Add(a, uint32(d+216)))
	av = aZ ^ au
	*(*int32)(unsafe.Add(a, uint32(d+248))) = av
	aw = j ^ av
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aw
	t = t + 32
	j = aw
	ap = K
	aq = L
	ar = J
	as = k
	H = H + 4
	goto j
b:
	m.StepsLeft = b
	return 0
c:
	ax = l0 + 376
	m.StepsLeft = b - 1
	a0 = Fn8943(m, l1, e, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a1 = Fn9033(m, O, c, ax)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto k
	}
	az = 0
l:
	m.StepsLeft = b
	return az
a:
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto d
e:
	goto a
h:
	x = 10911104
	y = -160
	U = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + y
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	z = 1020
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&z)+uint32(_consts[91]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&z)+uint32(_consts[92]))))
	V = 16
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[93]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&z)+uint32(_consts[94]))))
	A = aB ^ (aC<<24 ^ U ^ aD<<(uint(V)%32) ^ aE<<8 ^ aF)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = A
	aG = *(*int32)(unsafe.Add(a, uint32(g+164)))
	W = aG ^ A
	*(*int32)(unsafe.Add(a, uint32(g+180))) = W
	aH = *(*int32)(unsafe.Add(a, uint32(g+168)))
	X = aH ^ W
	*(*int32)(unsafe.Add(a, uint32(g+184))) = X
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ X
	Y = y + V
	if Y != 0 {
		x = x + 4
		y = Y
		U = A
		goto m
	}
	goto e
i:
	r = -168
	i = ad
	ae = u
	af = v
	ag = p
	ah = w
	B = 10911104
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1020
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&C)+uint32(_consts[94]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&C)+uint32(_consts[91]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&C)+uint32(_consts[92]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[93]))))
	D = aI ^ (aJ ^ (aK<<24 ^ ag ^ aL<<16 ^ aM<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = D
	E = ae ^ D
	*(*int32)(unsafe.Add(a, uint32(h+196))) = E
	F = E ^ af
	*(*int32)(unsafe.Add(a, uint32(h+200))) = F
	G = F ^ ah
	*(*int32)(unsafe.Add(a, uint32(h+204))) = G
	if r == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+184)))
	ai = aN ^ G
	*(*int32)(unsafe.Add(a, uint32(h+208))) = ai
	aj = i ^ ai
	*(*int32)(unsafe.Add(a, uint32(h+212))) = aj
	r = r + 24
	i = aj
	ae = E
	af = F
	ag = D
	ah = G
	B = B + 4
	goto n
k:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	ay = 1
	a4 = a3 | ay
	*(*uint8)(unsafe.Add(a, uint32(l0)+780)) = uint8(a4)
	az = ay
	goto l
}
func Fn9054(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d, c, e, f, g int32
	m.StepsLeft = a - 1
	b = Fn11757(m, 848, 9076928, 0)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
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
	base.MemoryCopy(m, b, l0, int32(848))
	c = 624
	m.StepsLeft = a - 1
	e = Fn9035(m, b+c, l0+c, b+128, b+376)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11761(m, b, 9076928, 0)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return b
}
func Fn9077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, j, k, l, e int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(uint32(l5) <= uint32(l3)) == c {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < k {
		goto c
	}
	e = 0
d:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8549687)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 106, d, d)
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
	if l2 != 0 {
		goto e
	}
f:
	e = 1
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
	goto f
}
func Fn9113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, d, k, e int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l2 == 0)|base.B2i32(d == e) == e {
		goto c
	}
d:
	m.StepsLeft = a
	return base.B2i32(d != 0)
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8549674)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 106, c, c)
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
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
	goto d
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, c int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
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
	i = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, l4, l5)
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
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 16
	n = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	o = *(*int32)(unsafe.Add(b, uint32(n)+16))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l6)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = base.B2i32(p != 0)
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn9162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, k, l, n, c, f, o, g, h, i int32
	d = l0 + 56
	e = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn9153(m, d, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
c:
	f = 0
	if base.B2i32(l4 == f)|c != 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0+56))))
	g = 2
	if int32(uint32(o)>>(uint(g)%32))&14+g == l5 {
		goto e
	}
	h = 0
f:
	i = base.B2i32(h != 0)
g:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a - 1
	j = Fn9155(m, d, l1, l2, l3, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
b:
	m.StepsLeft = a
	return 0
d:
	i = base.B2i32(c == f)
	goto g
e:
	if l5 != 0 {
		goto h
	}
i:
	h = l5
	goto f
h:
	base.MemoryCopy(m, l4, l0+72, l5)
	goto i
}
func Fn9192(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, d, g, h, e, i, j int32
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn6312(m, l0, 384)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+88))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+92))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+96))
	m.StepsLeft = a - 1
	e = Fn6312(m, d, h)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+88)) = e
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11761(m, b, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return b
d:
	m.StepsLeft = a
	return b
e:
	m.StepsLeft = a
	return b
}
func Fn9312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, j, g, h, d, k, l, n, o, i, p, q, r int32
	if base.B2i32(l0 == 0)|0 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto b
	}
	c = l0
	f = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	j = Fn24546(m, 8399622, f)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto e
	}
	g = c + 20
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		c = g
		f = h
		goto d
	}
b:
	d = 0
f:
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn6721(m, d, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8494432)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 104, i, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	q = Fn8910(m, l0, l1, 16, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
e:
	d = c
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn9373(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, e, j, k, l, n, d int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+388))
	if f != l0+128 {
		goto c
	}
	g = c
d:
	if g != 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+392))
	if h != l0+256 {
		goto e
	}
	i = 0
f:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn11757(m, 416, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	l = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, e, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = e
a:
	m.StepsLeft = a
	return d
c:
	g = f
	goto d
e:
	i = h
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn9399(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, j, e, f, k, l, c, g, h, n, o, i int32
	m.StepsLeft = d - 1
	b = Fn11758(m, 696, 9076928, 0)
	a = m.M
	d = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = d
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = 57231932
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 12
		e = 32
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
		f = 1
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
		l = k | int32(uint32(base.I32_wrap_i64(int64(3)))>>3)&e | f
		*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(b)+688)) = -1
		c = b + 128
		*(*int32)(unsafe.Add(a, uint32(c)+112)) = 57231656
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16
		g = 32
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
		h = 1
		*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
		n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
		o = n | int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&g | h
		*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(o)
		i = b
	} else {
		i = 0
	}
	m.StepsLeft = d
	return i
}
func Fn9405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j int32
	if l5 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if uint32(l3) < uint32(l5) {
		goto c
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
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8549892)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 106, c, c)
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
func Fn9420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, l, h, g, i, n, j, k, d, o, p, q, r, s, c int32
	f = 0
	base.MemoryFill(m, l0+20, f, int32(76))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = -1009589776
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(l0))) = -1167088121787636991
	if base.B2i32(l0 == f)|0 != 0 {
		c = f
		goto a
	}
	e = 1
	if l1 == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		c = e
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto b
	}
	g = l1
	i = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn24546(m, 8495049, i)
	b = m.M
	a = m.StepsLeft
	if n == 0 {
		goto d
	}
	j = g + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		g = j
		i = k
		goto c
	}
b:
	d = 0
e:
	if d == 0 {
		c = e
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o != 5 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	r = Fn8619(m, l0, 29, p, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	c = base.B2i32(r != 0)
a:
	m.StepsLeft = a
	return c
d:
	d = g
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn9422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, g, f, h, l, i, j, c, n, o, p, q, r, d int32
	if l0 == 0 {
		goto c
	}
	e = 1
	if l1 == 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		d = e
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto b
	}
	f = l1
	h = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn24546(m, 8495049, h)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto e
	}
	i = f + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		f = i
		h = j
		goto d
	}
b:
	c = 0
f:
	if c == 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n != 5 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	q = Fn8619(m, l0, 29, o, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	d = q
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 0
e:
	c = f
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn9435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 24
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	return 1
}
func Fn9522(m *base.Module, l0 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -5693941571891892659
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1599121648331468988
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -2699338429197172009
	*(*int64)(unsafe.Add(a, uint32(l0))) = 5266030373879420527
	return 1
}
func Fn9546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, h, e, p, i, g, j, q, k, l, d, r, s, t int32
	var u, v, c int32
	f = 0
	m.StepsLeft = a - 1
	n = Fn7154(m, l0)
	b = m.M
	a = m.StepsLeft
	if n == f {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn8618(m, l0+92)
	b = m.M
	a = m.StepsLeft
	h = o
d:
	if base.B2i32(l0 == f)|base.B2i32(h == 0) != 0 {
		c = f
		goto a
	}
	e = 1
	if l1 == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		c = e
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		goto b
	}
	g = l1
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn24546(m, 8495049, j)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto f
	}
	k = g + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		g = k
		j = l
		goto e
	}
b:
	d = 0
g:
	if d == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r != 5 {
		c = e
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	u = Fn9539(m, l0, 29, s, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto h
	}
	c = base.B2i32(u != 0)
a:
	m.StepsLeft = a
	return c
c:
	h = 0
	goto d
f:
	d = g
	goto g
h:
	m.StepsLeft = a
	return 0
}
func Fn9548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, g, f, h, l, i, j, c, n, o, p, q, r, d int32
	if l0 == 0 {
		goto c
	}
	e = 1
	if l1 == 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		d = e
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto b
	}
	f = l1
	h = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn24546(m, 8495049, h)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto e
	}
	i = f + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		f = i
		h = j
		goto d
	}
b:
	c = 0
f:
	if c == 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n != 5 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	q = Fn9539(m, l0, 29, o, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	d = q
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 0
e:
	c = f
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn9581(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_ = d
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn8548(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, l0+68, 32)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, l0+4, 32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, l0+36, 32)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, l0+100, 32)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+132)) = -1
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn8551(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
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
func Fn9594(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, f, e, d, g, q, r, h, s, t int32
	var i, u, v, w, x int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn9593(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	o = Fn8573(m, l, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	f = 8
	e = c + f
	d = l0 + f
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = h
	s = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = s
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(e))) = t
	i = 1
g:
	if i != 0 {
		m.StepsLeft = a
		return c
	}
d:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn8551(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8894(m, c+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	q = Fn8554(m, g)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		r = *(*int32)(unsafe.Add(b, uint32(d)+4))
		h = r
		goto f
	}
	i = 0
	goto g
}
func Fn9632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	var g int64
	if l1 != 0 {
		b = l1
	} else {
		b = 16
	}
	switch b - 8 {
	case 0, 8:
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		if e != 0 {
			c = e
		} else {
			c = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
		f = 1
		if b == c {
			d = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
			g = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g ^ 238
			d = f
		}
	default:
		d = 0
	}
	return d
}
func Fn9729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var g, b, c, d, f, h, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(e, uint32(b)+12)) = 0
	if l2 != 0 {
		c = l2
		d = b + 12 | 3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint8)(unsafe.Add(e, uint32(d))) = uint8(c)
			f = int32(uint32(c) >> 8)
			if f != 0 {
				c = f
				d = d - 1
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a - 1
	h = Fn9728(m, l0, l1, b+12, 4)
	e = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return h
}
func Fn9747(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11761(m, d, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11763(m, f, g, 9076928, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 1074790400
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 8
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1048576
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9784(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e int32
	m.StepsLeft = a - 1
	c = Fn6439(m, 148, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		d = 2147483647
		*(*int32)(unsafe.Add(b, uint32(l0)+92)) = d
		*(*int64)(unsafe.Add(b, uint32(l0)+84)) = 9223372034707292159
		*(*int32)(unsafe.Add(b, uint32(l0)+76)) = d
		*(*int32)(unsafe.Add(b, uint32(l0)+140)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 65536
		e = 1
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn9803(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7030(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8897(m, l0+4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	m.StepsLeft = a - 1
	Fn11763(m, g, h, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	m.StepsLeft = a - 1
	Fn11763(m, j, k, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, l0, 172)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+148)) = c
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn9823(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn8551(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn8551(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8551(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8549(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn8549(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6441(m, c, 144, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn9769(m, l0)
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
}
func Fn9839(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e int32
	m.StepsLeft = a - 1
	c = Fn6439(m, 356, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+132)) = 111
		*(*int32)(unsafe.Add(b, uint32(l0)+140)) = c
		d = 2147483647
		*(*int32)(unsafe.Add(b, uint32(l0)+92)) = d
		*(*int64)(unsafe.Add(b, uint32(l0)+84)) = 9223372034707292159
		*(*int32)(unsafe.Add(b, uint32(l0)+76)) = d
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 65536
		e = 1
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn9847(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	m.StepsLeft = a - 1
	Fn6422(m, c+20, 111)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c+131, 111)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c+242, 111)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
	}
c:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
	goto c
}
func Fn9950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f, g, h, i int32
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	d = e
d:
	if l1&135 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn11758(m, 80, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	g = Fn9951(m, b, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9952(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
c:
	d = 0
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return b
}
func Fn9953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, h, i, j, g, k, l, n, d int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) != 0 {
		d = c
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn8071(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn8065(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = f
	d = 1
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8559709)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 176, g, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9976(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, c, i, e, j, k, g, l, n, o, f int32
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = h
e:
	m.StepsLeft = a - 1
	c = Fn8101(m, d, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
b:
	f = 0
c:
	m.StepsLeft = a
	return f
d:
	d = 0
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	e = Fn7000(m, d, 1172)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	if e == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if g == 0 {
		f = c
		goto c
	}
	m.StepsLeft = a - 1
	l = m.T0[g].(func(*base.Module, int32, int32) int32)(m, c, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		f = c
		goto c
	}
g:
	m.StepsLeft = a - 1
	Fn8132(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, f, d, n, g, o, h, i, p, e, j, c, q, r, k int32
	_ = q
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = l
c:
	m.StepsLeft = a - 1
	d = Fn10058(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	k = 0
e:
	m.StepsLeft = a
	return k
b:
	f = 0
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	g = Fn8113(m, l0, 8785626)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = a - 1
	i = Fn8113(m, l0, 8785588)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	if g != 0 {
		goto h
	}
	j = 2
i:
	c = 0
	m.StepsLeft = a - 1
	q = Fn10057(m, d, h|base.B2i32(i != e), base.B2i32(i == e)|j, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = d
	goto e
f:
	h = 2
	goto g
h:
	j = e
	goto i
}
func Fn10092(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6441(m, e, f, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11761(m, h, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8894(m, l0+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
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
func Fn10094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, g, h, i, f, j, k, l, n, d int32
	c = 0
	if l0 == c {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f != 0 {
		goto g
	}
b:
	d = 1
c:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a
	return 0
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	h = Fn7082(m, 0, l1, 8417768, e, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto c
	}
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	j = Fn8592(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn7081(m, 0, l1, 8550099, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = c
		goto c
	}
	goto b
	goto b
}
func Fn10115(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, j, k, f, c, l int32
	var g int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		goto c
	}
	f = d
d:
	c = l0 + 32
	m.StepsLeft = b - 1
	Fn11761(m, f, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+40))
	m.StepsLeft = b - 1
	Fn6422(m, e, i<<9|64)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		f = k
		goto d
	}
e:
	m.StepsLeft = b
	return
}
func Fn10150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, g, f, h, i, j, b int32
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	e = l1 & 3
	switch e {
	case 0:
		b = 1
		goto a
	default:
	case 2:
		goto b
	}
	f = 0
	h = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	if h == f {
		b = f
		goto a
	}
	if e != 3 {
		b = 1
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn10151(m, l0, 1)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
a:
	m.StepsLeft = a
	return b
b:
	g = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	m.StepsLeft = a
	return base.B2i32(g != 0)
c:
	m.StepsLeft = a
	return 0
}
func Fn10196(m *base.Module, l0 int32, l1 int64) {
	h := m.M
	var a, b, c, d, e, f, g int64
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	*(*int64)(unsafe.Add(h, uint32(l0)+8)) = l1<<(uint(a)%64) | l1&b<<(uint(c)%64) | (l1&d<<(uint(e)%64) | l1&f<<(uint(g)%64)) | (int64(uint64(l1)>>(uint(g)%64))&f | int64(uint64(l1)>>(uint(e)%64))&d | (int64(uint64(l1)>>(uint(c)%64))&b | int64(uint64(l1)>>(uint(a)%64))))
	return
}
func Fn10204(m *base.Module, l0 int32, l1 int64) {
	h := m.M
	var a, b, c, d, e, f, g int64
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	*(*int64)(unsafe.Add(h, uint32(l0)+1)) = l1<<(uint(a)%64) | l1&b<<(uint(c)%64) | (l1&d<<(uint(e)%64) | l1&f<<(uint(g)%64)) | (int64(uint64(l1)>>(uint(g)%64))&f | int64(uint64(l1)>>(uint(e)%64))&d | (int64(uint64(l1)>>(uint(c)%64))&b | int64(uint64(l1)>>(uint(a)%64))))
	return
}
func Fn10300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e, j, k, l int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != g {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = d + 1
	if 0 < d {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8551723)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 786691, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7373(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, e, d, i, f, j, k, l int32
	m.StepsLeft = a - 1
	c = Fn11758(m, 12, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if l1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = h
e:
	m.StepsLeft = a - 1
	d = Fn7033(m, e, l0, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	f = Fn7029(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	m.StepsLeft = a - 1
	Fn6771(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		m.StepsLeft = a
		return c
	}
f:
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	e = 0
	goto e
}
func Fn10322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, d, h, i, e, j, k int32
	m.StepsLeft = a - 1
	b = Fn11758(m, 352, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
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
	if l0 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	d = g
e:
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b)+16)))
	i = h | 2
	*(*uint8)(unsafe.Add(c, uint32(b)+16)) = uint8(i)
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	e = Fn6309(m, l1)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = e
	if e != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11761(m, b, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	d = 0
	goto e
f:
	m.StepsLeft = a
	return b
g:
	m.StepsLeft = a
	return b
}
func Fn10391(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, j, b, g, k, l, n, h, o, d, i int32
	e = 0
	m.StepsLeft = a - 1
	f = Fn10321(m, l0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	if l0 == 0 {
		d = e
		goto b
	}
	b = 57265872
	g = 7
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(c, uint32(b+4)))
	m.StepsLeft = a - 1
	l = Fn8593(m, l0, k)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(c, uint32(b)))
	d = o
b:
	i = d
f:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	i = f
	goto f
e:
	h = g - 1
	if h != 0 {
		b = b + 8
		g = h
		goto d
	}
	d = e
	goto b
}
func Fn10518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, b, g, f, e, h, i, j, k, l, n, o, c, p, q int32
	d = 0
	m.StepsLeft = a - 1
	b = Fn8449(m)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	e = Fn8467(m, l0, 8935329, f)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.B2i32(b == f)|base.B2i32(e == 0) != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn8456(m, b, e, 0)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8457(m, b, l1, l2)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn8460(m, b, l3, 64)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = base.B2i32(n != 0)
b:
	m.StepsLeft = a - 1
	Fn8450(m, b)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8445(m, e)
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, h, i, d, e, j, k int32
	m.StepsLeft = a - 1
	b = Fn11758(m, 364, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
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
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b)+16)))
	h = g | 2
	*(*uint8)(unsafe.Add(c, uint32(b)+16)) = uint8(h)
	if l0 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	d = i
e:
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	e = Fn6309(m, l1)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = e
	if e != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11761(m, b, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	d = 0
	goto e
f:
	m.StepsLeft = a
	return b
g:
	m.StepsLeft = a
	return b
}
func Fn10543(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	Fn8450(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	Fn8445(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11761(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8132(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	m.StepsLeft = a - 1
	Fn6511(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+356))
	m.StepsLeft = a - 1
	Fn6511(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn10607(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	m.StepsLeft = a - 1
	Fn8450(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	m.StepsLeft = a - 1
	Fn8445(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+324)) = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8132(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	Fn11761(m, k, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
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
func Fn10656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l1 == 0 {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8450194)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m, 57, 122, 8490283, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	if l2 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn10657(m, l0, l3)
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
	m.StepsLeft = a - 1
	j = Fn10653(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
}
func Fn10704(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, e, h int32
	var i int64
	m.StepsLeft = a - 1
	c = Fn11758(m, 12, 9076928, 0)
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
	i = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(c))) = i
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+88))
	*(*int32)(unsafe.Add(b, uint32(d)+88)) = e + 1
	if 0 < e {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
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
func Fn10706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, j, g, k, t, l, n, e, u, o, f, h, v, i, w int32
	var p, q, x, r, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if l1 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	g = l1
	k = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn24546(m, 8586783, k)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto e
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto d
	}
c:
	e = 0
f:
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if u != 4 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if o == 0 {
		d = c
		goto a
	}
	f = 8884744
	h = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	i = Fn6296(m, v)
	b = m.M
	a = m.StepsLeft
	w = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	p = Fn6296(m, w)
	b = m.M
	a = m.StepsLeft
	if i != p {
		r = p
		goto h
	}
	q = 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if x != 0 {
		f = f + q
		h = h + q
		goto g
	}
	r = i
h:
	if i-r != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
b:
	d = 1
a:
	m.StepsLeft = a
	return d
e:
	e = g
	goto f
}
func Fn10958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, l, e, n, o, p, f, q, g, h, r, i int32
	c = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if j != 0 {
		goto b
	}
	d = c
c:
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	p = *(*int32)(unsafe.Add(b, uint32(o)+12))
	f = p << 2
	if l1 != 0 {
		goto e
	}
f:
	i = f
g:
	m.StepsLeft = a
	return i
b:
	d = l0
	goto c
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8553732)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 786690, e, e)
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
	q = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if q != 0 {
		goto h
	}
	g = 0
i:
	m.StepsLeft = a - 1
	h = Fn6312(m, g, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	if h == 0 {
		i = c
		goto g
	}
	goto f
h:
	g = l0
	goto i
}
func Fn11223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, c, i, d, j, g, k, l, n, e int32
	f = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	d = Fn7428(m, c+12, l1, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn8253(m, d, 1087)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8246(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	e = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn11255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, f, i, j, k, l, g, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	e = -1
	if l3 == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l3)))
	if f == 0 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(l3)+4))
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b+12, 0, i)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if j != 0 {
		goto c
	}
	g = -1
d:
	d = g
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	g = l
	goto d
}
func Fn11267(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 1 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn7405(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11761(m, h, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11761(m, j, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11274(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, d, j, k, l, n, f, o, p, c int32
	e = 1
	g = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if g != 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	switch h {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = e
	}
a:
	m.StepsLeft = a
	return c
c:
	d = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	k = Fn6343(m, j, 10, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = 0
	m.StepsLeft = a - 1
	o = Fn6343(m, n, 2, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = base.B2i32(o != 0)
	goto a
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
}
func Fn11304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, e, f, g, c, h, d int32
	if 268435456 <= uint32(l2) {
		b = l1
		e = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			m.StepsLeft = a - 1
			Fn11305(m, l0, b, -2147483648)
			a = m.StepsLeft
			f = 268435456
			g = b + f
			c = e - f
			if 268435455 < uint32(c) {
				b = g
				e = c
				continue
			}
			break
			break
		}
		h = g
		d = c
	} else {
		h = l1
		d = l2
	}
	if d != 0 {
		m.StepsLeft = a - 1
		Fn11305(m, l0, h, d<<3)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, v, k, w, c, l, e, n, o, p, q, f int32
	var r, s, t, u int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(g) <= uint32(l3) {
		h = l0 + 128
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = l2 + d
			j = l1 + d
			v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			k = 1
			w = m.G0
			c = w - 16
			m.G0 = c
			l = *(*int32)(unsafe.Add(b, uint32(i)))
			e = 16711935
			n = 8
			o = 24
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = base.I32_rotr(l&e, n) | base.I32_rotr(l, o)&e
			p = *(*int32)(unsafe.Add(b, uint32(i)+4))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = base.I32_rotr(p&e, n) | base.I32_rotr(p, o)&e
			if int32(uint32(v)>>(uint(k)%32))&k != 0 {
				m.StepsLeft = a - 1
				Fn11315(m, c+8, h)
				b = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn11316(m, c+8, h)
				b = m.M
				a = m.StepsLeft
			}
			q = *(*int32)(unsafe.Add(b, uint32(c)+8))
			f = 16711935
			r = 8
			s = 24
			*(*int32)(unsafe.Add(b, uint32(j))) = base.I32_rotr(q&f, r) | base.I32_rotr(q, s)&f
			t = *(*int32)(unsafe.Add(b, uint32(c)+12))
			*(*int32)(unsafe.Add(b, uint32(j)+4)) = base.I32_rotr(t&f, r) | base.I32_rotr(t, s)&f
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
	m.StepsLeft = a
	return 1
}
func Fn11345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, v, k, w, c, l, e, n, o, p, q, f int32
	var r, s, t, u int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(g) <= uint32(l3) {
		h = l0 + 128
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = l2 + d
			j = l1 + d
			v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			k = 1
			w = m.G0
			c = w - 16
			m.G0 = c
			l = *(*int32)(unsafe.Add(b, uint32(i)))
			e = 16711935
			n = 8
			o = 24
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = base.I32_rotr(l&e, n) | base.I32_rotr(l, o)&e
			p = *(*int32)(unsafe.Add(b, uint32(i)+4))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = base.I32_rotr(p&e, n) | base.I32_rotr(p, o)&e
			if int32(uint32(v)>>(uint(k)%32))&k != 0 {
				m.StepsLeft = a - 1
				Fn11336(m, c+8, h)
				b = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn11337(m, c+8, h)
				b = m.M
				a = m.StepsLeft
			}
			q = *(*int32)(unsafe.Add(b, uint32(c)+8))
			f = 16711935
			r = 8
			s = 24
			*(*int32)(unsafe.Add(b, uint32(j))) = base.I32_rotr(q&f, r) | base.I32_rotr(q, s)&f
			t = *(*int32)(unsafe.Add(b, uint32(c)+12))
			*(*int32)(unsafe.Add(b, uint32(j)+4)) = base.I32_rotr(t&f, r) | base.I32_rotr(t, s)&f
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
	m.StepsLeft = a
	return 1
}
func Fn11385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, f, g, j, h, i int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+68))
	if uint32(d) <= uint32(l3) {
		e = l0 + 128
		b = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = l2 + b
			g = l1 + b
			j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			h = 1
			if int32(uint32(j)>>(uint(h)%32))&h != 0 {
				m.StepsLeft = a - 1
				Fn11377(m, f, g, e)
				c = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn11378(m, f, g, e)
				c = m.M
				a = m.StepsLeft
			}
			i = b + d
			if uint32(i) <= uint32(l3-d) {
				b = i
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
func Fn11401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, i, g, j, c, h int32
	var k, l int64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(e) <= uint32(l3) {
		f = l0 + 128
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			g = 1
			j = m.G0
			c = j - 16
			m.G0 = c
			k = *(*int64)(unsafe.Add(b, uint32(l2+d)))
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = k
			if int32(uint32(i)>>(uint(g)%32))&g != 0 {
				m.StepsLeft = a - 1
				Fn11394(m, c+8, f)
				b = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn11395(m, c+8, f)
				b = m.M
				a = m.StepsLeft
			}
			l = *(*int64)(unsafe.Add(b, uint32(c)+8))
			*(*int64)(unsafe.Add(b, uint32(l1+d))) = l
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
func Fn11453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, i, f, j, g, c, h int32
	var k, l int64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(e) <= uint32(l3) {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			f = 1
			j = m.G0
			g = 16
			c = j - g
			m.G0 = c
			k = *(*int64)(unsafe.Add(b, uint32(l2+d)))
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = k
			m.StepsLeft = a - 1
			Fn9291(m, c+8, l0+128, int32(uint32(i)>>(uint(f)%32))&f)
			b = m.M
			a = m.StepsLeft
			l = *(*int64)(unsafe.Add(b, uint32(c)+8))
			*(*int64)(unsafe.Add(b, uint32(l1+d))) = l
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
func Fn11500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	switch l1 - 5 {
	case 0:
		goto a
	default:
	case 15:
		a = 57324160
		goto b
	case 16:
		goto c
	case 17:
		goto d
	}
	a = 0
b:
	return a
a:
	return 57329296
d:
	return 57329264
c:
	return 57328032
}
func Fn11505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, l, n, e, o, p int32
	m.StepsLeft = a - 1
	c = Fn6760(m, l1, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn6767(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	m.StepsLeft = a - 1
	Fn6761(m, c)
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
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8398407)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 36, 524324, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6761(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11568(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, k, l, n, f, o, g, b, p, h, i, d, j int32
	if l0 == 0 {
		goto b
	}
	d = l0
c:
	if d != 0 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = a
	return j
b:
	e = 0
	m.StepsLeft = a - 1
	k = Fn11772(m, 57628780, 7405)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if k == 0 {
		b = e
		goto a
	}
	n = *(*int32)(unsafe.Add(c, _consts[95]))
	if n == 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(c, _consts[96]))
	if uint32(f) <= 255 {
		goto g
	}
	g = 0
h:
	b = g
a:
	p = int32(*(*uint8)(unsafe.Add(c, _consts[98])))
	if p&1 != 0 {
		goto i
	}
	h = b
j:
	if b != 0 {
		goto k
	}
	i = h
l:
	d = i
	goto c
f:
	m.StepsLeft = a
	return 0
g:
	o = *(*int32)(unsafe.Add(c, uint32(f<<3)+uint32(_consts[97])))
	g = o
	goto h
i:
	h = 57628612
	goto j
k:
	i = b
	goto l
d:
	j = d + 4
	goto e
}
func Fn11590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, e, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, b, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, c, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, f int32
	if l1 != 6 {
		f = -1
		goto a
	}
	g = 0
	m.StepsLeft = d - 1
	e = Fn8591(m, l0)
	a = m.M
	d = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e < 0 {
		f = g
		goto a
	}
	m.StepsLeft = d - 1
	i = Fn8541(m, l3, e)
	a = m.M
	d = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i <= 0 {
		f = g
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+3)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+5)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+6)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+7)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+7)) = uint8(A)
	if uint32(e) < 16 {
		goto c
	}
	b = l3 + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(R)
	if !(uint32(e) < 24) {
		c = l3 + 16
		S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[99]))))
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
		U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[99]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(V)
		W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[99]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(X)
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[99]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(Z)
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[99]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ab)
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[99]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(ad)
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[99]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(af)
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[99]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ah)
	}
c:
	f = 1
a:
	m.StepsLeft = d
	return f
b:
	m.StepsLeft = d
	return 0
}
func Fn11593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, f, d, e, h, i, l, n, c, j int32
	var o, p int64
	if l0 == 0 {
		g = 0
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = k
	}
	f = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if uint32(f) <= uint32(l3) {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			h = e + 128
			i = e + 256
			l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			n = m.G0
			c = n - 16
			m.G0 = c
			o = *(*int64)(unsafe.Add(b, uint32(l2+d)))
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = o
			if l != 0 {
				m.StepsLeft = a - 1
				Fn9293(m, c+8, e, h, i)
				b = m.M
				a = m.StepsLeft
			} else {
				m.StepsLeft = a - 1
				Fn9294(m, c+8, e, h, i)
				b = m.M
				a = m.StepsLeft
			}
			p = *(*int64)(unsafe.Add(b, uint32(c)+8))
			*(*int64)(unsafe.Add(b, uint32(l1+d))) = p
			m.G0 = c + 16
			j = d + f
			if uint32(j) <= uint32(l3-f) {
				d = j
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
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, U, V, h, d, e, o, t, u, i, W, j, X, k, Y int32
	var Z, aa, v, p, l, w, g, x, ab, y, z, A, ac, B, C, q int32
	var ad, D, E, F, ae, G, H, I, r, af, J, K, L, ag, N, s int32
	var ah, O, P, Q, ai, R, S, n, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	f = Fn8591(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		m.StepsLeft = b
		return 0
	}
	if f <= 0 {
		m.StepsLeft = b
		return 0
	}
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(V)
	h = c + 2
	d = 4
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		e = c + d
		o = 3
		t = d + o
		*(*uint8)(unsafe.Add(a, uint32(e+5))) = uint8(t)
		u = 4
		i = 2
		W = d + i
		*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(W)
		j = 1
		X = d + j
		*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(X)
		*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(d)
		k = d - u
		Y = k + o
		*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(Y)
		Z = k + i
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Z)
		aa = k + j
		*(*uint8)(unsafe.Add(a, uint32(e-j))) = uint8(aa)
		*(*uint8)(unsafe.Add(a, uint32(e-i))) = uint8(k)
		if t != 255 {
			d = d + 8
			continue
		}
		break
		break
	}
	v = 0
	p = v
	l = 5
	w = v
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		g = c + l
		x = g - 3
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
		z = ab + (w + y)
		A = h + z&255
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ac)
		*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(y)
		B = g - 2
		C = p + 1
		if f != C {
			q = C
		} else {
			q = 0
		}
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
		D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
		E = ad + (z + D)
		F = h + E&255
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
		*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ae)
		*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(D)
		G = 1
		H = g - G
		I = q + G
		if f != I {
			r = I
		} else {
			r = 0
		}
		af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
		J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
		K = af + (E + J)
		L = h + K&255
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ag)
		*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(J)
		N = r + 1
		if f != N {
			s = N
		} else {
			s = 0
		}
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+s))))
		O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		P = (ah + (O + K)) & 255
		Q = h + P
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ai)
		*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(O)
		R = s + 1
		if f != R {
			S = R
		} else {
			S = 0
		}
		if uint32(l-5) < 252 {
			p = S
			l = l + 4
			w = P
			continue
		}
		break
		break
	}
	n = c + 260
	base.MemoryFill(m, c+276, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(n))) = -1167088121787636991
	T = 92
	base.MemoryCopy(m, c+352, n, T)
	base.MemoryCopy(m, c+444, n, T)
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = -1
	m.StepsLeft = b
	return 1
}
func Fn11619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn8589(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(d)+128))
	m.StepsLeft = a - 1
	Fn8950(m, l2, l1, l3, d, l0+32, c+12, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8590(m, l0, k)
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
func Fn11643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn8589(m, l0)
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
	Fn8950(m, l2, l1, l3, d, l0+32, c+12, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8590(m, l0, k)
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
func Fn11682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn8589(m, l0)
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
	Fn8950(m, l2, l1, l3, d, l0+32, c+12, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8590(m, l0, k)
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
func Fn11715(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, k, d, e, f, l, n, o, p, q, g int32
	c = 0
	h = int32(*(*uint8)(unsafe.Add(b, _consts[100])))
	if h == c {
		goto b
	}
	g = 1
c:
	m.StepsLeft = a
	return g
b:
	if l0 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = i
	e = j
	f = k
e:
	m.StepsLeft = a - 1
	l = Fn11566(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn8528(m, l, f, e, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(b, _consts[100])) = uint8(q)
	g = o
	goto c
d:
	d = 50
	e = c
	f = 0
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn11750(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, e, c int32
	_ = k
	d = 0
	m.StepsLeft = a - 1
	f = Fn11772(m, 57628956, 7577)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	if f == 0 {
		c = d
	} else {
		h = *(*int32)(unsafe.Add(b, _consts[101]))
		if h == 0 {
			c = d
		} else {
			i = *(*int32)(unsafe.Add(b, _consts[102]))
			j = *(*int32)(unsafe.Add(b, uint32(i)))
			if base.B2i32(j == 1) == 0 {
				c = d
			} else {
				k = 57367712
				e = *(*int32)(unsafe.Add(b, _consts[103]))
				*(*int32)(unsafe.Add(b, _consts[103])) = e + 1
				c = e
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn11809(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	m.StepsLeft = a - 1
	c = Fn11567(m, 0, 21)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
	}
b:
	m.StepsLeft = a - 1
	Fn24533(m, 57368288, 7, 64, 7595)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn24533(m, 57368736, 167, 64, 7595)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn24533(m, 57379424, 2, 64, 7595)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = 1
		*(*uint8)(unsafe.Add(b, _consts[104])) = uint8(h)
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
	goto b
}
func Fn11822(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var d, a, c, e, g, h, i int32
	d = l0
	a = l1
	c = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	switch e - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		goto c
	default:
	}
	if e == 0 {
		goto d
	}
c:
	*(*uint8)(unsafe.Add(f, uint32(a))) = uint8(e)
	g = a + 1
	h = c
e:
	d = d + 1
	a = g
	c = h
	goto a
d:
	i = 0
	*(*uint8)(unsafe.Add(f, uint32(a))) = uint8(i)
	m.StepsLeft = b
	return c
b:
	g = a
	h = c + 1
	goto e
}
func Fn11860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, c, i, j, f int32
	d = 0
	if l3 == d {
		f = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l3)))
	if e == 0 {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	Fn11761(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = 0
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	f = 1
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
}
func Fn11865(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, f, g int32
	d = 0
	m.StepsLeft = a - 1
	c = Fn11758(m, 2560, 9076928, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	g = d
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 4294967297
	m.StepsLeft = a - 1
	e = Fn7158(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	if e != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
		f = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = f
		g = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	_, _ = e, i
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = 8847008
	m.StepsLeft = a - 1
	e = Fn6356(m, l0, 9070999, b+16)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn11868(m, l0, l1, l2, l3, 57382156)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = 8847008
	m.StepsLeft = a - 1
	i = Fn6356(m, l0, 9071019, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 32
		m.StepsLeft = a
		return g
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, j, k, l, c, n, o, e, p, f, q, r int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn6583(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn11972(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6583(m, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	if d == 22 {
		goto d
	}
	e = 0
e:
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	f = p
g:
	if c != 0 {
	}
h:
	m.StepsLeft = a - 1
	q = Fn11869(m, l0, l1, l2, l3, d, k, e, 57382156, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return q
	}
a:
	m.StepsLeft = a
	return 0
b:
	c = l1 + 8
	goto c
d:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	e = o
	goto e
f:
	f = 0
	goto g
	goto h
}
func Fn11913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch l0 - 1 {
	case 0:
		goto b
	default:
	case 2:
		goto c
	}
d:
	m.StepsLeft = a
	return 1
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn8425(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn8551(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = a - 1
	d = Fn8550(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn8603(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn11938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 1 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8657259)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 181, c, c)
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
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	goto d
e:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = k
	goto f
}
func Fn11940(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, e, f, l, g, h, n, i, d, o, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn8425(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	if l1 == e {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	g = l
e:
	h = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(h)+4))
	i = n
g:
	m.StepsLeft = a - 1
	d = Fn8426(m, g, l1, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn8290(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn8425(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	g = 0
	goto e
f:
	i = 0
	goto g
}
func Fn11964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, e, f, g, j, k, l, n, o, p int32
	_, _ = k, o
	c = 0
	if l0 == c {
		e = c
		f = c
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = i
	f = h
b:
	m.StepsLeft = a - 1
	g = Fn6674(m, l0, l1, l2, 57382156, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
c:
	m.StepsLeft = a
	return g
d:
	e = 0
	f = c
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	k = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11965(m, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11987(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn4558(m)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	g = Fn24553(m, l1)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn747(m, l0, l1, g, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11988(m, b, l2, 8417768, 8402944)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11988(m, b, l2, 8808375, 8403680)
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
func Fn12022(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j, d int32
	var k, l int64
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
	if c != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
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
	h = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	i = Fn524(m, h, 8753123, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	k = *(*int64)(unsafe.Add(b, uint32(c)+688))
	l = base.I64_div_u_s(k, int64(1000000000))
	d = base.I32_wrap_i64(l)
	goto d
}
func Fn12023(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j int32
	var k, l, d int64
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
	if c != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(d)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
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
	h = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	i = Fn524(m, h, 8753123, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	k = *(*int64)(unsafe.Add(b, uint32(c)+696))
	l = base.I64_div_u_s(k, int64(1000000000))
	d = l
	goto d
}
func Fn12135(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, e, g, h, i, j, k, l, n int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	if f&4 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+1088))
	if d == 0 {
		goto a
	}
	e = d - 1
	*(*int32)(unsafe.Add(a, uint32(c)+1088)) = e
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn12183(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, a, e, f, g int32
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 6
	e = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	m.StepsLeft = c - 1
	f = Fn4563(m, a+16, a)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 32
	m.StepsLeft = c
	return
}
func Fn12215(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, g, h, f, i, j int32
	d = l1
	e = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4984(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	f = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	d = d - 1
	e = e + 4
	goto c
b:
	m.StepsLeft = a
	return
}
func Fn12236(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_, _ = g, i
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, _consts[106]))
	if c != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		g = 57636660
		h = *(*int32)(unsafe.Add(b, _consts[108]))
		*(*int32)(unsafe.Add(b, _consts[108])) = h - e
		i = 57636696
		j = *(*int32)(unsafe.Add(b, _consts[109]))
		*(*int32)(unsafe.Add(b, _consts[109])) = j - 1
		goto d
	}
e:
	m.StepsLeft = a
	return
}
func Fn12353(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, e, h, i, j, d int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if c&2 == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	if f == 1 {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		m.StepsLeft = a
		return g
	}
b:
	if c&16 != 0 {
		goto c
	}
	if c&1 != 0 {
		d = 0
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn12354(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	d = i
a:
	m.StepsLeft = a
	return d
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c&1024 == 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return h + e
d:
	m.StepsLeft = a
	return 0
}
func Fn12380(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, i, j, k, d, l, n, o, p int32
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	if e == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	g = f | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(g)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	d = j + k<<1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, c, h+i&(l<<8|n), l0+32)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn12499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, d int32
	var e, f int64
	g = m.G0
	c = g - 144
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return 0
	}
	if j != 0 {
		l = *(*int32)(unsafe.Add(b, _consts[13]))
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l
		d = 1802
	} else {
		e = *(*int64)(unsafe.Add(b, uint32(c)+48))
		if e != 1 {
			f = e
		} else {
			f = 0
		}
		*(*int64)(unsafe.Add(b, uint32(l1))) = f
		d = 0
	}
	m.G0 = c + 144
	m.StepsLeft = a
	return d
}
func Fn12513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c, j int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if l1 == d {
		goto a
	}
	if l1 == 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(b, _consts[112]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	if h < 0 {
		goto d
	}
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(j)
a:
	m.StepsLeft = a
	return 0
b:
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(e)
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	c = *(*int32)(unsafe.Add(b, _consts[13]))
	if c == 44 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	m.StepsLeft = a
	return 2058
}
func Fn12539(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, e, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	d = m.T0[i].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, c+12, 4, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return 0
	}
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(c)+12))
		f = 16711935
		*(*int32)(unsafe.Add(b, uint32(l2))) = base.I32_rotr(e&f, int32(8)) | base.I32_rotr(e, int32(24))&f
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return d
}
func Fn12590(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	var i, j int64
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12293(m, l0)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if d&144 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	i = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+17)))
	if f&32 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	h = g&36863 | l2
	*(*uint16)(unsafe.Add(b, uint32(l0)+16)) = uint16(h)
	goto d
}
func Fn12711(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_, _ = g, i
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	c = *(*int32)(unsafe.Add(b, _consts[106]))
	if c != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		g = 57636660
		h = *(*int32)(unsafe.Add(b, _consts[108]))
		*(*int32)(unsafe.Add(b, _consts[108])) = h - e
		i = 57636696
		j = *(*int32)(unsafe.Add(b, _consts[109]))
		*(*int32)(unsafe.Add(b, _consts[109])) = j - 1
		goto d
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn12807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c int32
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 1
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e | f&4194824
	c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if c <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 1
a:
	m.StepsLeft = b
	return
b:
	if l2 != 0 {
		goto c
	}
d:
	goto a
c:
	m.StepsLeft = b - 1
	Fn12230(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		goto d
	}
	m.StepsLeft = b
	return
}
func Fn12810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if l1 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn12667(m, f, l2)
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
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = l2
	*(*int32)(unsafe.Add(b, uint32(l2)+72)) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = c | 16908288
	if c&4 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if d == 167 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12288(m, l0, 8489170, 0)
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
}
func Fn12838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f, d, g, h, i, j, k int32
	_ = g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if e != 0 {
		goto b
	}
	a = l0
c:
	f = *(*int32)(unsafe.Add(b, uint32(a)+92))
	d = int32(1) << (uint(l2) % 32)
	if f&d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = int32(int64(d) | int64(f))
	if l2 != 1 {
		goto a
	}
	m.StepsLeft = c - 1
	g = Fn12306(m, a)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
a:
	i = *(*int32)(unsafe.Add(b, uint32(a)+88))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = int32(int64(i) | int64(d))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+20)))
	k = j | l1
	*(*uint8)(unsafe.Add(b, uint32(a)+20)) = uint8(k)
	m.StepsLeft = c
	return
b:
	a = e
	goto c
d:
	m.StepsLeft = c
	return
}
func Fn12839(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, h, e, i, j, k, d int32
	var g int64
	f = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h <= c {
		e = 0
		m.StepsLeft = b - 1
		i = Fn12428(m, l0, f, e, e, e)
		a = m.M
		b = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = k + c*20
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = g
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(d)+9)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b
	return c
}
func Fn12850(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, e, h, i, j, c, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g <= d {
		e = 0
		m.StepsLeft = b - 1
		h = Fn12428(m, l0, 9, e, l1, e)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = j + d*20
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(c))) = 9
	m.StepsLeft = b
	return
}
func Fn12883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 169 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if g != h {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn12288(m, i, 8999558, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
}
func Fn12923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, c, e, w, d, f, j, k, l, n, o, p, x, y, z int32
	var q, r, A, s, g, B, t, u, C, D, E int32
	var h int64
	_ = D
	i = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if i < w {
		goto b
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7857
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 7891
	m.StepsLeft = b - 1
	D = Fn12705(m, c, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	d = e + 8
	f = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 == f {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	if k&128 != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n + 1
	o = 2
	p = 4
	*(*int32)(unsafe.Add(a, uint32(l3+j<<(uint(o)%32)+p))) = n
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l3+x<<(uint(o)%32)+p)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	q = z
	r = y
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	if q&4 == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = *(*int32)(unsafe.Add(a, uint32(A)))
	if s == 0 {
		goto a
	}
	g = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	Fn13089(m, l0, l3, B, -1)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if t != 0 {
		g = t
		goto i
	}
a:
	u = f + 1
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if u < C {
		d = d + 48
		f = u
		goto e
	}
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(l3+j<<2+4)))
	if l != 0 {
		q = k
		r = l
		goto h
	}
	goto g
d:
	m.StepsLeft = b
	return
}
func Fn12927(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f, g, h int32
	var d int64
	_ = g
	e = m.G0
	a = e - 32
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f != 0 {
		goto a
	}
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l1)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 7857
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 7892
	m.StepsLeft = c - 1
	g = Fn12705(m, a, l0)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	m.StepsLeft = c
	return
}
func Fn13004(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, b, g, j, k, h, d, i, e, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&532480 == 0 {
		e = l0
		goto a
	}
	b = l0
	g = f
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g&524288 != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k != 114 {
		e = b
		goto a
	}
	h = b + 12
d:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&532480 != 0 {
		b = d
		g = i
		goto b
	}
	e = d
a:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	m.StepsLeft = c
	return base.B2i32(n == 0)
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = j + 8
	goto d
}
func Fn13161(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k, l, n int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= e {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = h
e:
	if c == 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(c)+16)))
	if i != 0 {
		goto f
	}
b:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l == 0 {
		goto a
	}
g:
	m.StepsLeft = a - 1
	Fn12349(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	f = Fn12385(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		c = f
		goto e
	}
c:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn12373(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if k&144 != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn13199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, c, i int32
	var j, k int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if 0 <= e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = h
d:
	if l1 != 0 {
		goto e
	}
a:
	if c == 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = k + 1
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	f = Fn12385(m, l0, 8)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		c = f
		goto d
	}
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int64(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if int64(1)<<(uint(j)%64)&6148914691236517205 == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn13201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, c, i int32
	var j, k int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if 0 <= e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = h
d:
	if l1 != 0 {
		goto e
	}
a:
	if c == 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = k - 1
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	f = Fn12385(m, l0, 8)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		c = f
		goto d
	}
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int64(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if int64(1)<<(uint(j)%64)&6148914691236517205 == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn13244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, c, j, k, l, e, n, o, p int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+16)))
	if 0 <= f {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = i
c:
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	g = Fn12385(m, l0, 8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn12347(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	e = Fn12359(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		p = *(*int32)(unsafe.Add(b, uint32(c)+4))
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = p + 1
		goto e
	}
	m.StepsLeft = a - 1
	Fn12364(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn13346(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, e, i, j int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c-12)))
	if d != 0 {
		goto d
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8772025, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn86(m, d+40, c-16, 8161)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c-8))))
	if h != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn13357(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if f&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	e = g - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if i != 1 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4984(m, c)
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
c:
	m.StepsLeft = a - 1
	Fn4700(m, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	goto d
}
func Fn13360(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, d, k, e, l, f, n, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-24)))
	if j != 0 {
		goto b
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8771944, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
e:
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f == 0 {
		goto f
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(f)+144)))
	g = n
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c-20)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if k != 0 {
		goto e
	}
	goto c
f:
	g = 0
	goto g
}
func Fn13373(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, f, E, i, e, j, F, o, p, q, r, G, s, H, I int32
	var t, k, J, c, d, u, K, l, v, w, L, x, N, y, z, g int32
	var h, A, n, B int32
	var O, P int64
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	f = Fn5032(m, (C-int32(uint32(D^-1)>>30)&1)<<4+120)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	base.MemoryFill(m, f, i, int32(72))
	e = f + 40
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8170
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	j = f + 72
	m.StepsLeft = b - 1
	Fn4409(m, j, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == o {
		goto b
	}
	q = f + 104
	r = p << 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if G&2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if s == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+s)))
	t = I
d:
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 1 {
		goto e
	}
	g = k
	h = q
	A = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = P
	n = 16
	B = A - n
	if B != 0 {
		g = g + n
		h = h + n
		A = B
		goto f
	}
b:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
c:
	t = l0 + 32
	goto d
e:
	c = k
	d = q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+u)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(c+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = w
	*(*int32)(unsafe.Add(a, uint32(d+u))) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if w&65280 != 0 {
		goto h
	}
i:
	x = 12
	N = *(*int32)(unsafe.Add(a, uint32(c+x)))
	*(*int32)(unsafe.Add(a, uint32(d+x))) = N
	y = 16
	z = c + y
	if z != k+r {
		c = z
		d = d + y
		goto g
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	goto i
}
func Fn13378(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	d = m.G0
	c = d - 32
	m.G0 = c
	m.StepsLeft = a - 1
	Fn1415(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8782889
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8431070
	m.StepsLeft = a - 1
	Fn1418(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 11112196
	*(*int32)(unsafe.Add(b, uint32(c))) = 8397989
	m.StepsLeft = a - 1
	Fn1418(m, 2, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1417(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1471(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn13425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, h, f, i, g, j, k, d int32
	var l int64
	e = -1
	if l1 == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn13393(m, c)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	j = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+77)) = uint8(j)
	k = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	l = *(*int64)(unsafe.Add(b, uint32(c)+64))
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = l
	d = g
a:
	m.StepsLeft = a
	return d
b:
	f = 0
	m.StepsLeft = a - 1
	Fn24279(m, f, 2, 8675102, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
}
func Fn13458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, e, d, h, i, j, k, l, n, o, p, c int32
	f = *(*int32)(unsafe.Add(b, _consts[113]))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[114]))
	e = g
d:
	if 0 < e {
		goto e
	}
f:
	c = 0
a:
	m.StepsLeft = a
	return c
c:
	e = 0
	goto d
e:
	d = -1
	m.StepsLeft = a - 1
	h = Fn1348(m, l0, l1, 8592147, 23)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn1348(m, l0, l1, 8546795, 12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn1348(m, l0, l1, 8546825, 17)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn1348(m, l0, l1, 8543456, 12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		c = d
		goto a
	}
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn13528(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, g, k, l, c, h, n, o, p int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	e = 1
	m.StepsLeft = b - 1
	i = Fn13473(m, e, d, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = i
	f = 1
	m.StepsLeft = b - 1
	g = Fn13473(m, f, 0, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = g
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c)
	m.StepsLeft = b - 1
	h = Fn13473(m, c, 0, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[117])) = h
		o = *(*int32)(unsafe.Add(a, uint32(h)+8))
		p = 2
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(p)
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn13621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, d, j, k int32
	_ = f
	if l2 != 0 {
		goto c
	}
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[77]))
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn24279(m, 0, 2, 8527702, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, _consts[118]))
	m.StepsLeft = a - 1
	f = Fn524(m, e, l1, l0)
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
	d = 0
	m.StepsLeft = a - 1
	Fn6211(m, d, l1, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, e, f, n, o, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn13633(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(i) <= 1 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f < e {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn13674(m, l0-16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(f < n)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	Fn4524(m, k, l1, 3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn13636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	c = m.T0[d].(func(*base.Module, int32) int32)(m, 80)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(80))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 12
	m.StepsLeft = a - 1
	f = Fn5076(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	h = Fn5076(m, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = h
	m.StepsLeft = a - 1
	j = Fn5076(m, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = j
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l
	goto c
}
func Fn13637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, h, a, i, f, g, j, k, e int32
	d = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	if l1 < d {
		e = d
		goto a
	}
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	f = i
c:
	if f <= l1 {
		e = d
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = g
	m.StepsLeft = b - 1
	Fn5165(m, l0, 8354, a+4)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(c, uint32(a)+12))
	e = k
a:
	m.G0 = a + 16
	m.StepsLeft = b
	return e
b:
	f = -1
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn13734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = 11148720
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l2-1))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[119]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[119]))))
	q = *(*int32)(unsafe.Add(b, _consts[120]))
	r = base.I32_rem_u_s(o*(i*i)+l2, q)
	c = r<<4 + 11148736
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
	v = *(*int32)(unsafe.Add(b, _consts[121]))
	m.StepsLeft = a - 1
	e = Fn13731(m, l0, v, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	if uint32(e) < 9 {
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
	s = Fn2631(m, j, l1, l2)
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
func Fn13779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if c == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
}
func Fn13785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, i, j, b int32
	if 198 <= uint32(l1) {
		goto d
	}
	if 7 < uint32(l2) {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l1<<5+l2<<2)+uint32(_consts[122])))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	i = Fn13744(m, l0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = i
	goto c
d:
	if l2-2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn13782(m, l0)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		b = d
		goto c
	}
b:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l1
	goto f
}
func Fn13809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, k, e int32
	_ = h
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = f - g
	m.StepsLeft = a - 1
	h = Fn2619(m, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d == 0 {
		m.StepsLeft = a
		return 2
	}
	if c != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		base.MemoryCopy(m, d, j, c)
	} else {
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(k+c))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = c
	m.StepsLeft = a
	return e
}
func Fn13812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, d, i, e, j, f, k, l, n, o int32
	base.MemoryCopy(m, l1, l0, int32(48))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = c + h
		if uint32(g) <= uint32(d) {
			break
		}
		i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		e = i - 9
		if base.B2i32(23 < uint32(e))|base.B2i32(int32(1)<<(uint(e)%32)&8388627 == 0) != 0 {
			break
		}
		c = c + 1
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == k {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if l == f {
			base.MemoryFill(m, l1, int32(0), int32(48))
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
			o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
		}
	}
	m.StepsLeft = b
	return 0
}
func Fn13819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, e, f int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c != 60 {
		goto c
	}
	d = 1
	m.StepsLeft = a - 1
	i = Fn13817(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	e = l1 + d
e:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return f
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8562
	f = l1
	goto b
c:
	if c != 33 {
		goto f
	}
	m.StepsLeft = a - 1
	g = Fn13817(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8568
	m.StepsLeft = a
	return l1 + 1
a:
	m.StepsLeft = a
	return 0
d:
	e = l2
	goto e
}
func Fn13822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, e, c, i, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	e = h + (l1 - d) + 4096
	m.StepsLeft = a - 1
	c = Fn2375(m, d, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = c
	if c == 0 {
		f = 2
		*(*int32)(unsafe.Add(b, uint32(l0)+124)) = f
		m.StepsLeft = a
		return f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c + e
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = c + (g - d)
	m.StepsLeft = a
	return 0
}
func Fn13828(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, f, g, h, c, i, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(e) < uint32(d+3) {
		goto a
	}
	c = d
b:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(i)
	j = int32(*(*uint16)(unsafe.Add(a, _consts[124])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + 3
	m.StepsLeft = b
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b - 1
	f = Fn13822(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = h
	goto b
d:
	m.StepsLeft = b
	return 0
}
func Fn13851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8595
	return l1
}
func Fn13858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		b = f
	} else {
		b = l1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8604
	return l1
}
func Fn13902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 47 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8640
		return l1 + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[125])))
	if c != 255 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8641
		d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d - e
		return l1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8639
	return l1
}
func Fn13915(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, i, e, f, j, k int32
	_, _ = g, j
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if d != 0 {
		goto b
	}
	e = c
c:
	f = e - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+144)) = f
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn13916(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	g = Fn13915(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+140)) = 0
		i = *(*int32)(unsafe.Add(b, uint32(l0)+144))
		e = i
		goto c
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn13918(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, f, g, e, h, k, i, j, l, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d == b {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e == 1 {
		goto b
	}
	h = 0
c:
	if h == 0 {
		goto d
	}
	j = f
e:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = l
a:
	return c
b:
	h = f
	goto c
d:
	if e == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(k+e<<2-4)))
	if i == 0 {
		c = b
		goto a
	}
	j = i
	goto e
}
func Fn13922(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var d, i, j, e, c, f, g, h, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = d
	c = i
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(j+g<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k != l1 {
		e = f
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l != 2 {
		e = f
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn13923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, h, i, g, d, e, f, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	g = c
	d = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i+f<<2)))
	if j != l1 {
		g = e
		d = f
		goto b
	}
	if l2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f + 1
a:
	m.StepsLeft = b
	return
}
func Fn13926(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, h, i, c, d, e, j, k, g int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	d = i
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != h {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b
	return g
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j == 181 {
		goto e
	}
a:
	c = c + 1
	d = d + 4
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 2 {
		g = e
		goto d
	}
	goto a
	goto a
}
func Fn13970(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, e, f, g, h, i, c, j, k, l, n int32
	d = 11315472
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 2 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(d+4)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if uint32(f) <= uint32(g) {
		goto d
	}
e:
	d = d + 8
	e = e + 1
	goto c
f:
	m.StepsLeft = a
	return base.B2i32(uint32(e) < 2)
a:
	goto f
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	c = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != f {
		goto h
	}
b:
	if uint32(f) <= uint32(c) {
		goto a
	}
	goto e
h:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(h+c))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[119]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(i+c))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[119]))))
	if k == n {
		c = c + 1
		goto g
	}
	goto b
	goto b
}
func Fn13997(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, s, l, c, n, o, t, p, q, u, v, e, w, x, y int32
	var f, z, A, g, d, h, i, r, B, C int32
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(s+k<<2-4)))
	c = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = c - 142
	if int32(1)<<(uint(n)%32)&61451 != 0 {
		goto e
	}
	o = 0
f:
	if base.B2i32(o|(base.B2i32(c == 44)|base.B2i32(c == 113)) == 0)&base.B2i32(c != 53) != 0 {
		goto a
	}
	if 145 == c {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q != 0 {
		goto j
	}
	e = 0
k:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w == 145 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	g = f
	d = z
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto p
	}
c:
	m.StepsLeft = b
	return
a:
	goto i
e:
	o = base.B2i32(uint32(n) <= 15)
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if t == 2 {
		goto a
	}
	goto h
j:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(u+q<<2-4)))
	e = v
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == 2 {
		goto o
	}
	goto m
n:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = *(*int32)(unsafe.Add(a, uint32(A+i<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if B != 145 {
		g = h
		d = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if C != 2 {
		g = h
		d = i
		goto b
	}
	goto c
	goto c
}
func Fn14002(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, e, i, j, k, l int32
	_ = i
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn13915(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if d == 0 {
		goto b
	}
	e = d - 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn13975(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a - 1
	k = Fn2377(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn14014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, e, i, f, j, k, l, n, o, d int32
	_ = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if g != 3 {
		d = 10
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	e = Fn14003(m, h, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = e
	f = 0
	if e == f {
		d = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn13763(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 4
	m.StepsLeft = a - 1
	Fn14006(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	d = o
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn14032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, h, f, i, g, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8687
	e = d
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if f != 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a
	return 0
}
func Fn14061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, c, h, s, i, d, t, j, e, u, k, f, v, l, n int32
	var o, p, w, x, q, y, z, A int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = r + 24
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 8 {
		goto b
	}
	j = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if e == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u != 1 {
		j = e
		goto c
	}
	k = e
d:
	f = k
e:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8687
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return A
a:
	f = 0
	goto e
b:
	i = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if d == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t != 1 {
		i = d
		goto g
	}
	k = d
	goto d
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+36)))
	if n != 0 {
		goto h
	}
	o = 8688
i:
	if n != 0 {
		goto j
	}
	p = 8689
k:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	x = Fn14054(m, w, v)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto l
	}
	q = p
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b
	return y
h:
	o = 8698
	goto i
j:
	p = 8697
	goto k
l:
	q = o
	goto m
}
func Fn14067(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, d, j, k, l, n, o int32
	_ = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == f {
		goto d
	}
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if g == 1 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2398(m, n, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if i == 11 {
		goto h
	}
	d = 0
i:
	j = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	m.StepsLeft = b - 1
	k = Fn2413(m, h, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	d = 32
	goto i
a:
	m.StepsLeft = b
	return
}
func Fn14071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, e, k, l, n, o, f int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto g
	}
h:
	if l1 != 0 {
		goto i
	}
	f = l0
j:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn2396(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = g
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn2409(m, d, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	goto f
g:
	m.StepsLeft = a - 1
	k = Fn2409(m, e, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = k
	goto h
i:
	m.StepsLeft = a - 1
	n = Fn2377(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto j
}
func Fn14106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+40))
		if d != 0 {
			*(*int32)(unsafe.Add(a, uint32(d)+44)) = l1
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = b
		e = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	return
}
func Fn14110(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e = b & -512
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		c = e | (b&511 + 1)
		goto a
	}
	if uint32(b) < 512 {
		c = 1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 1 {
		goto b
	}
	c = e | 1
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
b:
	return
}
func Fn14114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	} else {
	}
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == e {
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == g {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	} else {
	}
	return
}
func Fn14140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if uint32(e-c) <= uint32(l2) {
		goto a
	}
	d = c
b:
	if l2 != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = i + l2
	m.StepsLeft = a
	return 0
e:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a - 1
	f = Fn14143(m, l0, l2+1024)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if f != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	d = h
	goto b
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l1, l2)
	goto d
}
func Fn14143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, e, c, i, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	e = h - d + l1
	m.StepsLeft = a - 1
	c = Fn2375(m, d, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		f = 2
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = f
		m.StepsLeft = a
		return f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c + e
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = c + (g - d)
	m.StepsLeft = a
	return 0
}
func Fn14157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, e, n, g, h, f, i, j, q, r, k, l, s, t, u int32
	var c, o, v, w int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	n = base.I32_extend8_s(e)
	if 0 <= n {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn14149(m, d+12, l3)
	b = m.M
	a = m.StepsLeft
	c = t
a:
	m.G0 = d + 16
	if c != 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if w != 37 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 15
	m.StepsLeft = a
	return l2 + 1
b:
	c = 0
	goto a
g:
	m.StepsLeft = a - 1
	u = Fn14163(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	c = u
	goto a
d:
	if e != 45 {
		goto h
	}
	g = l2 + 1
	if uint32(l3) <= uint32(g) {
		goto b
	}
	h = 0
	f = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	i = base.I32_extend8_s(f)
	if i < h {
		k = f
		l = h
		goto c
	}
	if i == 45 {
		goto i
	}
	j = 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[126]))))
	if q == j {
		c = j
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn14163(m, g, l3)
	b = m.M
	a = m.StepsLeft
	if r|base.B2i32(i == 0) != 0 {
		c = j
		goto a
	}
	k = f
	l = h
c:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[126]))))
	c = l | base.B2i32(s == 1)
	goto a
h:
	if e == 92 {
		goto g
	}
	k = e
	l = base.B2i32(n == 0)
	goto c
i:
	c = 1
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 11
	m.StepsLeft = a - 1
	o = Fn14150(m, l0, l1+32, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+32)) = l2
		*(*int32)(unsafe.Add(b, uint32(l1)+36)) = o - l2
		m.StepsLeft = a
		return o
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return l2
}
func Fn14167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = l2 + 4
	if uint32(l3) < uint32(b) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if d != 33 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if e != 45 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if f == 45 {
		*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 16
		return b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 60
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	return l2 + c
}
func Fn14270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, i, c, j, e, k, g, l, h, n, o int32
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
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	c = i
a:
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	g = k + 1
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = g
b:
	m.StepsLeft = a - 1
	Fn14720(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Fn5510(m, c, h+16, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn13622(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn14279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, i, c, j, e, h, f, k int32
	d = 0
	if l0 == d {
		c = d
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)))
		if g == 0 {
			c = d
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(g)))
			c = i
		}
	}
	if c == 0 {
		m.StepsLeft = a - 1
		Fn13622(m, 11, 1)
		b = m.M
		a = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return -1
	}
	e = 0
	h = c + 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = *(*int32)(unsafe.Add(b, uint32(h)))
		if f != 0 {
			k = *(*int32)(unsafe.Add(b, uint32(f)+4))
			e = e + base.B2i32(k == 1)
			h = f + 24
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return 0
}
func Fn14331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, r, c, s, t, u, i, v, w, d, f, x, j, k, l int32
	var n, g, y, o, p, q int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	c = r
a:
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t == 18 {
		goto d
	}
	g = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)+4))
	switch y - 9 {
	case 0, 4:
		p = 1
		goto f
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if o != 0 {
		g = o
		goto e
	}
	p = 0
f:
	if p != 0 {
		goto g
	}
	q = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
i:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn13622(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a
	return 0
d:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u == 18 {
		goto j
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = w
b:
	if d != 0 {
		goto k
	}
	n = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = n
	goto i
j:
	i = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if i != 0 {
		m.StepsLeft = a - 1
		v = Fn14653(m, i)
		b = m.M
		a = m.StepsLeft
		d = v
		goto b
	}
	d = 0
	goto b
k:
	f = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)+4))
	switch x - 9 {
	case 0, 4:
		k = 1
		goto n
	default:
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if j != 0 {
		f = j
		goto m
	}
	k = 0
n:
	if k != 0 {
		goto o
	}
	l = 2
p:
	n = l
	goto l
o:
	l = 3
	goto p
g:
	q = 3
	goto h
}
func Fn14332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, c, h, i, f, j int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	c = g
a:
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch i - 9 {
	case 0, 4:
		goto d
	default:
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if f != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn14660(m, f, l1, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	goto b
c:
	m.StepsLeft = a - 1
	Fn13622(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto b
}
func Fn14436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, c, i, j, f, k, g, l, n, o, p int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	c = h
a:
	if c == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto e
	}
	f = l1
f:
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if g != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	o = Fn5076(m, k+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = o
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn13622(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
e:
	f = 57621664
	goto f
g:
	l = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn14462(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, e, i, j, k, l, n int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(d-16)))
	if e == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn14705(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	Fn4523(m, 0, 8840991, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14479(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, g, n, h, i, d, o, j, c, p, k, e, q int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f != 0 {
		goto d
	}
e:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(n)
	m.StepsLeft = a
	return
f:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+24)))
	i = 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(base.B2i32(h == i))
	if h != i {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn4557(m, l0, d, d, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if j == 0 {
		goto c
	}
	c = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p == 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if k != 0 {
		c = k
		goto g
	}
c:
	e = 0
i:
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13607(m, l0, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(f)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if g != 0 {
		goto f
	}
	goto e
b:
	m.StepsLeft = a
	return
h:
	e = c
	goto i
}
func Fn14576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n int32
	if l1&8192 == 0 {
		goto a
	}
	d = l0 + 12
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e == 1 {
		goto f
	}
g:
	d = c + 24
	goto e
a:
	m.StepsLeft = a
	return
h:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if h == 0 {
		goto i
	}
j:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if j == 0 {
		goto k
	}
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14582(m, l0, 8619968)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	goto a
b:
	goto h
f:
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	g = Fn24546(m, f, 8619968)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto b
	}
	goto g
i:
	m.StepsLeft = a - 1
	Fn14582(m, c, 8796310)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto j
	}
d:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn14582(m, c, 8407072)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn14601(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, o, p, i, q, j, e, k, f, g, l, r, n, d int32
	h = l0 + 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[127]))
	i = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if i == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn13600(m, i, p)
	b = m.M
	a = m.StepsLeft
	j = q
f:
	if j == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = 8705944
	if e == k {
		goto g
	}
	if e == 0 {
		goto h
	}
	f = e
	g = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if l != r {
		goto j
	}
	n = 1
	if l != 0 {
		f = f + n
		g = g + n
		goto i
	}
	d = 1
a:
	if d != 0 {
		goto b
	}
c:
	h = c + 24
	goto d
k:
	m.StepsLeft = a
	return c
b:
	goto k
e:
	j = 0
	goto f
g:
	d = 1
	goto a
h:
	d = 0
	goto a
j:
	d = 0
	goto a
}
func Fn14675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, i, j, f, k, l, g, n, o, d int32
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if i == 10 {
		goto c
	}
	f = l1
d:
	m.StepsLeft = a - 1
	k = Fn14695(m, f, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g < 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn13674(m, l0-16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(g < n)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = j + 8
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn14686(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, l, E, h, F, n, o, p, q, G, r, H, I int32
	var s, i, J, d, e, t, K, j, u, v, L, w, N, x, y, f int32
	var g, z, k, A int32
	var O, P int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5032(m, (B-int32(uint32(C^-1)>>30)&1)<<4+88)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	base.MemoryFill(m, c, l, int32(40))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 57640712
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	h = c + 40
	m.StepsLeft = b - 1
	Fn4409(m, h, l0)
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
	p = c + 72
	q = o << 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if G&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+r)))
	s = I
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 1 {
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
	d = i
	e = p
g:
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
		goto h
	}
i:
	w = 12
	N = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = N
	x = 16
	y = d + x
	if y != i+q {
		d = y
		e = e + x
		goto g
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	goto i
}
func Fn14727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, t, u, v, f, j, w, k, c, l, d, n, o, g, p int32
	var q, x, r, y, z, A, h, s, B int32
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if i == e {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if t != 13 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a - 1
	v = Fn13601(m, l0, u)
	b = m.M
	a = m.StepsLeft
	f = v
b:
	if f != 0 {
		goto g
	}
	c = l1
h:
	l = l0 + 44
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+8))
	o = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if o == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if g == 0 {
		goto d
	}
	p = 0
	m.StepsLeft = a - 1
	q = Fn24553(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn24555(m, c, g, q)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		h = p
		goto a
	}
	r = c + q
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if y != 58 {
		h = p
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn5079(m, r+1, n)
	b = m.M
	a = m.StepsLeft
	s = base.B2i32(z != 0)
j:
	if s != 0 {
		goto c
	}
	l = d + 24
	goto i
g:
	m.StepsLeft = a - 1
	j = Fn4782(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if j != 0 {
		goto k
	}
	k = l1
l:
	c = k
	goto h
e:
	m.StepsLeft = a
	return 0
k:
	k = j
	goto l
m:
	if l1 != c {
		goto n
	}
f:
	m.StepsLeft = a
	return d
c:
	goto m
a:
	s = h
	goto j
d:
	m.StepsLeft = a - 1
	A = Fn5079(m, n, c)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(A != 0)
	goto a
n:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn14732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, d, f, i, g, h, e int32
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	c = l0
	d = l1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto b
	}
	g = 1
c:
	m.StepsLeft = b
	return g
d:
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = h + e
	*(*int32)(unsafe.Add(a, uint32(l2+h<<2))) = f
	c = c + e
	d = d - e
	goto a
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))))
	if i == 1 {
		goto d
	}
	g = 0
	goto c
}
func Fn14747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f + l2
	if 4194303 < uint32(c) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn5049(m, g, 1, c<<4, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = d
		*(*int32)(unsafe.Add(b, uint32(l1))) = c
		m.StepsLeft = a
		return d
	}
a:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4984(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 0
		*(*int32)(unsafe.Add(b, uint32(l1))) = e
		*(*int32)(unsafe.Add(b, uint32(l0))) = e
		m.StepsLeft = a
		return e
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn14748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var c, f, d, g, b int32
	c = 0
	if uint32(l2-l1) < uint32(l3) {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	if f&4096 != 0 {
		b = c
		goto a
	}
	if l3 != 0 {
		goto b
	}
c:
	if uint32(l3) <= 8 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn4519(m, 1, 8538368, 0)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return b
b:
	base.MemoryCopy(m, l0+8, l1, l3)
	goto c
d:
	d = 1
	if d<<(uint(l3)%32)&276 != 0 {
		b = d
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn14752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, c, f, d, l, g, n, o, p, h, q, i, r int32
	m.StepsLeft = a - 1
	j = Fn24553(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4779(m, l0, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = l1 - 4
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	d = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if d == f {
		i = f
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn24553(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4779(m, d, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn24561(m, e, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4984(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = c + 8
	if o == 0 {
		c = h
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	i = q
c:
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn14773(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = 128
	d = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	Fn24509(m, d, 9033939, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14817(m, d, l1, 128)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn24510(m, 10, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn24510(m, 10, d)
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
func Fn14788(m *base.Module, l0 int64) int64 {
	var a, b, c, d, e, f, g int64
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	return l0<<(uint(a)%64) | l0&b<<(uint(c)%64) | (l0&d<<(uint(e)%64) | l0&f<<(uint(g)%64)) | (int64(uint64(l0)>>(uint(g)%64))&f | int64(uint64(l0)>>(uint(e)%64))&d | (int64(uint64(l0)>>(uint(c)%64))&b | int64(uint64(l0)>>(uint(a)%64))))
}
func Fn14800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i int32
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn14792(m, l0, c, 8787751, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a - 1
	Fn14791(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = -1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = i & -2
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = 0
	goto d
}
func Fn14808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, a, d, e, f, g, l, h, i, n, o int32
	var p, j int64
	k = m.G0
	a = k - 16
	m.G0 = a
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = p
	j = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	d = base.I32_wrap_i64(j)
	e = 16711935
	*(*int32)(unsafe.Add(b, uint32(a))) = base.I32_rotr(d, int32(24))&e | base.I32_rotr(d&e, int32(8))
	f = int32(*(*uint16)(unsafe.Add(b, uint32(a)+4)))
	g = 8
	l = (f<<(uint(g)%32) | int32(uint32(f)>>(uint(g)%32))) & 65535
	*(*uint16)(unsafe.Add(b, uint32(a)+4)) = uint16(l)
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a)+6)))
	i = 8
	n = (h<<(uint(i)%32) | int32(uint32(h)>>(uint(i)%32))) & 65535
	*(*uint16)(unsafe.Add(b, uint32(a)+6)) = uint16(n)
	m.StepsLeft = c - 1
	Fn14807(m, l0, l1, a)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = a + 16
	m.StepsLeft = c
	return
}
func Fn14818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, d, h, i, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(c, uint32(l1)+28))
	d = g & 3968
	if base.I32_popcnt(d) == 1 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	Fn14792(m, l0, 0, 8991626, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	e = -1
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return e
a:
	h = *(*int32)(unsafe.Add(c, uint32(base.I32_ctz(d)<<2)+uint32(_consts[130])))
	e = h
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn14822(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 37 {
	case 0:
		goto c
	case 1:
		a = 0
		goto a
	case 2, 3, 4, 7, 9:
		goto b
	case 5:
		goto d
	case 6:
		goto e
	case 8:
		goto f
	case 10:
		goto g
	default:
	}
	if l0 != 94 {
		goto h
	}
	return 2
a:
	return a
b:
	a = -1
	goto a
c:
	return 7
g:
	return 6
d:
	return 5
f:
	return 4
e:
	return 3
h:
	if l0 != 124 {
		goto b
	}
	return 1
}
func Fn14870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, q, h, i, r, s, x, t, j, u, k, y, d, l, n int32
	var e, o, v, w, z, A, B, C, D, p, c, E, F, G int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = 0
	q = f + 16
	h = *(*int32)(unsafe.Add(b, uint32(f)+12))
	i = q + h
	if h != 0 {
		goto e
	}
	j = i
f:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if u == 46 {
		c = g
		goto a
	}
	k = l1 & 1048576
	if k != 0 {
		goto g
	}
h:
	d = f + 17
	l = 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = d - 1
	e = base.B2i32(uint32(j) <= uint32(n))
	if uint32(j) <= uint32(n) {
		c = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if o == 46 {
		goto j
	}
	if 63 < uint32(l&255) {
		c = e
		goto a
	}
	if k == 0 {
		goto c
	}
	if o == 45 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	D = Fn24429(m, o)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		c = e
		goto a
	}
c:
	p = l + 1
d:
	d = d + 1
	l = p
	goto i
b:
	m.StepsLeft = a
	return 0
m:
	if c != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, _consts[45]))
	if E != 0 {
		goto b
	}
	if l1&268435456 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn4700(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto o
	}
	if l1&134217728 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	goto b
a:
	goto m
e:
	r = i - 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	x = base.B2i32(s == 46)
	if 253 < uint32(h-x) {
		c = g
		goto a
	}
	if s == 46 {
		goto q
	}
	t = i
r:
	j = t
	goto f
q:
	t = r
	goto r
g:
	m.StepsLeft = a - 1
	y = Fn24429(m, u)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		c = g
		goto a
	}
	goto h
j:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v == 46 {
		c = e
		goto a
	}
	w = 1
	if k == 0 {
		p = w
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d-2))))
	m.StepsLeft = a - 1
	A = Fn24429(m, z)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn24429(m, v)
	b = m.M
	a = m.StepsLeft
	if B != 0 {
		p = w
		goto d
	}
	c = e
	goto a
k:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if C != 0 {
		goto c
	}
	goto l
n:
	m.StepsLeft = a - 1
	Fn4700(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
		m.StepsLeft = a
		return -1
	}
o:
	m.StepsLeft = a
	return 0
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	m.StepsLeft = a
	return 0
}
func Fn14934(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, j, f, k, l, g, n, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e != 0 {
		goto b
	}
	h = c
	i = d
c:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i & -2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l1
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+100))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, f, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		n = *(*int32)(unsafe.Add(a, uint32(g)+4))
		h = g
		i = n
		goto c
	}
	m.StepsLeft = b
	return
}
func Fn14958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, f, d, g, e, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b < c {
		f = c
	} else {
		f = b
	}
	if b < 0 {
		d = f
	} else {
		d = c - b
	}
	g = base.I32_div_s(d*12, int32(10))
	if l1 != 0 {
		e = l1
	} else {
		e = g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	h = base.I32_div_s(e-d, int32(2))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = base.I32_div_s(j, int32(-2))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + k
	return
}
func Fn14960(m *base.Module, l0 int32, l1 int32) int32 {
	var b, h, c, d int32
	var e, a, f, g, i int64
	b = 0
	e = base.I64_extend_i32_s(l1)
	h = base.B2i32(l1 < b)
	if l1 < b {
		a = 0 - e
	} else {
		a = e
	}
	if a == 0 {
		c = 2147483647
	} else {
		f = base.I64_extend_i32_s(l0)
		if l0 < 0 {
			g = 0 - f
		} else {
			g = f
		}
		i = base.I64_div_u_s(g<<16+int64(uint64(a)>>1), a)
		c = base.I32_wrap_i64(i)
	}
	if base.B2i32(l0 < 0)^h != 0 {
		d = b - c
	} else {
		d = c
	}
	return d
}
func Fn14962(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, N, t, O, P, Q, u, R, S, T, b, U, n, d, v, w int32
	var V, e, W, X, x, y, g, Y, z, A, o, p, B, q, h, C int32
	var Z, f int32
	var i, D, E, F, aa, G, H, ab, r, ac, I, j, k, l, ad, J int64
	var ae, K, af, L int64
	_ = Y
	s = 35
	if l0 == 0 {
		f = s
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if N&2 == 0 {
		f = s
		goto a
	}
	t = 6
	if l1 < 0 {
		f = t
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O <= l1 {
		f = t
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	u = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if u != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = U + l1<<4
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	v = 32
	w = 6
	V = int32(uint32(d+v) >> (uint(w) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(V)
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	W = int32(uint32(e+v) >> (uint(w) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if X&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
	Z = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z << 6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
d:
	f = 0
a:
	m.StepsLeft = c
	return f
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	S = m.T0[u].(func(*base.Module, int32, int32) int32)(m, R, l1)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		m.StepsLeft = c
		return S
	}
	m.StepsLeft = c
	return 0
c:
	i = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	if i == 0 {
		goto e
	}
	g = 0
	D = int64(uint64(i) >> 1)
	E = base.I64_extend_i32_s(d)
	Y = base.B2i32(d < g)
	if d < g {
		goto f
	}
	F = E
g:
	aa = base.I64_div_u_s(D|F<<16, i)
	z = base.I32_wrap_i64(aa)
	if d < g {
		goto h
	}
	A = z
i:
	G = base.I64_extend_i32_s(e)
	if e < 0 {
		goto j
	}
	H = G
k:
	ab = base.I64_div_u_s(D|H<<16, i)
	o = A
	p = base.I32_wrap_i64(ab)
	B = int32(uint32(e) >> 31)
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if B != 0 {
		goto m
	}
	q = p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = base.I64_extend_i32_s(q)
	ac = int64(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	I = r * ac
	j = 63
	k = 32768
	l = 16
	h = -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(I+I>>(uint(j)%64)+k)>>(uint(l)%64))) & h
	ad = int64(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	J = ad * r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(J+J>>(uint(j)%64)+k)>>(uint(l)%64))) + 63) & h
	ae = int64(*(*int16)(unsafe.Add(a, uint32(l0)+74)))
	K = ae * r
	C = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(K+K>>(uint(j)%64)+k)>>(uint(l)%64))) + C) & h
	af = int64(*(*int16)(unsafe.Add(a, uint32(l0)+76)))
	L = af * base.I64_extend_i32_s(o)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(L+L>>(uint(j)%64)+k)>>(uint(l)%64))) + C) & h
	goto d
e:
	x = 2147483647
	if d < 0 {
		goto o
	}
	y = x
p:
	o = y
	p = x
	B = int32(uint32(e) >> 31)
	goto l
o:
	y = -2147483647
	goto p
f:
	F = 0 - E
	goto g
h:
	A = g - z
	goto i
j:
	H = 0 - G
	goto k
m:
	q = 0 - p
	goto n
}
func Fn14972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, n, o, f, v, p, q, g, r, s, h, i, j, d, t, k int32
	var l, u, w, e int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		e = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if n == 0 {
		e = c
		goto a
	}
	o = l0 + 20
	f = o
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	p = *(*int32)(unsafe.Add(b, uint32(v)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+8))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(g == 0)|base.B2i32(g != r) != 0 {
		k = g
		l = r
		goto b
	}
	s = 1
	h = q + s
	i = l1 + s
d:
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
	t = 1
	if d == j {
		h = h + t
		i = i + t
		goto d
	}
	k = d
	l = j
b:
	if k-l != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(p)+20))
	e = w
a:
	m.StepsLeft = a
	return e
e:
	u = f + 4
	if uint32(u) < uint32(o+n<<2) {
		f = u
		goto c
	}
	e = c
	goto a
}
func Fn14984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, f, g, i, j, k, c int32
	d = 85
	if l1 < 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = h + l1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(k) < uint32(e) {
		c = d
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	c = 0
a:
	m.StepsLeft = a
	return c
b:
	g = 0
	m.StepsLeft = a - 1
	i = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, g, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if i == 0 {
		goto c
	}
	c = d
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn15011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, j, f, k, g, h, c, d, i int32
	b = 0
	if b < l2 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
	h = 0
c:
	c = b
	d = h
d:
	i = 0
	if base.B2i32(l2 == b)|base.B2i32(l1 == b)|(d|base.B2i32(l2 == i)) == i {
		goto e
	}
f:
	*(*int32)(unsafe.Add(e, uint32(l3))) = d
	m.StepsLeft = a
	return c
a:
	j = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	m.StepsLeft = a - 1
	f = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	e = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	if f != 0 {
		goto h
	}
	g = 64
i:
	c = f
	d = g
	goto d
g:
	m.StepsLeft = a
	return 0
h:
	g = 0
	goto i
b:
	h = 6
	goto c
e:
	base.MemoryCopy(m, c, l1, l2)
	goto f
}
func Fn15074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, k, s, t, l, h, d, g, n, o, i, p, u, v, w int32
	var q, e, x, r, y, z, A, c int32
	if 0|base.B2i32(l1 == 0) != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[131]))
	if j == 0 {
		goto c
	}
	f = 22170548
	k = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn24546(m, k, l1)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if l != 0 {
		f = f + 8
		k = l
		goto d
	}
c:
	h = 0
f:
	if h != 0 {
		c = h
		goto a
	}
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		c = d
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
	u = *(*int32)(unsafe.Add(b, uint32(p)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+8))
	m.StepsLeft = a - 1
	w = Fn24546(m, v, 8439788)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto j
	}
	q = i + 4
	if uint32(q) < uint32(o+n<<2) {
		i = q
		goto i
	}
	e = 0
b:
	if e == 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	r = *(*int32)(unsafe.Add(b, uint32(x)+20))
	if r == 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	c = z
a:
	m.StepsLeft = a
	return c
e:
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	h = t
	goto f
g:
	e = 0
	goto b
h:
	e = 0
	goto b
j:
	e = p
	goto b
k:
	m.StepsLeft = a
	return 0
}
func Fn15100(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, K, b, L, n, e, s, t, N, f, O, P, u, v, g, Q int32
	var w, x, o, p, y, q, h, z, R, S, T, U, A, V int32
	var i, B, C, D, W, E, F, X, r, Y, G, j, k, l, Z, H int64
	var aa, I, ab, J int64
	_, _ = Q, S
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K&1 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(c)+88))
		L = *(*int32)(unsafe.Add(a, uint32(c)+32))
		n = L + l1<<4
		e = *(*int32)(unsafe.Add(a, uint32(n)+8))
		s = 32
		t = 6
		N = int32(uint32(e+s) >> (uint(t) % 32))
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(N)
		f = *(*int32)(unsafe.Add(a, uint32(n)+12))
		O = int32(uint32(f+s) >> (uint(t) % 32))
		*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(O)
		P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		if P&1 != 0 {
			i = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
			if i == 0 {
				u = 2147483647
				if e < 0 {
					v = -2147483647
				} else {
					v = u
				}
				o = v
				p = u
				y = int32(uint32(f) >> 31)
			} else {
				g = 0
				B = int64(uint64(i) >> 1)
				C = base.I64_extend_i32_s(e)
				Q = base.B2i32(e < g)
				if e < g {
					D = 0 - C
				} else {
					D = C
				}
				W = base.I64_div_u_s(B|D<<16, i)
				w = base.I32_wrap_i64(W)
				if e < g {
					x = g - w
				} else {
					x = w
				}
				E = base.I64_extend_i32_s(f)
				if f < 0 {
					F = 0 - E
				} else {
					F = E
				}
				X = base.I64_div_u_s(B|F<<16, i)
				o = x
				p = base.I32_wrap_i64(X)
				y = int32(uint32(f) >> 31)
			}
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
			if y != 0 {
				q = 0 - p
			} else {
				q = p
			}
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
			r = base.I64_extend_i32_s(q)
			Y = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
			G = r * Y
			j = 63
			k = 32768
			l = 16
			h = -64
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(G+G>>(uint(j)%64)+k)>>(uint(l)%64))) & h
			Z = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
			H = Z * r
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(H+H>>(uint(j)%64)+k)>>(uint(l)%64))) + 63) & h
			aa = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
			I = aa * r
			z = 32
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(I+I>>(uint(j)%64)+k)>>(uint(l)%64))) + z) & h
			ab = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
			J = ab * base.I64_extend_i32_s(o)
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = (base.I32_wrap_i64(int64(uint64(J+J>>(uint(j)%64)+k)>>(uint(l)%64))) + z) & h
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = 281474976776192
			R = int32(*(*int16)(unsafe.Add(a, uint32(n))))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = R << 6
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
		}
		m.StepsLeft = d - 1
		S = Fn15099(m, l0)
		a = m.M
		d = m.StepsLeft
		m.StepsLeft = d
		return 0
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+580))
	U = *(*int32)(unsafe.Add(a, uint32(T)+116))
	m.StepsLeft = d - 1
	A = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l0+12)
	a = m.M
	d = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		m.StepsLeft = d
		return 0
	}
	if A == 0 {
		m.StepsLeft = d
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = -1
	m.StepsLeft = d
	return A
}
func Fn15149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, e, f, g, c, l, h, i, p, q, r, j, n, o int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	k = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if base.B2i32(d == 0)|base.B2i32(d != k) != 0 {
		h = d
		i = k
		goto a
	}
	e = l1 + 1
	f = 8593590
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if c == 0 {
		h = c
		i = g
		goto a
	}
	l = 1
	if c == g {
		e = e + l
		f = f + l
		goto c
	}
	h = c
	i = g
a:
	if h-i != 0 {
		goto d
	}
	if l3 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = r
f:
	switch j - 35 {
	case 0:
		n = j
		goto b
	default:
		o = 7
	case 3, 5:
		goto g
	}
h:
	m.StepsLeft = a
	return o
d:
	m.StepsLeft = a
	return 12
e:
	m.StepsLeft = a - 1
	p = Fn24537(m, l2, 0, 10)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		j = p
		goto f
	}
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = n
	o = 0
	goto h
g:
	n = 40
	goto b
}
func Fn15177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, f, h, i, j, d, k, l, n, o int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = c + 8
	m.StepsLeft = a - 1
	f = Fn15178(m, l0, l1, e, c+7)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(i)+128))
	d = *(*int32)(unsafe.Add(b, uint32(j)+52))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, k, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn15224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, b, g, d, e, h, j, i int32
	f = 255
	b = *(*int32)(unsafe.Add(c, uint32(l1)))
	if uint32(b) <= uint32(f) {
		goto a
	}
	g = b
b:
	d = b
	e = b<<1 + 2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == g {
		goto d
	}
	h = d + 1
	j = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = int32(*(*uint16)(unsafe.Add(c, uint32(j+e))))
	if i == 0 {
		d = h
		e = e + 2
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = h
	m.StepsLeft = a
	return i
a:
	g = f
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn15232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, i, f, j, k, l, c int32
	d = 0
	if l1 == 65535 {
		c = d
		goto a
	}
	if 391 <= uint32(l1) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+3080))
	if f == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	c = k
a:
	m.StepsLeft = a
	return c
b:
	e = l1 - 391
	g = *(*int32)(unsafe.Add(b, uint32(l0)+1356))
	if uint32(g) <= uint32(e) {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+1360))
	i = *(*int32)(unsafe.Add(b, uint32(h+e<<2)))
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a
	return 0
}
func Fn15281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if b == 0 {
		goto a
	}
	d = 6
	e = *(*int32)(unsafe.Add(a, uint32(b)+1500))
	if e == 65535 {
		c = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(f) <= uint32(l1) {
		c = d
		goto b
	}
	if l2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1188))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g+l1<<1))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
a:
	c = 0
b:
	return c
}
func Fn15295(m *base.Module, l0 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var U, s, t, b, i, V, u, W, X, Y, v, Z, w, p, l, x int32
	var y, z, A, B, aa, ab, c, d, j, ac, C, ad, ae, af, D, ag int32
	var E, q, n, F, G, H, I, J, ah, ai, e, f, k, aj, K, ak int32
	var al, am, L, an, N, r, o, O, P, Q, R, S, ao, ap, g, T int32
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(s+12) <= uint32(U) {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		b = *(*int32)(unsafe.Add(a, uint32(s)))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		if i != 255 {
			if i != 30 {
				p = b + 1
				l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				switch i - 28 {
				case 0:
					if base.B2i32(uint32(l) < uint32(p))|base.B2i32(uint32(b+3) <= uint32(l)) == 0 {
						c = 0
					} else {
						x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
						y = 8
						c = base.I32_extend16_s(x<<(uint(y)%32) | int32(uint32(x)>>(uint(y)%32)))
					}
				case 1:
					if base.B2i32(uint32(l) < uint32(p))|base.B2i32(uint32(b+5) <= uint32(l)) == 0 {
						c = 0
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(b)+1))
						A = 16711935
						c = base.I32_rotr(z&A, int32(8)) | base.I32_rotr(z, int32(24))&A
					}
				default:
					if uint32(i) <= 246 {
						c = i - 139
					} else {
						B = base.B2i32(uint32(l) < uint32(p)) | base.B2i32(uint32(b+2) <= uint32(l))
						if uint32(i) <= 250 {
							if B == 0 {
								c = 0
							} else {
								aa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
								c = aa | i<<8 - 63124
							}
						} else {
							if B == 0 {
								c = 0
							} else {
								ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
								c = 64148 - (ab | i<<8)
							}
						}
					}
				}
			} else {
				V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				u = 0
				m.StepsLeft = h - 1
				W = Fn15290(m, b, V, u, u)
				a = m.M
				h = m.StepsLeft
				c = W >> 16
			}
		} else {
			X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
			v = 8
			Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
			w = 16
			c = ((X|(Y<<(uint(v)%32)|Z<<(uint(w)%32)))<<(uint(v)%32) + 32768) >> (uint(w) % 32)
		}
		*(*int32)(unsafe.Add(a, uint32(t)+128)) = c
		d = *(*int32)(unsafe.Add(a, uint32(s+4)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if j != 255 {
			if j != 30 {
				q = d + 1
				n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				switch j - 28 {
				case 0:
					if base.B2i32(uint32(n) < uint32(q))|base.B2i32(uint32(d+3) <= uint32(n)) == 0 {
						e = 0
					} else {
						F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
						G = 8
						e = base.I32_extend16_s(F<<(uint(G)%32) | int32(uint32(F)>>(uint(G)%32)))
					}
				case 1:
					if base.B2i32(uint32(n) < uint32(q))|base.B2i32(uint32(d+5) <= uint32(n)) == 0 {
						e = 0
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(d)+1))
						I = 16711935
						e = base.I32_rotr(H&I, int32(8)) | base.I32_rotr(H, int32(24))&I
					}
				default:
					if uint32(j) <= 246 {
						e = j - 139
					} else {
						J = base.B2i32(uint32(n) < uint32(q)) | base.B2i32(uint32(d+2) <= uint32(n))
						if uint32(j) <= 250 {
							if J == 0 {
								e = 0
							} else {
								ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
								e = ah | j<<8 - 63124
							}
						} else {
							if J == 0 {
								e = 0
							} else {
								ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
								e = 64148 - (ai | j<<8)
							}
						}
					}
				}
			} else {
				ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				C = 0
				m.StepsLeft = h - 1
				ad = Fn15290(m, d, ac, C, C)
				a = m.M
				h = m.StepsLeft
				e = ad >> 16
			}
		} else {
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
			D = 8
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
			E = 16
			e = ((ae|(af<<(uint(D)%32)|ag<<(uint(E)%32)))<<(uint(D)%32) + 32768) >> (uint(E) % 32)
		}
		*(*int32)(unsafe.Add(a, uint32(t)+132)) = e
		f = *(*int32)(unsafe.Add(a, uint32(s+8)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		if k != 255 {
			if k != 30 {
				r = f + 1
				o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				switch k - 28 {
				case 0:
					if base.B2i32(uint32(o) < uint32(r))|base.B2i32(uint32(f+3) <= uint32(o)) == 0 {
						g = 0
					} else {
						O = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
						P = 8
						g = base.I32_extend16_s(O<<(uint(P)%32) | int32(uint32(O)>>(uint(P)%32)))
					}
				case 1:
					if base.B2i32(uint32(o) < uint32(r))|base.B2i32(uint32(f+5) <= uint32(o)) == 0 {
						g = 0
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(f)+1))
						R = 16711935
						g = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
					}
				default:
					if uint32(k) <= 246 {
						g = k - 139
					} else {
						S = base.B2i32(uint32(o) < uint32(r)) | base.B2i32(uint32(f+2) <= uint32(o))
						if uint32(k) <= 250 {
							if S == 0 {
								g = 0
							} else {
								ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
								g = ao | k<<8 - 63124
							}
						} else {
							if S == 0 {
								g = 0
							} else {
								ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
								g = 64148 - (ap | k<<8)
							}
						}
					}
				}
			} else {
				aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				K = 0
				m.StepsLeft = h - 1
				ak = Fn15290(m, f, aj, K, K)
				a = m.M
				h = m.StepsLeft
				g = ak >> 16
			}
		} else {
			al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
			am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
			L = 8
			an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
			N = 16
			g = ((al|(am<<(uint(L)%32)|an<<(uint(N)%32)))<<(uint(L)%32) + 32768) >> (uint(N) % 32)
		}
		*(*int32)(unsafe.Add(a, uint32(t)+136)) = g
		T = 0
	} else {
		T = 161
	}
	m.StepsLeft = h
	return T
}
func Fn15323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, g, c, h, i, d, l, j, n, k, e int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+408))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	h = *(*int32)(unsafe.Add(a, uint32(g)+416))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	if uint32(c) < 2 {
		e = f
		goto a
	}
	i = c - 1
	d = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	j = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(l) < uint32(n) {
		goto c
	}
	e = 8
a:
	m.StepsLeft = b
	return e
c:
	k = i - 1
	if k != 0 {
		i = k
		d = j
		goto b
	}
	e = f
	goto a
}
func Fn15352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, e, h, i, g, j, k, c, l int32
	var n, o, p int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if e == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(e)+96))
			if h == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+88)) = d
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+504))
	m.StepsLeft = b - 1
	g = Fn14963(m, i, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	if g == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(f)+504))
		c = *(*int32)(unsafe.Add(a, uint32(k)+88))
		l = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
		n = *(*int64)(unsafe.Add(a, uint32(c)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = n
		o = *(*int64)(unsafe.Add(a, uint32(c)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = o
		p = *(*int64)(unsafe.Add(a, uint32(c)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = p
	} else {
	}
	m.StepsLeft = b
	return g
}
func Fn15353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, e, h, i, g, j, k, c, l int32
	var n, o, p int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if e == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(e)+96))
			if h == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+88)) = d
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+504))
	m.StepsLeft = b - 1
	g = Fn14962(m, i, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	if g == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(f)+504))
		c = *(*int32)(unsafe.Add(a, uint32(k)+88))
		l = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
		n = *(*int64)(unsafe.Add(a, uint32(c)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = n
		o = *(*int64)(unsafe.Add(a, uint32(c)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = o
		p = *(*int64)(unsafe.Add(a, uint32(c)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = p
	} else {
	}
	m.StepsLeft = b
	return g
}
func Fn15391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, u, d, n, e, o, f, p, q, g, h, i, c, r, j, k int32
	var s, t int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+280))
	if 0 < l {
		goto c
	}
a:
	t = 0
d:
	m.StepsLeft = a
	return t
c:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	d = 1
	n = u - 12
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = n + 12
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(f == 0)|base.B2i32(f != p) != 0 {
		j = f
		k = p
		goto b
	}
	q = 1
	g = o + q
	h = l1 + q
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
	s = j - k
	if l <= d {
		goto g
	}
	if s != 0 {
		d = d + 1
		n = e
		goto e
	}
g:
	if s == 0 {
		t = e
		goto d
	}
	goto a
	goto a
}
func Fn15424(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == -559038737 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn14910(m, c, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn14910(m, c, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn14910(m, c, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn15470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, g, h, c, d, e, i, f, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if g != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
		d = h + c<<3
		e = 10
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2 >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = l1 >> (uint(e) % 32)
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if l3 != 0 {
			f = 1
		} else {
			f = 2
		}
		*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(f)
	} else {
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	k = j + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	return
}
func Fn15517(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var a, e, b, c, d, f, g int32
	a = *(*int32)(unsafe.Add(h, uint32(l0)))
	e = 2147483647
	b = a & e
	c = *(*int32)(unsafe.Add(h, uint32(l1)))
	d = c & e
	if b == d {
		if uint32(c) < uint32(a) {
			return 1
		}
		if uint32(a) < uint32(c) {
			f = -1
		} else {
			f = 0
		}
		return f
	}
	if uint32(d) < uint32(b) {
		return 1
	}
	if uint32(b) < uint32(d) {
		g = -1
	} else {
		g = 0
	}
	return g
}
func Fn15531(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, f, c, i, g, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	e = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		goto a
	}
	f = 0
	c = 16
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn15547(m, l0+base.B2i32(l1 != f)*36+c, (d+d>>31+32768)&-65536>>(uint(c)%32), (e+e>>31+32768)&-65536>>(uint(c)%32), i, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn15563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, R, z, e, h, S, T, A, n, o, U, V, B, W, p int32
	var i, f, j, q, X, Y, Z, aa, g, C, D, E, F, G, k, c int32
	var H, r, ab, ac, s, I, t, l, u, J, ad, ae, K, L, af, N int32
	var v, O, P, w, x, ag, y int32
	Q = m.G0
	d = Q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	if 65535 < uint32(l1) {
		y = 0
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if R&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ag = Fn15565(m, l0, d+12, 0)
	a = m.M
	b = m.StepsLeft
	y = ag
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return y
g:
	z = d + 12
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	A = S<<8 | T
	n = int32(uint32(A) >> 1)
	if n == e {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+524))
	V = *(*int32)(unsafe.Add(a, uint32(o)+528))
	B = U + V
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	p = A & 65534
	i = W + e
	f = h + p + 16
	j = h + 14
	q = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	g = Z<<8 | aa
	if base.B2i32(uint32(g) <= uint32(i))|e == 0 {
		goto j
	}
	C = 2
	D = 65535
	E = X<<8 | Y
	if uint32(g) < uint32(i) {
		goto k
	}
	F = g
l:
	G = f + p
	k = G + p
	c = F
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(E) < uint32(c) {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	r = 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = ab | ac<<(uint(r)%32)
	I = base.B2i32(g == D) & base.B2i32(E == D) & base.B2i32(uint32(n-1) <= uint32(q)) & base.B2i32(s != 0) & base.B2i32(uint32(B) < uint32(s+k+2))
	if I != 0 {
		goto n
	}
	t = base.I32_extend16_s(H<<(uint(r)%32) | int32(uint32(H)>>(uint(r)%32)))
o:
	if I != 0 {
		goto p
	}
	l = s
q:
	if l != 0 {
		goto r
	}
	w = (c + t) & 65535
c:
	x = w
d:
	y = x
	goto b
h:
	x = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	w = 0
	goto c
e:
	w = P
	goto c
t:
	P = 0
	goto e
j:
	x = 0
	goto d
k:
	F = i
	goto l
a:
	O = q + 1
	if O != n {
		i = c
		f = f + C
		j = j + C
		q = O
		goto i
	}
	goto t
n:
	t = 1
	goto o
f:
	if 1|v != 0 {
		P = v
		goto e
	}
	if uint32(c) <= 65534 {
		c = c + 1
		goto m
	}
	goto s
p:
	l = 0
	goto q
r:
	if l == 65535 {
		goto a
	}
	u = l + k + (c-g)<<1
	if uint32(B) < uint32(u) {
		goto u
	}
	J = 0
v:
	if J != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = ad | ae<<8
	if K == 0 {
		goto w
	}
	L = (K + t) & 65535
	af = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(L) < uint32(af) {
		goto x
	}
	N = 0
y:
	v = N
	goto f
u:
	J = e
	goto v
w:
	v = 0
	goto f
x:
	N = L
	goto y
}
func Fn15585(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, av, aw, G, H, ax, ay, az, f, k, c, I, n, J, o int32
	var K, p, g, L, d, aA, aB, aC, N, O, P, q, Q, R, S, T int32
	var U, V, W, e, r, X, s, Y, aD, Z, aa, ab, ac, t, u, ad int32
	var aE, aF, aG, aH, ae, af, ag, ah, v, aI, h, w, x, i, y, ai int32
	var l, aj, ak, al, am, an, z, A, ao, ap, aq, ar, as, j, aJ, at int32
	var au, aK, aL, aM, aN, B, aO, C, D int32
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F == -1 {
		D = E
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aw != F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(H) <= uint32(G) {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ax + 1
	k = G
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = ay + k*12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	n = I << 16
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	o = J << 24
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	p = K << 8
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	L = n | o | p | g
	if uint32(L) < uint32(f) {
		goto j
	}
	d = L
k:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	N = aA<<16 | aB<<24 | aC<<8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	P = N | O
	if uint32(P) < uint32(d) {
		goto l
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	R = Q << 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	T = S << 16
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	V = U << 24
	W = d ^ -1
	e = 0
	r = W + (n + o + p + g)
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(q|(R|(T|V))) {
		goto d
	}
	X = e + (V + d + T + R + q - g - p - n - o)
	if X != 0 {
		goto n
	}
	if e == W {
		goto c
	}
	s = 1
	Y = e + s
	if uint32(d+Y-s) < uint32(P) {
		e = Y
		r = r - s
		goto m
	}
	u = N + O + 1
e:
	ad = k + 1
	if ad != H {
		f = u
		k = ad
		goto i
	}
c:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aE)
o:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aF == 0 {
		D = E
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	m.StepsLeft = b
	return aG
a:
	m.StepsLeft = b
	return D
b:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = 16711935
	v = base.I32_rotr(ag&ah, int32(8)) | base.I32_rotr(ag, int32(24))&ah
	if v == ae {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aI + 1
	w = v
	x = ae
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(w+x) >> 1)
	y = af + i*12
	ai = *(*int32)(unsafe.Add(a, uint32(y)+20))
	l = 16711935
	aj = 8
	ak = 24
	al = base.I32_rotr(ai&l, aj) | base.I32_rotr(ai, ak)&l
	am = *(*int32)(unsafe.Add(a, uint32(y)+16))
	an = base.I32_rotr(am&l, aj) | base.I32_rotr(am, ak)&l
	if uint32(an) <= uint32(h) {
		goto r
	}
	z = x
	A = i
s:
	if uint32(z) < uint32(A) {
		w = A
		x = z
		goto q
	}
	j = 0
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(h) <= uint32(al) {
		au = i
		goto f
	}
	at = i + 1
	if at != v {
		au = at
		goto f
	}
	C = 0
g:
	D = C
	goto a
j:
	d = f
	goto k
l:
	u = d
	goto e
d:
	u = e + d
	goto e
n:
	aD = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if uint32(aD) <= uint32(X) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	Z = K << 8
	aa = J << 24
	ab = I << 16
	ac = Z | (aa | ab) | g
	if uint32(ac) < uint32(f) {
		goto u
	}
	t = ac
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t + e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t + U<<24 + S<<16 + Q<<8 + q - g - Z - ab - aa + e
	goto o
u:
	t = f
	goto v
p:
	C = 0
	goto g
w:
	ao = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ap = 16711935
	aq = base.I32_rotr(ao&ap, int32(8)) | base.I32_rotr(ao, int32(24))&ap
	ar = h - an
	if uint32(aq) <= uint32(ar^-1) {
		goto x
	}
	as = 0
y:
	j = as
	goto t
r:
	if uint32(h) <= uint32(al) {
		goto w
	}
	z = i + 1
	A = w
	goto s
x:
	as = aq + ar
	goto y
z:
	C = B
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aK)
	if j != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn15586(m, l0)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aM == 0 {
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = aN
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO
	goto z
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	B = j
	goto h
A:
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if uint32(j) < uint32(aL) {
		goto D
	}
	goto B
C:
	B = 0
	goto h
}
func Fn15591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, W, X, i, y, Y, Z, aa, c, j, k, z, A, B, f int32
	var C, D, E, F, G, l, ab, H, ac, ad, ae, af, I, J, K, L int32
	var n, ag, g, o, p, d, q, N, h, O, P, Q, R, r, s, S int32
	var T, e, ah, U, V, ai, aj, ak, al, t, am, u, v int32
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x == -1 {
		v = w
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if W == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if X != x {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(i) < uint32(y) {
		goto g
	}
h:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ac)
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ad == 0 {
		v = w
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	m.StepsLeft = b
	return ae
a:
	m.StepsLeft = b
	return v
b:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = 16711935
	n = base.I32_rotr(K&L, int32(8)) | base.I32_rotr(K, int32(24))&L
	if n == I {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = ag + 1
	o = n
	p = I
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(uint32(o+p) >> 1)
	q = J + d*12
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	h = 16711935
	O = 8
	P = 24
	Q = base.I32_rotr(N&h, O) | base.I32_rotr(N, P)&h
	R = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if uint32(base.I32_rotr(R&h, O)|base.I32_rotr(R, P)&h) <= uint32(g) {
		goto l
	}
	r = p
	s = d
m:
	if uint32(r) < uint32(s) {
		o = s
		p = r
		goto k
	}
	e = 0
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) <= uint32(Q) {
		V = d
		goto c
	}
	U = d + 1
	if U != n {
		V = U
		goto c
	}
	u = 0
d:
	v = u
	goto a
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Y + i*12
	j = i
	k = Z + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = 16711935
	B = base.I32_rotr(z&A, int32(8)) | base.I32_rotr(z, int32(24))&A
	if uint32(B) < uint32(k) {
		goto p
	}
	f = B
q:
	C = *(*int32)(unsafe.Add(a, uint32(c+20)))
	D = 16711935
	if uint32(base.I32_rotr(C&D, int32(8))|base.I32_rotr(C, int32(24))&D) < uint32(f) {
		goto e
	}
	E = 24
	F = *(*int32)(unsafe.Add(a, uint32(c+E)))
	G = 16711935
	l = base.I32_rotr(F&G, int32(8)) | base.I32_rotr(F, E)&G
	if l == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if !(uint32(ab) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
		goto i
	}
e:
	H = j + 1
	if y != H {
		c = c + 12
		j = H
		k = f
		goto o
	}
	goto h
p:
	f = k
	goto q
j:
	u = 0
	goto d
r:
	S = *(*int32)(unsafe.Add(a, uint32(q)+24))
	T = 16711935
	e = base.I32_rotr(S&T, int32(8)) | base.I32_rotr(S, int32(24))&T
	goto n
l:
	if uint32(g) <= uint32(Q) {
		goto r
	}
	r = d + 1
	s = o
	goto m
s:
	u = t
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ai)
	if e != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn15592(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ak == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = al
f:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	goto s
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	t = e
	goto f
t:
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if uint32(e) < uint32(aj) {
		goto w
	}
	goto u
v:
	t = 0
	goto f
}
func Fn15645(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, d, i, j, k, e, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+686)))
	if f != 0 {
		goto a
	}
b:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+688)))
	if i != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(l)
	m.StepsLeft = b
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	m.StepsLeft = b - 1
	Fn14910(m, c, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+686)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+692)) = d
		goto b
	}
e:
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	m.StepsLeft = b - 1
	Fn14910(m, c, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+688)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = e
	goto d
}
func Fn15682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, g, b, h, i, j, f, c int32
	d = 0
	if base.B2i32(l3 == d)|base.B2i32(l4 == d) != 0 {
		c = 6
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	if l2 != 0 {
		goto b
	}
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	c = 0
a:
	return c
b:
	if uint32(e) <= uint32(l1) {
		c = 142
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b = g + l1<<4
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = j
	goto c
}
func Fn15689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, u, c, n, d, v, w, o, f, p, q, g, h, i, e, r int32
	var j, k, s, t int32
	l = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l < n {
		goto c
	}
d:
	t = 0
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return t
c:
	d = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn15644(m, l0, d, c+12)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if v == 0 {
		goto h
	}
a:
	s = d + 1
	if n != s {
		d = s
		goto f
	}
	goto d
g:
	m.StepsLeft = a
	return 0
h:
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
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
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto b
	}
	r = 1
	if e == i {
		g = g + r
		h = h + r
		goto i
	}
	j = e
	k = i
b:
	if j-k == 0 {
		t = d
		goto e
	}
	goto a
	goto a
}
func Fn15795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, e, h, c, d, i int32
	m.StepsLeft = a - 1
	f = Fn15752(m, 4, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[133])))
	if e != 0 {
		goto c
	}
d:
	c = l2 << 2
	m.StepsLeft = a - 1
	d = Fn5044(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[133]))) = d
	if d == 0 {
		goto b
	}
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[134]))) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[135]))) = l2
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
e:
	base.MemoryCopy(m, d, l1, c)
	goto f
}
func Fn15800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, f, g, e, h, i int32
	if l2 <= 0 {
	} else {
		b = l1
		d = l2 - 1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 0 {
				break
			}
			f = *(*int32)(unsafe.Add(c, uint32(b)))
			g = *(*int32)(unsafe.Add(c, uint32(b+4)))
			e = b + 8
			h = *(*int32)(unsafe.Add(c, uint32(e)))
			i = *(*int32)(unsafe.Add(c, uint32(b+12)))
			m.StepsLeft = a - 1
			Fn15780(m, l0, f, g, h, i, l3)
			c = m.M
			a = m.StepsLeft
			b = e
			d = d - 1
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn15962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, c, d, e, g, f int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	c = base.I32_extend8_s(a)
	if c < -96 {
		goto a
	}
	if 37 < uint32((c - -64)&255) {
		f = a
		goto b
	}
	d = 22291120
	e = -384
c:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(e+(d+a<<1)))))
	f = g
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	return 1
a:
	d = 22291056
	e = -256
	goto c
}
func Fn15971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var c, d, e, a, b int32
	if uint32(l2) <= 159 {
		goto c
	}
	c = 160
	if l2 == c {
		a = c
		goto a
	}
	d = -1
	if 95 < uint32(l2-3712) {
		b = d
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(l2)+uint32(_consts[136]))))
	if e == 0 {
		b = d
		goto b
	}
	a = e
a:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(a)
	b = 1
b:
	return b
c:
	a = l2
	goto a
}
func Fn16131(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, b, I, d, j, J, K, L, v, g, p, w, k, N, O, x int32
	var P, Q, h, q, y, l, R, S, z, T, U, i, A, n, V, W int32
	var B, X, C, Y, f, r, Z, aa, e, s, D, t, E, F, u, o int32
	var ab, G, ac, ad, ae int32
	H = m.G0
	b = H - 224
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+222)))
	if I&16 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn16127(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	j = int32(uint32(d) >> 24)
	if base.B2i32(4294967238 <= uint32(j-123))&base.B2i32(5 < uint32(j-91)) == 0 {
		goto d
	}
	v = j
	g = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	p = int32(uint32(d) >> 16)
	w = p & 255
	if base.B2i32(uint32(w-123) < 4294967238)|base.B2i32(uint32(w-91) < 6) == 0 {
		goto f
	}
	k = b + g
	N = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(N)
	O = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(O)
	x = 15
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p&x)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&x)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(Q)
	h = g + 4
g:
	q = int32(uint32(d) >> 8)
	y = q & 255
	if base.B2i32(uint32(y-123) < 4294967238)|base.B2i32(uint32(y-91) < 6) == 0 {
		goto h
	}
	l = h + b
	R = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(R)
	S = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(S)
	z = 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q&z)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&z)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(U)
	i = h + 4
i:
	A = d & 255
	if base.B2i32(uint32(A-123) < 4294967238)|base.B2i32(uint32(A-91) < 6) == 0 {
		goto j
	}
	n = i + b
	V = 91
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(W)
	B = 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d&B)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(X)
	C = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(C)%32))&B)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(Y)
	f = i + C
k:
	r = f + b
	if l1 == 0 {
		goto l
	}
	aa = 8250
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aa)
	e = -195
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = e + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s+195))))
	if D == 0 {
		goto n
	}
	t = e + r
	*(*uint8)(unsafe.Add(a, uint32(t+197))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+196))))
	if E == 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(t+198))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+197))))
	if F == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(t+199))) = uint8(F)
	u = e + 3
	if u != 0 {
		e = u
		goto m
	}
	o = u + f + 197
a:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(ab)
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if G != 0 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn16124(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
s:
	m.G0 = b + 224
	m.StepsLeft = c
	return
d:
	J = 93
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(L)
	v = 91
	g = 4
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(p)
	h = g + 1
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(q)
	i = h + 1
	goto i
j:
	*(*uint8)(unsafe.Add(a, uint32(i+b))) = uint8(d)
	f = i + 1
	goto k
l:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(Z)
	goto q
n:
	o = e + f + 197
	goto a
p:
	o = e + f + 199
	goto a
o:
	o = e + f + 198
	goto a
r:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto s
	}
b:
	m.StepsLeft = c
	return
}
func Fn16235(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.StepsLeft
	f := m.M
	var j, t, h, n, o, p, k, a, c, u, b, q, d, r, e, g int32
	var s, v, w, l int32
	j = 0
	t = m.G0
	h = t - 16
	m.G0 = h
	*(*int32)(unsafe.Add(f, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(f, uint32(h)+8)) = j
	n = h + 12
	o = h + 8
	p = *(*int32)(unsafe.Add(f, uint32(n)))
	k = *(*int32)(unsafe.Add(f, uint32(o)))
	if uint32(l1) <= uint32(k) {
		e = p
		g = k
		goto b
	}
	a = p
	c = k
f:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	u = int32(*(*uint8)(unsafe.Add(f, uint32(l0+c))))
	switch u - 43 {
	case 0:
		b = 4
		goto c
	default:
		e = a
		g = c
	case 2:
		goto g
	case 3:
		goto h
	case 5:
		goto i
	case 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto j
	case 26, 58:
		goto k
	}
b:
	*(*int32)(unsafe.Add(f, uint32(o))) = g
	*(*int32)(unsafe.Add(f, uint32(n))) = e
	if int32(uint32(e)>>3)&1 == 0 {
		l = j
		goto d
	}
	s = *(*int32)(unsafe.Add(f, uint32(h)+8))
	if l1 != s {
		goto l
	}
e:
	w = *(*int32)(unsafe.Add(f, uint32(h)+12))
	l = w
d:
	m.G0 = h + 16
	m.StepsLeft = i
	return l
m:
	e = d
	g = l1
	goto b
c:
	switch b&60 | a&3 - 4 {
	case 0:
		goto n
	default:
		e = a
		g = c
		goto b
	case 2:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 12:
		goto s
	case 28:
		goto t
	case 29:
		goto u
	}
k:
	b = 32
	goto c
j:
	b = 264
	goto c
i:
	b = 8
	goto c
h:
	b = 16
	goto c
g:
	b = 132
	goto c
a:
	r = c + 1
	if l1 != r {
		a = d
		c = r
		goto f
	}
	goto m
r:
	d = a | 72
	goto a
o:
	if a&60 != 0 {
		e = a
		g = c
		goto b
	}
	d = a | 4
	goto a
u:
	if a&8 == 0 {
		e = a
		g = c
		goto b
	}
	d = a&448 | 2
	goto a
q:
	d = a | b | 64
	goto a
t:
	if a&8 == 0 {
		e = a
		g = c
		goto b
	}
	d = a&448 | 2
	goto a
p:
	if a&16 != 0 {
		goto v
	}
	q = a
w:
	d = q | b | 64
	goto a
s:
	if a&16 != 0 {
		e = a
		g = c
		goto b
	}
	if a&8 != 0 {
		d = a | b
		goto a
	}
	d = a&448 | b | 1
	goto a
n:
	if a&60 != 0 {
		e = a
		g = c
		goto b
	}
	d = a | b
	goto a
v:
	q = a&384 | 17
	goto w
l:
	v = int32(*(*uint8)(unsafe.Add(f, uint32(l0+s))))
	if v != 0 {
		l = j
		goto d
	}
	goto e
	goto e
}
func Fn16237(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c int32
	var a float64
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		goto a
	}
	a = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(l0)), base.F64_convert_i32_s(l1)), float64(0.5)))
	c = 0
	if base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == c)|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == c) == 0 {
		return base.I32_trunc_sat_f64_s(a)
	}
a:
	return 0
}
func Fn16256(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn15758(m, 4, 9047611, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	d = 0
c:
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn24341(m, d, 1)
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
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	d = g
	goto c
d:
	m.StepsLeft = a - 1
	Fn15758(m, 3, 9069511, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn24407(m, 99)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16262(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(f) < 20 {
		c = 9051857
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g-10) < 4294967285 {
		c = 9068334
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 31 < uint32(h) {
		c = 9051033
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(i) < 5 {
		e = 1
		goto b
	}
	c = 9038252
a:
	d = 0
	m.StepsLeft = a - 1
	Fn15757(m, c, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	e = d
b:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
}
func Fn16273(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o int64
	var c, p, h, i, q, r, s, t, d, u, j, k, v, w, x, y float64
	var e float64
	var z, f, l, A, B, g, n, C int32
	o = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = o
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = o
	c = base.F64_div(base.F64_mul(l1, float64(3.141592653589793)), float64(180))
	z = m.G0
	f = z - 16
	m.G0 = f
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1044816030 {
			d = float64(1)
		} else {
			m.StepsLeft = a - 1
			p = Fn24452(m, c, float64(0))
			b = m.M
			a = m.StepsLeft
			d = p
		}
	} else {
		if 2146435072 <= uint32(l) {
			d = base.F64_sub(c, c)
		} else {
			m.StepsLeft = a - 1
			A = Fn24453(m, c, f)
			b = m.M
			a = m.StepsLeft
			h = *(*float64)(unsafe.Add(b, uint32(f)+8))
			i = *(*float64)(unsafe.Add(b, uint32(f)))
			switch A&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				r = Fn24454(m, i, h, 1)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(r)
			case 1:
				m.StepsLeft = a - 1
				s = Fn24452(m, i, h)
				b = m.M
				a = m.StepsLeft
				d = base.F64_neg(s)
			case 2:
				m.StepsLeft = a - 1
				t = Fn24454(m, i, h, 1)
				b = m.M
				a = m.StepsLeft
				d = t
			default:
				m.StepsLeft = a - 1
				q = Fn24452(m, i, h)
				b = m.M
				a = m.StepsLeft
				d = q
			}
		}
	}
	m.G0 = f + 16
	*(*float64)(unsafe.Add(b, uint32(l0)+24)) = d
	B = m.G0
	g = B - 16
	m.G0 = g
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(n) <= 1072243195 {
		if uint32(n) < 1045430272 {
			e = c
		} else {
			m.StepsLeft = a - 1
			u = Fn24454(m, c, float64(0), 0)
			b = m.M
			a = m.StepsLeft
			e = u
		}
	} else {
		if 2146435072 <= uint32(n) {
			e = base.F64_sub(c, c)
		} else {
			m.StepsLeft = a - 1
			C = Fn24453(m, c, g)
			b = m.M
			a = m.StepsLeft
			j = *(*float64)(unsafe.Add(b, uint32(g)+8))
			k = *(*float64)(unsafe.Add(b, uint32(g)))
			switch C&3 - 1 {
			case 0:
				m.StepsLeft = a - 1
				w = Fn24452(m, k, j)
				b = m.M
				a = m.StepsLeft
				e = w
			case 1:
				m.StepsLeft = a - 1
				x = Fn24454(m, k, j, 1)
				b = m.M
				a = m.StepsLeft
				e = base.F64_neg(x)
			case 2:
				m.StepsLeft = a - 1
				y = Fn24452(m, k, j)
				b = m.M
				a = m.StepsLeft
				e = base.F64_neg(y)
			default:
				m.StepsLeft = a - 1
				v = Fn24454(m, k, j, 1)
				b = m.M
				a = m.StepsLeft
				e = v
			}
		}
	}
	m.G0 = g + 16
	*(*float64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	*(*float64)(unsafe.Add(b, uint32(l0)+16)) = base.F64_neg(e)
	m.StepsLeft = a
	return 1
}
func Fn16382(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, f, g, h, c, r, i, j, k, s, l, d, n, o, t int32
	var u, p, v, w, x, y, z, A, F, B, C, D, G, E, H int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	q = int32(*(*uint8)(unsafe.Add(b, _consts[138])))
	if base.B2i32(e == 0)|base.B2i32(e != q) != 0 {
		i = e
		j = q
		goto a
	}
	f = l1 + 1
	g = 9047612
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if c == 0 {
		i = c
		j = h
		goto a
	}
	r = 1
	if c == h {
		f = f + r
		g = g + r
		goto b
	}
	i = c
	j = h
a:
	if i-j != 0 {
		goto c
	}
	C = 8523070
d:
	D = l0 - 4
	if uint32(D) <= 3 {
		goto e
	}
	E = 1
f:
	m.StepsLeft = a - 1
	Fn24277(m, 0, E, C, l2)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	k = 8580020
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s == 0 {
		goto h
	}
	l = l1 + 1
	d = k
	n = 43
	o = s
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 0
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(n == t)|(base.B2i32(o != u)|base.B2i32(u == t)) != 0 {
		x = d
		y = o
		goto j
	}
	p = 1
	v = d + p
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if w != 0 {
		l = l + p
		d = v
		n = n - p
		o = w
		goto i
	}
	x = v
	y = 0
j:
	z = x
	A = y
k:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if A-F != 0 {
		goto l
	}
	B = k
m:
	C = B
	goto d
h:
	z = k
	A = 0
	goto k
l:
	B = l1
	goto m
e:
	G = *(*int32)(unsafe.Add(b, uint32(D<<2)+uint32(_consts[139])))
	E = G
	goto f
g:
	m.StepsLeft = a
	return
}
func Fn16410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, f, c, l, d, n, g, o, h, p, i, q, r, j int32
	e = 0
	k = m.G0
	f = 16
	c = k - f
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn16242(m, l, l0+f, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	j = e
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	g = m.T0[l2].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	i = g
e:
	q = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = i
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = 0
	m.StepsLeft = a - 1
	Fn24279(m, h, 2, 8465774, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = h
	goto e
}
func Fn16696(m *base.Module, l0 int32) int32 {
	f := m.M
	var b, a, d, e, c int32
	if 400 <= l0 {
		if uint32(l0) < 102145 {
			b = 1
		} else {
			b = 9
		}
		if 26148865 <= uint32(l0) {
			a = 17
		} else {
			a = b
		}
		d = base.I32_div_u_s(l0-1, int32(399))
		e = int32(*(*uint8)(unsafe.Add(f, uint32(int32(uint32(d)>>(uint(a)%32)))+uint32(_consts[140]))))
		c = int32(uint32(l0+3)>>2)*20 + (a+e)*22 + 378
	} else {
		c = l0
	}
	return c
}
func Fn16702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, t, aj, u, v, w, d, j, x, y, z, A, B, C, D, e int32
	var E, F, k, l, G, H, I, J, K, L, N, O, P, f, Q, R int32
	var g, h, i, S, T, U, ak, n, V, o, W, al, p, X, q, r int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, am, s, ah, ai int32
	if 0 < l3 {
		goto a
	}
	f = l1
b:
	Q = f - l3<<2
	R = 0
	if l3 != 1 {
		goto c
	}
	ac = l0
	ad = f
	ae = Q
	af = R
d:
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	am = *(*int32)(unsafe.Add(a, uint32(ad)))
	s = ag + am
	ah = s + af
	*(*int32)(unsafe.Add(a, uint32(ac))) = ah
	ai = base.B2i32(uint32(s) < uint32(ag)) | base.B2i32(uint32(ah) < uint32(s))
e:
	m.StepsLeft = b
	return ai
a:
	c = l1
	t = l3 + 1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aj * l4
	v = int32(uint32(u) >> 16)
	w = u & 65535
	d = c
	j = l2
	x = l3
	y = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = 65535
	C = A & B
	D = C * w
	e = 16
	E = int32(uint32(A) >> (uint(e) % 32))
	F = E * w
	k = F + C*v + int32(uint32(D)>>(uint(e)%32))
	l = z + D&B + k<<(uint(e)%32)
	G = y + l
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	H = v * E
	if uint32(k) < uint32(F) {
		goto h
	}
	I = H
i:
	J = int32(uint32(k)>>(uint(e)%32)) + I + base.B2i32(uint32(l) < uint32(z)) + base.B2i32(uint32(G) < uint32(l))
	K = 4
	L = x - 1
	if L != 0 {
		d = d + K
		j = j + K
		x = L
		y = J
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	N = c + 4
	O = 1
	P = t - O
	if uint32(O) < uint32(P) {
		c = N
		t = P
		goto f
	}
	f = N
	goto b
h:
	I = H + 65536
	goto i
c:
	g = l0
	h = f
	i = Q
	S = l3 & -2
	T = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	n = U + ak
	V = T + n
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	o = 4
	W = *(*int32)(unsafe.Add(a, uint32(i+o)))
	al = *(*int32)(unsafe.Add(a, uint32(h+o)))
	p = W + al
	X = p + (base.B2i32(uint32(n) < uint32(U)) | base.B2i32(uint32(V) < uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(g+o))) = X
	q = base.B2i32(uint32(p) < uint32(W)) | base.B2i32(uint32(X) < uint32(p))
	r = 8
	Y = g + r
	Z = i + r
	aa = h + r
	ab = S - 2
	if ab != 0 {
		g = Y
		h = aa
		i = Z
		S = ab
		T = q
		goto j
	}
	if l3&1 == 0 {
		ai = q
		goto e
	}
	ac = Y
	ad = aa
	ae = Z
	af = q
	goto d
}
func Fn16740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, f, d, g, h, b int32
	if l1 != 0 {
		goto c
	}
a:
	if l3 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 3
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f<<(uint(d)%32)+l5<<2|g&d)+uint32(_consts[141]))))
	b = h
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
d:
	return
c:
	c = 31
	if l2 != 1 {
		b = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 1 {
		b = c
		goto b
	}
	goto a
	goto a
}
func Fn16756(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	d = m.G0
	c = d - 32
	m.G0 = c
	m.StepsLeft = a - 1
	Fn1415(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8782889
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8430782
	m.StepsLeft = a - 1
	Fn1418(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[142]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = 8594246
	m.StepsLeft = a - 1
	Fn1418(m, 2, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1417(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn16759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, h, E, l, n, o, p, F, q, G, H, r, i int32
	var I, d, e, s, J, j, t, u, K, v, L, w, x, f, g, y int32
	var k, z int32
	var A, N, O int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5032(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	h = c + 16
	m.StepsLeft = b - 1
	Fn4409(m, h, l0)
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
	o = c + 48
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23095920
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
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
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+s)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if u&65280 != 0 {
		goto h
	}
i:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L
	w = 16
	x = d + w
	if x != i+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto i
}
func Fn16859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c int32
	b = l1&7 | (base.B2i32(l1+l2 != 1600) | base.B2i32(1599 < uint32(l1-1)))
	if b != 0 {
	} else {
		base.MemoryFill(m, l0, int32(0), int32(200))
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+200)) = l1
	}
	if b != 0 {
	} else {
		c = 6
		*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = l3
	}
	return
}
func Fn16879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4336155066020087143
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -8526495038839145832
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 8526495042105434608
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn16888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	if l1 != 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	d = Fn17007(m, l0, l2, 8980342)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if 63 < uint32(e) {
		goto c
	}
	f = -2000
	g = *(*int32)(unsafe.Add(b, uint32(c)+100))
	h = e << 3
	if h+8 <= g {
		goto d
	}
	i = 0
e:
	if g < h {
		goto f
	}
	j = i
g:
	k = j
h:
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return -1
b:
	k = d
	goto h
c:
	m.StepsLeft = a
	return -2000
d:
	i = f
	goto e
f:
	j = f
	goto g
}
func Fn16900(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var h, J, K, aJ, aK, aL, aM, aN, aO, aP, aQ, L, N, O, P, Q int32
	var R, S, T, l, n, o, p, q, r, s, U, V, W, X, Y, Z int32
	var t, aa, i, ab, ac, f, g, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, j, H, k, I, b, c, ad, ae, af, ag, ah, d int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	h = -32
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if h != 0 {
			J = *(*int32)(unsafe.Add(a, uint32(l1+h+32)))
			K = 16711935
			*(*int32)(unsafe.Add(a, uint32(l0+h - -64))) = base.I32_rotr(J&K, int32(8)) | base.I32_rotr(J, int32(24))&K
			h = h + 4
			continue
		}
		break
		break
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = aK
	n = aL
	o = aM
	p = aN
	q = aO
	r = aP
	s = aQ
	U = O
	V = P
	W = Q
	X = R
	Y = S
	Z = T
	t = aJ
	aa = L
	i = 0
	ab = N
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if i != 8 {
			ac = i << 11
			f = ac + 23164320
			g = ac + 23163296
			u = l
			v = n
			w = o
			x = p
			y = q
			z = r
			A = s
			B = U
			C = V
			D = W
			E = X
			F = Y
			G = Z
			j = -16
			H = t
			k = aa
			I = ab
			for {
				e--
				if e < 0 {
					e = base.StepsOut(m, e)
				}
				if j != 0 {
					b = 255
					c = 2
					ad = *(*int32)(unsafe.Add(a, uint32(g+k&b<<(uint(c)%32))))
					ae = ad ^ I
					af = *(*int32)(unsafe.Add(a, uint32(g+ae&b<<(uint(c)%32))))
					ag = af ^ B
					ah = *(*int32)(unsafe.Add(a, uint32(f+ag&b<<(uint(c)%32))))
					d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
					ai = ah ^ C
					aj = *(*int32)(unsafe.Add(a, uint32(f+ai&b<<(uint(c)%32))))
					ak = aj ^ D
					al = *(*int32)(unsafe.Add(a, uint32(g+ak&b<<(uint(c)%32))))
					am = al ^ E
					an = *(*int32)(unsafe.Add(a, uint32(g+am&b<<(uint(c)%32))))
					ao = an ^ F
					ap = *(*int32)(unsafe.Add(a, uint32(f+ao&b<<(uint(c)%32))))
					aq = ap ^ G
					ar = *(*int32)(unsafe.Add(a, uint32(f+aq&b<<(uint(c)%32))))
					as = ar ^ A
					at = *(*int32)(unsafe.Add(a, uint32(g+as&b<<(uint(c)%32))))
					au = at ^ z
					av = *(*int32)(unsafe.Add(a, uint32(g+au&b<<(uint(c)%32))))
					aw = av ^ y
					ax = *(*int32)(unsafe.Add(a, uint32(f+aw&b<<(uint(c)%32))))
					ay = ax ^ x
					az = *(*int32)(unsafe.Add(a, uint32(f+ay&b<<(uint(c)%32))))
					aA = az ^ w
					aB = *(*int32)(unsafe.Add(a, uint32(g+aA&b<<(uint(c)%32))))
					aC = aB ^ v
					aD = *(*int32)(unsafe.Add(a, uint32(g+aC&b<<(uint(c)%32))))
					aE = aD ^ u
					aF = *(*int32)(unsafe.Add(a, uint32(f+aE&b<<(uint(c)%32))))
					aG = aF ^ (ad ^ H)
					aH = *(*int32)(unsafe.Add(a, uint32(f+aG&b<<(uint(c)%32))))
					u = base.I32_rotr(aH^aE, d)
					v = base.I32_rotr(aF^aC, d)
					w = base.I32_rotr(aD^aA, d)
					x = base.I32_rotr(aB^ay, d)
					y = base.I32_rotr(az^aw, d)
					z = base.I32_rotr(ax^au, d)
					A = base.I32_rotr(av^as, d)
					B = base.I32_rotr(aj^ag, d)
					C = base.I32_rotr(al^ai, d)
					D = base.I32_rotr(an^ak, d)
					E = base.I32_rotr(ap^am, d)
					F = base.I32_rotr(ar^ao, d)
					G = base.I32_rotr(at^aq, d)
					j = j + 4
					H = base.I32_rotr(aG, d)
					k = base.I32_rotr(k^af^aH, d)
					I = base.I32_rotr(ah^ae, d)
					continue
				}
				break
				break
			}
			l = u
			n = v
			o = w
			p = x
			q = y
			r = z
			s = A
			U = B
			V = C
			W = D
			X = E
			Y = F
			Z = G
			t = H
			aa = k
			i = i + 1
			ab = I
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s ^ T
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r ^ S
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q ^ R
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p ^ Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o ^ P
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n ^ O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l ^ N
	*(*int32)(unsafe.Add(a, uint32(l0))) = t ^ L
	aI = 32
	base.MemoryFill(m, l0+aI, int32(0), aI)
	m.StepsLeft = e
	return
}
func Fn16922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var f, b, d, i, c, e, j, g int32
	f = l0 + l1
	if l3 != 0 {
		b = l0
		d = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(b) {
				g = d
				break
			}
			i = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
			b = b + 1
			d = (d ^ i) * 16777619
			continue
			break
		}
	} else {
		c = l0
		e = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(c) {
				g = e
				break
			}
			j = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
			c = c + 1
			e = j ^ e*16777619
			continue
			break
		}
	}
	m.StepsLeft = a
	return g
}
func Fn16932(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var h, e, i, f, d, c, j, g int32
	h = m.G0
	e = h - 16
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = i * 9
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = (int32(uint32(f)>>11) ^ f) * 32769
	d = l0
	c = 3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != -1 {
			j = int32(*(*uint8)(unsafe.Add(b, uint32(e+12+c))))
			*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(j)
			g = 1
			d = d + g
			c = c - g
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return
}
func Fn17003(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i, j, k, l, n int32
	_ = k
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn24553(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4779(m, l0, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, e, d, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	k = Fn4589(m, 57643980, i, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn17034(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, i, j, c, g, k, h, l, n int32
	d = l0 - 16
	e = l0 - 12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto a
	}
b:
	c = l0 - 4
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn17013(m, i, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		goto b
	}
e:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if h != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4984(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto d
f:
	base.MemoryFill(m, g, int32(0), h)
	goto g
}
func Fn17104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, d, s, l, c, t, n, u, e, f, g, o, p, q, h, r int32
	var i, j int32
	k = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != s {
		j = k
		goto a
	}
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = d - 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	if t != u {
		j = k
		goto a
	}
	e = 0
	if c == e {
		i = e
		goto b
	}
	f = l
	g = n
	o = c
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == q {
		goto e
	}
	i = p - q
b:
	j = base.B2i32(i == 0)
a:
	m.StepsLeft = b
	return j
c:
	m.StepsLeft = b
	return 1
e:
	h = 1
	r = o - h
	if r != 0 {
		f = f + h
		g = g + h
		o = r
		goto d
	}
	i = e
	goto b
}
func Fn17133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	if base.B2i32(l3 == b)|base.B2i32(l2 < b) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < c {
		goto a
	}
	if l2 < l1 {
		goto b
	}
	if l1 == l2 {
		goto c
	}
	e = 15
d:
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
a:
	return l2
b:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(l0+l2<<1))) = uint16(d)
	if c == -124 {
		f = d
		goto e
	}
	goto a
c:
	e = -124
	goto d
}
func Fn17134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, d, e int32
	b = 0
	if base.B2i32(l3 == b)|base.B2i32(l2 < b) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f {
		goto a
	}
	if l2 < l1 {
		goto b
	}
	if l1 == l2 {
		goto c
	}
	d = 15
d:
	e = d
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
a:
	return l2
b:
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+l2))) = uint8(c)
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g == -124 {
		e = c
		goto e
	}
	goto a
c:
	d = -124
	goto d
}
func Fn17141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, d, i, j int32
	if l0 == l1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < e {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	m.StepsLeft = a - 1
	g = Fn17142(m, l0, f+1, 0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c
	d = c + 1
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	base.MemoryCopy(m, i, j, d)
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn17144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, c, n, u, v, g, h, i, j, k, o, p, q, l, r, d int32
	var s, t, e int32
	f = 0
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c == f {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if n < c {
		e = f
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = u
	h = n
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if c == i {
		d = i
		goto b
	}
	j = g
	k = v
	o = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if p == q {
		goto e
	}
	d = p - q
b:
	s = base.B2i32(d == 0)
	if d == 0 {
		e = s
		goto a
	}
	t = 1
	if c != h {
		g = g + t
		h = h - t
		goto c
	}
	e = s
a:
	m.StepsLeft = a
	return e
e:
	l = 1
	r = o - l
	if r != 0 {
		j = j + l
		k = k + l
		o = r
		goto d
	}
	d = i
	goto b
}
func Fn17160(m *base.Module, l0 float64) float64 {
	var b int64
	var c, a float64
	b = base.I64_reinterpret_f64(l0)
	if 9218868437227405312 < uint64(b&9223372036854775807) {
		a = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	c = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(l0), c) != 0 {
		a = c
		goto a
	}
	if b < 0 {
		goto b
	}
	a = base.F64_floor(l0)
a:
	return a
b:
	return base.F64_ceil(l0)
}
func Fn17162(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, j, d, k, e, l, n int32
	_ = g
	f = *(*int32)(unsafe.Add(a, _consts[144]))
	if f == 2 {
		goto a
	}
	g = 57644400
	c = 0
	h = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if h == c {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, _consts[144]))
	if j == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, _consts[144]))
	if k != 1 {
		e = c
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b
	return n
g:
	if e == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[145]))
	if l == 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, _consts[144])) = 2
	goto a
d:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(i)
	goto e
b:
	goto g
f:
	d = 1
	*(*int32)(unsafe.Add(a, _consts[144])) = d
	e = d
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[145])) = 9076928
	m.StepsLeft = b - 1
	Fn17096(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[147])) = 10666
	goto c
	goto c
}
func Fn17191(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k int32
	m.StepsLeft = a - 1
	c = Fn17078(m, 64)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(f)
	*(*int32)(unsafe.Add(b, uint32(c))) = 23198628
	m.StepsLeft = a - 1
	d = Fn17174(m, c, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if h&1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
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
	return d
}
func Fn17284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var i, b, c, d, e, j, f, g int32
	_ = j
	if l1 < 0 {
		goto b
	}
	b = l1
c:
	if uint32(b-2) <= 6 {
		goto d
	}
e:
	g = 0
f:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	i = Fn24553(m, l0)
	h = m.M
	a = m.StepsLeft
	b = i
	goto c
d:
	c = l0
	d = b - 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*int8)(unsafe.Add(h, uint32(c))))
	j = base.B2i32(uint32((e&223-65)&255) < 26)
	if uint32((e&223-65)&255) < 26 {
		goto h
	}
a:
	if uint32((e&223-65)&255) < 26 {
		g = 1
		goto f
	}
	goto e
h:
	f = 1
	if d != 0 {
		c = c + f
		d = d - f
		goto g
	}
	goto a
	goto a
}
func Fn17290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d int32
	if l1 < 0 {
		goto c
	}
	c = l1
d:
	if c != 2 {
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(uint32((f&223-65)&255) < 26) == 0 {
		goto e
	}
b:
	h = int32(*(*int8)(unsafe.Add(b, uint32(l0)+1)))
	if uint32((h&223-65)&255) < 26 {
		d = 1
		goto f
	}
a:
	d = 0
f:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	e = Fn24553(m, l0)
	b = m.M
	a = m.StepsLeft
	c = e
	goto d
e:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 9 < uint32((g-48)&255) {
		goto a
	}
	goto b
	goto b
}
func Fn17304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, k, c, f, d, g, h, i, l, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	c = e * 12
	f = e
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = f + 1
	if k <= d {
		j = 0
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = 12
	i = c + h
	l = *(*int32)(unsafe.Add(b, uint32(g+c+h)))
	if l < 0 {
		c = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	j = i + g
b:
	m.StepsLeft = a
	return j
}
func Fn17328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g int32
	var e int64
	c = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23200812
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= c {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b - 1
	d = Fn17078(m, 32)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b
	return l0
}
func Fn17331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f int32
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23200812
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= c {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b - 1
	d = Fn17078(m, 32)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return l0
}
func Fn17333(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, f, g, d, h, l, i, n, o, p, e, j int32
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f <= 0 {
		goto a
	}
	g = f
	d = c
	h = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l+d)))
	if i != 0 {
		goto c
	}
	e = g
d:
	j = h + 1
	if j < e {
		g = e
		d = d + 4
		h = j
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		e = p
		goto d
	}
	m.StepsLeft = a
	return
}
func Fn17409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, e, b int32
	c = -1
	if l1 == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		b = c
		goto a
	}
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d&-268435456 != 1879048192 {
		goto c
	}
	e = 4
	b = d << (uint(e) % 32) >> (uint(e) % 32)
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	return -1
}
func Fn17432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b <= 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	if l0 == 0 {
		goto d
	}
	switch l1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	return f
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn17433(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, f, g, d, e, k, l, h, n, o, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	d = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	e = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if e == 0 {
		h = 0
	} else {
		m.StepsLeft = a - 1
		k = Fn24553(m, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		l = Fn17136(m, e, k)
		b = m.M
		a = m.StepsLeft
		h = l
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	if d == 0 {
		i = 0
	} else {
		m.StepsLeft = a - 1
		n = Fn24553(m, d)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		o = Fn17136(m, d, n)
		b = m.M
		a = m.StepsLeft
		i = o
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return h + i*37
}
func Fn17452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, j, g, k, h, l, e, f int32
	d = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == d {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+104))
	j = *(*int32)(unsafe.Add(b, uint32(c)+108))
	if j-1 <= i {
		e = d
		f = 0
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn17416(m, c, c+112, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	l = Fn24553(m, h)
	b = m.M
	a = m.StepsLeft
	e = h
	f = l
b:
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return e
a:
	e = d
	f = 0
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	goto e
}
func Fn17463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, A, B, h, C, D, i, j, k, e, E, l, n, F, G, o int32
	var H, I, p, q, r, f, J, s, t, K, R, L, N, u, O, P int32
	var v, w, x, g, Q, y, z, c int32
	d = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(h == d)|base.B2i32(h != C) != 0 {
		l = h
		n = C
		goto b
	}
	D = 1
	i = A + D
	j = B + D
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 0 {
		l = e
		n = k
		goto b
	}
	E = 1
	if e == k {
		i = i + E
		j = j + E
		goto e
	}
	l = e
	n = k
b:
	if l-n != 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(o == 0)|base.B2i32(o != H) != 0 {
		s = o
		t = H
		goto c
	}
	I = 1
	p = F + I
	q = G + I
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if f == 0 {
		s = f
		t = r
		goto c
	}
	J = 1
	if f == r {
		p = p + J
		q = q + J
		goto f
	}
	s = f
	t = r
c:
	if s-t != 0 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != R {
		c = d
		goto a
	}
	if 0 < K {
		c = 1
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(u == 0)|base.B2i32(u != O) != 0 {
		y = u
		z = O
		goto d
	}
	P = 1
	v = L + P
	w = N + P
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if g == 0 {
		y = g
		z = x
		goto d
	}
	Q = 1
	if g == x {
		v = v + Q
		w = w + Q
		goto g
	}
	y = g
	z = x
d:
	c = base.B2i32(y-z == 0)
a:
	m.StepsLeft = b
	return c
}
func Fn17479(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, i, j, k, e int32
	d = *(*int32)(unsafe.Add(b, _consts[148]))
	if d != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, _consts[148])) = 0
	c = *(*int32)(unsafe.Add(b, _consts[149]))
	if c != 0 {
		goto e
	}
a:
	e = 0
	*(*int32)(unsafe.Add(b, _consts[150])) = e
	*(*int32)(unsafe.Add(b, _consts[149])) = e
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	f = Fn17478(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn17093(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17523(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, i int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55116956
	c = *(*int32)(unsafe.Add(b, uint32(l0)+196))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	f = l0 + 36
	if base.B2i32(c == e)|base.B2i32(c == f) == 0 {
		goto a
	}
	d = e
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+196)) = 0
	if d != f {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a - 1
	Fn17080(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
		d = h
		goto b
	}
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn17080(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 0
	goto d
}
func Fn17540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, e, h, i int32
	var j, k int64
	f = m.G0
	c = f - 32
	m.G0 = c
	d = c + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	} else {
		m.StepsLeft = b - 1
		g = Fn24553(m, l1)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	}
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	} else {
		m.StepsLeft = b - 1
		h = Fn24553(m, l2)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn17551(m, l0, c+8, c, l3)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn17555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, k, g, d, h, i, e int32
	f = 0
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f < j {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = c + g + 1
	if l1 != 0 {
		h = c
		i = g
		goto b
	}
	e = c
c:
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	e = h
	goto c
a:
	d = 0
	if l1 == d {
		e = d
		goto c
	}
	h = d
	i = f
	goto b
}
func Fn17605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = 192
	if l1&b != b {
		goto a
	}
	switch l1&15 - 10 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	case 3:
		c = -1
		goto d
	}
a:
	c = l1
d:
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	return g
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>11)&2097148)))
	return e
}
func Fn17619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c <= 0 {
		goto a
	}
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l1<<4
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = d & -113
	if uint32(l1) < 4 {
		goto c
	}
	if l1 != -1 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l2&112
	return
}
func Fn17652(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	return l0
}
func Fn17662(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e|f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17333(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
a:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(j)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn17080(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn17663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, e, h, i, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	c = Fn17078(m, l2<<1+2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = c
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn17080(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+36)) = 0
		goto c
	}
d:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l2
	if l2 <= 0 {
		goto a
	}
	e = l2 << 1
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, c, l1, e)
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	j = 0
	*(*uint16)(unsafe.Add(b, uint32(h+i<<1))) = uint16(j)
	goto f
}
func Fn17693(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e|f == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return l0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d != 0 {
		goto f
	}
a:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(j)
	goto c
d:
	m.StepsLeft = b - 1
	Fn17080(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto e
	}
g:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn17333(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn17706(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, h, b, d, e, g, i int32
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 1114112
	if f < l1 {
		d = l1
	} else {
		d = f
	}
	if 1114111 <= d {
		e = 1114111
	} else {
		e = d
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = e + 1
	g = 2
	m.StepsLeft = a - 1
	Fn17699(m, l0, b+4, g, g)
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
func Fn17763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, d, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if -1 <= c {
		goto a
	}
b:
	m.StepsLeft = b - 1
	f = Fn17602(m, l0, c+1, l2)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = h
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(i+d<<2))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
d:
	m.StepsLeft = b
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < e {
		d = c
		goto e
	}
	goto b
c:
	m.StepsLeft = b
	return
}
func Fn17779(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, l, n, o, p, q, r, g, h, c, i, d, s, t, u int32
	var e, v, w, x, j int32
	_ = q
	f = 57644812
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[151]))
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if n == 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, _consts[151]))
	if p != 0 {
		goto a
	}
	q = 57644176
	r = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = f
	*(*int32)(unsafe.Add(a, _consts[153])) = r
	*(*int32)(unsafe.Add(a, _consts[151])) = f
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h <= 0 {
		goto b
	}
	c = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 0
	if c < d {
		e = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s <= c {
		e = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+c<<2)))
	e = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32, int32))(m, l0, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	j = c + 1
	if h != j {
		c = j
		goto f
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(o)
	goto e
g:
	m.StepsLeft = b
	return
}
func Fn17796(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, c, p, q, r, s int32
	var t, u, v int32
	_, _ = j, s
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55131732
	d = 57644828
	e = *(*int32)(unsafe.Add(a, _consts[154]))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[154]))
	if f != 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if g == 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[154]))
	if i != 0 {
		goto b
	}
	j = 57644176
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = d
	*(*int32)(unsafe.Add(a, _consts[155])) = k
	*(*int32)(unsafe.Add(a, _consts[154])) = d
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+72))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	m.StepsLeft = b - 1
	s = Fn17192(m, l0+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn17776(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return u
d:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	h = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(h)
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, d, v, i, j, n, o, w, e, p, x, k, f, l, q int32
	var g, y, r, z, s, t, A, B, C, h int32
	u = m.G0
	c = u - 32
	m.G0 = c
	d = 0
	v = *(*int32)(unsafe.Add(b, uint32(l4)))
	if d < v {
		h = d
		goto a
	}
	i = l0 + 72
	j = 0
	n = 2147483647
	o = 20
	w = m.G0
	e = w - 16
	m.G0 = e
	p = 0
	if base.B2i32(c == p)|0 == p {
		goto c
	}
	s = j
d:
	m.G0 = e + 16
	if 19 < s {
		h = d
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn17078(m, 12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if t == 0 {
		h = d
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn17826(m, t, c, l1, l4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	h = B
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return h
c:
	x = *(*int32)(unsafe.Add(b, uint32(i)+8))
	k = int32(*(*int16)(unsafe.Add(b, uint32(i)+4)))
	if k < 0 {
		goto e
	}
	f = k >> 5
f:
	if j < f {
		goto g
	}
	l = f
h:
	q = f - l
	if n < q {
		goto i
	}
	g = q
j:
	if g <= o {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	z = Fn17134(m, c, o, g, e+12)
	b = m.M
	a = m.StepsLeft
	s = z
	goto d
e:
	f = x
	goto f
g:
	l = j
	goto h
i:
	g = n
	goto j
k:
	y = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if k&2 != 0 {
		goto m
	}
	r = y
n:
	m.StepsLeft = a - 1
	Fn17106(m, l<<1+r, c, g)
	b = m.M
	a = m.StepsLeft
	goto l
m:
	r = l0 + 78
	goto n
b:
	m.StepsLeft = a
	return 0
}
func Fn17865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, n int32
	var e int64
	_ = i
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = 0
	if base.B2i32(l4 == c)|l1&8192 == c {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	i = Fn17738(m, g, l1, d, d+h, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = e
	goto e
a:
	m.StepsLeft = b
	return
}
func Fn17874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, k, l, n, o int32
	var e int64
	_ = j
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = 0
	if base.B2i32(l4 == c)|l1&8192 == c {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	j = Fn17747(m, g, l1, h, d, d+i, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l3)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = e
	goto e
a:
	m.StepsLeft = b
	return
}
func Fn17885(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, A, q, B, r, s, e, C, D, E, F, G, H, I, k, i int32
	var J, n, K, f, L, N, t, g, O, P, h, Q, R, S, T, U int32
	var V, l, W, c, u, X, Y, Z, aa, v, w, x, y, z, ab, j int32
	var o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if l1 < A {
		p = 1
		goto e
	}
	if uint32(l1) <= 65535 {
		goto g
	}
h:
	if l1&-1024 != 55296 {
		goto i
	}
	n = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(n) < uint32(K) {
		c = n
		goto b
	}
	f = n
j:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(L) <= uint32(f) {
		j = 0
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(N) <= uint32(f) {
		c = f
		goto b
	}
	t = f & 6
	if 3 <= uint32(t) {
		goto k
	}
	o = int32(uint32(t) >> 1)
f:
	p = base.B2i32(uint32(o) < 2)
e:
	m.StepsLeft = d
	return p
g:
	q = 1
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(l1)>>8)))))
	s = 0
	if base.B2i32(r == s)|base.B2i32(q<<(uint(int32(uint32(l1)>>5)&7)%32)&r == s) != 0 {
		p = q
		goto e
	}
	goto h
a:
	o = j
	goto f
b:
	u = 0
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(c) <= uint32(X) {
		j = u
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if c == Y|1 {
		j = u
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(c) < uint32(v) {
		goto l
	}
	w = aa + (c - v)
m:
	x = Z + w&65534
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	z = int32(uint32(y) >> 8)
	if y&128 == 0 {
		j = z
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	j = ab<<8 | z
	goto a
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l1) <= 65535 {
		goto n
	}
	if uint32(l1) <= 1114111 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = I - 1
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(C+k<<1))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(i) < uint32(J) {
		c = i
		goto b
	}
	if uint32(i) < 64512 {
		f = i
		goto j
	}
	o = int32(uint32(i)>>1) & 255 * 257
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D+int32(uint32(l1)>>5)&134217726))))
	k = E + l1&63
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if !(F <= l1) {
		m.StepsLeft = d - 1
		H = Fn17626(m, e, l1)
		a = m.M
		d = m.StepsLeft
		k = H
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = G - 2
	goto c
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	h = l1 + int32(uint32(f)>>3) - P
	if uint32(h) <= 65535 {
		goto p
	}
	if uint32(h) <= 1114111 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = V - 1
d:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(O+l<<1))))
	c = W
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q+int32(uint32(h)>>5)&134217726))))
	l = R + h&63
	goto d
q:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if !(S <= h) {
		m.StepsLeft = d - 1
		U = Fn17626(m, g, h)
		a = m.M
		d = m.StepsLeft
		l = U
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = T - 2
	goto d
l:
	w = c
	goto m
}
func Fn17918(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c, j, k, l int32
	_ = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55170956
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	d = Fn17915(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn17915(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17303(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17919(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, c, j, k, l, n int32
	_ = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55170956
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	d = Fn17915(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn17915(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17303(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	m.StepsLeft = a - 1
	Fn17093(m, l0)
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
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k, l int32
	_ = j
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d <= 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+68)))
	if e&1 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn17078(m, 64)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn17310(m, h, c, l0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn17316(m, f, l0+76)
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
f:
	m.StepsLeft = a - 1
	j = Fn17186(m, c, l0+76)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, j, k, b, l, g, d, n, o, p, e, f int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < h {
		f = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = *(*int32)(unsafe.Add(a, uint32(i)+72))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j != k {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if l <= b {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b + 1
	g = l0 + 116
	d = 0
	if b < d {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n <= b {
		e = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o+b<<2)))
	e = p
b:
	f = e
a:
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25
	return 0
}
func Fn17976(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 25 {
		goto a
	}
	if 0 < c {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	e = *(*int32)(unsafe.Add(b, uint32(d)+72))
	*(*int32)(unsafe.Add(b, uint32(l0)+140)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = e
	m.StepsLeft = a - 1
	Fn17800(m, d, l0+116, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto c
d:
	m.StepsLeft = a
	return
}
func Fn18040(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, d, f, g, h, b, i int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+472)))
	if e == 0 {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	b = f
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	return (b - i) >> 1
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if g == c {
		b = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	b = h
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if c != d {
		goto d
	}
	goto a
	goto a
}
func Fn18069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, h, q, d, e, i, j, b, r, s, t, G, u, k, c int32
	var v, H, f, w, x, y, z, I, A, B, J, C, D, l, E, n int32
	var g, F int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if o == 0 {
		goto e
	}
	p = o - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	q = int32(*(*int8)(unsafe.Add(a, uint32(h+p))))
	d = q & 255
	if q < 0 {
		goto f
	}
	F = d
g:
	return F
e:
	return -1
f:
	e = l0 + 380
	if d&192 != 128 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i <= 0 {
		goto a
	}
	j = i - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(h+j))))
	if uint32((b+62)&255) <= 50 {
		goto h
	}
	if base.B2i32(j <= 0)|base.B2i32(-65 < base.I32_extend8_s(b)) != 0 {
		goto a
	}
	u = d & 63
	k = i - 2
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h+k))))
	if uint32((c+32)&255) <= 20 {
		goto i
	}
	if base.B2i32(k <= 0)|base.B2i32(-65 < base.I32_extend8_s(c)) != 0 {
		goto a
	}
	A = i - 3
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	if 4 < uint32((B+16)&255) {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[156]))))
	C = B & 7
	if int32(uint32(J)>>(uint(C)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	D = c<<12&258048 | C<<18
	l = D | (b<<6&4032 | u)
	E = 65534
	if base.B2i32(uint32(l) < 64976)|1|(base.B2i32(l&E != E)|base.B2i32(1114111 < uint32(D)))&base.B2i32(65008 <= uint32(l)) != 0 {
		n = l
		goto c
	}
	g = 1114111
b:
	F = g
	goto g
d:
	g = 65533
	goto b
c:
	g = n
	goto b
j:
	n = 65533
	goto c
a:
	goto j
h:
	if uint32(b) <= 223 {
		goto k
	}
	if uint32(b) <= 239 {
		goto l
	}
	s = b & 7
	t = int32(uint32(d)>>4)&11 + 23198528
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if int32(uint32(G)>>(uint(s)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	g = d&63 | b<<6 - 12288
	goto b
l:
	r = 5
	s = int32(uint32(d)>>(uint(r)%32)) & r
	t = b&15 + 8971421
	goto m
i:
	if uint32(c) <= 239 {
		goto n
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[156]))))
	if int32(uint32(I)>>(uint(c&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	goto d
n:
	v = c & 15
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[157]))))
	if int32(uint32(H)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	f = b<<6&4032 | v<<12 | u
	if base.B2i32(uint32(f) < 64976)|1 != 0 {
		n = f
		goto c
	}
	w = 65535
	x = 65534
	if f&x == x {
		goto o
	}
	y = f
p:
	if uint32(f) < 65008 {
		goto q
	}
	z = y
r:
	g = z
	goto b
o:
	y = w
	goto p
q:
	z = w
	goto r
}
func Fn18087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, h, e, i, j, f, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	g = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if c < 0 {
		m.StepsLeft = b
		return 192
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 4
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+int32(uint32(c)>>(uint(f)%32))&268435454))))
	l = *(*int32)(unsafe.Add(a, uint32(i+k<<(uint(f)%32)+c&31<<2)))
	m.StepsLeft = b
	return l
}
func Fn18133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j, k, l, n, o int32
	_, _, _ = g, i, n
	d = *(*int32)(unsafe.Add(b, uint32(l3)))
	if d <= 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	k = Fn17545(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn17528(m, l0, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	goto c
e:
	m.StepsLeft = a - 1
	i = Fn17528(m, l0, l1+20)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+228)))
	if f != 0 {
		goto f
	}
	c = e + 88
g:
	m.StepsLeft = a - 1
	g = Fn17528(m, l0, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	c = l1 + 20
	goto g
a:
	m.StepsLeft = a
	return
}
func Fn18154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, f, g, j, k, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	if i <= 0 {
		goto a
	}
	h = 0
b:
	m.StepsLeft = a
	return h
a:
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if e != 0 {
		goto c
	}
	f = 1
d:
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	j = Fn18155(m, l0, d, e, c, g, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	h = j
	goto b
c:
	f = d
	goto d
e:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if c|base.B2i32(g == 0) != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = a
	return 0
}
func Fn18237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	m.StepsLeft = a - 1
	d = Fn18236(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l0 != d {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4700(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	c = l1
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 4 {
		goto d
	}
e:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	c = d
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 5
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(c))) = base.F64_convert_i32_s(h)
	goto e
}
func Fn18272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, g, h, i, b, f, d, j, k int32
	_ = j
	e = 0
	g = *(*int32)(unsafe.Add(c, uint32(l3)))
	if e < g {
		b = e
	} else {
		switch l2 {
		case 0:
			i = *(*int32)(unsafe.Add(c, uint32(l1)+4))
			b = i
		case 1:
			h = *(*int32)(unsafe.Add(c, uint32(l1)))
			b = h
		default:
			*(*int32)(unsafe.Add(c, uint32(l3))) = 1
			b = 0
		}
	}
	if b != 0 {
		f = b
	} else {
		f = 9076928
	}
	d = 0
	m.StepsLeft = a - 1
	j = Fn17527(m, l0, f, d, d, d)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn18311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if uint32(c) < 20 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if f != 78 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if g != 114 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
	if h != 109 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+11)))
	if i != 50 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if j == 5 {
		b = 1
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn18324(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, f, o, p, g, c, q, r, e, h, s, i, j, k, t int32
	var u, l int32
	_ = t
	n = m.G0
	d = n + -64
	m.G0 = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn17186(m, d, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	c = Fn18322(m, o, 1, g, g, 11249)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = int32(*(*int16)(unsafe.Add(b, uint32(c)+4)))
	if e&2 != 0 {
		goto c
	}
	h = r
d:
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e < 0 {
		goto e
	}
	i = e >> 5
f:
	m.StepsLeft = a - 1
	j = Fn17135(m, h, i)
	b = m.M
	a = m.StepsLeft
	if uint32(j) <= 1 {
		goto g
	}
	k = j
h:
	m.StepsLeft = a - 1
	t = Fn17192(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = k
i:
	m.G0 = d - -64
	m.StepsLeft = a
	return l
b:
	l = 0
	goto i
a:
	m.StepsLeft = a
	return 0
c:
	h = c + 6
	goto d
e:
	i = s
	goto f
g:
	k = 1
	goto h
}
func Fn18350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, f, g, i, j, k, l, n, o, p, e int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	f = c + 12
	m.StepsLeft = a - 1
	g = Fn17852(m, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < j {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn17732(m, g, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)+52))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	p = Fn17629(m, o, l1)
	b = m.M
	a = m.StepsLeft
	e = base.B2i32(int32(uint32(p^-1)>>31) != 0)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn18379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, f, h, i, j, k, l, n, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = l2 - 4106
	if uint32(e-6) < 4294967292 {
		d = 1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	f = Fn18319(m, e, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < i {
		d = 2
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+84))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = l
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn18427(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, i, j, e, f, k, l, g, h, n, o, p int32
	var d int64
	_, _ = k, n
	m.StepsLeft = c - 1
	a = Fn17078(m, 152)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return a
a:
	m.StepsLeft = c
	return 0
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+20)) = uint8(j)
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = 4294967321
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 55130816
	*(*int32)(unsafe.Add(b, uint32(a))) = 55130676
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 52
	e = *(*int32)(unsafe.Add(b, _consts[158]))
	if e != 0 {
		goto d
	}
	f = 57646380
e:
	m.StepsLeft = c - 1
	k = Fn17688(m, a, f)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[159])))
	if g != 0 {
		goto f
	}
	h = 57646380
g:
	m.StepsLeft = c - 1
	n = Fn17688(m, a, h)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17714(m, a)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	f = e
	goto e
f:
	h = g
	goto g
}
func Fn18459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f <= 0 {
		goto a
	}
	d = l2
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 4294967295
	*(*int32)(unsafe.Add(b, uint32(c))) = 55388512
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+20))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, c, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn18488(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 12
	b = l0 + 60
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	return l0
}
func Fn18506(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c int32
	var d int64
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f == 1 {
		goto a
	}
b:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d
	m.StepsLeft = b
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn17080(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(i)
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn18533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c int32
	var j int64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = l1 - e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f == 1 {
		goto b
	}
	if 15 < uint32(b) {
		c = d
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	c = base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(b<<2))%64))) & 15
a:
	return base.I32_extend8_s(c)
b:
	if b < 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g <= b {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
	return base.I32_extend8_s(i)
}
func Fn18550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, l, d int32
	_ = g
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55390924
	m.StepsLeft = a - 1
	e = Fn18555(m, l0+8)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = 0
	if l0 != l1 {
		goto b
	}
c:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	g = Fn18559(m, e, l1+8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+104))
	if c != 0 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = d
	goto c
d:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto e
}
func Fn18593(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, e, f, h, b, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c+52)))
		return g
	}
	d = -1
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if e < 0 {
		b = d
	} else {
		f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
		if f < 0 {
			b = d
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[160])))
			b = h + f
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[161])))
	return i
}
func Fn18598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, r, s, C, e, f, t, g, h, i, d, u, j, k, D int32
	var l, v, E, w, x, F, n, G, o, p, q, y, H, z, A, I int32
	m.StepsLeft = b - 1
	c = Fn18580(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55393344
	r = c + 12
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	if s == -1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[162])))
	e = C
f:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(f == 0)|base.B2i32(f != t) != 0 {
		j = f
		k = t
		goto a
	}
	g = 8407275
	h = e + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d == 0 {
		j = d
		k = i
		goto a
	}
	u = 1
	if d == i {
		g = g + u
		h = h + u
		goto g
	}
	j = d
	k = i
a:
	if j-k != 0 {
		goto h
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	if l == -1 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 0 {
		goto j
	}
	w = -1
	if l < 0 {
		n = w
		goto b
	}
	x = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if x < 0 {
		n = w
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[160])))
	n = F + x
b:
	G = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[161])))
	o = G
c:
	p = o
	q = r
	y = 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(H)
	z = 1
	A = y - z
	if A != 0 {
		p = p + z
		q = q + 2
		y = A
		goto k
	}
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(I)
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return 0
e:
	e = 9076928
	goto f
h:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return c
i:
	o = 9076928
	goto c
j:
	E = *(*int32)(unsafe.Add(a, uint32(v+52)))
	o = E
	goto c
}
func Fn18643(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var l, b, n, o, p, h, c, q, f, r, i, j, s, t, u, v int32
	var d, g, k, w int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 0 {
		goto d
	}
	h = l1 + 4
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n<<1 + h
	c = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	q = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	f = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if f == 0 {
		goto f
	}
	i = -1
	j = base.B2i32(c == i)
	if j&1|base.B2i32(c < i) != 0 {
		goto a
	}
	if j|1 != 0 {
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1))))
	if s != 0 {
		goto a
	}
	d = c
	g = 8
b:
	if d <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	k = g | -32
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	m.G0 = b + 16
	m.StepsLeft = e
	return
d:
	h = o
	goto e
f:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(r)
	goto c
g:
	if c != -1 {
		d = c
		g = 8
		goto b
	}
	m.StepsLeft = e - 1
	u = Fn17119(m, f)
	a = m.M
	e = m.StepsLeft
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	d = u
	g = v
	goto b
a:
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto c
h:
	k = g&31 | d<<5
	goto i
}
func Fn18668(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, e int32
	c = *(*int32)(unsafe.Add(b, _consts[164]))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, _consts[164])) = 0
	d = *(*int32)(unsafe.Add(b, _consts[165]))
	if d != 0 {
		goto e
	}
b:
	e = 0
	*(*int32)(unsafe.Add(b, _consts[166])) = e
	*(*int32)(unsafe.Add(b, _consts[165])) = e
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	f = Fn17664(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, f)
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
	m.StepsLeft = a - 1
	i = Fn17664(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18675(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_, _, _, _ = c, e, g, i
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55393916
	m.StepsLeft = a - 1
	c = Fn17192(m, l0+652)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17664(m, l0+500)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn17192(m, l0+436)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17664(m, l0+284)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55394012
	m.StepsLeft = a - 1
	Fn18629(m, l0+136)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18629(m, l0+4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18676(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	_, _, _, _ = c, e, g, i
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55393916
	m.StepsLeft = a - 1
	c = Fn17192(m, l0+652)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17664(m, l0+500)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn17192(m, l0+436)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17664(m, l0+284)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55394012
	m.StepsLeft = a - 1
	Fn18629(m, l0+136)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18629(m, l0+4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, l0)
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
func Fn18711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var e, f, i, a, g, j, k, h, l, d int32
	e = 5
	f = *(*int32)(unsafe.Add(c, uint32(l0)+48))
	if f <= 0 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0)))
	a = i
	g = f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(c, uint32(a)))
	if l1 == j {
		goto d
	}
b:
	h = g - 1
	if h != 0 {
		a = a + 12
		g = h
		goto c
	}
	d = e
a:
	m.StepsLeft = b
	return d
e:
	l = *(*int32)(unsafe.Add(c, uint32(a+8)))
	d = l
	goto a
d:
	k = *(*int32)(unsafe.Add(c, uint32(a+4)))
	if k == l2 {
		goto e
	}
	goto b
	goto b
}
func Fn18727(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, l, n, o, p, q int32
	var d int64
	e = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(e)
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	g = Fn18725(m, l0, c, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+8))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, l1, i, j, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn18725(m, l0, c, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn18749(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h, i, j int32
	m.StepsLeft = a - 1
	c = Fn17078(m, 16)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = 55395024
	m.StepsLeft = a - 1
	d = Fn18743(m, c, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g <= 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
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
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return d
}
func Fn18757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, f, j, e, k, d, g, h, l, n int32
	i = m.G0
	c = i - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18756(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 55395072
	j = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn17119(m, e)
	a = m.M
	b = m.StepsLeft
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if d <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	h = g | -32
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	goto c
d:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	goto g
e:
	h = g&31 | d<<5
	goto f
b:
	m.StepsLeft = b
	return
}
func Fn18765(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55395112
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	m.StepsLeft = b - 1
	Fn17093(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn18768(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55395128
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b - 1
	Fn17093(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn18810(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_, _, _, _ = c, e, g, j
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 55395996
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 55395952
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55395900
	m.StepsLeft = a - 1
	c = Fn17192(m, l0+264)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17192(m, l0+184)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn17192(m, l0+120)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17560(m, l0 - -64)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn18589(m, l0+44)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18811(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_, _, _, _ = c, e, g, j
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 55395996
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 55395952
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55395900
	m.StepsLeft = a - 1
	c = Fn17192(m, l0+264)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17192(m, l0+184)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn17192(m, l0+120)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17560(m, l0 - -64)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn18589(m, l0+44)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn18836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, j, k, f, l, d, n, o, p, q, r, s, t int32
	var u, g, v int32
	_ = u
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	p = Fn17158(m, o, f, l1+8)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	r = Fn17158(m, q, f, l1+32)
	a = m.M
	b = m.StepsLeft
	if (p|r)&255 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	u = Fn17158(m, s, t, d+12)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto d
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn18517(m, l1, g, c+12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18909(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h int32
	e = m.G0
	b = e - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn17441(m, 0, 8475232, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 55398016
	m.StepsLeft = a - 1
	Fn17426(m, d, 8475238, b+8, l1)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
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
	Fn17403(m, d)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18981(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	_, _ = h, j
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55399060
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn17093(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+140))
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	h = Fn18961(m, c+72)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn18961(m, c+4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, c)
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
	return
}
func Fn19119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k, l int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+29)))
	if d&128 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+200)))
	m.StepsLeft = a - 1
	Fn19102(m, c, l1, l2, base.B2i32(k == 219), l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, e, 0, 55295)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, h, 57344, 1114111)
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
func Fn19125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c <= 0 {
		goto a
	}
b:
	return
a:
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0)+61)))
	if b <= 0 {
		goto c
	}
	e = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if e < b {
		goto d
	}
	if b != 0 {
		goto e
	}
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+61)))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(g)
	goto b
c:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d)
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, l1, f, b)
	goto f
}
func Fn19126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, e, c, f, g, h, i int32
	b = l2
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d <= 0 {
		goto a
	}
b:
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = int32(*(*int8)(unsafe.Add(a, uint32(c)+71)))
	if b <= f {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
e:
	if b != 0 {
		goto f
	}
g:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+66)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+61)) = uint8(b)
	goto b
c:
	g = int32(*(*int8)(unsafe.Add(a, uint32(c)+70)))
	if g <= b {
		goto e
	}
	goto d
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, h, l1, b)
	goto g
}
func Fn19252(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, i, f, j, k int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto d
	}
e:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto h
	}
b:
	m.StepsLeft = a - 1
	Fn17080(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	d = c - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto g
	}
c:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn17361(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn19291(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var b, c, d, e, a, f, h, i int32
	b = 1536
	if l1&b == b {
		a = 384
	} else {
		if l1&1024 != 0 {
			a = 224
		} else {
			c = 768
			if l1&c == c {
				a = 368
			} else {
				if l1&512 != 0 {
					d = 376
				} else {
					d = 216
				}
				if l1&256 != 0 {
					e = 208
				} else {
					e = d
				}
				a = e
			}
		}
	}
	f = a + l0
	h = *(*int32)(unsafe.Add(g, uint32(f)+4))
	i = *(*int32)(unsafe.Add(g, uint32(f)))
	return h - i
}
func Fn19320(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int64
	var d, e, f, g, h, i, j int32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(d)
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(e)
	f = 23198628
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	m.StepsLeft = b - 1
	Fn17175(m, l0+72)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17175(m, l0+136)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+200)) = uint16(j)
		m.StepsLeft = b
		return l0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn19333(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, c, f, g, l, h, n, d, o, p, q, r, s, t int32
	var u, v, i, w int32
	_ = v
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if j == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	k = m.G0
	e = 16
	c = k - e
	m.G0 = c
	f = 0
	g = l0 + 4
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	h = f - l
	n = m.G0
	d = n - e
	m.G0 = d
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if o == f {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	q = Fn17158(m, p, h, l1+8)
	b = m.M
	a = m.StepsLeft
	r = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	s = Fn17158(m, r, h, l1+32)
	b = m.M
	a = m.StepsLeft
	if (q|s)&255 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	v = Fn17158(m, t, u, d+12)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = d + 16
	i = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if i != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn18515(m, l1, i, c+12)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto e
	}
	m.StepsLeft = a
	return
}
func Fn19398(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	_, _, _, _, _ = c, e, g, i, k
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55423768
	m.StepsLeft = a - 1
	c = Fn17192(m, l0+372)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17192(m, l0+308)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+236)) = 55421848
	m.StepsLeft = a - 1
	g = Fn17192(m, l0+240)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn19403(m, l0+68)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn17192(m, l0+4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn19399(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	_, _, _, _, _ = c, e, g, i, k
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55423768
	m.StepsLeft = a - 1
	c = Fn17192(m, l0+372)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17192(m, l0+308)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+236)) = 55421848
	m.StepsLeft = a - 1
	g = Fn17192(m, l0+240)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn19403(m, l0+68)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn17192(m, l0+4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, l0)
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
func Fn19422(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, e, h, i, f, j int32
	d = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if e == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+68)))
	if h == d&255 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+318)) = uint8(d)
	i = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(i)+68)) = uint8(base.B2i32(d != f))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	Fn19414(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
func Fn19423(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, e, h, i, f, j int32
	d = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if e == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+445)))
	if h == d&255 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+336)) = uint8(d)
	i = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(i)+445)) = uint8(base.B2i32(d != f))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	Fn19414(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
func Fn19468(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, e, i int32
	f = m.G0
	d = f - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if c == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+372)))
	if g == 0 {
		goto b
	}
c:
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+372)) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(c)+376)) = l1
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	m.StepsLeft = a - 1
	Fn19414(m, l0, d+12)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)+376))
	if l1 == h {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return
}
func Fn19508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55356824
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+80))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, c+4)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto d
	}
e:
	goto b
c:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto e
}
func Fn19514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, e, k, f, l, n, g, o, p, c int32
	if l1 != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn19513(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	if e < k {
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	m.StepsLeft = a - 1
	g = m.T0[n].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17591(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	c = 0
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	h = Fn19515(m, l0, l1, l2)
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
}
func Fn19517(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d, h int32
	*(*int32)(unsafe.Add(a, _consts[167])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[168]))
	if c != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[169])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[170]))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 1
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, _consts[168])) = 0
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn17303(m, d)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = 0
	goto d
}
func Fn19609(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var j, g, q, e, h, r, k, i, l, a, n, f, s, o, p, b int32
	j = int32(*(*uint16)(unsafe.Add(d, uint32(l0)+12)))
	g = base.I32_extend16_s(j)
	if j&17 != 0 {
		e = 0
		goto b
	}
	if g&2 != 0 {
		e = l0 + 14
		goto b
	}
	q = *(*int32)(unsafe.Add(d, uint32(l0)+24))
	e = q
b:
	h = e + l1<<1
	r = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	if g < 0 {
		goto c
	}
	k = g >> 5
d:
	i = k - l1
	if i <= 0 {
		b = h
		goto a
	}
	l = 1
	a = h
	n = i + l
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = int32(*(*uint16)(unsafe.Add(d, uint32(a))))
	if 256 <= uint32(f) {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(d, uint32(f)+uint32(_consts[171]))))
	if s&4 == 0 {
		b = a
		goto a
	}
g:
	o = 1
	p = n - o
	if o < p {
		a = a + 2
		n = p
		goto e
	}
	b = h + i<<(uint(l)%32)
a:
	m.StepsLeft = c
	return (b - e) >> 1
c:
	k = r
	goto d
f:
	if uint32((f-8234)&65535) < 65508 {
		b = a
		goto a
	}
	if 24 <= uint32((f-8208)&65535) {
		goto g
	}
	b = a
	goto a
}
func Fn19719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k int32
	_ = i
	m.StepsLeft = a - 1
	c = Fn19712(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < f {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	m.StepsLeft = a - 1
	d = Fn17078(m, 64)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = d
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k | 40
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	i = Fn17186(m, d, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19814(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k, l, n, o int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55430720
	c = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	n = Fn19788(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn17303(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+144))
	m.StepsLeft = a - 1
	Fn17403(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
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
func Fn19815(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k, l, n, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55430720
	c = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	n = Fn19788(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn17303(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+144))
	m.StepsLeft = a - 1
	Fn17403(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, c)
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
func Fn19830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, c, i, j, k, l, n, o, p, q int32
	var r, s int64
	_ = l
	d = *(*int32)(unsafe.Add(b, uint32(l6)))
	if 0 < d {
		goto b
	}
	m.StepsLeft = a - 1
	Fn19698(m, l1, base.I64_extend_i32_s(l2))
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn19700(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn19697(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l3 <= base.I32_wrap_i64(r) {
		goto b
	}
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	j = Fn17677(m, i, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn19694(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn19700(m, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn19697(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if base.I32_wrap_i64(s) < l3 {
		c = o
		goto c
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn19855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k int32
	var d, l int64
	_ = g
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < e {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
b:
	m.StepsLeft = a
	return l0
c:
	c = l0 + 480
	m.StepsLeft = a - 1
	d = Fn19697(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn19704(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < i {
		goto b
	}
	m.StepsLeft = a - 1
	Fn19698(m, c, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn19697(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l == d {
		goto b
	}
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn19882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, i, b, d, j, e, k, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(g+l1<<3)))
	c = l2 + h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if b < 0 {
		d = i
	} else {
		d = b >> 5
	}
	if uint32(c) < uint32(d) {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if b&2 != 0 {
			e = l0 + 14
		} else {
			e = j
		}
		k = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+e))))
		f = k
	} else {
		f = 65535
	}
	return f
}
func Fn19889(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	i = Fn19890(m, l1, g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+48))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, k, l, p+r-1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn19937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d, f, g, h int32
	_ = f
	e = m.G0
	b = e - 16
	m.G0 = b
	if l2 == 2 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1 + 4
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = l1 + 161
	m.StepsLeft = a - 1
	Fn18272(m, l0, b+8, l2, l3)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	d = 0
	m.StepsLeft = a - 1
	f = Fn17527(m, l0, l1+318, d, d, d)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn19940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k, l, n, o, p, q, r, s int32
	_, _ = n, r
	e = m.G0
	c = e - 208
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+40))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn17525(m, c+4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+48))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn19930(m, d, h, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn17523(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 208
		m.StepsLeft = a
		return p
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn19968(m *base.Module, l0 int32) int64 {
	var a int32
	var b, c int64
	a = l0 & 255
	if uint32(a) <= 191 {
		return base.I64_extend_i32_u(a<<8) | (base.I64_extend_i32_u(l0<<16&-16777216) | base.I64_extend_i32_u(l0&-65536)<<32)
	}
	b = base.I64_extend_i32_u(l0 & -256)
	if l0&15 == 1 {
		c = b<<32 | 83887360
	} else {
		c = b
	}
	return c
}
func Fn19972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, s, j, k, t, f, g, u, h, l, b, n, o, p, c int32
	var i, q, v, r int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if j < 0 {
		goto b
	}
	k = j >> 5
c:
	if e != k {
		goto d
	}
	r = -1
e:
	return r
b:
	k = s
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if f < 0 {
		goto f
	}
	g = f >> 5
g:
	if uint32(g) <= uint32(e) {
		c = 65535
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f&2 != 0 {
		goto h
	}
	h = u
i:
	l = h + e<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto j
	}
	if e <= 0 {
		c = b
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l-2))))
	if p&64512 != 55296 {
		c = b
		goto a
	}
	c = b + p<<10 - 56613888
a:
	i = c
k:
	if uint32(i) < 65536 {
		goto l
	}
	q = 2
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = q + v
	r = i
	goto e
f:
	g = t
	goto g
h:
	h = d + 6
	goto i
j:
	n = e + 1
	if n == g {
		c = b
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h+n<<1))))
	if o&64512 != 56320 {
		c = b
		goto a
	}
	i = b<<10 + o - 56613888
	goto k
l:
	q = 1
	goto m
}
func Fn19995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.M
	var b, a, c, d, e, f, g int32
	b = 0
	if l3 != -1 {
		goto a
	}
	a = b
b:
	c = *(*int32)(unsafe.Add(h, uint32(l0)))
	if c < 0 {
		goto c
	}
	if a == c {
		g = 1
		goto d
	}
	d = 0
e:
	e = d
	f = 512
f:
	*(*int32)(unsafe.Add(h, uint32(l0))) = f
	g = e
d:
	return g
a:
	if l3 != 192 {
		d = b
		goto e
	}
	a = 256
	goto b
c:
	e = 1
	f = a
	goto f
}
func Fn20110(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, E, h, F, l, n, o, p, G, q, H, I, r int32
	var i, J, d, e, s, K, j, t, u, L, v, N, w, x, f, g int32
	var y, k, z int32
	var A, O, P int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5032(m, (B-int32(uint32(C^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn18195(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = c + 16
	m.StepsLeft = b - 1
	Fn4409(m, h, l0)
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
	H = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 57648056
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
g:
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
		goto h
	}
i:
	v = 12
	N = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = N
	w = 16
	x = d + w
	if x != i+p {
		d = x
		e = e + w
		goto g
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	goto i
}
func Fn20124(m *base.Module, l0 int32) int32 {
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
	c = Fn5032(m, (C-int32(uint32(D^-1)>>30)&1)<<4 - -64)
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
	Fn4409(m, h, l0)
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
	H = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 57648176
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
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
func Fn20244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, c int32
	var h, d, i float64
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e <= b {
		c = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if f == 0 {
			c = b
		} else {
			h = *(*float64)(unsafe.Add(a, uint32(f+e<<3-8)))
			g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if g == 2 {
				d = h
			} else {
				d = base.F64_sub(h, base.F64_convert_i32_s(l1))
			}
			if g != 0 {
				i = d
			} else {
				i = base.F64_sub(d, base.F64_convert_i32_s(l2))
			}
			*(*float64)(unsafe.Add(a, uint32(l3))) = i
			c = 1
		}
	}
	return c
}
func Fn20258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, i, s, t, u, v, w, d, x, j, y, z, A, B, C int32
	var k, D, l, E, n, e, F, f, o, G, p, H, c, q, I, J int32
	var K, L, g int32
	h = 0
	if l0 == l1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 4
	s = *(*int32)(unsafe.Add(a, uint32(r-i)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u-i)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if t != w {
		g = h
		goto b
	}
	d = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 4
	y = *(*int32)(unsafe.Add(a, uint32(x-j)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A-j)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if z != C {
		c = d
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if k&1 != 0 {
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if l&1 != 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = base.I32_extend16_s(k)
	if n < 0 {
		goto e
	}
	e = n >> 5
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = base.I32_extend16_s(l)
	if f < 0 {
		goto g
	}
	o = f >> 5
h:
	if e != o {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f&2 != 0 {
		goto i
	}
	p = G
j:
	m.StepsLeft = b - 1
	H = Fn17204(m, l0+4, p, e)
	a = m.M
	b = m.StepsLeft
	c = base.B2i32(H != 0)
a:
	q = c
k:
	if q == 0 {
		g = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+44))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto l
	}
	g = base.B2i32(K != 0)
b:
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b
	return 1
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	q = D & 1
	goto k
e:
	e = E
	goto f
g:
	o = F
	goto h
i:
	p = l1 + 10
	goto j
l:
	m.StepsLeft = b
	return 0
}
func Fn20284(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, l, U, V, W, X, Y, Z, u, h, v, n, w, aa, ab, x int32
	var y, ac, z, A, ad, B, c, ae, af, C, d, i, ag, o, p, D int32
	var E, ah, ai, F, G, aj, ak, H, j, I, J, k, al, K, q, L int32
	var N, am, f, e, O, an, ao, ap, P, Q, R, aq, r, ar int32
	var as, s float64
	var at, au, av, aw, ax, t, ay, az, aA, aB, aC, g, S int64
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	if T <= 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l == 0 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	if base.F64_ge(l1, as) == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	m.StepsLeft = b
	return
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	u = base.I32_extend16_s(X + (Y + Z))
	if 0 < u {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq * 1000
	r = R + 4
c:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar * 1000
	goto g
h:
	m.StepsLeft = b
	return
i:
	s = base.F64_floor(base.F64_div(l1, float64(1000)))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	if l2 != 0 {
		goto j
	}
	if 0 < h {
		goto k
	}
	n = base.I32_extend16_s(0 - h)
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if n < w {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	x = ab + base.I32_extend16_s(n-w)<<3
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(x+4))))
	t = aw<<32 | ax
d:
	if base.F64_lt(s, base.F64_convert_i64_s(t)) != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		ac = *(*int32)(unsafe.Add(a, uint32(y)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = ac * 1000
		r = y + 4
		goto c
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	A = z - 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	B = u & 65535
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	d = B
	i = ad + B<<3 - 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d <= 0 {
		goto n
	}
	o = d - 1
	if d <= h {
		goto o
	}
	p = base.I32_extend16_s(o - h)
	if p < C {
		goto p
	}
	D = af + base.I32_extend16_s(p-C)<<3
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(D+4))))
	g = aB<<32 | aC
e:
	E = 0
	if base.B2i32(l2 == 0)|base.B2i32(base.F64_ge(s, base.F64_convert_i64_s(g-86400)) == E) == E {
		goto q
	}
	S = g
r:
	if base.F64_ge(s, base.F64_convert_i64_s(S)) == 0 {
		d = o
		i = i - 8
		goto m
	}
	O = z + o&65535
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ao = *(*int32)(unsafe.Add(a, uint32(c+an<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao * 1000
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = 1
	Q = ap<<(uint(P)%32) | P
s:
	r = c + Q<<2
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(v+4))))
	t = at<<32 | au
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	av = int64(*(*int32)(unsafe.Add(a, uint32(aa+n<<2))))
	t = av
	goto d
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag * 1000
	Q = 1
	goto s
o:
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(i+4))))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	g = ay | az<<32
	goto e
p:
	aA = int64(*(*int32)(unsafe.Add(a, uint32(ae+p<<2))))
	g = aA
	goto e
q:
	if d == 1 {
		goto t
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+A))))
	G = c + F<<3
	aj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 1
	j = aj + ak
	I = F<<(uint(H)%32) | H
u:
	J = *(*int32)(unsafe.Add(a, uint32(c+I<<2)))
	k = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+A+1))))
	K = c + al<<3
	q = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = base.B2i32(J == k) & base.B2i32(q != k)
	N = base.B2i32(q == k) & base.B2i32(J != k)
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	f = q + am
	if j <= f {
		goto v
	}
	if N&0 != 0 {
		goto w
	}
	if L&0 != 0 {
		goto x
	}
	e = f
a:
	S = g + base.I64_extend_i32_s(e)
	goto r
t:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	j = ah + ai
	I = 1
	goto u
v:
	if 0&N != 0 {
		e = j
		goto a
	}
	if 0&L != 0 {
		e = j
		goto a
	}
	e = f
	goto a
w:
	e = f
	goto a
x:
	e = f
	goto a
}
func Fn20285(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, p, ac, ad, ae, af, ag, ah, z, A, q, i, j, B, C, ai int32
	var D, c, aj, ak, E, r, e, k, al, s, t, F, G, am, an, H int32
	var I, ao, ap, J, d, K, L, l, aq, N, u, n, o, ar, f, as int32
	var at, v, O, w, P, Q, au, av, x, R, y, S, T, g, U, aw int32
	var ax, ay, V, W, X, az, Y, aA int32
	var aB, Z float64
	var aC, aD, aE, aF, aG, h, aa int64
	ab = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ab <= 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if p == 0 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	if base.F64_ge(l1, aB) == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, p, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	m.StepsLeft = b
	return
b:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	z = base.I32_extend16_s(af + (ag + ah))
	if 0 < z {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = az * 1000
	Y = X + 4
h:
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aA * 1000
	goto e
f:
	m.StepsLeft = b
	return
g:
	Z = base.F64_floor(base.F64_div(l1, float64(1000)))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	q = 3
	i = l3 & q
	j = l2 & q
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	C = B - 2
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = z & 65535
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	r = 12
	e = D
	k = ai + D<<(uint(q)%32) - 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e <= 0 {
		goto j
	}
	s = e - 1
	if e <= A {
		goto k
	}
	t = base.I32_extend16_s(s - A)
	if t < E {
		goto l
	}
	F = ak + base.I32_extend16_s(t-E)<<3
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(F+4))))
	h = aF<<32 | aG
c:
	G = 0
	if 0|base.B2i32(base.F64_ge(Z, base.F64_convert_i64_s(h-86400)) == G) == G {
		goto m
	}
	aa = h
n:
	if base.F64_ge(Z, base.F64_convert_i64_s(aa)) == 0 {
		e = s
		k = k - 8
		goto i
	}
	U = B + s&65535
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ax = *(*int32)(unsafe.Add(a, uint32(c+aw<<3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax * 1000
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = 1
	W = ay<<(uint(V)%32) | V
o:
	Y = c + W<<2
	goto h
j:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = al * 1000
	W = 1
	goto o
k:
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(k+4))))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	h = aC | aD<<32
	goto c
l:
	aE = int64(*(*int32)(unsafe.Add(a, uint32(aj+t<<2))))
	h = aE
	goto c
m:
	if e == 1 {
		goto p
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+C))))
	I = c + H<<3
	ao = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1
	d = ao + ap
	K = H<<(uint(J)%32) | J
q:
	L = *(*int32)(unsafe.Add(a, uint32(c+K<<2)))
	l = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+C+1))))
	N = c + aq<<3
	u = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = base.B2i32(L == l) & base.B2i32(u != l)
	o = base.B2i32(u == l) & base.B2i32(L != l)
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	f = u + ar
	if d <= f {
		goto r
	}
	au = base.B2i32(i == 1)
	if o&au != 0 {
		goto s
	}
	av = base.B2i32(i == 3)
	if n&av != 0 {
		goto t
	}
	if l3&r == 4 {
		goto u
	}
	x = f
v:
	if o != 0 {
		goto w
	}
	R = x
x:
	if i == 3 {
		goto y
	}
	y = x
z:
	if n != 0 {
		goto A
	}
	S = y
B:
	if i == 1 {
		goto C
	}
	T = y
D:
	g = T
a:
	aa = h + base.I64_extend_i32_s(g)
	goto n
p:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	d = am + an
	K = 1
	goto q
r:
	as = base.B2i32(j == 1)
	if as&o != 0 {
		g = d
		goto a
	}
	at = base.B2i32(j == 3)
	if at&n != 0 {
		g = d
		goto a
	}
	if l2&r == r {
		goto E
	}
	v = f
F:
	if o != 0 {
		goto G
	}
	O = v
H:
	if j == 3 {
		goto I
	}
	w = v
J:
	if n != 0 {
		goto K
	}
	P = w
L:
	if j == 1 {
		goto M
	}
	Q = w
N:
	g = Q
	goto a
E:
	v = d
	goto F
G:
	O = f
	goto H
I:
	w = O
	goto J
K:
	P = f
	goto L
M:
	Q = P
	goto N
s:
	g = f
	goto a
t:
	g = f
	goto a
u:
	x = d
	goto v
w:
	R = d
	goto x
y:
	y = R
	goto z
A:
	S = d
	goto B
C:
	T = S
	goto D
}
func Fn20299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn20297(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn17175(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	Fn17185(m, l1, 1, c+12, -1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	if g <= 0 {
		goto e
	}
	goto b
	goto b
}
func Fn20364(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, _consts[172]))
	if d != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[174]))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[175])) = 0
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b - 1
	Fn17303(m, d)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, _consts[172])) = 0
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = 0
	goto d
}
func Fn20492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, l, n, o, d, p, q, r, s, e int32
	_ = l
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 0 {
		goto d
	}
	e = 0
e:
	m.StepsLeft = b
	return e
d:
	c = 57648556
	g = *(*int32)(unsafe.Add(a, _consts[176]))
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[176]))
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if i == 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[176]))
	if k != 0 {
		goto a
	}
	l = 57644176
	n = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = c
	*(*int32)(unsafe.Add(a, _consts[177])) = n
	*(*int32)(unsafe.Add(a, _consts[176])) = c
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1248))
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn17078(m, 264)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if d == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	q = Fn20357(m, d, l0+320)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1248)) = q
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1248))
	e = s
	goto e
f:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(j)
	goto g
c:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
}
func Fn20505(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, f, j, g, k, l, n, o, p, d int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn20506(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn20507(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn24764(m, 57648584)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+48))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn20540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e <= 0 {
		goto a
	}
	d = 2147483647
b:
	return d
a:
	if 0 <= l1 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 2147483647
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(g+l1<<2)))
	if b == -2147483391 {
		goto f
	}
	c = b >> 16
g:
	d = c
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < f {
		goto e
	}
	goto d
f:
	c = -1
	goto g
}
func Fn20575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var j, a, b, e, k, f, l, d, n, g, h, i, o int32
	var p int64
	j = m.G0
	a = j - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	if 12 <= uint32(l2) {
		b = 12
		e = a + b
		if 0 <= l2 {
			k = base.I32_div_s(l2, b)
			d = k
		} else {
			f = 1
			l = base.I32_div_s(l2+f, b)
			d = l - f
		}
		if e != 0 {
			*(*int32)(unsafe.Add(c, uint32(e))) = l2 - b*d
		} else {
		}
		n = *(*int32)(unsafe.Add(c, uint32(a)+12))
		g = d + l1
		h = n
	} else {
		g = l1
		h = l2
	}
	p = base.I64_rem_s(base.I64_extend_i32_s(g)*25+11, int64(33))
	if 7 < p {
		i = 55447724
	} else {
		i = 55447712
	}
	o = int32(*(*int8)(unsafe.Add(c, uint32(h+i))))
	m.G0 = a + 16
	return o
}
func Fn20605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, d, e, f, i, j, k, l, n, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	d = 12
	e = l1 * d
	f = b + d
	m.StepsLeft = a - 1
	i = Fn20601(m, e, f)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn20601(m, e-12, f)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.G0 = b + 16
	if 0 < n {
		goto b
	}
	g = i - k
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	g = 355
	goto c
}
func Fn20630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	j := m.M
	var g, a, b, c, h, d, i, e, f int32
	if uint32(l1-1601) <= 4294966994 {
		goto a
	}
	i = *(*int32)(unsafe.Add(j, uint32(l1<<2)+uint32(_consts[178])))
	if int32(uint32(i)>>(uint(11-l2)%32))&1 != 0 {
		goto b
	}
	e = 29
c:
	f = e
d:
	return f
a:
	g = base.I32_rem_s(l2+1, int32(2))
	a = g + 29
	if l2 != 11 {
		f = a
		goto d
	}
	b = 30
	c = 11
	h = base.I32_rem_s(l1*c+14, b)
	if h < c {
		goto e
	}
	d = a
f:
	return d
e:
	d = b
	goto f
b:
	e = 30
	goto c
}
func Fn20691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, i, j, e, k, l, n, o, c int32
	m.StepsLeft = a - 1
	f = Fn20784(m, l0, 22, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d < h {
		c = d
		goto b
	}
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn20815(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	i = Fn20784(m, l0, 2, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e < k {
		c = e
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[179])))
	m.StepsLeft = a
	return l
}
func Fn20826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, e, h, i, j, f, k, l, n int32
	var o, p int64
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	e = c + 12
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+156))
	m.StepsLeft = a - 1
	o = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1+1, d, d, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+156))
	m.StepsLeft = a - 1
	p = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, f, f, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return base.I32_wrap_i64(o - p)
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn20846(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, e, f, g int32
	var h, i float64
	m.StepsLeft = c - 1
	b = Fn20770(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55460912
	h = *(*float64)(unsafe.Add(a, uint32(l1)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l1)+624))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = e
	i = *(*float64)(unsafe.Add(a, uint32(l1)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+644)))
	*(*uint16)(unsafe.Add(a, uint32(b)+644)) = uint16(g)
	m.StepsLeft = c
	return b
}
func Fn20854(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var b, c, d, e, a int32
	b = l1 & 3
	c = *(*int32)(unsafe.Add(f, uint32(l0)+640))
	if b|base.B2i32(l1 < c) == 0 {
		goto c
	}
	if b|base.B2i32(c <= l1) != 0 {
		a = 365
		goto a
	}
b:
	a = 366
a:
	return a
c:
	d = base.I32_rem_s(l1, int32(100))
	if d != 0 {
		goto b
	}
	e = base.I32_rem_s(l1, int32(400))
	if e == 0 {
		goto b
	}
	a = 365
	goto a
}
func Fn20856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, c, e, f, a, g int32
	b = l2 & 3
	c = *(*int32)(unsafe.Add(d, uint32(l0)+640))
	if b|base.B2i32(l2 < c) == 0 {
		goto c
	}
	if b|base.B2i32(c <= l2) != 0 {
		a = 55461220
		goto a
	}
b:
	a = 55461208
a:
	g = int32(*(*int8)(unsafe.Add(d, uint32(a+l1))))
	return g
c:
	e = base.I32_rem_s(l2, int32(100))
	if e != 0 {
		goto b
	}
	f = base.I32_rem_s(l2, int32(400))
	if f == 0 {
		goto b
	}
	a = 55461220
	goto a
}
func Fn20900(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, e, l, n, o int32
	_ = i
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	i = Fn17192(m, d+24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20938(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k, l, n, o int32
	_, _ = h, n
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55464988
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	h = Fn17192(m, l0+72)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	n = Fn17192(m, l0+4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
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
a:
	m.StepsLeft = a
	return 0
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
func Fn20939(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k, l, n, o, p int32
	_, _ = h, n
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55464988
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	h = Fn17192(m, l0+72)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	n = Fn17192(m, l0+4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
func Fn21036(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, e, f, g, i, j, k, l, n, o, p, q int32
	_, _ = k, p
	d = l1
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	if e != 0 {
		goto b
	}
c:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = c + 12
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+108))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, d, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+108))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1, d, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*uint8)(unsafe.Add(b, uint32(e)+240)) = uint8(d)
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn21045(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, h, d, i, j, e, k, l int32
	_, _ = i, k
	m.StepsLeft = a - 1
	b = Fn17078(m, 280)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
c:
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(b)+8)) = uint8(g)
	*(*int32)(unsafe.Add(c, uint32(b))) = 55467612
	h = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = h
	d = 12
	m.StepsLeft = a - 1
	i = Fn17528(m, b+d, l0+d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = 55467196
	e = 216
	m.StepsLeft = a - 1
	k = Fn17186(m, b+e, l0+e)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, c, e, f, g, h, k, l, n int32
	i = m.G0
	d = i - 80
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if j != l2 {
		c = l0 + 524
		e = 0
		*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+95)) = e
		f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
		if f&1 != 0 {
			g = 2
		} else {
			g = f & 30
		}
		*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+528)) = l2
	} else {
	}
	if l3 != 0 {
		h = l3
	} else {
		h = d + 8
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+44))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, h, l4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = d + 80
	m.StepsLeft = b
	return
}
func Fn21089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+92))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l3, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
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
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn18558(m, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 4
	goto c
}
func Fn21102(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i, j, k int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	m.StepsLeft = a - 1
	Fn18195(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn17094(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4616(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn4984(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	goto i
}
func Fn21118(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, d, j, c, e, k, l, n, o, p, f int32
	m.StepsLeft = a - 1
	Fn18195(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn18195(m, d-16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d-8)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+64))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8532651, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 2
	goto e
}
func Fn21119(m *base.Module, l0 int32) int32 {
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
	c = Fn5032(m, (C-int32(uint32(D^-1)>>30)&1)<<4 - -64)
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
	Fn4409(m, h, l0)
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
	H = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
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
func Fn21156(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, c, F, h, G, l, n, o, p, H, q, I, J, r, i int32
	var K, d, e, s, L, j, t, u, N, v, O, w, x, f, g, y int32
	var k, z, A, B int32
	var C, P, Q int64
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5032(m, (D-int32(uint32(E^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	h = c + 16
	m.StepsLeft = b - 1
	Fn4409(m, h, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if H&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(I+q)))
	r = J
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K != 1 {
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
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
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
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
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
	L = *(*int32)(unsafe.Add(a, uint32(d+s)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	O = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = O
	w = 16
	x = d + w
	if x != i+p {
		d = x
		e = e + w
		goto i
	}
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	goto k
g:
	A = c
	goto h
}
func Fn21242(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, E, i, F, n, o, p, q, G, r, H, I, s int32
	var j, J, d, e, t, K, k, u, v, L, w, N, x, y, f, g int32
	var z, l, A int32
	var h, O, P int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5032(m, (B-int32(uint32(C^-1)>>30)&1)<<4+80)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn21101(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = c + 32
	m.StepsLeft = b - 1
	Fn4409(m, i, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = c + 64
	q = o << 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if G&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+r)))
	s = I
d:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 1 {
		goto e
	}
	f = j
	g = p
	z = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	l = 16
	A = z - l
	if A != 0 {
		f = f + l
		g = g + l
		z = A
		goto f
	}
b:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	s = l0 + 32
	goto d
e:
	d = j
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	K = *(*int32)(unsafe.Add(a, uint32(d+t)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	N = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = N
	x = 16
	y = d + x
	if y != j+q {
		d = y
		e = e + x
		goto g
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	goto i
}
func Fn21310(m *base.Module, l0 int32) int32 {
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
	c = Fn5032(m, (C-int32(uint32(D^-1)>>30)&1)<<4 - -64)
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
	Fn4409(m, h, l0)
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
	H = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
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
func Fn21370(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g int32
	var h, i int64
	_ = f
	m.StepsLeft = a - 1
	c = Fn17078(m, 92)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 55477832
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 55477800
	*(*int32)(unsafe.Add(b, uint32(c))) = 55477736
	d = 12
	m.StepsLeft = a - 1
	f = Fn17186(m, c+d, l0+d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(l0)+76))
	*(*int64)(unsafe.Add(b, uint32(c)+76)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l0)+84))
	*(*int64)(unsafe.Add(b, uint32(c)+84)) = i
	goto c
}
func Fn21375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, k, l, e, n, q, f, g, r, h, c, o, d, i, s, j int32
	var t, u, v, w, x int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if k < 0 {
		goto c
	}
	l = k >> 5
d:
	if l == 0 {
		goto e
	}
	e = l0 + 12
	n = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if f < n {
		goto f
	}
	g = f >> 5
g:
	if uint32(g) <= uint32(n) {
		d = 65535
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f&2 != 0 {
		goto h
	}
	h = r
i:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(h+0))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto j
	}
	d = c
a:
	i = d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	j = Fn21347(m, s, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b
	return w
c:
	l = p
	goto d
e:
	m.StepsLeft = b
	return 1
f:
	g = q
	goto g
h:
	h = l0 + 18
	goto i
j:
	if 1 == g {
		d = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if o&64512 != 56320 {
		d = c
		goto a
	}
	i = c<<10 + o - 56613888
	goto k
b:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return base.B2i32(l1 == i&255)
}
func Fn21376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, k, l, e, n, q, f, g, r, h, c, o, d, i, s, j int32
	var t, u, v, w, x int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if k < 0 {
		goto c
	}
	l = k >> 5
d:
	if l == 0 {
		goto e
	}
	e = l0 + 8
	n = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if f < n {
		goto f
	}
	g = f >> 5
g:
	if uint32(g) <= uint32(n) {
		d = 65535
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f&2 != 0 {
		goto h
	}
	h = r
i:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(h+0))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto j
	}
	d = c
a:
	i = d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	j = Fn21347(m, s, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b
	return w
c:
	l = p
	goto d
e:
	m.StepsLeft = b
	return 1
f:
	g = q
	goto g
h:
	h = l0 + 14
	goto i
j:
	if 1 == g {
		d = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if o&64512 != 56320 {
		d = c
		goto a
	}
	i = c<<10 + o - 56613888
	goto k
b:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return base.B2i32(l1 == i&255)
}
func Fn21403(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, d, i, j, k, l int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55478116
	e = l0 - 4
	*(*int32)(unsafe.Add(b, uint32(e))) = 55478068
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto e
	}
a:
	m.StepsLeft = a - 1
	Fn17093(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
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
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21404(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, h, i, j, e, k, l, n, o int32
	m.StepsLeft = b - 1
	c = Fn17078(m, 16)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55478116
	*(*int32)(unsafe.Add(a, uint32(c))) = 55478068
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	goto c
}
func Fn21449(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, k, f, l, e, g, h, i, n, o, p, q int32
	_ = o
	j = m.G0
	d = j - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 55478876
	c = d + 16
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn17119(m, f)
	a = m.M
	b = m.StepsLeft
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	h = g | -32
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
e:
	m.StepsLeft = b - 1
	i = Fn21518(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = 55478904
	m.G0 = d + 80
	m.StepsLeft = b
	return i
b:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	goto e
c:
	h = g&31 | e<<5
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn21476(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d, j, k, l, n, o, p int32
	_ = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55479928
	m.StepsLeft = a - 1
	e = Fn17192(m, l0+84)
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
	n = Fn21519(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, n)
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
func Fn21542(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, k, l, n, o, p, e, q, r, s, f, t int32
	var u, g int32
	_ = o
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 57650356
	i = *(*int32)(unsafe.Add(a, _consts[180]))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[180]))
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if k == 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[180]))
	if n != 0 {
		goto a
	}
	o = 57644176
	p = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = d
	*(*int32)(unsafe.Add(a, _consts[181])) = p
	*(*int32)(unsafe.Add(a, _consts[180])) = d
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = *(*int32)(unsafe.Add(a, _consts[182]))
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn21535(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q == 0 {
		g = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[182]))
	f = s
g:
	t = *(*int32)(unsafe.Add(a, uint32(f)+140))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	g = u
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(l)
	goto c
d:
	f = e
	goto g
e:
	m.StepsLeft = b
	return 0
}
func Fn21599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b, f, g, h, i, j int32
	_ = f
	e = m.G0
	d = 112
	b = e - d
	m.G0 = b
	base.MemoryFill(m, b, int32(0), d)
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(c, uint32(b))) = 878368812
	m.StepsLeft = a - 1
	f = Fn19709(m, b, l1, base.I64_extend_i32_s(l2), l3)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)))
	i = *(*int32)(unsafe.Add(c, uint32(h)+32))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, l0, b, l3)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 112
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn21629(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, e, b, i, f, j, k, l, g int32
	h = m.G0
	d = h - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if e == 0 {
		goto a
	}
	g = e
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return g
a:
	m.StepsLeft = c - 1
	b = Fn17078(m, 24)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 55484772
		f = 0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 55426940
		*(*int32)(unsafe.Add(a, uint32(b))) = 55427148
		j = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+484)) = b
		k = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+484))
		g = l
		goto b
	}
	m.StepsLeft = c
	return 0
}
func Fn21670(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, i, c, e, j, k, l, n, o int32
	m.StepsLeft = a - 1
	Fn18195(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn18195(m, d-40)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d-32)))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+56))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = n
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8532916, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn21680(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, i, c, e, j, k, l, n, o int32
	m.StepsLeft = a - 1
	Fn18195(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn18195(m, d-40)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d-32)))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+76))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = n
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8532916, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn21683(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, d, e, j, k int32
	m.StepsLeft = a - 1
	Fn18195(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn18195(m, c-40)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c-32)))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+480))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8532916, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn21685(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, c, F, n, h, G, o, p, q, r, H, s, I, J, t int32
	var i, K, d, e, u, L, j, v, w, N, x, O, y, z, f, g int32
	var A, k, B, C, l int32
	var P, Q int64
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5032(m, (D-int32(uint32(E^-1)>>30)&1)<<4+88)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 40
	base.MemoryFill(m, c, int32(0), n)
	h = c + n
	m.StepsLeft = b - 1
	Fn4409(m, h, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == o {
		goto b
	}
	q = c + 72
	r = p << 4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if H&2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if s == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(I+s)))
	t = J
d:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K != 1 {
		goto e
	}
	f = i
	g = q
	A = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	k = 16
	B = A - k
	if B != 0 {
		f = f + k
		g = g + k
		A = B
		goto f
	}
b:
	if c != 0 {
		goto g
	}
	C = 57650876
h:
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	t = l0 + 32
	goto d
e:
	d = i
	e = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	L = *(*int32)(unsafe.Add(a, uint32(d+u)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = w
	*(*int32)(unsafe.Add(a, uint32(e+u))) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if w&65280 != 0 {
		goto j
	}
k:
	x = 12
	O = *(*int32)(unsafe.Add(a, uint32(d+x)))
	*(*int32)(unsafe.Add(a, uint32(e+x))) = O
	y = 16
	z = d + y
	if z != i+r {
		d = z
		e = e + y
		goto i
	}
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	goto k
g:
	C = c
	goto h
}
func Fn21878(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, f, g, c, h int32
	var i, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = g
	d = 1
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(c) < uint32(f) {
			h = int32(*(*int8)(unsafe.Add(a, uint32(c))))
			c = c + 1
			d = d + base.I64_extend_i32_u(base.B2i32(-65 < h))
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = d
	m.StepsLeft = b
	return
}
func Fn21950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var c, e, b, f, d, g, h int32
	c = l2
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c <= b {
		goto d
	}
	f = b + (c - 1)
	d = int32(uint32(f) >> 1)
	g = int32(*(*uint16)(unsafe.Add(i, uint32(l1+f&-2))))
	if l0 < g {
		goto e
	}
	if uint32(l0) <= uint32(g) {
		h = d
		goto a
	}
	b = d + 1
	goto c
f:
	m.StepsLeft = a
	return h
a:
	goto f
d:
	h = -1
	goto a
e:
	c = d
	e = b
	goto b
}
func Fn21970(m *base.Module, l0 int32) int32 {
	var b, a, c, d int32
	if 28 <= l0 {
		a = l0 + 8244
	} else {
		if 21 <= l0 {
			a = l0 + 8624
		} else {
			if l0 < 0 {
				b = 10716
			} else {
				b = 8634
			}
			a = b + l0
		}
	}
	c = 94
	d = base.I32_div_s(a, c)
	return d<<8 + 8448 | (a - d*c + 33)
}
func Fn22055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, c, e, f, g int32
	a = l3
	c = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 == c {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(d, uint32(a))))
	if e <= l0 {
		goto d
	}
b:
	a = a + 6
	c = c + 1
	goto c
a:
	m.StepsLeft = b
	return base.B2i32(uint32(c) < uint32(l2))
e:
	g = int32(*(*uint16)(unsafe.Add(d, uint32(a+4))))
	*(*int32)(unsafe.Add(d, uint32(l1))) = g + (l0 - e)
	goto a
d:
	f = int32(*(*uint16)(unsafe.Add(d, uint32(a+2))))
	if uint32(l0) <= uint32(f) {
		goto e
	}
	goto b
	goto b
}
func Fn22160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, i, j, f int32
	c = int32(uint32(l0)>>16) ^ l0
	g = base.I32_rem_u_s(c*73244475, l2)
	a = int32(*(*int16)(unsafe.Add(b, uint32(l1+g<<1))))
	if a <= 0 {
		d = 0 - a
	} else {
		h = base.I32_rem_u_s((a^c)*73244475, l4)
		d = h
	}
	e = l3 + d<<3
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if l0 == i {
		j = *(*int32)(unsafe.Add(b, uint32(e)+4))
		f = j
	} else {
		f = -1
	}
	return f
}
func Fn22169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, i, e, j, o, p, N, w, f, q, k, x, y, z, A, B int32
	var C, c, r, g, l, s, t, O, D, h, u, n, E, F, G, H int32
	var I, J, d, K, L int32
	v = 0
	m.StepsLeft = a - 1
	i = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	if i != -1 {
		goto e
	}
	f = l1
	q = 0
	k = v
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if x == 0 {
		c = k
		goto a
	}
	if q == 0 {
		goto g
	}
	A = q
	B = k
h:
	C = 1
	f = f + C
	q = A - C
	k = B
	goto f
i:
	r = 0
	if i != -1 {
		goto j
	}
	h = l1
	u = 0
	n = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == 0 {
		d = n
		goto b
	}
	if u == 0 {
		goto l
	}
	H = u
	I = n
m:
	J = 1
	h = h + J
	u = H - J
	n = I
	goto k
a:
	goto i
c:
	c = 0
	goto a
e:
	e = l1
	j = i
	o = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		c = o
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn22180(m, e, l0)
	b = m.M
	a = m.StepsLeft
	if uint32(j) < uint32(p) {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if N == 92 {
		goto o
	}
	w = o
p:
	e = e + p
	j = j - p
	o = w
	goto n
o:
	w = e
	goto p
g:
	m.StepsLeft = a - 1
	y = Fn22180(m, f, l0)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto c
	}
	if 92 == x {
		goto q
	}
	z = k
r:
	A = y
	B = z
	goto h
q:
	z = f
	goto r
s:
	K = 0
	if base.B2i32(c == r)|base.B2i32(d == K) == K {
		goto t
	}
	if c != 0 {
		goto u
	}
	if d != 0 {
		goto v
	}
	L = l1
w:
	m.StepsLeft = a
	return L
b:
	goto s
d:
	d = 0
	goto b
j:
	g = l1
	l = i
	s = r
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		d = s
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn22180(m, g, l0)
	b = m.M
	a = m.StepsLeft
	if uint32(l) < uint32(t) {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if O == 47 {
		goto y
	}
	D = s
z:
	g = g + t
	l = l - t
	s = D
	goto x
y:
	D = g
	goto z
l:
	m.StepsLeft = a - 1
	F = Fn22180(m, h, l0)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto d
	}
	if 47 == E {
		goto A
	}
	G = n
B:
	H = F
	I = G
	goto m
A:
	G = h
	goto B
t:
	if !(uint32(d) < uint32(c)) {
		m.StepsLeft = a
		return d + 1
	}
	m.StepsLeft = a
	return c + 1
u:
	m.StepsLeft = a
	return c + 1
v:
	L = d + 1
	goto w
}
func Fn22171(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i int32
	var j int64
	_ = h
	c = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[184])) = c
	d = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, _consts[186])) = d
	j = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, _consts[188])) = j
	*(*int32)(unsafe.Add(a, _consts[189])) = 0
	m.StepsLeft = b - 1
	Fn22172(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[183]))
	g = *(*int32)(unsafe.Add(a, _consts[190]))
	m.StepsLeft = b - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn22224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = i
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	e = *(*int32)(unsafe.Add(b, _consts[191]))
	f = *(*int32)(unsafe.Add(b, _consts[188]))
	m.StepsLeft = a - 1
	g = Fn22142(m, l0, l1, l3, l2, e, f, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	i = 57651036
	j = *(*int32)(unsafe.Add(b, _consts[189]))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[189])) = j + k
	m.G0 = c + 16
	m.StepsLeft = a
	return g
}
func Fn22256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var e, a, f, d, g, h int32
	e = l1 + l2<<2
	a = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a) < uint32(e) {
		goto c
	}
d:
	m.StepsLeft = b
	return base.B2i32(uint32(a) < uint32(e))
a:
	a = a + 16
	goto b
c:
	f = *(*int32)(unsafe.Add(c, uint32(a+8)))
	d = l0 - f
	g = *(*int32)(unsafe.Add(c, uint32(a)))
	if uint32(d) < uint32(g) {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(a+4)))
	if uint32(h) < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l3))) = d
	goto d
}
func Fn22289(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn728(m, g, 8389957, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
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
	d = 2
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	l = Fn22290(m, 0, j, k, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	e = d
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto c
d:
	e = 3
	goto e
}
func Fn22298(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j, k int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn728(m, e, 8389582, a)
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
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(a)+12))
	j = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn22299(m, 0, h, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, O, P, B, Q, o, c, d, p, R, C, g, q, S, T, h int32
	var r, U, V, e, s, t, D, W, X, u, v, E, Y, Z, w, i int32
	var F, aa, ab, G, ac, ad, j, f, x, ae, H, k, y, af, ag, l int32
	var z, ah, ai, n, aj, I, ak, al, J, K, L, N int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if A == -1 {
		goto i
	}
	B = A
j:
	Q = *(*int32)(unsafe.Add(b, _consts[0]))
	o = Q + B*12 + 4
	c = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(d) < uint32(c) {
		goto k
	}
	p = d
l:
	R = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	C = R & 4
	if C != 0 {
		goto m
	}
	h = d
	r = d*24 + 8
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == p {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U+r))))
	if V != 0 {
		e = h
		goto b
	}
	h = h + 1
	r = r + 24
	goto n
i:
	m.StepsLeft = a - 1
	Fn22306(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		B = P
		goto j
	}
o:
	m.StepsLeft = a
	return 0
c:
	i = l0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if F&33554432 != 0 {
		goto q
	}
	if F&16777216 != 0 {
		goto r
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	G = base.B2i32(ab == 8)
s:
	if G != 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(f) < uint32(j) {
		goto u
	}
	x = f
v:
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	H = ae & 4
	if H == 0 {
		goto w
	}
	l = f
	z = f<<4 | 8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == x {
		goto d
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+z))))
	if ai != 0 {
		n = l
		goto e
	}
	l = l + 1
	z = z + 16
	goto x
k:
	p = c
	goto l
a:
	goto c
b:
	if uint32(c) <= uint32(e) {
		goto a
	}
	if C != 0 {
		goto y
	}
	u = e
	v = e*24 + 32
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == c-1 {
		goto f
	}
	E = u + 1
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y+v))))
	if Z == 0 {
		u = E
		v = v + 24
		goto z
	}
	w = E
g:
	*(*int32)(unsafe.Add(b, uint32(o))) = w
	goto c
m:
	g = d
	q = d<<4 | 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == p {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S+q))))
	if T != 0 {
		e = g
		goto b
	}
	g = g + 1
	q = q + 16
	goto A
f:
	w = c
	goto g
y:
	s = e
	t = e<<4 + 24
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == c-1 {
		goto f
	}
	D = s + 1
	W = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W+t))))
	if X == 0 {
		s = D
		t = t + 16
		goto B
	}
	w = D
	goto g
q:
	aa = *(*int32)(unsafe.Add(b, uint32(i)))
	i = aa - 56
	goto p
r:
	G = 1
	goto s
t:
	m.StepsLeft = a - 1
	ac = Fn22307(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto o
	}
	m.StepsLeft = a
	return ac
h:
	if L == 3 {
		goto C
	}
	N = 0
D:
	m.StepsLeft = a
	return N
u:
	x = j
	goto v
d:
	L = 3
	goto h
e:
	aj = base.B2i32(uint32(j) <= uint32(n))
	if uint32(j) <= uint32(n) {
		goto E
	}
	I = 2
F:
	if aj|H != 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(b, uint32(ak+n*24)+20))
	if al != 0 {
		goto H
	}
	J = 2
I:
	K = J
J:
	L = K
	goto h
w:
	k = f
	y = f*24 + 8
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == x {
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af+y))))
	if ag != 0 {
		n = k
		goto e
	}
	k = k + 1
	y = y + 24
	goto K
E:
	I = 3
	goto F
G:
	K = I
	goto J
H:
	J = 1
	goto I
C:
	N = -1
	goto D
}
func Fn22339(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, y, q, r, z, A, s, B, j, d, k, C, t, u int32
	var g, l, D, E, v, h, n, F, G, i, w, H, x, f, I, J int32
	var K, e int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = o - 56
	m.StepsLeft = b - 1
	c = Fn22292(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = o - 36
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto d
	}
	s = r
e:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(B+s*12+4)))
	if uint32(d) < uint32(j) {
		goto f
	}
	k = d
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = C & 4
	if t != 0 {
		goto h
	}
	v = 1
	h = d
	n = d*24 + 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == k {
		e = v
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+n))))
	if G != 0 {
		i = h
		w = v
		goto c
	}
	h = h + 1
	n = n + 24
	goto i
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn22306(m, c, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	s = A
	goto e
j:
	m.StepsLeft = b
	return
f:
	k = j
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto j
c:
	if uint32(j) <= uint32(i) {
		e = w
		goto a
	}
	if t != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = H + i*24
	f = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if f != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
m:
	e = 4
	goto a
h:
	u = 1
	g = d
	l = d<<4 | 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == k {
		e = u
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+l))))
	if E != 0 {
		i = g
		w = u
		goto c
	}
	g = g + 1
	l = l + 16
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if I&64 == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn22349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, c, g, h, i, j, k, l int32
	d = 1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if f&d != 0 {
		goto c
	}
	switch l1 - 1 {
	case 0:
		e = d
		goto b
	default:
	case 2, 3:
		goto d
	}
c:
	m.StepsLeft = a - 1
	k = Fn4492(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	c = Fn22292(m, l0-56)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = j + 1
	m.StepsLeft = a
	return c
d:
	e = 0
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	h = Fn4586(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
}
func Fn22358(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, f, g, i, n, o, p, q, j, e, h, r, d, s, t int32
	var k, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0-36)))
	if c != -1 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	if d == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	k = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4618(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn4413(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4700(m, l0-56)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + c*12
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4294967293 < uint32(g-1) {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if i == 255 {
		goto c
	}
	n = i - 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(n)
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c != o {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p-1 == c {
		goto i
	}
j:
	goto f
g:
	m.StepsLeft = b - 1
	Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 12
	e = c
	h = q + c*j - j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		goto d
	}
	e = e - 1
	h = h - 12
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	goto j
d:
	goto l
b:
	m.StepsLeft = b
	return
}
func Fn22360(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, c, x, o, p, y, z, q, A, e, d, i, B, r, f int32
	var j, C, D, g, k, E, F, h, G, s, H, I, t, u, v, w int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	n = l - 56
	m.StepsLeft = a - 1
	c = Fn22292(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = l - 36
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p == -1 {
		goto e
	}
	q = p
f:
	A = *(*int32)(unsafe.Add(b, _consts[0]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(A+q*12+4)))
	if uint32(d) < uint32(e) {
		goto g
	}
	i = d
h:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = B & 4
	if r == 0 {
		goto i
	}
	g = d
	k = d<<4 | 8
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == i {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E+k))))
	if F != 0 {
		h = g
		goto c
	}
	g = g + 1
	k = k + 16
	goto j
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn22306(m, c, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(o)))
	q = z
	goto f
d:
	if v == 3 {
		goto k
	}
	w = 0
l:
	m.StepsLeft = a
	return w
g:
	i = e
	goto h
b:
	v = 3
	goto d
c:
	G = base.B2i32(uint32(e) <= uint32(h))
	if uint32(e) <= uint32(h) {
		goto m
	}
	s = 2
n:
	if G|r != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+16))
	I = *(*int32)(unsafe.Add(b, uint32(H+h*24)+20))
	if I != 0 {
		goto p
	}
	t = 2
q:
	u = t
r:
	v = u
	goto d
i:
	f = d
	j = d*24 + 8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == i {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+16))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C+j))))
	if D != 0 {
		h = f
		goto c
	}
	f = f + 1
	j = j + 24
	goto s
m:
	s = 3
	goto n
o:
	u = s
	goto r
p:
	t = 1
	goto q
k:
	w = -1
	goto l
}
func Fn22362(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, y, q, r, z, A, s, B, j, d, k, C, t, u int32
	var g, l, D, E, v, h, n, F, G, i, w, H, x, f, I, J int32
	var K, e int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = o - 56
	m.StepsLeft = b - 1
	c = Fn22292(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = o - 36
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto d
	}
	s = r
e:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(B+s*12+4)))
	if uint32(d) < uint32(j) {
		goto f
	}
	k = d
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = C & 4
	if t != 0 {
		goto h
	}
	v = 1
	h = d
	n = d*24 + 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == k {
		e = v
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+n))))
	if G != 0 {
		i = h
		w = v
		goto c
	}
	h = h + 1
	n = n + 24
	goto i
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn22306(m, c, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	s = A
	goto e
j:
	m.StepsLeft = b
	return
f:
	k = j
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto j
c:
	if uint32(j) <= uint32(i) {
		e = w
		goto a
	}
	if t != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = H + i*24
	f = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if f != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
m:
	e = 4
	goto a
h:
	u = 1
	g = d
	l = d<<4 | 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == k {
		e = u
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+l))))
	if E != 0 {
		i = g
		w = u
		goto c
	}
	g = g + 1
	l = l + 16
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if I&64 == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn22416(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, e, i, j, k, c, l, n int32
	_ = l
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if h == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d-120)))
	k = *(*int32)(unsafe.Add(b, uint32(d-104)))
	c = 0
	m.StepsLeft = a - 1
	l = Fn131(m, j, k, c, 8604882, 11, l1, c, c, c)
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
	Fn689(m)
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
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8777365, e)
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
	var h, i, d, j, e, k, c, l, n, o, p, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if j == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(d-96)))
	if c != 0 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8777365, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(c)+64))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
	f = 3
g:
	g = f
	goto e
f:
	f = 2
	goto g
}
func Fn22460(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, f, l int32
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
	f = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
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
	Fn4523(m, d, 8777365, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, e, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22473(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, l, n, f, o, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if i == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c-24)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+64))
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = c - 120
	m.StepsLeft = a - 1
	o = Fn22470(m, f)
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
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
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
d:
	d = 0
	m.StepsLeft = a - 1
	Fn4523(m, d, 8777365, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn22471(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22514(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, d, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn22502(m, g-4168)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	j = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		goto d
	}
	d = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	m.StepsLeft = a
	return
d:
	d = 6
	goto e
}
func Fn22559(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn728(m, g, 8627448, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return
	}
	if h != -1 {
		d = f - 4144
		j = *(*int32)(unsafe.Add(b, uint32(c)+12))
		k = *(*int32)(unsafe.Add(b, uint32(d)))
		*(*int32)(unsafe.Add(b, uint32(d))) = j&32752 | k&-32753
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn22571(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c != 0 {
		goto c
	}
d:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
c:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = 0
	goto d
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4700(m, l0+56)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = 0
	goto f
}
func Fn22580(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, g, f, h, i, j, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == b {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = 9
	if g&f != f {
		d = b
		goto a
	}
	switch e - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		d = b
	}
a:
	return d
b:
	return 1
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if i != 13 {
		d = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	d = base.B2i32(j == 10)
	goto a
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	return base.B2i32(h == 10)
}
func Fn22596(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-4128)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if e == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4523(m, d, 8754946, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn22611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, d, i int32
	if l2 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn22613(m, g-4168)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 56303824
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8736448, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn22669(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	_ = k
	d = *(*int32)(unsafe.Add(b, _consts[192]))
	if d != 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f == 8 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn4472(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	c = 0
	m.StepsLeft = a - 1
	Fn4523(m, c, 8762963, c)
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
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	k = Fn4615(m, l0+-64, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-12))))
	if g&4 == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn22671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = j
	d = *(*int32)(unsafe.Add(b, _consts[192]))
	if d != 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f != 8 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-12))))
	if g&2 == 0 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn4468(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	c = 0
	m.StepsLeft = a - 1
	Fn4523(m, c, 8762963, c)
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
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	j = Fn22624(m, l0+-64, i, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn22677(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4683(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4700(m, d+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn4422(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn22734(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn728(m, f, 8389957, c)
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
	k = Fn22735(m, i-16, j, 0)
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
func Fn22739(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g, h, i, j, k int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(c, uint32(a))) = a + 12
	m.StepsLeft = b - 1
	f = Fn728(m, e, 8389582, a)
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
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(c, uint32(a)+12))
	j = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn22740(m, h-16, i, j)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22765(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, e, i, j, k, l, n, o, p, q int32
	_ = p
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	c = 16
	d = l0 + c
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h - c
	m.StepsLeft = a - 1
	i = Fn22763(m, e, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	l = Fn22766(m, k, l1, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[193]))
	m.StepsLeft = a - 1
	p = Fn524(m, o, 8564127, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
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
func Fn22816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, b, e, f, i, g, j int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	e = 128
c:
	m.StepsLeft = a - 1
	f = Fn3262(m, l0, d, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
e:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
b:
	e = d
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	if l1 != 0 {
		goto f
	}
	g = 9076928
g:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = g
	m.StepsLeft = a - 1
	Fn24279(m, 0, 2, 8514631, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	g = 8787810
	goto g
}
func Fn22832(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	_ = g
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	g = Fn4498(m, c+12, 0, 8842990, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn4984(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(l1))) = k
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn22881(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, i, g, h, j, k, l, n int32
	d = l0 - 8
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(e)+60)) = f
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+88))
	g = i - 1
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = g
	h = c + 88
	if g == f {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+92))
	if k&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4683(m, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	Fn4413(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4422(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
}
func Fn22908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, d, c, k, e int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+188))
	if g != 0 {
		goto a
	}
	d = 8472390
c:
	c = 0
	m.StepsLeft = a - 1
	Fn4523(m, c, d, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = c
d:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	h = Fn737(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		e = l0
		goto d
	}
	j = *(*int32)(unsafe.Add(b, _consts[45]))
	if j != 0 {
		goto e
	}
	d = 8479742
	goto c
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn22928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, k, d, l, g, e, n, o, p, h, i, q, r, c int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn4481(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	d = j - 8
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	g = *(*int32)(unsafe.Add(b, uint32(l)+52))
	if g == 0 {
		goto c
	}
	i = g
d:
	m.StepsLeft = a - 1
	q = Fn4555(m, i, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	n = Fn22924(m, d, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = e
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	h = *(*int32)(unsafe.Add(b, uint32(p)+52))
	if h == 0 {
		c = e
		goto b
	}
	i = h
	goto d
}
func Fn22966(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, f, i, c, g, j, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(d)+48))
	if uint32(e) <= 2 {
		goto c
	}
	f = 8865461
d:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	c = 0
	m.StepsLeft = a - 1
	g = Fn12280(m, i, f, c, c, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return base.B2i32(g == 0)
c:
	h = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[194])))
	f = h
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn22948(m, l0, 0, 8806877, 266)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22987(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, f, d, j, k, c, l, n, g, o, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if i == 0 {
		h = l0
		goto b
	}
	e = l0
	f = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	d = Fn22988(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+92))
	if k == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn22988(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+92))
	if n == 0 {
		h = c
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn22988(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != c {
		e = c
		f = g
		goto d
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return d
}
func Fn22997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var c, r, h, i, j, e, f, k, l, n, g, o, p, q, a int32
	c = 0
	if l1 == c {
		a = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	h = base.B2i32(r == 47)
	i = l1 - h
	if uint32(i) < 5 {
		a = c
		goto a
	}
	j = l0 + h
	e = j
	f = 8556715
	k = 5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	if l == n {
		goto c
	}
	p = l - n
d:
	if p != 0 {
		a = c
		goto a
	}
	if i == 5 {
		a = 1
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(d, uint32(j)+5)))
	a = base.B2i32(q == 47) | base.B2i32(q == 92)
a:
	m.StepsLeft = b
	return a
c:
	g = 1
	o = k - g
	if o != 0 {
		e = e + g
		f = f + g
		k = o
		goto b
	}
	p = 0
	goto d
}
func Fn23066(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	Fn23183(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[195])))
	if h == 1 {
		goto d
	}
e:
	j = int32(*(*uint8)(unsafe.Add(b, _consts[196])))
	if j == 1 {
		goto f
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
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
d:
	m.StepsLeft = a - 1
	Fn757(m, l1, 8821200, 2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn757(m, l1, 8955291, 5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	if e&4 != 0 {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[196])))
	if f == 0 {
		goto c
	}
b:
	h = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	if h != 0 {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if i&16 == 0 {
		b = c
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = 2
a:
	return b
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if g&32 != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn23098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, k, h, l, n, i, c int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint16)(unsafe.Add(b, uint32(e)+106)))
	if f&4|f&8 != 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	g = j & 61440
	if g == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == k {
		c = d
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	l = Fn23006(m, e, l1+4, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	i = h
d:
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	i = 2
	goto d
}
func Fn23099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	if d&4 != 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		c = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if e == c&61440 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
			f = d | 2
			*(*uint16)(unsafe.Add(a, uint32(b)+106)) = uint16(f)
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c&-61441 | e
		}
	}
	return 0
}
func Fn23112(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, l, d, n, e, o, p, f, q, r, g, h int32
	_ = o
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	d = *(*int32)(unsafe.Add(b, uint32(c-l)))
	if d == 0 {
		goto b
	}
	f = d + 208
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = base.B2i32(r != 0)
d:
	if g != 0 {
		goto e
	}
	h = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
b:
	n = *(*int32)(unsafe.Add(b, _consts[197]))
	e = 0
	m.StepsLeft = a - 1
	o = Fn545(m, n, e, 8461540, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	g = 1
	goto d
e:
	h = 3
	goto f
}
func Fn23122(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, e, k, l, n int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	d = *(*int32)(unsafe.Add(b, uint32(c-i)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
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
	j = *(*int32)(unsafe.Add(b, _consts[197]))
	e = 0
	m.StepsLeft = a - 1
	k = Fn545(m, j, e, 8461991, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn23125(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, d, k, e, l, n, o, f int32
	_ = l
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	d = *(*int32)(unsafe.Add(b, uint32(c-j)))
	if d == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(d)+106)))
	if o&1 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, _consts[197]))
	e = 0
	m.StepsLeft = a - 1
	l = Fn545(m, k, e, 8461991, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	f = 3
	goto d
}
func Fn23126(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, e, k, l, n int32
	_ = k
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	d = *(*int32)(unsafe.Add(b, uint32(c-i)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n & -61952
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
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
	j = *(*int32)(unsafe.Add(b, _consts[197]))
	e = 0
	m.StepsLeft = a - 1
	k = Fn545(m, j, e, 8461991, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn23128(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, l, d, n, e, o, p, f, q, r, g, h int32
	_ = o
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	d = *(*int32)(unsafe.Add(b, uint32(c-l)))
	if d == 0 {
		goto b
	}
	f = d + 24
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = base.B2i32(r != 0)
d:
	if g != 0 {
		goto e
	}
	h = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
b:
	n = *(*int32)(unsafe.Add(b, _consts[197]))
	e = 0
	m.StepsLeft = a - 1
	o = Fn545(m, n, e, 8461991, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	g = 1
	goto d
e:
	h = 3
	goto f
}
func Fn23173(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn1939(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	m.StepsLeft = a - 1
	Fn1931(m, c, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1940(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn23236(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, c, g, h int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+6)))
	if e&4 == 0 {
		m.StepsLeft = a
		return l0
	}
	m.StepsLeft = a - 1
	d = Fn5017(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	base.MemoryCopy(m, d, l0, int32(156))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c))) = h + 1
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	m.StepsLeft = a
	return d
}
func Fn23272(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n != 0 {
		goto c
	}
	f = 3
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[45]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8462118, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[198]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 2
	goto d
}
func Fn23286(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i, j int32
	var k int64
	_ = i
	f = m.G0
	c = f - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d&2097152 != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = k
	e = c + 16
	m.StepsLeft = a - 1
	Fn23264(m, c+8, e, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn4604(m, h, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = d & -2097153
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn23316(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn23205(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[45]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8462118, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[198]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn23317(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if n != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
e:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[45]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8462118, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[198]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn23333(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn23205(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[45]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8462118, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[198]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn23345(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&16 != 0 {
		goto b
	}
	if e&512 != 0 {
		c = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = j + (k-32)&-16
a:
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f + g<<4
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 12 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	return i
}
func Fn23453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, f, h, i, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn3263(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f != 0 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4523(m, 0, 8744602, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	d = e
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn23467(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn1413(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[45]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8462118, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[198]))
	if i == j {
		goto e
	}
	goto b
	goto b
}
func Fn23517(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, f, l, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g-16)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn23227(m, l0, l1, k, f, f, 64, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[45]))
	if d != 0 {
		goto d
	}
e:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8462118, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	i = *(*int32)(unsafe.Add(b, _consts[198]))
	if h == i {
		goto c
	}
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn23530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, g, d, h, i, j, k int32
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l1
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+4)))
	if f&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(l1))) = g + 1
	d = 262
c:
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = d
	m.StepsLeft = a - 1
	Fn23525(m, 57653848, 1, b+16, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn23526(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4700(m, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return i
b:
	d = 6
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn23549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, u, d, e, v, w, x, y, l, i, z, A, B, n, C, o int32
	var c, f, D, E, F, p, G, H, q, I, J, g, K, j, r, s int32
	var L, N, t, O, P, k int32
	h = 0
	u = m.G0
	d = u - 4096
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= uint32(w) {
		g = h
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn23565(m, l1)
	a = m.M
	b = m.StepsLeft
	if x == -1 {
		g = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(y+(i+z<<1)-4086) < 4294963199 {
		g = h
		goto a
	}
	if i != 0 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = d + B
	C = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(C)
	o = l1 + 16
	c = n + 6
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < D {
		goto f
	}
	p = c - 5
	G = int32(*(*uint8)(unsafe.Add(a, _consts[199])))
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto g
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+I))) = uint8(J)
	g = d
a:
	if g == 0 {
		goto i
	}
	K = m.G0
	j = K - 48
	m.G0 = j
	m.StepsLeft = b - 1
	r = Fn24377(m, d, j+44, 74432880, 74432884, 1)
	a = m.M
	b = m.StepsLeft
	s = -1
	if r == s {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, _consts[201]))
	m.StepsLeft = b - 1
	N = Fn24373(m, r, L, 0)
	a = m.M
	b = m.StepsLeft
	t = N
k:
	m.G0 = j + 48
	if t != -1 {
		k = 0
		goto b
	}
	m.StepsLeft = b - 1
	O = Fn23541(m, e, l1, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto l
	}
	k = O
b:
	m.G0 = d + 4096
	m.StepsLeft = b
	return k
c:
	base.MemoryCopy(m, d, l+16, i)
	goto d
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	F = 47
	*(*uint8)(unsafe.Add(a, uint32(c-4))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c-5))) = uint8(E)
	c = c + 2
	f = f + 1
	goto e
g:
	base.MemoryCopy(m, c, o, q)
	goto h
i:
	k = -1
	goto b
j:
	*(*int32)(unsafe.Add(a, _consts[13])) = 44
	t = s
	goto k
l:
	m.StepsLeft = b
	return 0
}
func Fn23561(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = *(*int32)(unsafe.Add(b, _consts[202]))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	e = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto e
	}
a:
	*(*int64)(unsafe.Add(b, _consts[202])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn23584(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	_ = h
	c = *(*int32)(unsafe.Add(b, _consts[203]))
	if c == 2 {
		goto a
	}
b:
	m.StepsLeft = a
	return base.B2i32(c == 2)
a:
	d = *(*int32)(unsafe.Add(b, _consts[204]))
	if d == 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(b, _consts[206]))
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, 57653716)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, _consts[203])) = 1
	goto b
c:
	e = int32(*(*uint8)(unsafe.Add(b, _consts[205])))
	if e&1 == 0 {
		goto f
	}
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn23610(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[203]))
	if g != 2 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn23586(m, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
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
c:
	c = 0
	m.StepsLeft = a - 1
	Fn24279(m, c, 2, 8590881, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn23629(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, e, k, l, n int32
	_, _ = h, k
	f = m.G0
	c = f - 544
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, _consts[207]))
	*(*int32)(unsafe.Add(b, uint32(c))) = g * 60
	d = c + 16
	m.StepsLeft = a - 1
	h = Fn903(m, d, 513, 8797332, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn24553(m, d)
	b = m.M
	a = m.StepsLeft
	e = 1
	m.StepsLeft = a - 1
	k = Fn1381(m, d, j, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23627(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 544
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn23654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, j, o, k, g, e, h, i, l, p, n, a, f int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	if l1 == 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
	k = 8
g:
	g = *(*int32)(unsafe.Add(c, uint32(d+k)))
	if l1 != 0 {
		goto h
	}
	e = 0
i:
	if g == e {
		goto j
	}
	if g == 0 {
		goto k
	}
	if e == 0 {
		goto l
	}
	h = g
	i = e
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if l != p {
		goto n
	}
	n = 1
	if l != 0 {
		h = h + n
		i = i + n
		goto m
	}
	a = 1
a:
	if a != 0 {
		f = 1
		goto b
	}
d:
	f = 0
b:
	m.StepsLeft = b
	return f
c:
	j = 1
	if d == 0 {
		f = j
		goto b
	}
	o = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if o != 0 {
		goto e
	}
	f = j
	goto b
f:
	k = 12
	goto g
h:
	e = l1 + 16
	goto i
j:
	a = 1
	goto a
k:
	a = 0
	goto a
l:
	a = 0
	goto a
n:
	a = 0
	goto a
}
func Fn23657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, h, f, i, j, g, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto b
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8754710, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f) <= 3 {
		goto e
	}
	g = c
f:
	m.StepsLeft = a - 1
	k = Fn23659(m, l0, g, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
b:
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[208])))
	j = *(*int32)(unsafe.Add(b, uint32(c+i)))
	g = j
	goto f
}
func Fn23695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d, i, j int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5013(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn115(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 56351632
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = j - 72
	m.StepsLeft = a
	return c
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8736448, e)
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
func Fn23817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, f, d, j, k, l, n int32
	g = m.G0
	c = g - 16
	m.G0 = c
	if l2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h != 57654560 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = i
b:
	if d != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4471(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	e = Fn4556(m, 57654560, l1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != 0 {
		goto g
	}
h:
	d = f
	goto b
f:
	d = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = 57654560
	goto h
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8838274, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
d:
	m.StepsLeft = b
	return
}
func Fn23818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, k, v, w, e, f, x, l, g, n, c, d, y, o int32
	var z, A, p, h, q, i, j, r int32
	_, _ = u, v
	if l1 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 57654560 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		m.StepsLeft = b
		return t
	}
d:
	u = 57654560
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto e
	}
	e = k
f:
	f = *(*int32)(unsafe.Add(a, _consts[209]))
	x = *(*int32)(unsafe.Add(a, _consts[210]))
	l = *(*int32)(unsafe.Add(a, uint32(f+(x|e)<<2)))
	if l == -1 {
		goto a
	}
	g = l + f
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if n == l0 {
		i = g
		goto b
	}
	c = g
	d = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(y != e) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != z {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn24540(m, d+16, l0+16, o)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		i = c
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == -1 {
		goto a
	}
	h = p + f
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q != l0 {
		c = h
		d = q
		goto g
	}
	i = h
b:
	j = i
h:
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return r
e:
	m.StepsLeft = b - 1
	v = Fn4538(m, l0)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto f
a:
	j = 0
	goto h
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = 57654560
	goto k
}
func Fn23822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, e, f, d, k, l, n, o, p, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l3 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i != 57654560 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d = j
b:
	if d != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn4461(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	g = o
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b - 1
	e = Fn4556(m, 57654560, l1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3 != 0 {
		goto g
	}
h:
	d = f
	goto b
f:
	d = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = 57654560
	goto h
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8837332, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = l2
		goto e
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn23884(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, i, j, e, k, f, l, n, h, o, p, q, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	e = j
d:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	f = k
f:
	if f == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if l != 6 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn5341(m, n, 8924745)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h < 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5372(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = h
a:
	m.StepsLeft = a
	return c
c:
	e = 0
	goto d
e:
	f = 0
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn23894(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, k, l, e, n, f, o, h, p, i, q, j, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = l
c:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = n
e:
	if f == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o != 2 {
		c = d
		goto a
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn5310(m, p, h, l0+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if i < 0 {
		goto g
	}
	j = i
h:
	c = j
a:
	m.StepsLeft = b
	return c
b:
	e = 0
	goto c
d:
	f = 0
	goto e
f:
	m.StepsLeft = b
	return 0
g:
	j = -1
	goto h
}
func Fn23957(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, e, j, k, l int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn23955(m, c+12)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn23953(m, l0, l1, d, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8543469, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24001(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, d, e int32
	var b, c, g int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f != 1 {
		goto a
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = l1 + b
	if uint64(c) < uint64(b) {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(c) <= uint64(g) {
		goto b
	}
a:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	return d
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
		return e + base.I32_wrap_i64(b)
	}
	return 0
}
func Fn24004(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g int32
	var b, e, h int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f != 1 {
		goto a
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446744073709551611 < uint64(b) {
		goto a
	}
	e = b + 4
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(e) <= uint64(h) {
		goto b
	}
a:
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
		g = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(b))))
		return g
	}
	return 0
}
func Fn24005(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, c int32
	var b, d, g, h int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		goto a
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446744073709551607 < uint64(b) {
		goto a
	}
	d = b + 8
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(d) <= uint64(g) {
		goto b
	}
a:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	return 0
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
		h = *(*int64)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(b))))
		return h
	}
	return 0
}
func Fn24006(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, e, f, i, b int32
	var g, c, j int64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h != 1 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = g + 1
	if c == 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(c) <= uint64(j) {
		goto c
	}
a:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	b = d
b:
	return b
c:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == e {
		b = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(g)))))
	b = i
	goto b
}
func Fn24014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c int32
	var b, d, g int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		goto a
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446744073709551611 < uint64(b) {
		goto a
	}
	d = b + 4
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(d) <= uint64(g) {
		goto b
	}
a:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
		*(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(b)))) = l1
		return
	}
	return
}
func Fn24015(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, f, c int32
	var b, d, g int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		goto a
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446744073709551607 < uint64(b) {
		goto a
	}
	d = b + 8
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(d) <= uint64(g) {
		goto b
	}
a:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(b)))) = l1
		return
	}
	return
}
func Fn24016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, c int32
	var d, b, h int64
	e = l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f != 1 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	b = d + 1
	if b == 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(b) <= uint64(h) {
		goto b
	}
a:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
		*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(d)))) = uint8(e)
		return
	}
	return
}
func Fn24019(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int64
	var g, d, h, i, e, f int32
	if l2 < 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn23988(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if c < 0 {
		goto e
	}
	if uint64(l2) <= uint64(c) {
		f = 0
		goto f
	}
	if l3 != 0 {
		goto g
	}
a:
	f = -1
f:
	m.StepsLeft = b
	return f
c:
	if l3 != 0 {
		goto h
	}
i:
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 20
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	if l0 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn23963(m, l0)
	a = m.M
	b = m.StepsLeft
	if l3 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = i
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = e
b:
	goto a
j:
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	e = 0
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	goto a
}
func Fn24033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, c, f, g, e int32
	h = l0
	d = l1
	m.StepsLeft = a - 1
	c = Fn24565(m, 12)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto b
	}
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(d)
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(h)
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
d:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	f = Fn24565(m, d)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
h:
	e = f
a:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
e:
	e = 0
	goto a
f:
	g = 0
	m.StepsLeft = a - 1
	Fn23968(m, g, 14, g)
	b = m.M
	a = m.StepsLeft
	e = g
	goto a
g:
	base.MemoryCopy(m, f, l2, d)
	goto h
}
func Fn24042(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, f, h int64
	var d, i, j, k, c, l, n int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	g = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if base.B2i32(g == 0) == 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn24566(m, k)
	b = m.M
	a = m.StepsLeft
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn24566(m, l0)
	b = m.M
	a = m.StepsLeft
	goto b
c:
	d = 0
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn23996(m, i+d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	f = e + 1
	h = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if uint64(f) < uint64(h) {
		d = d + 16
		e = f
		goto g
	}
	goto d
h:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn24566(m, l)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn24566(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn24089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var f, g, h, i, j, k, l, n, c, d int32
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	f = l0 + 20
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if g == 1 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn2144(m, f, -15)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
c:
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return base.B2i32(c == 0)
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	j = Fn13391(m, f, h, 8, -15, i, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
b:
	m.StepsLeft = b
	return 0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto f
	}
g:
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 13
	goto g
}
func Fn24115(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c int64
	var i, j, k, f, g, l, n, h int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		c = d
		goto a
	}
	if l2 < 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	e = Fn23988(m, j, l1, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if 0 <= e {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn23963(m, f)
	a = m.M
	b = m.StepsLeft
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
b:
	c = -1
a:
	m.StepsLeft = b
	return c
c:
	if l0 != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return -1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 0
f:
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	h = 0
	goto g
}
func Fn24119(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, c, k, l int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if e != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
a:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn24566(m, i)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn24566(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	c = l0 + 128
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn24566(m, k)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	m.StepsLeft = a - 1
	Fn24566(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn24566(m, l0)
	b = m.M
	a = m.StepsLeft
	goto c
d:
	m.StepsLeft = a
	return
}
func Fn24162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, f, d, g, j int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l2&8 == 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	f = i
c:
	d = 0
	m.StepsLeft = a - 1
	g = Fn24026(m, f, c+12, l2, l0+8)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(l1 == d)|base.B2i32(g == d) == d {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if e != 0 {
		f = e
		goto c
	}
	goto b
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	goto e
}
func Fn24163(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, d, i, j, k, l, n, o, e, r, f, c, s, p, t int32
	var g int32
	var u int64
	h = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	i = 18
	u = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(u) <= uint64(l1) {
		f = i
		goto b
	}
	j = base.I32_wrap_i64(l1)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = l3 & 8
	if l == 0 {
		goto d
	}
e:
	o = k + j<<4
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		f = i
		goto b
	}
	if l != 0 {
		c = e
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if r&1 == 0 {
		c = e
		goto a
	}
	f = 23
b:
	m.StepsLeft = b - 1
	Fn23968(m, l0+8, f, 0)
	a = m.M
	b = m.StepsLeft
	c = 0
a:
	if c == 0 {
		g = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	p = Fn24026(m, s, d+12, l3, l0+8)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		g = h
		goto c
	}
	if l2 != 0 {
		goto f
	}
g:
	g = p
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
d:
	n = *(*int32)(unsafe.Add(a, uint32(k+j<<4)+4))
	if n != 0 {
		c = n
		goto a
	}
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	goto g
}
func Fn24193(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	f = Fn728(m, e, 8558640, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	j = *(*int32)(unsafe.Add(b, _consts[211]))
	m.StepsLeft = a - 1
	k = Fn100(m, i, 8395402, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Fn96(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn24209(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, k, l, n, o, p, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = h - 32
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4527(m, 8461934, 0)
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
	Fn689(m)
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
	k = Fn24204(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i != 0 {
		goto e
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	o = Fn24205(m, n-32, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto h
	}
	e = 2
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto g
h:
	e = 3
	goto i
}
func Fn24255(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, d, e, c, j, k, l, n, o, f, p int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = i - 32
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4527(m, 8461934, 0)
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
	Fn689(m)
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
	m.StepsLeft = a - 1
	k = Fn24204(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c != 0 {
		goto e
	}
	goto d
f:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+40)))
	if n == 1 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto g
h:
	o = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	Fn24025(m, o)
	b = m.M
	a = m.StepsLeft
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+40)) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = f
	goto i
}
func Fn24304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, B, f, c, T, k, u, l, U, n, v, o, V, C, p, w int32
	var q, W, D, d, e, i, E, X, r, x, Y, F, G, H, I, y int32
	var J, z, g, h, s, K, Z, L, N, O, aa, P, ab, Q, R, A int32
	var S, ac, t int32
	j = 0
	B = -1
	f = l1 + 16
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.B2i32(f&3 == j)|base.B2i32(c == j) == j {
		goto e
	}
	d = f
	e = c
	i = base.B2i32(c != j)
b:
	if i == 0 {
		goto d
	}
	E = 0
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(E == X)|base.B2i32(uint32(e) < 4) == E {
		goto f
	}
	J = d
	z = e
g:
	if z == 0 {
		goto d
	}
	g = J
	h = z
a:
	s = g
	K = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if 0 == Z {
		goto i
	}
	L = 1
	N = K - L
	if N != 0 {
		s = s + L
		K = N
		goto h
	}
d:
	O = 0
j:
	if O != 0 {
		t = B
		goto c
	}
	m.StepsLeft = a - 1
	aa = Fn24548(m, f, 9076799)
	b = m.M
	a = m.StepsLeft
	P = aa + f
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ab != 0 {
		goto k
	}
	Q = 0
l:
	if Q != 0 {
		t = B
		goto c
	}
	if l1 != 0 {
		goto m
	}
	R = 0
n:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = R
	A = 0
	S = *(*int32)(unsafe.Add(b, _consts[212]))
	if S == A {
		t = A
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	t = A
c:
	m.StepsLeft = a
	return t
e:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if T == 0 {
		goto p
	}
	k = c - 1
	u = 0
	l = l1 + 17
	if base.B2i32(l&3 == u)|base.B2i32(k == u) != 0 {
		d = l
		e = k
		i = base.B2i32(k != u)
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if U == 0 {
		g = l
		h = k
		goto a
	}
	n = c - 2
	v = 0
	o = l1 + 18
	if base.B2i32(o&3 == v)|base.B2i32(n == v) != 0 {
		d = o
		e = n
		i = base.B2i32(n != v)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if V == 0 {
		g = o
		h = n
		goto a
	}
	C = 3
	p = c - C
	w = 0
	q = l1 + 19
	if base.B2i32(q&C == w)|base.B2i32(p == w) != 0 {
		d = q
		e = p
		i = base.B2i32(p != w)
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if W == 0 {
		g = q
		h = p
		goto a
	}
	D = c - 4
	d = l1 + 20
	e = D
	i = base.B2i32(D != 0)
	goto b
p:
	g = f
	h = c
	goto a
f:
	r = d
	x = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(r)))
	F = Y ^ 0
	G = -2139062144
	if (16843008-F|F)&G != G {
		g = r
		h = x
		goto a
	}
	H = 4
	I = r + H
	y = x - H
	if 3 < uint32(y) {
		r = I
		x = y
		goto q
	}
	J = I
	z = y
	goto g
i:
	O = s
	goto j
k:
	Q = P
	goto l
m:
	R = l1 + 16
	goto n
o:
	m.StepsLeft = a
	return 0
}
func Fn24332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, _consts[213]))
	d = *(*int32)(unsafe.Add(b, _consts[214]))
	if uint32(l1) <= uint32(8388608-(c+d)) {
		if l1 != 0 {
			base.MemoryCopy(m, c+57655352, l0, l1)
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[213])) = l1 + c
		m.StepsLeft = a
		return l1
	}
	e = 1
	*(*uint8)(unsafe.Add(b, _consts[215])) = uint8(e)
	m.StepsLeft = a - 1
	Fn4508(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, d, c int32
	b = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[216])) = b
	e = int32(*(*uint8)(unsafe.Add(a, _consts[215])))
	if e != 0 {
		d = 3
	} else {
		d = l0
	}
	*(*int32)(unsafe.Add(a, _consts[217])) = d
	c = *(*int32)(unsafe.Add(a, _consts[214]))
	if c != 0 {
		base.MemoryCopy(m, b+57655352, int32(66043968), c)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + b + 8
	return
}
func Fn24357(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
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
	h = m.Wasi_snapshot_preview1.Fd_seek(m, l0, l1, l2&255, b+8)
	d = m.M
	a = m.StepsLeft
	c = h & 65535
	if c != 0 {
		if c == 76 {
			e = 70
		} else {
			e = c
		}
		*(*int32)(unsafe.Add(d, _consts[13])) = e
		f = -1
	} else {
		i = *(*int64)(unsafe.Add(d, uint32(b)+8))
		f = i
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn24358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, a, d, e, h, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
	m.StepsLeft = b - 1
	d = Fn24363(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d != 0 {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[13])) = e
		f = -1
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn24359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, a, d, e, h, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
	m.StepsLeft = b - 1
	d = Fn24365(m, l0, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d != 0 {
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, _consts[13])) = e
		f = -1
	} else {
		h = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = h
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn24380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, R, l, f, S, T, v, w, x, n, y, z, A, o, B int32
	var p, C, q, D, E, d, e, g, F, G, H, r, I, J, s, h int32
	var K, t, i, j, u, L, N, O, P, Q int32
	c = *(*int32)(unsafe.Add(a, _consts[218]))
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn24553(m, c)
	a = m.M
	b = m.StepsLeft
	if uint32(l1) < uint32(S+1) {
		goto e
	}
	if (c^l0)&3 != 0 {
		goto f
	}
	if c&3 == 0 {
		d = c
		e = l0
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	if v == 0 {
		goto a
	}
	w = 1
	x = l0 + w
	n = c + w
	if n&3 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	if y == 0 {
		goto a
	}
	z = 2
	A = l0 + z
	o = c + z
	if o&3 == 0 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	if B == 0 {
		goto a
	}
	p = 3
	C = l0 + p
	q = c + p
	if q&p == 0 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	if D == 0 {
		goto a
	}
	E = 4
	d = c + E
	e = l0 + E
b:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	F = -2139062144
	if (16843008-g|g)&F != F {
		t = d
		i = g
		j = e
		goto c
	}
	G = d
	H = g
	r = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	I = 4
	J = r + I
	s = G + I
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	K = -2139062144
	if (16843008-h|h)&K == K {
		G = s
		H = h
		r = J
		goto j
	}
	t = s
	i = h
	j = J
c:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(i)
	if i&255 == 0 {
		goto a
	}
	u = t + 1
	L = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = L + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	if P != 0 {
		u = u + N
		L = O
		goto k
	}
a:
	Q = l0
l:
	m.StepsLeft = b
	return Q
d:
	k = 0
	m.StepsLeft = b - 1
	R = Fn24553(m, c)
	a = m.M
	b = m.StepsLeft
	l = R + 1
	m.StepsLeft = b - 1
	f = Fn24565(m, l)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(f == k)|base.B2i32(l == k) == k {
		goto m
	}
n:
	if f != 0 {
		Q = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 48
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, f, c, l)
	goto n
e:
	*(*int32)(unsafe.Add(a, _consts[13])) = 68
	m.StepsLeft = b
	return 0
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = c
	i = T
	j = l0
	goto c
g:
	d = n
	e = x
	goto b
h:
	d = o
	e = A
	goto b
i:
	d = q
	e = C
	goto b
}
func Fn24382(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, f, i, j, d, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn24362(m, l0, b+8)
	c = m.M
	a = m.StepsLeft
	if e != 0 {
		d = e
		goto a
	}
	f = 59
	i = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
	if i != 2 {
		d = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(b)+16)))
	if j&36 != 0 {
		d = f
		goto a
	}
	g = 1
b:
	m.G0 = b + 32
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(c, _consts[13])) = d
	g = 0
	goto b
}
func Fn24389(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn24377(m, l0, c+12, 74432880, 74432884, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[13])) = 44
		f = e
	} else {
		h = *(*int32)(unsafe.Add(b, _consts[201]))
		m.StepsLeft = a - 1
		i = Fn24374(m, d, h)
		b = m.M
		a = m.StepsLeft
		f = i
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn24390(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn24377(m, l0, c+12, 74432880, 74432884, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[13])) = 44
		f = e
	} else {
		h = *(*int32)(unsafe.Add(b, _consts[201]))
		m.StepsLeft = a - 1
		i = Fn24375(m, d, h)
		b = m.M
		a = m.StepsLeft
		f = i
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn24473(m *base.Module, l0 int64) int32 {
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
func Fn24493(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c - 1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
	return 0
}
func Fn24519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if l1 == 2 {
		goto b
	}
	if 1 < uint32(l1) {
		c = b
		goto c
	}
	if l1 != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 10
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e | 64
	c = 0
c:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto a
}
func Fn24527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var k, a, c, S, D, l, v, n, T, E, o, w, p, U, x, q int32
	var y, r, V, F, G, e, f, i, H, W, s, z, X, I, J, K int32
	var L, A, N, B, g, h, t, O, Y, P, Q, C, u, j, R int32
	k = 0
	a = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	c = l2 + 256
	if base.B2i32(a&3 == k)|base.B2i32(c == k) == k {
		goto d
	}
	e = a
	f = c
	i = base.B2i32(c != k)
b:
	if i == 0 {
		goto c
	}
	H = 0
	W = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(H == W)|base.B2i32(uint32(f) < 4) == H {
		goto e
	}
	N = e
	B = f
f:
	if B == 0 {
		goto c
	}
	g = N
	h = B
a:
	t = g
	O = h
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if 0 == Y {
		goto h
	}
	P = 1
	Q = O - P
	if Q != 0 {
		t = t + P
		O = Q
		goto g
	}
c:
	C = 0
i:
	if C != 0 {
		goto j
	}
	u = c
k:
	if uint32(u) < uint32(l2) {
		goto l
	}
	j = l2
m:
	if j != 0 {
		goto n
	}
o:
	R = a + u
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = R
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = j + a
	m.StepsLeft = d
	return j
d:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if S == 0 {
		goto p
	}
	D = 1
	l = c - D
	v = 0
	n = a + D
	if base.B2i32(n&3 == v)|base.B2i32(l == v) != 0 {
		e = n
		f = l
		i = base.B2i32(l != v)
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if T == 0 {
		g = n
		h = l
		goto a
	}
	E = 2
	o = c - E
	w = 0
	p = a + E
	if base.B2i32(p&3 == w)|base.B2i32(o == w) != 0 {
		e = p
		f = o
		i = base.B2i32(o != w)
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if U == 0 {
		g = p
		h = o
		goto a
	}
	x = 3
	q = c - x
	y = 0
	r = a + x
	if base.B2i32(r&x == y)|base.B2i32(q == y) != 0 {
		e = r
		f = q
		i = base.B2i32(q != y)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if V == 0 {
		g = r
		h = q
		goto a
	}
	F = 4
	G = c - F
	e = a + F
	f = G
	i = base.B2i32(G != 0)
	goto b
p:
	g = a
	h = c
	goto a
e:
	s = e
	z = f
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	X = *(*int32)(unsafe.Add(b, uint32(s)))
	I = X ^ 0
	J = -2139062144
	if (16843008-I|I)&J != J {
		g = s
		h = z
		goto a
	}
	K = 4
	L = s + K
	A = z - K
	if 3 < uint32(A) {
		s = L
		z = A
		goto q
	}
	N = L
	B = A
	goto f
h:
	C = t
	goto i
j:
	u = C - a
	goto k
l:
	j = u
	goto m
n:
	base.MemoryCopy(m, l1, a, j)
	goto o
}
func Fn24529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, g, j, h, f, i int32
	if l2 != 0 {
		goto a
	}
b:
	i = 0
c:
	m.StepsLeft = a
	return i
a:
	b = l1
	c = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(uint32(c) >> 1)
	e = b + d*l3
	m.StepsLeft = a - 1
	g = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if g < 0 {
		goto f
	}
	if g == 0 {
		i = e
		goto c
	}
	h = l3 + e
	f = c + (d ^ -1)
g:
	if f != 0 {
		b = h
		c = f
		goto d
	}
	goto b
e:
	m.StepsLeft = a
	return 0
f:
	h = b
	f = d
	goto g
}
func Fn24546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, j, k, e, f, g, b, l, h, i int32
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if base.B2i32(d == 0)|base.B2i32(d != j) != 0 {
		h = d
		i = j
		goto a
	}
	k = 1
	e = l0 + k
	f = l1 + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	b = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if b == 0 {
		h = b
		i = g
		goto a
	}
	l = 1
	if b == g {
		e = e + l
		f = f + l
		goto b
	}
	h = b
	i = g
a:
	m.StepsLeft = a
	return h - i
}
func Fn24583(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(l3+-64)) % 64))
		b = 0
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(64-l3))%64) | int64(uint64(l1)>>(uint(c)%64))
			b = int64(uint64(l2) >> (uint(c) % 64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn24588(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64, l9 int64) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = l9
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l8
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l7
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l6
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(l0))) = l2
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = l1
	return 1
}
func Fn24600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, d, g, h, e, i, j int32
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn6312(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	d = *(*int32)(unsafe.Add(c, uint32(b)+88))
	if d == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+92))
	if g == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+96))
	m.StepsLeft = a - 1
	e = Fn6312(m, d, h)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+88)) = e
	if e != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11761(m, b, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a
	return b
f:
	m.StepsLeft = a
	return b
g:
	m.StepsLeft = a
	return b
}
func Fn24649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, d, i, e, j, k, l, f, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	m.StepsLeft = a - 1
	d = Fn11119(m, b+12, l1, l2)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	j = Fn6340(m, l0, e, d)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, 0)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != j {
		goto c
	}
	f = d
d:
	g = f
e:
	m.G0 = b + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	g = -1
	goto e
c:
	f = -1
	goto d
}
func Fn24688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 1035087118416
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l1, 964)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
		m.StepsLeft = a
		return 64
	}
	d = 0
	base.MemoryFill(m, c, d, int32(964))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	m.StepsLeft = a
	return d
}
func Fn24691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, b, g, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == e+f<<3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
a:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 130
	return
}
func Fn24700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l1) <= 159 {
		a = l1
		goto a
	}
	if uint32(l1) < 176 {
		goto c
	}
	if uint32(l1-l5) < 96 {
		b = l4
		c = l6
		goto b
	}
	if l1 == l3 {
		a = l2
		goto a
	}
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l0))) = uint8(a)
	return 1
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l1+b+c))))
	if d != 0 {
		a = d
		goto a
	}
	return -1
c:
	b = l7
	c = -160
	goto b
}
func Fn24711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var c, b, a int32
	if uint32(l1) <= 127 {
		goto c
	}
	if l1 == 165 {
		goto d
	}
	if l1 != 8254 {
		a = -1
		goto a
	}
	b = 126
b:
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(b)
	a = 1
a:
	return a
c:
	c = -1
	if l1 == l2 {
		a = c
		goto a
	}
	if l1 != 126 {
		b = l1
		goto b
	}
	a = c
	goto a
d:
	b = l2
	goto b
}
func Fn24740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, i, j, k, a int32
	c = 0
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if uint32(d) < 20 {
		a = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
		if e != 0 {
			a = c
		} else {
			f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
			if f != 0 {
				a = c
			} else {
				g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
				if g != l5 {
					a = c
				} else {
					h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
					if h != l4 {
						a = c
					} else {
						i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+10)))
						if i != l3 {
							a = c
						} else {
							j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+11)))
							if j != l2 {
								a = c
							} else {
								k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
								a = base.B2i32(k == l1)
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn24753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, V, n, e, o, W, b, X, z, A, g, p, r, B, C, Y int32
	var s, t, Z, D, aa, ab, E, F, ac, G, H, u, ad, ae, af, ag int32
	var I, j, f, l, ah, c, ai, J, K, h, q, v, L, N, aj, w int32
	var x, ak, O, al, am, P, Q, an, R, S, y, ao, ap, aq, ar, T int32
	var k, U int32
	var as, at, au, av int64
	i = 0
	V = m.G0
	n = V - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 55391036
	e = l0 + l3
	o = n + 12
	W = m.G0
	b = W - 48
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if z < i {
		goto e
	}
	A = z >> 5
f:
	if A == 0 {
		j = i
		goto a
	}
	g = 0
	p = i
	r = i
	B = i
	C = i
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if g < 0 {
		j = p
		goto a
	}
	if g != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if G < 0 {
		goto i
	}
	H = G >> 5
j:
	if H <= 0 {
		j = p
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	m.StepsLeft = d - 1
	Fn18680(m, b+32, b, e, o)
	a = m.M
	d = m.StepsLeft
	u = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if u < ad {
		j = u
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I != l1 {
		g = ag
		p = u
		r = ae
		B = af
		C = I
		goto g
	}
	j = 1
a:
	m.G0 = b + 48
	if j == 0 {
		goto k
	}
	U = 1
l:
	m.G0 = n + 16
	m.StepsLeft = d
	return U
e:
	A = X
	goto f
h:
	switch r {
	case 0:
	default:
		goto c
	case 2:
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if E < 0 {
		goto n
	}
	F = E >> 5
o:
	if g < F {
		goto c
	}
	j = p
	goto a
m:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if s < 0 {
		goto p
	}
	t = s >> 5
q:
	if base.B2i32(uint32(t) <= uint32(g))|base.B2i32(g != t-1) != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s&2 != 0 {
		goto r
	}
	D = Z
s:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+D))))
	if aa != 39 {
		goto c
	}
	j = 0
	goto a
p:
	t = Y
	goto q
r:
	D = e + 6
	goto s
n:
	F = ab
	goto o
i:
	H = ac
	goto j
k:
	f = l0 + l2
	l = 0
	ah = m.G0
	c = ah - 48
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if J < l {
		goto t
	}
	K = J >> 5
u:
	if K == 0 {
		k = l
		goto b
	}
	h = 0
	q = l
	v = l
	L = l
	N = l
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if h < 0 {
		k = q
		goto b
	}
	if h != 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if R < 0 {
		goto x
	}
	S = R >> 5
y:
	if S <= 0 {
		k = q
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av
	m.StepsLeft = d - 1
	Fn18680(m, c+32, c, f, o)
	a = m.M
	d = m.StepsLeft
	y = 0
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if y < ao {
		k = y
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if T != l1 {
		h = ar
		q = y
		v = ap
		L = aq
		N = T
		goto v
	}
	k = 1
b:
	m.G0 = c + 48
	U = k
	goto l
t:
	K = ai
	goto u
w:
	switch v {
	case 0:
	default:
		goto d
	case 2:
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if P < 0 {
		goto A
	}
	Q = P >> 5
B:
	if h < Q {
		goto d
	}
	k = q
	goto b
z:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if w < 0 {
		goto C
	}
	x = w >> 5
D:
	if base.B2i32(uint32(x) <= uint32(h))|base.B2i32(h != x-1) != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w&2 != 0 {
		goto E
	}
	O = ak
F:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1+O))))
	if al != 39 {
		goto d
	}
	k = 0
	goto b
C:
	x = aj
	goto D
E:
	O = f + 6
	goto F
A:
	Q = am
	goto B
x:
	S = an
	goto y
}
func Fn24757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, e, g, h, i int32
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(c, uint32(l0)+352))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn17175(m, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	m.StepsLeft = a
	return l1
b:
	e = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	m.StepsLeft = a - 1
	Fn19056(m, d+752, e, l2, l1, b+12)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if h <= 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn24758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	_, _, _, _ = g, i, k, n
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+612))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn17664(m, l0+460)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17664(m, l0+308)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn17664(m, l0+156)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55429332
	m.StepsLeft = a - 1
	n = Fn17664(m, l0+4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
func Fn24767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, e, j, g, k, f int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn20784(m, l0, 19, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e < j {
		f = e
	} else {
		g = d + l2
		*(*int32)(unsafe.Add(b, uint32(c+12))) = g
		if base.B2i32(l2 < 0)^base.B2i32(g < d) != 0 {
			*(*int32)(unsafe.Add(b, uint32(l1))) = 1
			f = e
		} else {
			k = *(*int32)(unsafe.Add(b, uint32(c)+12))
			f = k
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn24780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, c, h, i int32
	var j, k int64
	m.StepsLeft = a - 1
	d = Fn17078(m, 80)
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
	e = Fn21518(m, d, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 55480728
	m.StepsLeft = a - 1
	c = Fn17078(m, 20)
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
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(c))) = k
	goto e
}
func Fn24801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	e = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b))) = b + 12
	m.StepsLeft = a - 1
	f = Fn728(m, e, 8389957, b)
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
	Fn22322(m, l1, h-56, l2, 6, i)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	h = Fn728(m, g, 8899366, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	if h != -1 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(e-l1))) = j
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn24812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn5014(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn115(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8736448, e)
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
func Fn24816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, d, k, e, l, n, o, f int32
	_ = l
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	d = *(*int32)(unsafe.Add(b, uint32(c-j)))
	if d == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(d)+236)))
	if o&l2 != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
b:
	k = *(*int32)(unsafe.Add(b, _consts[197]))
	e = 0
	m.StepsLeft = a - 1
	l = Fn545(m, k, e, 8461540, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	f = 3
	goto d
}
func Fn24833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, e, j, k, c, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(d-4)))
	e = d - 8
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	c = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, l2, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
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
	m.StepsLeft = a - 1
	Fn2763(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = 6
	goto e
}
func Fn24856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(i)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
}
func Fn24861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		m.StepsLeft = b - 1
		Fn689(m)
		a = m.M
		b = m.StepsLeft
		f = m.ExcPending
		if f != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if g == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l4)))
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		if d&65280 == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
		}
	}
	m.StepsLeft = b
	return
}
func Fn24867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, i, d, h, e, j, k, f, g, l int32
	b = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = l2
	if base.B2i32(l3 == b)|base.B2i32(l0 == b) == b {
		h = 0
		e = *(*int32)(unsafe.Add(c, uint32(l0)+36))
		if e == h {
			f = b
			g = h
		} else {
			j = *(*int32)(unsafe.Add(c, uint32(e)+32))
			k = *(*int32)(unsafe.Add(c, uint32(e)+28))
			f = j
			g = k
		}
	} else {
		f = b
		g = 0
	}
	m.StepsLeft = a - 1
	Fn6212(m, l3, l0, l1, l2, g, f)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return
}
