package p131

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p125"
	"unsafe"
)

func Fn46(m *base.Module, l0 int32, l1 int32) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, k int64
	var l, b, d, n, f, g, h, i, o, p, q, r int32
	var s float64
	e = 0
	l = m.G0
	b = l - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	d = b + 16
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = e
	n = *(*int32)(unsafe.Add(a, uint32(d)+40))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = base.I64_extend_i32_s(n - f)
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(g-f) <= e) != 0 {
		h = g
	} else {
		h = f + base.I32_wrap_i64(e)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = h
	i = 1
	m.StepsLeft = c - 1
	Fn44(m, b, d, i, i)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = c
		return float64(0)
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	if l1 != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+112))
		q = *(*int32)(unsafe.Add(a, uint32(b)+20))
		r = *(*int32)(unsafe.Add(a, uint32(b)+56))
		*(*int32)(unsafe.Add(a, uint32(l1))) = p + (l0 + (q - r))
	} else {
	}
	m.StepsLeft = c - 1
	s = Fn23741(m, k, j)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 128
	m.StepsLeft = c
	return s
}
func Fn48(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, g, d, h, i int32
	b = l2
	if uint32(b) < 2147483639 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn47(m)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(b) <= 10 {
		goto c
	}
	e = b & 2147483640
	m.StepsLeft = a - 1
	f = Fn41(m, e+8)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = e - 2147483640
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(c, uint32(l0))) = f
	d = f
d:
	if b != 0 {
		goto e
	}
f:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(d+b))) = uint8(h)
	m.StepsLeft = a
	return
c:
	*(*uint8)(unsafe.Add(c, uint32(l0)+11)) = uint8(b)
	d = l0
	goto d
a:
	m.StepsLeft = a
	return
e:
	base.MemoryCopy(m, d, l1, b)
	goto f
}
func Fn81(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	m.StepsLeft = a - 1
	Fn80(m, l0, l1, l2, l3, l5, l6)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l3, l4)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l6].(func(*base.Module, int32, int32))(m, l3, l4)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l6].(func(*base.Module, int32, int32))(m, l2, l3)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l6].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l6].(func(*base.Module, int32, int32))(m, l0, l1)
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
}
func Fn85(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, k, l, n, c, d, f, g, o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = h + 11
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn5030(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d != 0 {
		goto d
	}
	f = l0
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	j = Fn4980(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	f = d
	goto e
f:
	base.MemoryCopy(m, c+8, l1, g)
	goto g
}
func Fn100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, e, d, f, o, C, p, D, q, r, g, s, E int32
	var t, h, F, i, j, u, G, k, H, v, w, x, I, l, y, J int32
	var n int32
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == l2 {
		goto g
	}
	e = 0
	if l1 == e {
		n = e
		goto b
	}
	d = c + 28
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C != 1 {
		goto i
	}
	r = o
j:
	g = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d != 0 {
		goto k
	}
l:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = E + 16
c:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == i {
		l = i
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if G == 1 {
		x = u
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn3240(m, j)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch H - 1 {
	case 0:
		x = k
		goto e
	case 1:
		goto m
	default:
		l = i
	}
d:
	y = l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4523(m, 8726449, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto o
	}
	n = e
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = B
	goto b
a:
	h = 9059171
	goto c
f:
	t = 9059171
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	h = t
	goto c
h:
	if d != 0 {
		goto f
	}
	goto a
p:
	if d == 0 {
		goto a
	}
	goto f
i:
	m.StepsLeft = b - 1
	p = Fn3240(m, f)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 1
	if uint32(q) < uint32((D-q)&255) {
		goto p
	}
	r = p
	goto j
k:
	if g != 0 {
		goto q
	}
	s = 9059171
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto l
q:
	s = 8913241
	goto r
e:
	I = *(*int32)(unsafe.Add(a, uint32(x)+8))
	l = I + 16
	goto d
m:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v != 0 {
		goto s
	}
	w = 8593089
t:
	y = w
	goto n
s:
	w = v + 16
	goto t
o:
	m.StepsLeft = b
	return 0
}
func Fn108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, g, h, i, j, e int32
	f = m.G0
	d = f - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn23725(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	h = Fn4602(m, 46005736, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if h == 0 {
		m.StepsLeft = b - 1
		Fn23726(m, c)
		a = m.M
		b = m.StepsLeft
		e = -1
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		e = j - 1
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return e
}
func Fn161(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, i, c, j, k, f, l, n, g, h, o, p int32
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if i&4 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c == 0 {
		goto a
	}
	if c&1 != 0 {
		goto b
	}
	f = c
c:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 1 {
		goto d
	}
	g = e
e:
	h = f + g<<2
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 3 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn159(m, l0, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(j+c)))
	f = k
	goto c
d:
	g = l
	goto e
f:
	m.StepsLeft = b
	return
}
func Fn219(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var j, k, g, l, n, h, e, b, f, i, o, p, q, r, s, t int32
	var d int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		d = l0
	} else {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		if k != 8 {
			d = l0
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			l = *(*int32)(unsafe.Add(a, uint32(g)+16))
			n = *(*int32)(unsafe.Add(a, _consts[5]))
			if l != n {
				d = l0
			} else {
				e = l0 + 32
				f = g
				h = e
				b = f
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					i = *(*int32)(unsafe.Add(a, uint32(h)))
					o = *(*int32)(unsafe.Add(a, uint32(b)+128))
					p = *(*int32)(unsafe.Add(a, uint32(o)+128))
					if p != 0 {
						q = *(*int32)(unsafe.Add(a, uint32(b)+48))
						*(*int32)(unsafe.Add(a, uint32(q)+32)) = i
						r = *(*int32)(unsafe.Add(a, uint32(b)+128))
						e = b + 48
						f = r
						h = e
						b = f
						continue
					}
					break
					break
				}
				s = *(*int32)(unsafe.Add(a, uint32(b)+48))
				*(*int32)(unsafe.Add(a, uint32(s)+32)) = i
				t = *(*int32)(unsafe.Add(a, uint32(b)+48))
				d = t
			}
		}
	}
	m.StepsLeft = c
	return d
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, f, i, j, k, l, g, n, o, c, p, q, d, r int32
	_, _ = i, n
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(h)+48))
	if e == 0 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k)+5)))
	if l&16 != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	n = Fn524(m, g, 8727625, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	f = 0
	m.StepsLeft = a - 1
	i = Fn524(m, f, 8530217, f)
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
	c = Fn5011(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn115(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 9061984
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a
	return c
}
func Fn384(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, f, i, j, e, d, k, l, n int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if h&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if i != -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	if e&268435456 != 0 {
		goto f
	}
	d = 8478797
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4517(m, 16, 8830619, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	d = 8451589
	goto b
e:
	d = 8732389
	goto b
f:
	d = 8605205
	goto b
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l int32
	var n int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	m.StepsLeft = c - 1
	f = Fn4813(m, b+24, e)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = c - 1
	Fn4517(m, 64, 8830005, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
}
func Fn423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, i, j, f, k, l, n, o, p int32
	g = m.G0
	c = g - 32
	m.G0 = c
	d = l4 & 1
	h = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	e = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4&255 | l5<<8
	j = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if j&64 != 0 {
		goto b
	}
	f = 262
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l
	m.StepsLeft = a - 1
	o = Fn420(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return o
	}
a:
	m.StepsLeft = a
	return 0
b:
	f = 6
	goto c
}
func Fn432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, k, f, l, n, g, o, p, h, i, c, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < e {
		goto a
	}
	f = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn5035(m, l, n, f, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = p
	i = g
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	m.StepsLeft = b
	return j
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = d
	i = k
	goto c
b:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, i+h*c, l1, c)
	goto e
}
func Fn454(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, o, f, p, c, q, r, g, h, s, i, j, k, l, t int32
	var n, u int32
	d = 0
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != e {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn708(m, c, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto b
	}
	i = c
	j = 9
	k = g
	l = 4
e:
	m.StepsLeft = a - 1
	Fn691(m, j, k, 0, l, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(n)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn690(m, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = d
		j = e
		k = d
		l = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	n = r
	goto b
}
func Fn463(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, u, h, v, c, w, x, i, j, y, k, l, n, o, z int32
	var p, q, d, e, r, A, s, B, C, t int32
	f = 0
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto d
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn708(m, c, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		p = j
		goto b
	}
	k = c
	l = 9
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn691(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	q = 46101808
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(q)))
	if d == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto i
	}
j:
	q = d + 32
	goto g
d:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, h)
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
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	p = x
	goto b
k:
	m.StepsLeft = a - 1
	B = Fn430(m, p, s, 256)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	t = 2
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	m.StepsLeft = a
	return
c:
	goto k
h:
	s = 0
	goto c
i:
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r|base.B2i32(A != 1) != 0 {
		s = r
		goto c
	}
	goto j
l:
	t = 3
	goto m
}
func Fn494(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, d, k, l, c, n, o, p int32
	var q int64
	_, _ = j, o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if g != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i == 0 {
		goto d
	}
	j = 46102064
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d <= 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	c = k + l*(d-1)
f:
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	*(*int64)(unsafe.Add(a, _consts[11])) = q
	o = 46102064
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = p - 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn4698(m, 46102016)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto h
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	goto g
e:
	c = 0
	goto f
}
func Fn532(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, d, o, g, p, h, q, r, s, e, t int32
	var u, v, w, x, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	if f != d {
		goto c
	}
	h = d
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	e = Fn816(m, h, q, s, 0, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn4711(m, e, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	o = Fn4769(m, f, d)
	a = m.M
	b = m.StepsLeft
	if o&1 != 0 {
		goto h
	}
	g = 46007412
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p
	goto d
h:
	g = 46007288
	goto i
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	i = v
	goto f
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, d, i, f, j, g int32
	e = 0
	base.MemoryFill(m, l0+4, e, int32(36))
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+28)) = uint8(h)
	if l2 != 0 {
		goto a
	}
	g = e
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	c = Fn23713(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto d
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(j)
	g = d
	goto b
c:
	m.StepsLeft = a
	return
d:
	base.MemoryCopy(m, f, l2, c)
	goto e
}
func Fn575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, n, t, e, f, g, u, o, h, i, j, p, q, r, k, s int32
	var l, v, w, x, y, c int32
	d = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if n != t {
		c = d
		goto a
	}
	switch n {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(x == y)
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b
	return base.B2i32(v == w)
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e == f {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != u {
		c = d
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
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q == r {
		goto h
	}
	l = q - r
b:
	m.StepsLeft = b
	return base.B2i32(l == 0)
f:
	m.StepsLeft = b
	return 1
h:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto g
	}
	l = h
	goto b
}
func Fn630(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, l, f, n, o, h, p, i, j, k, q int32
	_ = n
	c = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 < c) {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = g + 4
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) < uint32(l) {
		i = d
		j = e
		k = g
		goto c
	}
	f = e
d:
	m.StepsLeft = a - 1
	n = Fn5063(m, l0, f, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(h)+12))
	i = h
	j = f
	k = p
c:
	*(*int32)(unsafe.Add(b, uint32(i+k)+16)) = 538976288
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = j
	c = c - 1
	goto a
b:
	f = 4
	goto d
e:
	m.StepsLeft = a
	return
}
func Fn689(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, c, j, k, e, l, f, n int32
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	i = *(*int32)(unsafe.Add(b, uint32(h)+28))
	m.StepsLeft = a - 1
	c = Fn3243(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	m.StepsLeft = a - 1
	Fn4524(m, 8594423, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, e, d, g, h, i int32
	var j int64
	f = m.G0
	b = f - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e&2 != 0 {
		goto b
	}
	if e&1 != 0 {
		goto c
	}
	if e&268435456 != 0 {
		goto d
	}
	d = 8478330
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if g == 1 {
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	Fn4515(m, l0, 8976020, b+16)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto f
	}
g:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	d = 8451007
	goto a
c:
	d = 8732173
	goto a
d:
	d = 8603224
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	Fn4515(m, l0, 8827816, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto g
	}
f:
	m.StepsLeft = c
	return
}
func Fn725(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, f, j, d, k, l, g, n int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(f)+4))
		d = j + 16
	} else {
		d = 9059171
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if k != 0 {
		g = 8913241
	} else {
		g = 9059171
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	m.StepsLeft = c - 1
	Fn4517(m, 16, 8522763, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, f, k, h, r, l, e, s, i, j, n, o, c, g, t, u int32
	var p, d, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	f = q - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = f + 12
	e = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		d = e
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		d = e
		goto a
	}
	c = j - 48
	g = i + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = c
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		d = e
		goto a
	}
	c = c*10 + p
	g = g + 1
	goto g
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	y = Fn4595(m, k, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	w = Fn4604(m, k, v, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t == 45 {
		goto j
	}
	if c < 0 {
		d = e
		goto a
	}
k:
	d = 1
	goto a
j:
	if c-1 < 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0 - c
	goto k
d:
	m.StepsLeft = a
	return
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j, k int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn5030(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	e = d + 16
	if l3 != 0 {
		goto b
	}
c:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+e))) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn4604(m, i, l1, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	base.MemoryCopy(m, e, l2, l3)
	goto c
}
func Fn756(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, f, i, j, k, l int32
	_ = k
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5030(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto b
	}
c:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn4602(m, j, c)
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
b:
	base.MemoryCopy(m, f, l1, d)
	goto c
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j, k int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn5030(m, l2&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	e = d + 16
	if l2 != 0 {
		goto b
	}
c:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+e))) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn4602(m, i, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	base.MemoryCopy(m, e, l1, l2)
	goto c
}
func Fn801(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, f, i, j, k int32
	_ = j
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5030(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto b
	}
c:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	j = Fn794(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	base.MemoryCopy(m, f, l1, d)
	goto c
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e, h, i, j int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn5030(m, l2&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	e = d + 16
	if l2 != 0 {
		goto b
	}
c:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+e))) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	i = Fn794(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	base.MemoryCopy(m, e, l1, l2)
	goto c
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, g, j int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn23713(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5030(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int64)(unsafe.Add(b, uint32(e)+4)) = 22
	f = e + 16
	if d != 0 {
		goto b
	}
c:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(g)
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn808(m, l0, l1, l2, l3, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	base.MemoryCopy(m, f, l4, d)
	goto c
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, f, i int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn5030(m, l5&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l5
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 22
	e = d + 16
	if l5 != 0 {
		goto b
	}
c:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(l5+e))) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn808(m, l0, l1, l2, l3, c)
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
b:
	base.MemoryCopy(m, e, l4, l5)
	goto c
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, e, l, a, f, d, g, n, h int32
	var i, j, o, p int64
	k = l1
	e = 0
	l = m.G0
	a = l - 16
	m.G0 = a
	*(*uint16)(unsafe.Add(b, uint32(a)+14)) = uint16(e)
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	f = -1
	if l2 == e {
		d = f
	} else {
		i = *(*int64)(unsafe.Add(b, uint32(l2)))
		if 2147482 < uint64(i) {
			d = f
		} else {
			j = 1000
			o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
			p = base.I64_div_s(o, j)
			d = base.I32_wrap_i64(i*j + p)
		}
	}
	m.StepsLeft = c - 1
	g = Fn23509(m, a+8, 1, d)
	b = m.M
	c = m.StepsLeft
	n = int32(*(*int16)(unsafe.Add(b, uint32(a)+14)))
	m.G0 = a + 16
	if 0 < g {
		h = n
	} else {
		h = g
	}
	m.StepsLeft = c
	return h
}
func Fn843(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, h, c, f, i, j, p, k, l, g, d, e, q, n, r int32
	o = m.G0
	h = 1024
	c = o - h
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn23564(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	if uint32(h) <= uint32(i) {
		j = 1023
		base.MemoryCopy(m, c, f, j)
		p = 0
		*(*uint8)(unsafe.Add(b, uint32(c+j))) = uint8(p)
		l = 68
	} else {
		k = i + 1
		if k != 0 {
			base.MemoryCopy(m, c, f, k)
		} else {
		}
		l = 0
	}
	if l != 0 {
		g = 8532440
	} else {
		g = c
	}
	m.StepsLeft = a - 1
	d = Fn23713(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5030(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		base.MemoryCopy(m, n, g, d)
	} else {
	}
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(d+n))) = uint8(r)
	m.G0 = c + 1024
	m.StepsLeft = a
	return e
}
func Fn855(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, k, d, h, g, l, e, n, o, b, i, p, q, r, j, s int32
	f = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == f {
		b = f
		goto a
	}
	m.StepsLeft = c - 1
	g = Fn4552(m, h, 8697508, 27)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		b = f
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 6 {
		b = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&64 != 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8390434
	if b != 0 {
		goto d
	}
	i = 8567524
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn23443(m, 0, 2, 8574019, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	j = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4982(m, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	i = b + 16
	goto e
c:
	m.StepsLeft = c
	return
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, e, d, g, h, b, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(e) <= uint32(d) {
		goto a
	}
	if uint32(e) < uint32(l2+d) {
		goto b
	}
	b = l2
c:
	if b != 0 {
		goto d
	}
e:
	return 0
d:
	if b != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + b
	return b
a:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	h = g | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(h)
	goto e
b:
	b = e - d
	goto c
f:
	base.MemoryCopy(m, l1, d+f+16, b)
	goto g
}
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, f, g, e, k, l, d, n, o, p, q int32
	m.StepsLeft = b - 1
	c = Fn5038(m, 1, 40)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if l2 != 0 {
		goto b
	}
c:
	if l0 == 4 {
		goto d
	}
	f = 8799473
e:
	if l0 == 1 {
		goto f
	}
	g = f
g:
	m.StepsLeft = b - 1
	e = Fn3169(m, 9128356, c, 0, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = l | 2
	m.StepsLeft = b - 1
	d = Fn943(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = e
		o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
		p = o | 16
		*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(p)
		q = *(*int32)(unsafe.Add(a, uint32(d)+84))
		*(*int32)(unsafe.Add(a, uint32(d)+84)) = q | 128
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	i = Fn5039(m, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto c
d:
	f = 8799481
	goto e
f:
	g = 8797458
	goto g
}
func Fn967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, d int64
	var e, f, u, g, v, w, x, y, o, h, p, q, i, j, k, c int32
	var r, l, n, s int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	d = t
	e = 8
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = u + e
	v = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if l1 != v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if l2 != w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	o = x + y
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(h == 0)|base.B2i32(h != p) != 0 {
		l = h
		n = p
		goto b
	}
	q = 1
	i = l3 + q
	j = o + q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if c == 0 {
		l = c
		n = k
		goto b
	}
	r = 1
	if c == k {
		i = i + r
		j = j + r
		goto f
	}
	l = c
	n = k
b:
	if l-n == 0 {
		s = f
		goto c
	}
a:
	d = d - 1
	e = e + 20
	f = f + 1
	goto d
g:
	m.StepsLeft = b
	return s
c:
	goto g
e:
	s = -9999999
	goto c
}
func Fn1009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, e, f, g, h, l, n, j, k int32
	m.StepsLeft = a - 1
	c = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	if l0 == l1 {
		goto a
	}
	if uint32(c) < uint32(d) {
		goto b
	}
	i = d
c:
	e = l0
	f = l1
	g = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto e
	}
	h = 1
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[14]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[14]))))
	if j == k {
		e = e + h
		f = f + h
		g = g - h
		goto d
	}
	m.StepsLeft = a
	return j - k
a:
	m.StepsLeft = a
	return 0
b:
	i = c
	goto c
e:
	m.StepsLeft = a
	return c - d
}
func Fn1030(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int64
	var g, d, h, i, e, j, k, f, l int32
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 2147483648 <= uint64(c) {
		m.StepsLeft = b - 1
		Fn1026(m)
		a = m.M
		b = m.StepsLeft
		g = m.ExcPending
		if g != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return -1
	}
	d = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	e = -4
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i & e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = j & e
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if k != 0 {
		f = 3
	} else {
		f = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l & -4
	m.StepsLeft = b
	return 0
}
func Fn1038(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, d, i, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-16)))
	k = *(*int32)(unsafe.Add(a, uint32(c-8)))
	m.StepsLeft = b - 1
	Fn1028(m, l1, j, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d&65280 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	m.StepsLeft = b
	return
}
func Fn1066(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aw, S, T, l, d, e, n, U, o, p, q, r, ax, ay, V int32
	var W, X, Y, Z, aa, s, t, u, f, g, v, ab, w, x, y, z int32
	var az, aA, ac, ad, ae, af, ag, ah, A, B, C, h, i, D, ai, E int32
	var F, G, H, aB, aC, aj, ak, al, am, an, ao, I, J, K, j, k int32
	var L, ap, N, O, P, Q, aD, aE, aq, ar, as, at, au, av, R, aF int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	S = aw - 9
	if int32(1)<<(uint(S)%32)&8388639 != 0 {
		goto g
	}
	T = 0
h:
	if T != 0 {
		goto b
	}
	l = 8739454
	m.StepsLeft = a - 1
	d = Fn23713(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn23713(m, l)
	b = m.M
	a = m.StepsLeft
	if c == l {
		goto i
	}
	if uint32(d) < uint32(e) {
		goto j
	}
	n = e
k:
	if 2 < uint32(n) {
		goto l
	}
	U = n
m:
	o = c
	p = l
	q = U
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto o
	}
	r = 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[14]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[14]))))
	if V == W {
		o = o + r
		p = p + r
		q = q - r
		goto n
	}
	s = V - W
c:
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = 8734336
	m.StepsLeft = a - 1
	f = Fn23713(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn23713(m, u)
	b = m.M
	a = m.StepsLeft
	if t == u {
		goto p
	}
	if uint32(f) < uint32(g) {
		goto q
	}
	v = g
r:
	if 2 < uint32(v) {
		goto s
	}
	ab = v
t:
	w = t
	x = u
	y = ab
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto v
	}
	z = 1
	az = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[14]))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[14]))))
	if ac == ad {
		w = w + z
		x = x + z
		y = y - z
		goto u
	}
	A = ac - ad
d:
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	C = 8429188
	m.StepsLeft = a - 1
	h = Fn23713(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn23713(m, C)
	b = m.M
	a = m.StepsLeft
	if B == C {
		goto w
	}
	if uint32(h) < uint32(i) {
		goto x
	}
	D = i
y:
	if 2 < uint32(D) {
		goto z
	}
	ai = D
A:
	E = B
	F = C
	G = ai
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 0 {
		goto C
	}
	H = 1
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[14]))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[14]))))
	if aj == ak {
		E = E + H
		F = F + H
		G = G - H
		goto B
	}
	I = aj - ak
e:
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = 8633244
	m.StepsLeft = a - 1
	j = Fn23713(m, J)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn23713(m, K)
	b = m.M
	a = m.StepsLeft
	if J == K {
		goto D
	}
	if uint32(j) < uint32(k) {
		goto E
	}
	L = k
F:
	if 2 < uint32(L) {
		goto G
	}
	ap = L
H:
	N = J
	O = K
	P = ap
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == 0 {
		goto J
	}
	Q = 1
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+uint32(_consts[14]))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[14]))))
	if aq == ar {
		N = N + Q
		O = O + Q
		P = P - Q
		goto I
	}
	R = aq - ar
f:
	if R != 0 {
		goto b
	}
a:
	aF = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = aF + 2
b:
	m.StepsLeft = a
	return
g:
	T = base.B2i32(uint32(S) <= 23)
	goto h
i:
	s = 0
	goto c
j:
	n = d
	goto k
l:
	U = 2
	goto m
o:
	X = 2
	if uint32(X) < uint32(d) {
		goto K
	}
	Y = d
L:
	Z = 2
	if uint32(Z) < uint32(e) {
		goto M
	}
	aa = e
N:
	s = Y - aa
	goto c
K:
	Y = X
	goto L
M:
	aa = Z
	goto N
p:
	A = 0
	goto d
q:
	v = f
	goto r
s:
	ab = 2
	goto t
v:
	ae = 2
	if uint32(ae) < uint32(f) {
		goto O
	}
	af = f
P:
	ag = 2
	if uint32(ag) < uint32(g) {
		goto Q
	}
	ah = g
R:
	A = af - ah
	goto d
O:
	af = ae
	goto P
Q:
	ah = ag
	goto R
w:
	I = 0
	goto e
x:
	D = h
	goto y
z:
	ai = 2
	goto A
C:
	al = 2
	if uint32(al) < uint32(h) {
		goto S
	}
	am = h
T:
	an = 2
	if uint32(an) < uint32(i) {
		goto U
	}
	ao = i
V:
	I = am - ao
	goto e
S:
	am = al
	goto T
U:
	ao = an
	goto V
D:
	R = 0
	goto f
E:
	L = j
	goto F
G:
	ap = 2
	goto H
J:
	as = 2
	if uint32(as) < uint32(j) {
		goto W
	}
	at = j
X:
	au = 2
	if uint32(au) < uint32(k) {
		goto Y
	}
	av = k
Z:
	R = at - av
	goto f
W:
	at = as
	goto X
Y:
	av = au
	goto Z
}
func Fn1217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, h, i, j, g, k, l, n, o, p, d int32
	c = 0
	m.StepsLeft = a - 1
	e = Fn4552(m, l1, 8681281, 13)
	b = m.M
	a = m.StepsLeft
	if e == c {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn4552(m, l1, 8688948, 8)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		d = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if h != 4 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(i-4) < 4294967293 {
		d = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if j != 6 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	l = Fn23713(m, g+16)
	b = m.M
	a = m.StepsLeft
	if k != l {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	o = Fn1214(m, n, g, 0)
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
b:
	m.StepsLeft = a
	return 0
}
func Fn1229(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, f, n, g, h, i, j, o, p, q, r, s int32
	var t, u int32
	_ = r
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != c {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 7 {
		goto c
	}
	g = 6
	h = 9
	i = f
	j = 1
d:
	m.StepsLeft = a - 1
	Fn691(m, h, j, 0, g, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	q = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	r = Fn737(m, l1, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn1230(m, t-16, p)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn690(m, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn1252(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, j, f, c, d, k, g, l int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn1122(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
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
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	c = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(l)
	goto d
e:
	base.MemoryCopy(m, g, f, c)
	goto f
}
func Fn1264(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, g, i, e, p, q, c, j, k, f, r, s, t, u, v int32
	var l, w, d, x, h, y, z int32
	var A int64
	n = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	g = n
	i = 0
	e = o
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		m.StepsLeft = a
		return
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if p&4 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+20))
	c = q
	j = e + 24
g:
	if c == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if base.B2i32(k == 0)|base.B2i32(k == 10) != 0 {
		goto c
	}
	f = 0
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch r - 3 {
	case 0:
		goto h
	default:
		d = f
	case 2:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 8:
		goto l
	case 13:
		goto m
	case 15:
		goto n
	}
a:
	h = d
d:
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn1168(m, y, c, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto o
	}
c:
	g = g - 1
	i = c
	e = j
	goto e
f:
	c = i
	j = e + 16
	goto g
b:
	h = 1
	goto d
n:
	m.StepsLeft = a - 1
	x = Fn23700(m, c+16, 8670346, 18)
	b = m.M
	a = m.StepsLeft
	h = base.B2i32(x == 0)
	goto d
m:
	l = 16
	m.StepsLeft = a - 1
	w = Fn23700(m, c+l, 8670378, l)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(w == 0)
	goto a
l:
	m.StepsLeft = a - 1
	v = Fn23700(m, c+16, 8507494, 11)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	d = f
	goto a
k:
	A = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if A == 7809653462537629289 {
		goto b
	}
	d = f
	goto a
h:
	m.StepsLeft = a - 1
	u = Fn23700(m, c+16, 8738968, 3)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto b
	}
	d = f
	goto a
j:
	m.StepsLeft = a - 1
	t = Fn23700(m, c+16, 8440373, 7)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto b
	}
	d = f
	goto a
i:
	m.StepsLeft = a - 1
	s = Fn23700(m, c+16, 8432405, 5)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		d = f
		goto a
	}
	goto b
o:
	m.StepsLeft = a
	return
}
func Fn1270(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, j, k, l, c int32
	var f, g, h, i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(b-20)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b-24)))
		f = *(*int64)(unsafe.Add(a, uint32(e)+176))
		g = *(*int64)(unsafe.Add(a, uint32(d)+176))
		if f == g {
			h = *(*int64)(unsafe.Add(a, uint32(d)+48))
			i = *(*int64)(unsafe.Add(a, uint32(e)+48))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(b-6))))
			if j == 1 {
				c = base.B2i32(h < i)
			} else {
				c = base.B2i32(h <= i)
			}
		} else {
			c = base.B2i32(g <= f)
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		l = *(*int32)(unsafe.Add(a, uint32(b-12)))
		c = base.B2i32(l <= k)
	}
	return 0 - c
}
func Fn1278(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, u, v, c, d, e, f, H, I, w, x, g, J, h, y, z int32
	var i, j, k, l, K, L, A, B, n, N, C, D, E, o, p, q int32
	var r, O, P, F, G, s int32
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t == 6 {
		goto e
	}
	h = t
f:
	if h == 3 {
		goto g
	}
	C = h
h:
	if C != 4 {
		goto i
	}
	D = l0 + 16
	E = 8689694
	if D == E {
		goto j
	}
	o = D
	p = E
	q = 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto l
	}
	r = 1
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[16]))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[16]))))
	if F == G {
		o = o + r
		p = p + r
		q = q - r
		goto k
	}
	s = F - G
a:
	m.StepsLeft = a
	return base.B2i32(s == 0)
b:
	m.StepsLeft = a
	return 1
e:
	u = l0 + 16
	v = 8457997
	if u == v {
		goto m
	}
	c = u
	d = v
	e = 6
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto o
	}
	f = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[16]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[16]))))
	if w == x {
		c = c + f
		d = d + f
		e = e - f
		goto n
	}
	g = w - x
c:
	if g == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = J
	goto f
m:
	g = 0
	goto c
o:
	g = 0
	goto c
g:
	y = l0 + 16
	z = 8413376
	if y == z {
		goto p
	}
	i = y
	j = z
	k = 3
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto r
	}
	l = 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[16]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[16]))))
	if A == B {
		i = i + l
		j = j + l
		k = k - l
		goto q
	}
	n = A - B
d:
	if n == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	C = N
	goto h
p:
	n = 0
	goto d
r:
	n = 0
	goto d
i:
	m.StepsLeft = a
	return 0
j:
	s = 0
	goto a
l:
	s = 0
	goto a
}
func Fn1369(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, a, e, f, g, h, i, j, k, l int32
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	m.StepsLeft = c - 1
	f = Fn728(m, e, 8478847, a)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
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
	h = *(*int32)(unsafe.Add(b, uint32(a)+28))
	i = *(*int32)(unsafe.Add(b, uint32(a)+20))
	j = *(*int32)(unsafe.Add(b, uint32(a)+24))
	k = *(*int32)(unsafe.Add(b, uint32(a)+16))
	m.StepsLeft = c - 1
	Fn1305(m, h, i, j, k, 0)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto c
}
func Fn1383(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, e, f, l, c, n, g, h, o, p, q, r int32
	d = *(*int32)(unsafe.Add(b, _consts[17]))
	if d != 0 {
		goto c
	}
d:
	if l0 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = 58
	m.StepsLeft = a - 1
	f = Fn23705(m, k, e)
	b = m.M
	a = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if l == e {
		goto e
	}
	c = 0
f:
	if c == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(g)
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	o = Fn23713(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1384(m, h, o, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(n)
b:
	m.StepsLeft = a - 1
	Fn85(m, 46009520, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn411(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	i = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 46009520)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i&1 == 0 {
		goto g
	}
	goto d
a:
	m.StepsLeft = a
	return
e:
	c = f
	goto f
}
func Fn1391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, A, c, p, q, r, s, h, d, i, e, j, t, B, C, k int32
	var u, v, w, l, n, D, E, F, x, y, G, o, H, z, I, J int32
	var K, L, f int32
	_ = J
	g = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, _consts[18]))
	if p == g {
		f = g
		goto a
	}
	q = 8809964
	if l1 == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if r != 0 {
		goto e
	}
	w = q
f:
	l = w
	n = 0
c:
	m.StepsLeft = a - 1
	D = Fn23599(m, n)
	b = m.M
	a = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	F = Fn23599(m, E)
	b = m.M
	a = m.StepsLeft
	x = D - F
g:
	if x == 0 {
		f = g
		goto a
	}
	m.StepsLeft = a - 1
	y = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if y == 0 {
		f = g
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn5039(m, y)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	z = *(*int32)(unsafe.Add(b, _consts[19]))
	if z == 0 {
		f = o
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn23713(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 3, l0, c+12, I, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = L
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
d:
	x = 0
	goto g
e:
	s = 1
	h = l0 + s
	d = q
	i = l1 - s
	e = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	t = 0
	if base.B2i32(j == t)|base.B2i32(i == t) != 0 {
		l = d
		n = e
		goto c
	}
	if e != j {
		goto i
	}
j:
	k = 1
	u = d + k
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if v != 0 {
		h = h + k
		d = u
		i = i - k
		e = v
		goto h
	}
	w = u
	goto f
i:
	m.StepsLeft = a - 1
	B = Fn23599(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn23599(m, j)
	b = m.M
	a = m.StepsLeft
	if B != C {
		l = d
		n = e
		goto c
	}
	goto j
b:
	m.StepsLeft = a
	return 0
}
func Fn1394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, k, l, n, o, e, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	d = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	k = Fn4587(m, 46009864, d, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	e = o - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 16
	if k != 0 {
		goto c
	}
	f = -1
d:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	f = 0
	goto d
}
func Fn1410(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, e, i, f, j, g, k, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j - 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn1405(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	goto d
e:
	m.StepsLeft = b - 1
	Fn94(m, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
}
func Fn1793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, h, i, u, j, k, v, w, l, n, o, c, p, q, r int32
	var x, g, s, y, e, z, t int32
	var A int64
	f = l1 + 32
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d = Fn4635(m, l1, f)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 12 {
		goto d
	}
	j = d
	k = h
e:
	if k&255 == 0 {
		goto f
	}
	o = j
g:
	c = o
h:
	if c == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p&65280 == 0 {
		e = c
		goto a
	}
	if p&255 == 10 {
		goto j
	}
	g = c
k:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
	e = g
a:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	t = z
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	m.StepsLeft = b
	return
c:
	c = 0
	goto h
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	j = i
	k = u
	goto e
f:
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	w = Fn4631(m, l1, f)
	a = m.M
	b = m.StepsLeft
	l = w
n:
	n = 0
	if l == n {
		goto b
	}
	o = n
	goto g
m:
	m.StepsLeft = b - 1
	v = Fn4630(m, l1, f)
	a = m.M
	b = m.StepsLeft
	l = v
	goto n
i:
	t = 2
	goto l
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if x == 0 {
		e = r
		goto a
	}
	g = r
	goto k
}
func Fn1799(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, K, q, L, r, s, N, t, u, v, w, O, c, P, x, g int32
	var y, z, Q, A, B, R, C, D, E, k, d, l, S, F, G, h int32
	var n, T, U, H, i, o, V, W, j, I, X, J, f, Y, Z, aa int32
	var e int32
	p = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != p {
		goto d
	}
	s = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if uint32((N-7)&255) < 2 {
		goto e
	}
	t = 1
	u = 9
	v = s
	w = 6
f:
	m.StepsLeft = a - 1
	Fn691(m, u, t, 0, w, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	c = Fn1792(m, s, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	x = c + 32
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn4635(m, c, x)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if y == 12 {
		goto i
	}
	A = g
	B = y
j:
	if B&255 == 0 {
		goto k
	}
	D = A
l:
	E = D
m:
	if E != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return
d:
	q = 1
	m.StepsLeft = a - 1
	Fn690(m, q, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 0
		t = r
		u = p
		v = 0
		w = r
		goto f
	}
b:
	m.StepsLeft = a
	return
h:
	E = 0
	goto m
i:
	z = *(*int32)(unsafe.Add(b, uint32(g)))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(z)+8)))
	A = z
	B = Q
	goto j
k:
	m.StepsLeft = a - 1
	R = Fn4630(m, c, x)
	b = m.M
	a = m.StepsLeft
	C = 0
	if R == C {
		goto g
	}
	D = C
	goto l
n:
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(c+32)))
	if uint32(d) < uint32(k) {
		goto p
	}
	l = d
q:
	S = *(*int32)(unsafe.Add(b, uint32(c)+8))
	F = S & 4
	if F != 0 {
		goto r
	}
	H = 1
	i = d
	o = d*24 + 8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == l {
		e = H
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V+o))))
	if W != 0 {
		j = i
		I = H
		goto c
	}
	i = i + 1
	o = o + 24
	goto s
p:
	l = k
	goto q
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto o
c:
	if uint32(k) <= uint32(j) {
		e = I
		goto a
	}
	if F != 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	J = X + j*24
	f = *(*int32)(unsafe.Add(b, uint32(J)+20))
	if f != 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(b, uint32(J)+16))
	*(*int32)(unsafe.Add(b, uint32(l1))) = aa
v:
	e = 4
	goto a
r:
	G = 1
	h = d
	n = d<<4 | 8
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == l {
		e = G
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T+n))))
	if U != 0 {
		j = h
		I = G
		goto c
	}
	h = h + 1
	n = n + 16
	goto w
t:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	goto v
u:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if Y&64 == 0 {
		Z = *(*int32)(unsafe.Add(b, uint32(f)))
		*(*int32)(unsafe.Add(b, uint32(f))) = Z + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn1850(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0&-9 - 1 {
	case 0:
		if l1 != 0 {
			a = 612
		} else {
			a = 613
		}
		return a
	case 1:
		if l0&8 != 0 {
			if l1 != 0 {
				b = 614
			} else {
				b = 615
			}
			return b
		}
		if l1 != 0 {
			c = 616
		} else {
			c = 617
		}
		return c
	default:
		if l1 != 0 {
			g = 624
		} else {
			g = 625
		}
		return g
	case 4:
		if l1 != 0 {
			f = 622
		} else {
			f = 623
		}
		return f
	case 5:
		if l0&8 != 0 {
			if l1 != 0 {
				d = 618
			} else {
				d = 619
			}
			return d
		}
		if l1 != 0 {
			e = 620
		} else {
			e = 621
		}
		return e
	}
}
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, h, i, l, c, e, f, g, n, o int32
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	if d != 0 {
		k = *(*int32)(unsafe.Add(b, uint32(d)))
		h = k
	} else {
		h = 0
	}
	m.StepsLeft = a - 1
	i = Fn1916(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	if i != 0 {
	} else {
		c = d
		e = h
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c == 0 {
				break
			}
			f = c + e<<2 + 8
			g = e
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				n = *(*int32)(unsafe.Add(b, uint32(c)))
				if g < n {
					*(*int32)(unsafe.Add(b, uint32(f))) = 0
					f = f + 4
					g = g + 1
					continue
				}
				break
				break
			}
			o = *(*int32)(unsafe.Add(b, uint32(c)+4))
			c = o
			e = 0
			continue
			break
		}
	}
	m.StepsLeft = a
	return i
}
func Fn1925(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, k, l, h, d, n, i, j, e, f, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if l&8 == 0 {
		goto c
	}
	h = 10
d:
	d = 0
	m.StepsLeft = a - 1
	Fn691(m, h, c, d, d, d)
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
	i = 0
	if i < c {
		goto f
	}
	j = i
g:
	e = j
	f = l0 + 48
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1923(m, f, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = e - 1
	f = f + 16
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn690(m, g, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		h = g
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	j = c
	goto g
}
func Fn1927(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, k, l, h, d, n, i, j, e, f, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if l&8 == 0 {
		goto c
	}
	h = 10
d:
	d = 0
	m.StepsLeft = a - 1
	Fn691(m, h, c, d, d, d)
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
	i = 0
	if i < c {
		goto f
	}
	j = i
g:
	e = j
	f = l0 + 48
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1926(m, f, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = e - 1
	f = f + 16
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn690(m, g, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		h = g
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	j = c
	goto g
}
func Fn1938(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, e, l, n, f, g, h int32
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	if i == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	c = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4555(m, c, 16, 131, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	if l != 0 {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = c
	f = c
	g = 1
e:
	*(*int32)(unsafe.Add(a, _consts[21])) = g
	h = f
d:
	m.StepsLeft = b
	return h
f:
	n = *(*int32)(unsafe.Add(a, _consts[22]))
	f = n
	g = d + 1
	goto e
b:
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	if d != 0 {
		goto f
	}
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn1973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, h, i, j, k, c, d int32
	var g int64
	e = l4
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 647
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 648
	*(*int32)(unsafe.Add(a, uint32(l0))) = 649
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = g
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		c = l1
		d = l2
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn5040(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = j
	d = l2
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	m.StepsLeft = b
	return
b:
	f = 0
	c = f
	d = f
	goto a
c:
	m.StepsLeft = b - 1
	h = Fn5041(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		c = h
		d = l2
		goto a
	}
d:
	m.StepsLeft = b
	return
}
func Fn2046(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, x, j, y, k, e, z, l, n, o, p, A, B, f, C, D int32
	var E, c, g, d, q, r, s, t, u, F, G, v, H, w, h, I int32
	var J, K, L int32
	_ = K
	i = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != i {
		goto d
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 7 {
		goto e
	}
	l = e
	n = 9
	o = 6
	p = 1
f:
	m.StepsLeft = a - 1
	Fn691(m, n, p, 0, o, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if B != 7 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	C = *(*int32)(unsafe.Add(b, uint32(f)+8))
	D = *(*int32)(unsafe.Add(b, uint32(f)+16))
	E = *(*int32)(unsafe.Add(b, uint32(f)+20))
	c = D
	g = E
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto h
	}
	q = 8
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c+q))))
	if r != q {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+16))
	u = *(*int32)(unsafe.Add(b, _consts[23]))
	if t != u {
		goto j
	}
	v = s
k:
	H = *(*int32)(unsafe.Add(b, uint32(v-8)))
	w = int32(int64(d) | int64(int32(1)<<(uint(H-1)%32)))
l:
	c = c + (C<<1&8 ^ 24)
	g = g - 1
	d = w
	goto g
d:
	j = 1
	m.StepsLeft = a - 1
	Fn690(m, j, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		k = 0
		l = k
		n = i
		o = 0
		p = k
		goto f
	}
a:
	m.StepsLeft = a
	return
c:
	if h == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	K = Fn2044(m, J-56, h)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = 0
	goto c
h:
	h = d
	goto c
i:
	if r == 0 {
		w = d
		goto l
	}
	goto b
j:
	m.StepsLeft = a - 1
	F = Fn4769(m, t, u)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	v = G
	goto k
m:
	m.StepsLeft = a - 1
	Fn697(m, 1, 8489374, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn2121(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, g, i, j, n, h, c, d, o, k, p, f int32
	e = 0
	if l0 == e {
		f = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(l) < 3 {
		f = e
		goto a
	}
	g = l0 + 17
	i = 36
	m.StepsLeft = a - 1
	j = Fn23705(m, g, i)
	b = m.M
	a = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if n == i {
		goto b
	}
	h = 0
c:
	if h == 0 {
		f = e
		goto a
	}
	c = h - g
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto e
	}
f:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c+k))) = uint8(p)
	f = d
a:
	m.StepsLeft = a
	return f
b:
	h = j
	goto c
d:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, k, g, c)
	goto f
}
func Fn2122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, e, g, l, n, d, h, o, i, p, j, q, r, f int32
	m.StepsLeft = a - 1
	c = Fn2121(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		f = l1
		goto b
	}
	e = 0
	if c == e {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn4554(m, 46095916, c)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		d = e
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if l != 13 {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	d = n
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	i = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		goto d
	}
	if h&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	if d == 0 {
		f = l1
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if j != 0 {
		goto g
	}
e:
	f = d
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
g:
	m.StepsLeft = a - 1
	q = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = l1
		goto b
	}
	goto e
	goto e
}
func Fn2130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, c, g, d, h, j, k, l, n, o, e int32
	var p int64
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if l1 == f {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, n, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = p + base.I64_extend_i32_u(l1)
	e = f
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	d = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 65 <= uint32(d) {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn2133(m, l0, d, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
	goto a
e:
	m.StepsLeft = a - 1
	h = Fn2133(m, l0, 64, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		e = h
		goto a
	}
	d = d + -64
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn2252(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, e, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
b:
	c = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+48)) = 0
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if g != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e == h {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[24]))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, 9705424, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(b, _consts[24]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, 9705424, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = f
		goto d
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn2277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, e, n, o, p, q, r, f int32
	c = 0
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	if h == c {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	if i == 0 {
		e = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	if j == 0 {
		e = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[28]))
	if k == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	e = base.B2i32(l != 0)
a:
	if e != 1 {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n == 1 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn2276(m, l0, d+12, 9705424)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	f = c
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
d:
	f = 10
	goto b
e:
	f = 2
	goto b
c:
	m.StepsLeft = b
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn2267(m, l0, q, 9705424)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = 3
	goto b
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, f, g, d, k, l, n int32
	_ = j
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, 9705424, 1, 16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	if c == 0 {
		m.StepsLeft = b
		return 0
	}
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	j = base.B2i32(l1 == l2)
	if l1 == l2 {
		f = e
	} else {
		f = l2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if l1 == l2 {
		g = e
	} else {
		g = l1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(d)+52))
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = c
	m.StepsLeft = b
	return 1
}
func Fn2310(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, l, g, n, c, o, x, h, e, p, f int32
	var i, y, j, z, q, k, A, B, d, C, D, E, F, G int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l1
	s = 9705424
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, 4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+20))
	o = 0
	x = m.G0
	h = x - 16
	m.G0 = h
	e = 1
	if base.B2i32(g == o)|base.B2i32(n == o)|base.B2i32(uint32(c) <= uint32(n)) != 0 {
		d = e
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(p)
	f = h + 12
	m.StepsLeft = b - 1
	i = Fn2287(m, f, n, c)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(i == p)|base.B2i32(uint32(c) <= uint32(i)) != 0 {
		d = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if y != 46 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn2284(m, f, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn2287(m, f, i+1, c)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(j == 0)|base.B2i32(uint32(c) <= uint32(j)) != 0 {
		d = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z != 46 {
		d = e
		goto a
	}
	q = 1
	m.StepsLeft = b - 1
	Fn2284(m, f, g+q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn2287(m, f, j+q, c)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == 0)|base.B2i32(uint32(c) <= uint32(k)) != 0 {
		d = e
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A != 46 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn2284(m, f, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B = Fn2287(m, f, k+1, c)
	a = m.M
	b = m.StepsLeft
	if B != c {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn2284(m, f, g+3)
	a = m.M
	b = m.StepsLeft
	d = 0
a:
	m.G0 = h + 16
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	E = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, 9705424, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
	goto e
}
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, k, l, h, n, o, c, p, q, i, j, r, s, t int32
	var d int32
	_ = s
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f == 0 {
		goto c
	}
	h = e + 16
	m.StepsLeft = a - 1
	n = Fn2322(m, l0, h, h+f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
d:
	switch c {
	case 0:
		d = c
		goto b
	case 1:
		i = 8767195
		j = 46096552
		goto e
	default:
	}
	m.StepsLeft = a - 1
	p = Fn2332(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		d = -1
		goto b
	}
	i = 8632887
	j = 46096528
e:
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	s = Fn524(m, r, i, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = -1
b:
	m.StepsLeft = a
	return d
c:
	g = 0
	m.StepsLeft = a - 1
	k = Fn2322(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, f, j, c, k, l, n, o, p, g, d int32
	_ = l
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if k != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4699(m, c+8)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
e:
	p = *(*int32)(unsafe.Add(b, _consts[30]))
	if p != 0 {
		goto f
	}
	g = 0
g:
	d = g
b:
	m.StepsLeft = a
	return d
c:
	e = 0
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if h&64 != 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = i - 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	if f != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4616(m, l1)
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
d:
	m.StepsLeft = a - 1
	l = Fn803(m, c, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	g = -1
	goto g
}
func Fn2406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, g, n, c, o, h, p, i, q, j, d, k, e int32
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn2377(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = a - 1
	g = Fn2378(m, f, l1+4)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn2384(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	if c != 0 {
		goto e
	}
	d = 3
f:
	if d != 0 {
		e = d
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = k
	e = k
b:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 3
d:
	m.StepsLeft = a
	return 9
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	h = Fn2377(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	i = Fn2393(m, h, 512, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	j = 0
h:
	d = j
	goto f
g:
	j = i
	goto h
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, d, g, e, j, k, h, l, n, o, p, c int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = i - f
	g = d << 1
	if l2 == f {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn2374(m, f, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	o = Fn2376(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + g
	m.StepsLeft = a
	return c + d
c:
	m.StepsLeft = a - 1
	e = Fn2373(m, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if d == 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, e, k, d)
	c = e
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn2605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, c, g, e, j, k, h, l, n, o, p, d int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = i - f
	g = c << 1
	if l2 == f {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn2374(m, f, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	o = Fn2376(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = d + c>>1<<2
	m.StepsLeft = a
	return d + c
c:
	m.StepsLeft = a - 1
	e = Fn2373(m, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if c == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, e, k, c)
	d = e
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, f, d, j, k, g, h, l, n, o, c, p int32
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	e = i - l0 + l4
	f = e << 2
	if l0 == l1 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn2374(m, l0, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn2376(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
b:
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = c + (p - l0)
	*(*int32)(unsafe.Add(b, uint32(l3))) = c + e<<2
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	d = Fn2373(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = k - l0
	if g == 0 {
		c = d
		goto b
	}
	base.MemoryCopy(m, d, l0, g)
	c = d
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var c, b, i, g, j, h, f, k, l, n, d int32
	c = l0
	b = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < uint32(l0+l1<<2) {
		goto e
	}
	if uint32(b) <= uint32(c) {
		goto f
	}
b:
	m.StepsLeft = a - 1
	l = Fn2615(m, c, b, l2)
	e = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	d = l
a:
	m.StepsLeft = a
	return d
e:
	i = *(*int32)(unsafe.Add(e, uint32(b)))
	if i == 46 {
		goto g
	}
	h = c
h:
	c = h
	b = b + 4
	goto d
g:
	m.StepsLeft = a - 1
	g = Fn2615(m, c, b, l2)
	e = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if g != 0 {
		d = g
		goto a
	}
	h = b + 4
	goto h
c:
	m.StepsLeft = a
	return 0
f:
	f = 0
	if l1 == f {
		d = f
		goto a
	}
	k = *(*int32)(unsafe.Add(e, uint32(b-4)))
	if k != 46 {
		d = f
		goto a
	}
	goto b
	goto b
}
func Fn2647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, k, l, n, e, g, h, c, o, i, j int32
	f = *(*int32)(unsafe.Add(b, _consts[31]))
	if f == 0 {
		goto c
	}
	h = f
d:
	m.StepsLeft = a - 1
	c = Fn2415(m, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	j = i
e:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a
	return 2
c:
	m.StepsLeft = a - 1
	d = Fn2375(m, 1, 16)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[31])) = d
	if d != 0 {
		goto f
	}
	e = 3
g:
	if e != 0 {
		j = e
		goto e
	}
	g = *(*int32)(unsafe.Add(b, _consts[31]))
	if g == 0 {
		goto b
	}
	h = g
	goto d
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	l = Fn2413(m, d, 5, 12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto g
}
func Fn2656(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, d, g, e, h, f, a int32
	b = 0
	d = l1 - l0
	if uint32(d) < 2 {
		a = b
	} else {
		g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
		if 25 < uint32((g&223-65)&255) {
			a = b
		} else {
			e = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
			if base.B2i32(e != 124)&base.B2i32(e != 58) != 0 {
				a = b
			} else {
				if d == 2 {
					a = 1
				} else {
					h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
					f = h - 35
					if 57 < uint32(f&255) {
						a = 0
					} else {
						a = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(f)) % 64)))
					}
				}
			}
		}
	}
	return a & 1
}
func Fn2659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, i, f, j, k, g, l, n, o, p, h int32
	var q int64
	_ = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		g = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(i) < uint32(e) {
		goto e
	}
	f = e + 1
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, d, c, f)
b:
	m.StepsLeft = b
	return 0
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	n = Fn2619(m, l1, l2, g, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		goto f
	}
	h = 2
g:
	m.StepsLeft = b
	return h
e:
	m.StepsLeft = b - 1
	Fn2621(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = k
	goto a
d:
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	goto b
c:
	m.StepsLeft = b
	return 0
f:
	h = 0
	goto g
}
func Fn2660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, d, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if e != 0 {
		goto a
	}
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn2640(m, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	c = Fn2409(m, j, k+1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	if c == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = n + 1
	if d != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = p
	goto d
f:
	m.StepsLeft = b
	return 2
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, c, o, d)
	goto h
}
func Fn2712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, h, d, t, i, j, u, c, e, f, g, k, l, v, w int32
	var x, y, z, n, o, p, A, q int32
	if l1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	d = Fn5030(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = 16
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l0 + j
	e = u
	f = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = d + j + f
	if e == 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = e - 1
	if base.B2i32(k != 37)|base.B2i32(uint32(l) < 2) != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	w = Fn23598(m, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	y = Fn23598(m, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn869(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	n = c + 2
	o = e - 3
g:
	p = 1
	c = n + p
	e = o
	f = f + p
	goto e
b:
	m.StepsLeft = b
	return q
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r&64 != 0 {
		q = l0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	m.StepsLeft = b
	return l0
d:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	q = d
	goto b
f:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(k)
	n = c
	o = l
	goto g
}
func Fn2765(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, p, f, q, c, r, s, g, h, t, i, j, k, l, u int32
	var n, v, o, w int32
	d = 0
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn708(m, c, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto b
	}
	i = 9
	j = c
	k = g
	l = 4
e:
	m.StepsLeft = a - 1
	Fn691(m, i, k, 0, l, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = 0
	m.StepsLeft = a - 1
	Fn2724(m, l0, l1, n, v-8, 1, o, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn690(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = e
		j = d
		k = d
		l = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	n = s
	goto b
}
func Fn2803(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, h, i, j, k, e, l, n, f, o, p, q, r, s int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(d)+252))
	m.StepsLeft = a - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0-4)))
	j = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	e = m.T0[k].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c-4))) = e
	m.StepsLeft = a - 1
	Fn4415(m, c, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	f = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4681(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn5059(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4420(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2804(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, j, d, k, l, n, o, p, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, e, i, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	l = Fn4587(m, 46096456, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	f = p - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 16
	if l != 0 {
		goto c
	}
	g = -1
d:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	g = 0
	goto d
}
func Fn2839(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, d int32
	var j, k int64
	m.StepsLeft = b - 1
	c = Fn1390(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	if f != -1 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
	d = 65534
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	*(*int32)(unsafe.Add(a, _consts[33])) = d
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	if g != -1 {
		goto e
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, _consts[32])) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, _consts[33])) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*uint32)(unsafe.Add(a, _consts[34])) = uint32(j)
	k = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, _consts[35])) = k
	m.StepsLeft = b
	return
}
func Fn2860(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, j, d, k, g, l, c, n, o, p, q, e, r, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 1 {
		goto c
	}
	g = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if l == 6 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn4723(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if r&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn690(m, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, d, d, d, d)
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
d:
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
	e = c
	goto b
e:
	h = 6
	goto f
}
func Fn2876(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, f, q, c, r, s, g, t, u, h, v, i, j, k, d, e int32
	var l, w, x, n, o int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != 1 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch s - 7 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	f = 1
	m.StepsLeft = a - 1
	Fn690(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	t = *(*int32)(unsafe.Add(b, uint32(g)+20))
	u = *(*int32)(unsafe.Add(b, uint32(t)+76))
	if u != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	v = *(*int32)(unsafe.Add(b, _consts[36]))
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(h)+272))
	if j == i {
		goto f
	}
	k = j + 1
	d = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = k - 1
	l = 0
	if e == l {
		goto h
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)+288))
	x = *(*int32)(unsafe.Add(b, uint32(w+d)))
	if x != v {
		k = e
		d = d + 4
		goto g
	}
h:
	n = base.B2i32(e != l)
i:
	if n != 0 {
		goto j
	}
	o = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
f:
	n = 0
	goto i
j:
	o = 3
	goto k
}
func Fn2894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var h, k, b, i, e, f, l, g, j, c, n int32
	h = 0
	k = m.G0
	b = k - 512
	m.G0 = b
	*(*uint8)(unsafe.Add(d, uint32(b)+499)) = uint8(h)
	i = -1
	e = l2
	f = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		l = int32(*(*uint8)(unsafe.Add(d, uint32(l7+e&int32(int64(i<<(uint(l6)%32))^int64(i))))))
		*(*uint8)(unsafe.Add(d, uint32(b+f+498))) = uint8(l)
		g = f - 1
		j = int32(uint32(e) >> (uint(l6) % 32))
		if j != 0 {
			e = j
			f = g
			continue
		}
		break
		break
	}
	c = 0
	m.StepsLeft = a - 1
	Fn2893(m, l0, l1, b+g+499, l3, c, l4, l5, c-g, c, l8, c)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 512
	m.StepsLeft = a
	return
}
func Fn2984(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, o, x, y, O, P, e, z, A, p, B, Q, C, D, E int32
	var f, q, F, r, G, s, t, j, H, R, g, I, u, S, k, J int32
	var h, v, l, T, U, n, w, K, V, i, L, W, N, X, Y int32
	_ = P
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if c != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = R + 16
	m.StepsLeft = a - 1
	I = Fn23705(m, g, 61)
	b = m.M
	a = m.StepsLeft
	if g != I {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, _consts[37])) = 28
c:
	V = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn23726(m, V)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	L = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if L&64 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(i)))
	N = W - 1
	*(*int32)(unsafe.Add(b, uint32(i))) = N
	if N != 0 {
		goto a
	}
	if L&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4982(m, i)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	m.StepsLeft = a
	return
i:
	o = 0
	m.StepsLeft = a - 1
	x = Fn23705(m, c, 61)
	b = m.M
	a = m.StepsLeft
	if c != x {
		goto m
	}
n:
	m.StepsLeft = a - 1
	P = Fn23563(m, c)
	b = m.M
	a = m.StepsLeft
o:
	goto c
p:
	m.StepsLeft = a - 1
	Fn23540(m)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, _consts[38]))
	if e == 0 {
		f = o
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	if z == 0 {
		f = o
		goto e
	}
	A = z
	p = e
	B = o
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Q = Fn23715(m, c, A, y+1)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto r
	}
	C = B + 1
	D = p + 4
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		A = E
		p = D
		B = C
		goto q
	}
	f = C
e:
	q = f << 2
	F = q + 8
	r = *(*int32)(unsafe.Add(b, _consts[39]))
	if r == e {
		goto s
	}
	m.StepsLeft = a - 1
	s = Fn23725(m, F)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto f
	}
	t = 0
	if base.B2i32(f == t)|base.B2i32(q == t) == t {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn23726(m, r)
	b = m.M
	a = m.StepsLeft
	j = s
v:
	*(*int32)(unsafe.Add(b, _consts[39])) = j
	*(*int32)(unsafe.Add(b, _consts[38])) = j
	H = j + f<<2
	*(*int32)(unsafe.Add(b, uint32(H))) = c
	*(*int32)(unsafe.Add(b, uint32(H+4))) = 0
g:
	goto o
m:
	y = x - c
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c+y))))
	if O != 0 {
		goto p
	}
	goto n
r:
	*(*int32)(unsafe.Add(b, uint32(p))) = c
	goto g
f:
	m.StepsLeft = a - 1
	Fn23726(m, 0)
	b = m.M
	a = m.StepsLeft
	goto g
s:
	m.StepsLeft = a - 1
	G = Fn23728(m, r, F)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		j = G
		goto v
	}
	goto f
t:
	base.MemoryCopy(m, s, e, q)
	goto u
w:
	m.StepsLeft = a - 1
	Fn23540(m)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, _consts[38]))
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(k)))
	if J == 0 {
		goto b
	}
	h = k
	v = k
	l = J
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn23715(m, g, l, u)
	b = m.M
	a = m.StepsLeft
	if T != 0 {
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l+u))))
	if U != 61 {
		goto h
	}
	n = h
y:
	w = v + 4
	K = *(*int32)(unsafe.Add(b, uint32(w)))
	if K != 0 {
		h = n
		v = w
		l = K
		goto x
	}
	if n == w {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0
b:
	goto c
j:
	u = I - g
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g+u))))
	if S == 0 {
		goto w
	}
	goto k
h:
	if h != v {
		goto z
	}
A:
	n = h + 4
	goto y
z:
	*(*int32)(unsafe.Add(b, uint32(h))) = l
	goto A
l:
	m.StepsLeft = a - 1
	Fn23726(m, i)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return
}
func Fn3010(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, h, k, d, l, n, e, o, p, f, q, r, g, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if k&4 == 0 {
		f = h
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, d, n, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		f = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	f = d
a:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 0
	m.StepsLeft = b - 1
	Fn3256(m, f, q, r, g, j, i, g, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3104(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, j, k, l, c, n, o, f, g, h, p, i, q int32
	_ = k
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[40])) = e - 1
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if h != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = b - 1
	Fn3102(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	goto c
d:
	k = 46097932
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	c = l - 1
	*(*int32)(unsafe.Add(a, _consts[42])) = c
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(n) < uint32(c) {
		goto h
	}
	f = 0
i:
	g = f
j:
	*(*int32)(unsafe.Add(a, _consts[41])) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return
h:
	if !(uint32(c) <= 8) {
		o = *(*int32)(unsafe.Add(a, _consts[44]))
		f = o + c*12 - 108
		goto i
	}
	g = c*12 + 46097940
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = p
	goto f
g:
	m.StepsLeft = b
	return
}
func Fn3191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, b, f, g, i, j, k, l int32
	h = m.G0
	d = h - 16
	m.G0 = d
	if l2 == 1 {
		goto a
	}
	e = 36
b:
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b != 0 {
		goto d
	}
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return base.B2i32(b == 0)
a:
	e = 32
	goto b
f:
	l = *(*int32)(unsafe.Add(c, uint32(b)+24))
	b = l
	goto c
d:
	f = *(*int32)(unsafe.Add(c, uint32(b+e)))
	if f != 0 {
		goto g
	}
	g = 8704072
h:
	i = *(*int32)(unsafe.Add(c, uint32(b)))
	j = *(*int32)(unsafe.Add(c, uint32(i)+12))
	*(*int32)(unsafe.Add(c, uint32(d))) = j
	m.StepsLeft = a - 1
	Fn23443(m, 0, 2, g, d)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto i
	}
	goto e
g:
	if l1|base.B2i32(f != 1) != 0 {
		goto f
	}
	g = 8573498
	goto h
i:
	m.StepsLeft = a
	return 0
}
func Fn3232(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, c, n, e, o, f, p, g, q, h, i, r int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == 12 {
		goto b
	}
	d = l0
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if l == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 26 {
		goto e
	}
	h = c
	i = f
f:
	if i&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4681(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = k
	goto c
d:
	m.StepsLeft = b - 1
	Fn4697(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
g:
	m.StepsLeft = b
	return
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if p&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = g
	i = q
	goto f
}
func Fn3244(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, g, h, i, j, k, d, l, n, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto c
	}
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		f = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b - 1
	d = Fn5005(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1852399981
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d
	goto b
c:
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	h = Fn4808(m, g, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, b, g, h, e, i, j, k, l int32
	_ = g
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = d
	m.StepsLeft = a - 1
	g = Fn4495(m, b+24, d, l1, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if l0&512 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = e
	m.StepsLeft = a - 1
	Fn4517(m, 1, 8524179, b)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = e
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8524179, b+16)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn4982(m, j)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = b + 32
	m.StepsLeft = a
	return
}
func Fn3274(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, l, c, d, h, i, n, o, p, q, r, j, k int32
	_, _ = o, q
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if f != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(b, uint32(e)+80))
	c = l0 + 56
	d = l
	h = f << 2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn4588(m, g, i, c-8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
f:
	j = 4
	k = h - j
	if k != 0 {
		c = c + 16
		d = d + j
		h = k
		goto c
	}
	goto b
d:
	m.StepsLeft = a - 1
	o = Fn4610(m, g, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto f
	}
e:
	m.StepsLeft = a
	return
}
func Fn3304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, e, k, l, n, o, d int32
	c = 0
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&64 == c {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn3305(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if i&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = j - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	switch e {
	case 0:
		goto f
	case 1:
		goto b
	default:
		d = c
	}
c:
	m.StepsLeft = a
	return d
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = g + 1
	goto e
a:
	m.StepsLeft = a
	return 0
b:
	l = *(*int32)(unsafe.Add(b, _consts[30]))
	if l != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn4601(m, l0, l1, 46101488)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto c
f:
	m.StepsLeft = a - 1
	Fn4616(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn3417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, n, c, o, e, p, f, q, r, s int32
	_ = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 0 {
		goto c
	}
	d = l2
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	j = Fn4740(m, l0+i, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if l&6 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
c:
	m.StepsLeft = b - 1
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = 46101488
		goto d
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, e, l, n, d, o, f, p, g, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 12 {
		goto c
	}
	e = c
d:
	m.StepsLeft = b - 1
	Fn3620(m, l0+16, h, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if o == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4697(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 56
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = k
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, d, l, e, n, f, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn3623(m, l0+16, l0+g, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4697(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q + 56
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, k, l, e, n, o, d, p, f, q, g, r, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 12 {
		goto c
	}
	e = c
d:
	m.StepsLeft = b - 1
	Fn3612(m, l0+h, i, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4697(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t + 56
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	e = l
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, k, l, d, n, e, o, f, p, q, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn3615(m, l0+h, l0+g, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if n == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4697(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r + 56
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, c, i, d, j, k, l, n, o, p, q, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 6 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	o = Fn4723(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = q
e:
	m.StepsLeft = b
	return f + 28
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	f = l1
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	goto g
b:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn3741(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, e, p, f, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if g != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	m.StepsLeft = b - 1
	k = Fn4602(m, j, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3311(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, c, e, h, f, i, j, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = g - 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) <= uint32(d) {
		goto b
	}
	f = d
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+f*20)+11)))
	if j&6 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k | -2147483648
d:
	return l1 + 28
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l & 2147483647
	goto d
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if h&64 == 0 {
		goto a
	}
	f = e
	goto c
}
func Fn4115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, k, l, c, f, n, x, o, g, p, d, e, y, q int32
	var z, A, r, h, s, i, j, B, C, D, E, F, t, G, H, I int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(u+v)))
	if w == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return l1 + 28
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
d:
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f+(n|x)<<2)))
	if o == -1 {
		goto a
	}
	g = o + f
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == c {
		i = g
		goto b
	}
	d = g
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(y != n) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != z {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn23700(m, e+16, c+16, q)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		i = d
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == -1 {
		goto a
	}
	h = r + f
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != c {
		d = h
		e = s
		goto g
	}
	i = h
b:
	j = i
h:
	if j == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = Fn4812(m, j, l, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	if F != 0 {
		goto f
	}
	t = D
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(G+H))) = t
	goto e
a:
	j = 0
	goto h
i:
	t = 0
	goto k
j:
	m.StepsLeft = b
	return 0
}
func Fn4141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, e, k, l, f, g, n, o int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + h
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if d == 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d == 10 {
		f = c
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4515(m, 8, 8663516, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3951(m, c, e, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return o + 28
b:
	m.StepsLeft = a - 1
	Fn3833(m, f, g, 1, l1, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
c:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	f = j
	g = i
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn4143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, k, e, l, n, f, g, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	c = l0 + h
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if d == 12 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = l0 + k
	if d == 10 {
		f = c
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4515(m, 8, 8663516, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3951(m, c, e, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p + 28
b:
	m.StepsLeft = a - 1
	Fn3833(m, f, g, 8, l1, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
c:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	f = j
	g = l0 + i
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn4178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, e, l, n, o, p, q, r, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[30])) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+68))
	q = base.I32_div_s(l1-p, int32(28))
	m.StepsLeft = b - 1
	r = Fn4131(m, l0, l1, n, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = b
	return r
a:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if g != 1 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)+68))
		e = 28
		m.StepsLeft = b
		return k + d*e + e
	}
	m.StepsLeft = b - 1
	h = Fn3344(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn4217(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i, j, k, l int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if f == 8 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + g
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8419884, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j&6 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+k)+8)) = 0
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return l
}
func Fn4223(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, x, y, n, c, f, o, z, p, g, q, d, e, A, r, B int32
	var C, s, h, t, i, j, D, u, E, F, v, G, w, H, I, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x != 6 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(f+(o|z)<<2)))
	if p == -1 {
		goto a
	}
	g = p + f
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if q == c {
		i = g
		goto b
	}
	d = g
	e = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(A != o) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != B {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn23700(m, e+16, c+16, r)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		i = d
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == -1 {
		goto a
	}
	h = s + f
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t != c {
		d = h
		e = t
		goto f
	}
	i = h
b:
	j = i
g:
	if j != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = l1 + F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if G != 1 {
		k = v
		goto d
	}
	w = v
i:
	m.StepsLeft = b - 1
	H = Fn3344(m, l0, w)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	k = H
d:
	m.StepsLeft = b
	return k
e:
	m.StepsLeft = b
	return l1 + 28
a:
	j = 0
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	u = l1 + D
	E = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if E == 1 {
		w = u
		goto i
	}
	k = u
	goto d
j:
	m.StepsLeft = b
	return 0
}
func Fn4283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if i&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4616(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[30]))
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return l1 + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn4413(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, g, d, h, i, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	b = Fn5030(m, (e-int32(uint32(f^-1)>>30)&1)<<4+48)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738369
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	m.StepsLeft = c - 1
	Fn4419(m, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if j&64 != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b+l<<4+40))) = 0
	goto c
}
func Fn4414(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var e, f, i, b, d, j, k, g, l, h, n int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if i&32 == e {
	} else {
		b = l0 + 40
		d = e
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			j = *(*int32)(unsafe.Add(a, uint32(f)+24))
			if uint32(j) <= uint32(d) {
				break
			}
			if l1 != 0 {
				k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				if k == 0 {
				} else {
					g = b + 4
					l = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int32)(unsafe.Add(a, uint32(g))) = l | 2
				}
			} else {
				h = b + 4
				n = *(*int32)(unsafe.Add(a, uint32(h)))
				*(*int32)(unsafe.Add(a, uint32(h))) = n & -3
			}
			b = b + 16
			d = d + 1
			continue
			break
		}
	}
	m.StepsLeft = c
	return
}
func Fn4477(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, e, f, j, k, g, l, h, n int32
	i = m.G0
	b = i - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&4 != 0 {
		e = 8667800
	} else {
		e = 8755176
	}
	if d&1 != 0 {
		f = 8792794
	} else {
		f = e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l2 != 0 {
		g = l2 + 4
	} else {
		g = 46099648
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	if l2 != 0 {
		h = 9013472
	} else {
		h = 8688455
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	m.StepsLeft = c - 1
	Fn4521(m, 0, 8824447, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn4566(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, c, n, o, e int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&128 != 0 {
		goto c
	}
	if d == 8 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn5042(m, d<<4|8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	if c == 0 {
		goto e
	}
	n = 20
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(n)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = c - o<<2
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(e-8))) = -1
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn4980(m, d<<4|8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	i = Fn5042(m, 136)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	goto b
e:
	m.StepsLeft = a
	return -1
}
func Fn4585(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, l, f, n, g, h, o int32
	i = *(*int32)(unsafe.Add(b, _consts[47]))
	c = 4
	d = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.StepsLeft = a
		return
	}
	j = *(*int32)(unsafe.Add(b, _consts[48]))
	e = j + c
	k = *(*int32)(unsafe.Add(b, uint32(e-4)))
	if l0 == k {
		goto b
	}
c:
	c = c + 12
	d = d - 1
	goto a
b:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	f = Fn4580(m, l1, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = *(*int32)(unsafe.Add(b, _consts[48]))
		h = c + g + 4
		o = *(*int32)(unsafe.Add(b, uint32(h)))
		*(*int32)(unsafe.Add(b, uint32(g+f*12)+8)) = o
		*(*int32)(unsafe.Add(b, uint32(h))) = f
		goto c
	}
	m.StepsLeft = a
	return
}
func Fn4641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, l, c, n, d, o, e, p, f, g, q int32
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if h&4 != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j + 1
	m.StepsLeft = a - 1
	Fn4640(m, l0, 152, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 26 {
		goto f
	}
	f = l0
	g = d
g:
	if g&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4681(m, f)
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
	Fn4573(m, l0)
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
	Fn4616(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if o&2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(e)+4))
	f = e
	g = p
	goto g
}
func Fn4673(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, h, i, r, s, t, c, f, u, v, w, x, y, d int32
	var j, g, z, k, A, l, n, o int32
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	e = Fn4670(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 48
	i = e - h
	m.StepsLeft = b - 1
	Fn4622(m, i, l0-h, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e-28)))
	t = *(*int32)(unsafe.Add(a, uint32(e-32)))
	c = t
	f = s * 24
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto d
	}
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if u != 0 {
		goto e
	}
f:
	o = 24
	c = c + o
	f = f - o
	goto c
e:
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn4646(m, v<<3, i|1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if x == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(y != 10)|base.B2i32(j != 1) == 0 {
		goto g
	}
	l = j
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = l + 1
b:
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	l = A
	n = g
	goto h
}
func Fn4698(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, d, k, l, n, f, o, g, h, p int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto b
	}
	if d == 26 {
		goto c
	}
	g = c
	h = d
d:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4681(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[50])))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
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
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = o
	goto d
}
func Fn4699(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, e, o, f, p, g, h, q int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 26 {
		goto c
	}
	g = c
	h = e
d:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4681(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k&15<<2)+uint32(_consts[50])))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if o&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = p
	goto d
}
func Fn4701(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, d, c, j, e, k, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if h == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(i != 10)|base.B2i32(d != 1) == 0 {
		goto b
	}
	f = d
	g = b
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if e&65280 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k
	g = c
	goto c
}
func Fn4703(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, d, k, l, n, f, o, g, h, p, q int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto c
	}
	if d == 26 {
		goto d
	}
	g = c
	h = d
e:
	if h&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4681(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn5026(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d&15<<2)+uint32(_consts[50])))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = o
	goto e
}
func Fn4822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, f, i, j, k, l, n, o, d int32
	g = l1
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[51]))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	f = Fn4587(m, e, l0, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f != 0 {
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
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if j&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn5004(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
e:
	*(*int32)(unsafe.Add(b, uint32(f))) = d
	*(*uint8)(unsafe.Add(b, uint32(d)+8)) = uint8(g)
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	goto c
d:
	m.StepsLeft = a - 1
	k = Fn4980(m, 12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto e
}
func Fn4825(m *base.Module, l0 int32) int32 {
	f := m.M
	var c, a, d, e, b int32
	c = 1
	a = int32(*(*uint8)(unsafe.Add(f, uint32(l0)+24)))
	if uint32(a-16) < 6 {
		b = c
		goto a
	}
	d = a - 122
	if int32(1)<<(uint(d)%32)&67174403 != 0 {
		goto b
	}
	e = 0
c:
	if base.B2i32(uint32(a-114) < 2)|e != 0 {
		b = c
		goto a
	}
	switch a - 194 {
	case 0, 2:
		b = c
		goto a
	case 1:
		goto d
	default:
	}
	if base.B2i32(a == 48)|base.B2i32(a == 154)|(base.B2i32(a == 180)|base.B2i32(a == 189)) != 0 {
		b = c
		goto a
	}
d:
	b = 0
a:
	return b
b:
	e = base.B2i32(uint32(d) <= 26)
	goto c
}
func Fn4873(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, l, f, h, n, i, d, o, g, p, q, j, r, s, c int32
	var t, u int32
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if 3 <= uint32(e-768) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4517(m, 64, 8420674, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	switch h - 512 {
	case 0, 1, 3:
		goto c
	case 2:
		goto d
	default:
	}
	switch h - 768 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
	}
	i = 0
h:
	if i == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4517(m, 64, 8420475, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.B2i32(e != 550)&base.B2i32(e != 516) != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4517(m, 64, 8420625, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn4517(m, 64, 8413054, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = 1
	goto h
d:
	goto k
c:
	n = *(*int32)(unsafe.Add(b, uint32(f)+8))
	f = n
	goto g
i:
	d = 0
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if o != 256 {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if p != 64 {
		c = d
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if q != 6 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+8))
	r = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if r != 7 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn23700(m, j+16, 8835881, 7)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(s == 0)
b:
	if c != 0 {
		goto j
	}
	m.StepsLeft = a
	return
}
func Fn4892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, f, o, p, g, i, q, r, s, e, b, j, k, d, l, n int32
	var t, u int32
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	f = *(*int32)(unsafe.Add(a, uint32(h)+64))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(f == 0)|base.B2i32(o != 2) != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+68))
	g = p + f*28
	i = g - 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 2 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g-16)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != s {
		goto a
	}
	e = 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(g-28)+24)))
	if uint32(b-16) < 6 {
		d = e
		goto b
	}
	j = b - 122
	if int32(1)<<(uint(j)%32)&67174403 != 0 {
		goto c
	}
	k = 0
d:
	if base.B2i32(uint32(b-114) < 2)|k != 0 {
		d = e
		goto b
	}
	switch b - 194 {
	case 0, 2:
		d = e
		goto b
	case 1:
		goto e
	default:
	}
	if base.B2i32(b == 48)|base.B2i32(b == 154)|(base.B2i32(b == 180)|base.B2i32(b == 189)) != 0 {
		d = e
		goto b
	}
e:
	d = 0
b:
	if d == 0 {
		goto a
	}
	if l0 == 43 {
		goto f
	}
	l = 34
g:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(l)
a:
	n = 0
	m.StepsLeft = c - 1
	t = Fn4828(m, n, l0, l1, n)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l2
	m.StepsLeft = c
	return f
c:
	k = base.B2i32(uint32(j) <= 26)
	goto d
f:
	l = 18
	goto g
h:
	m.StepsLeft = c
	return 0
}
func Fn4894(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, c, d, i, e, j, k, l, g, n int32
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 3
	h = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(h)
	if l1 == f {
		goto b
	}
	c = l1 + 12
	d = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(i) <= uint32(d) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4895(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if k == 262 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4866(m, l0, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	c = c + 4
	d = d + 1
	goto c
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4904(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = g
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(g)
	goto e
}
func Fn5001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j, k int32
	e = l0 + 168
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4979(m, 8753069)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = a - 1
	Fn4979(m, 8753069)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	Fn4979(m, 8753069)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 != f {
		e = c + 8
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[53]))
	if (g-1)&d != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if uint32(h) < uint32(d) {
		goto e
	}
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn5029(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, k, e, f, l, n int32
	c = *(*int32)(unsafe.Add(b, _consts[54]))
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != 0 {
		goto c
	}
	if l0&4095 != 0 {
		goto a
	}
	d = l0 & -2097152
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if j != c {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e = l1 + 4095
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k - e&-4096
	f = 12
	m.StepsLeft = a - 1
	Fn4996(m, c, d, int32(uint32(l0)>>(uint(f)%32))&511, int32(uint32(e)>>(uint(f)%32)))
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(c)+212))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn4979(m, 8753069)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, j, k, l, d, e, n, f int32
	var h int64
	g = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	h = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if base.B2i32(int64(uint64(h)>>32) == 0) == g {
		goto b
	}
	d = base.I32_wrap_i64(h)
	m.StepsLeft = a - 1
	e = Fn5030(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if d == 0 {
		f = e
		goto a
	}
	base.MemoryFill(m, e, int32(0), d)
	f = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	j = *(*int32)(unsafe.Add(b, _consts[54]))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn4977(m, k, 8968462, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		f = g
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn5041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, d, k, f, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = l1 + 1
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn23725(m, e)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(k)
	f = d
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn4990(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[54]))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn4977(m, i, 8980670, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 0
		goto e
	}
f:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l0, l1)
	goto d
}
func Fn5060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, j, k, l, d, e, n, f int32
	var h int64
	g = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	h = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if base.B2i32(int64(uint64(h)>>32) == 0) == g {
		goto b
	}
	d = base.I32_wrap_i64(h)
	m.StepsLeft = a - 1
	e = Fn4980(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if d == 0 {
		f = e
		goto a
	}
	base.MemoryFill(m, e, int32(0), d)
	f = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	j = *(*int32)(unsafe.Add(b, _consts[54]))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn4977(m, k, 8968462, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		f = g
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn5075(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, j, e, k, f, h, i, l, g int32
	d = 0
	if l0 == d {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	if c < 0 {
		g = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32) int32)(m, c+1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if e == 0 {
		g = d
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+e))) = uint8(l)
f:
	g = e
a:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	f = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f))))
	*(*uint8)(unsafe.Add(b, uint32(f+e))) = uint8(h)
	if h == 0 {
		goto f
	}
	i = f + 1
	if c != i {
		f = i
		goto g
	}
	goto b
	goto b
}
func Fn5081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, e, j, k, g, l, h, f, i int32
	if base.B2i32(l0 == l1)|base.B2i32(l2 <= 0) != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	c = l0
	d = l1
	e = l2 - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[56]))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[56]))))
	h = k - l
	if h != 0 {
		i = h
		goto e
	}
	if e == 0 {
		goto a
	}
	f = 1
	if g != 0 {
		c = c + f
		d = d + f
		e = e - f
		goto d
	}
a:
	i = 0
e:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return 1
}
func Fn5109(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, d, f, i, g, j, k, e, l int32
	b = 0
	h = m.G0
	d = h - 16
	m.G0 = d
	f = 1450
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = f
	i = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(d))) = l1
	m.StepsLeft = a - 1
	j = Fn5542(m, b, b, b, b, b, 14, f, 3, b, l1, g, b, i-g, 9030815, d)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = 2
	e = 0
	m.StepsLeft = a - 1
	Fn5532(m, e, e, e, 14, e)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5121(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, g, d, h, t, i, u, j, v, c, w, k, l, e, n int32
	var x, o, y, p, z, A, q, r int32
	if l1 == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if s != 2 {
		} else {
			f = 0
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
			g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
			if g <= f {
			} else {
				d = 4
				h = g
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
					i = t + d
					u = *(*int32)(unsafe.Add(a, uint32(i-4)))
					if u != 0 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(i)))
						if j < 0 {
						} else {
							v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
							c = *(*int32)(unsafe.Add(a, uint32(v+j<<2)))
							if c == 0 {
							} else {
								w = *(*int32)(unsafe.Add(a, uint32(c)+8))
								if w != 2 {
								} else {
									k = 0
									*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
									l = *(*int32)(unsafe.Add(a, uint32(c)+24))
									if l <= k {
									} else {
										e = 4
										n = l
										for {
											b--
											if b < 0 {
												b = base.StepsOut(m, b)
											}
											x = *(*int32)(unsafe.Add(a, uint32(c)+28))
											o = x + e
											y = *(*int32)(unsafe.Add(a, uint32(o-4)))
											if y != 0 {
											} else {
												p = *(*int32)(unsafe.Add(a, uint32(o)))
												if p < 0 {
												} else {
													z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
													A = *(*int32)(unsafe.Add(a, uint32(z+p<<2)))
													m.StepsLeft = b - 1
													Fn5121(m, l0, A)
													a = m.M
													b = m.StepsLeft
												}
											}
											q = n - 1
											if q != 0 {
												e = e + 20
												n = q
												continue
											}
											break
											break
										}
									}
								}
							}
						}
					}
					r = h - 1
					if r != 0 {
						d = d + 20
						h = r
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn5171(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, k, l, n, e int32
	f = 0
	if l0 == -1 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 4294967294
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	i = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l0+1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(n)
	e = c
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, f, d, o, g, p, h, e, q, r, s, i, j, k int32
	var t, u, v int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if l != 0 {
		goto c
	}
d:
	if c == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(b, uint32(c)+44))
	h = p
h:
	e = h
i:
	if e == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn5482(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5442(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(i)+44)) = 0
	j = i
k:
	m.StepsLeft = a - 1
	k = Fn5445(m, j, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(u)+44)) = k
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6061(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if n != 1 {
		goto a
	}
	goto d
e:
	e = 0
	goto i
f:
	d = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o == 14 {
		h = d
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if g != 0 {
		d = g
		goto l
	}
	goto g
j:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = q
	goto k
b:
	m.StepsLeft = a
	return
}
func Fn5280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, b, d int32
	if l0 == 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	c = l1 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(c)>>8) == 0)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = e&6889572 | l1&74000869
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(f)+72)) = 2862
	} else {
	}
	if l1&524288 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+296))
		if b == 0 {
		} else {
			d = 0
			if b == d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
	return
}
func Fn5330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, e, f, j, k, l int32
	var d int64
	g = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 36)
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
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = -1
	m.StepsLeft = a - 1
	i = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	e = 1
	m.StepsLeft = a - 1
	f = Fn5172(m, l0, i, int32(uint32(l1)>>(uint(e)%32))&e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if f != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return c
}
func Fn5343(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, o, p, q, g, r, c, h, d, s, t, i, j, u, v int32
	var k, l, w, n int32
	_, _ = o, u
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f == e {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn5308(m, f, 1, 9059145)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = q + l1
	if g <= 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	c = r
	h = g
	d = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	i = h - d
	if i < c {
		goto d
	}
	j = c
e:
	m.StepsLeft = a - 1
	u = Fn5308(m, s, t*j, l0+24)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	l = k + d
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = w + l1
	if l < n {
		c = k
		h = n
		d = l
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	j = i
	goto e
}
func Fn5356(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, h, i, j, k, f, l, n, o, p, q, r, s, t int32
	var g int32
	_, _, _ = n, q, s
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch h - 3 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if g != 0 {
		c = g
		goto e
	}
	goto d
g:
	m.StepsLeft = a - 1
	n = Fn5308(m, d, 1, 8997743)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	q = Fn5339(m, d, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn5308(m, d, 1, 8912267)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)+40))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		goto h
	}
	f = 3
i:
	m.StepsLeft = a - 1
	Fn5307(m, i, j, -1, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
h:
	f = 1
	goto i
a:
	m.StepsLeft = a
	return
}
func Fn5365(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, d, i, j, k, l, n, o, c, p, e, g int32
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != i {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = c
a:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l < 0 {
		f = d
		goto c
	}
	goto e
b:
	m.StepsLeft = b
	return
}
func Fn5433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, j, g, k, h, l, i int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if f == 58 {
		goto a
	}
	d = f
	c = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	if d != 58 {
		goto d
	}
	g = l0 + c
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if k == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5073(m, l0, c-1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return g
b:
	i = 0
g:
	m.StepsLeft = a
	return i
a:
	i = l0
	goto g
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	d = j
	c = c + 1
	goto c
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
}
func Fn5526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, y, k, l, z, R, A, d, B, n, o, C, S, D, e, E int32
	var p, q, F, T, G, f, r, H, s, t, I, U, J, g, K, u int32
	var v, L, V, N, h, O, w, x, P, W, Q, i, c int32
	if l0|l1 == 0 {
		c = -1
		goto a
	}
	if l1 != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
k:
	c = 0
a:
	m.StepsLeft = a
	return c
h:
	j = 1
	y = 8853823
	if l1 == y {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	k = l1
	l = y
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if z != R {
		goto o
	}
	A = 1
	if z != 0 {
		k = k + A
		l = l + A
		goto n
	}
	d = 1
b:
	if d != 0 {
		c = j
		goto a
	}
	B = 8853788
	if l1 == B {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	n = l1
	o = B
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if C != S {
		goto s
	}
	D = 1
	if C != 0 {
		n = n + D
		o = o + D
		goto r
	}
	e = 1
c:
	if e != 0 {
		c = j
		goto a
	}
	E = 8853894
	if l1 == E {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	p = l1
	q = E
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if F != T {
		goto w
	}
	G = 1
	if F != 0 {
		p = p + G
		q = q + G
		goto v
	}
	f = 1
d:
	if f != 0 {
		c = j
		goto a
	}
	goto i
l:
	d = 1
	goto b
m:
	d = 0
	goto b
o:
	d = 0
	goto b
p:
	e = 1
	goto c
q:
	e = 0
	goto c
s:
	e = 0
	goto c
t:
	f = 1
	goto d
u:
	f = 0
	goto d
w:
	f = 0
	goto d
j:
	r = 1
	H = 8732968
	if l0 == H {
		goto x
	}
	if l0 == 0 {
		goto y
	}
	s = l0
	t = H
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if I != U {
		goto A
	}
	J = 1
	if I != 0 {
		s = s + J
		t = t + J
		goto z
	}
	g = 1
e:
	if g != 0 {
		c = r
		goto a
	}
	K = 8732916
	if l0 == K {
		goto B
	}
	if l0 == 0 {
		goto C
	}
	u = l0
	v = K
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if L != V {
		goto E
	}
	N = 1
	if L != 0 {
		u = u + N
		v = v + N
		goto D
	}
	h = 1
f:
	if h != 0 {
		c = r
		goto a
	}
	O = 8733077
	if l0 == O {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	w = l0
	x = O
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if P != W {
		goto I
	}
	Q = 1
	if P != 0 {
		w = w + Q
		x = x + Q
		goto H
	}
	i = 1
g:
	if i != 0 {
		c = r
		goto a
	}
	goto k
x:
	g = 1
	goto e
y:
	g = 0
	goto e
A:
	g = 0
	goto e
B:
	h = 1
	goto f
C:
	h = 0
	goto f
E:
	h = 0
	goto f
F:
	i = 1
	goto g
G:
	i = 0
	goto g
I:
	i = 0
	goto g
}
func Fn5549(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, k, l, h, c, i, n, o, p, q int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = d - e
	if e < d {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h != 0 {
		goto h
	}
c:
	p = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5549(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	c = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto i
	}
	goto c
	goto c
}
func Fn5591(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, e, f, i, j, k int32
	var d int64
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	if l0 != 0 {
		goto d
	}
	e = 9059171
e:
	m.StepsLeft = b - 1
	f = Fn5074(m, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	if f != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	e = l0
	goto e
f:
	m.StepsLeft = b
	return c
}
func Fn5615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, g, j, h, k, f, l, i, d, n, o, c int32
	b = 0
	if l0 == b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if e == 0 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e)+4))
			j = *(*int32)(unsafe.Add(a, uint32(g)+4))
			h = j - 2
			if base.B2i32(h == 0)|base.B2i32(h == 16) != 0 {
				c = b
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(e)))
				if l1 == k {
					c = b
				} else {
					if l1 == 0 {
						d = g
					} else {
						f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
						if f == 0 {
							d = l1
						} else {
							l = *(*int32)(unsafe.Add(a, uint32(f)+4))
							if l == 14 {
								i = f
							} else {
								i = l1
							}
							d = i
						}
					}
					n = *(*int32)(unsafe.Add(a, uint32(d)+4))
					if n == 9 {
						c = b
					} else {
						o = *(*int32)(unsafe.Add(a, uint32(d)+28))
						c = o
					}
				}
			}
		}
	}
	return c
}
func Fn5821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, h, f, g, d, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, l4, l5, l6, l7, l8)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if d == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if i != 47 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if j != 62 {
		goto a
	}
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+58)) = uint16(k)
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
d:
	m.StepsLeft = b
	return
}
func Fn5855(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, f, j, c, g, k, l, d, h, n, o, p, q int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f != 0 {
		goto h
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	d = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	n = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto i
	}
c:
	p = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn6035(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5123(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, e, l, f, n, g, o, p int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn5880(m, c+12, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn5088(m, j, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	e = Fn5088(m, d, 9053335)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	f = 0
	m.StepsLeft = a - 1
	Fn5871(m, l0, 1, l1, l2, f, e, l4, l5, l6, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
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
	o = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, i, e, j, k, l, n, o, p, q, r, s int32
	var t int32
	m.StepsLeft = a - 1
	d = Fn5489(m, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	c = d
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	e = Fn5554(m, i, c, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	s = Fn5994(m, l0, l1, l2, e, l3, l4)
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
c:
	m.StepsLeft = a - 1
	g = Fn5074(m, 9059171)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5532(m, o, p, q, 16, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, ad, bo, ae, n, o, f, af, ag, ah, ai, aj, ak, al int32
	var u, am, v, an, ao, w, ap, aq, ar, as, x, y, z, A, at, au int32
	var B, av, aw, ax, c, C, ay, bp, az, bq, br, bs, bt, bu, aA, D int32
	var E, aB, bv, g, aC, bw, aD, p, k, h, aE, aF, aG, aH, aI, aJ int32
	var aK, F, aL, G, aM, aN, H, aO, aP, aQ, aR, I, J, K, L, aS int32
	var aT, N, aU, aV, aW, d, O, aX, bx, aY, by, bz, bA, bB, bC, aZ int32
	var P, Q, a0, bD, i, bE, q, j, a1, a2, a3, a4, a5, a6, a7, R int32
	var a8, S, a9, ba, T, bb, bc, bd, be, U, V, W, X, bf, bg, Y int32
	var bh, bi, bj, e, Z, bk, bF, bl, bG, bH, bI, bJ, bK, bm, aa, ab int32
	var bn, bL, l, ac int32
	if l0 == 0 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == r {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	if r == 0 {
		goto s
	}
	s = l2
	t = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad != bo {
		goto u
	}
	ae = 1
	if ad != 0 {
		s = s + ae
		t = t + ae
		goto t
	}
	n = 1
d:
	if n != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aC == 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = bw
y:
	if aD < 2 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 != 0 {
		goto A
	}
	k = 8997934
B:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aE == 0 {
		i = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aG = base.I32_rotl(aF, int32(15))
	aH = aF ^ 15104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aI != 0 {
		goto C
	}
	H = aH
	aO = aG
D:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = H * 81
	aR = 7
	I = 5
	J = base.I32_rotl(aQ+base.I32_rotl(aO+H*9, aR)*I, aR) * I
	K = J ^ aQ + base.I32_rotl(J, int32(14))
	L = K ^ J + base.I32_rotl(K, int32(26))
	aS = L ^ K + base.I32_rotl(L, I)
	aT = aS ^ L + base.I32_rotl(aS, int32(24))
	N = aE - 1
	aU = aT & N
	aV = aP + aU*20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		i = h
		goto a
	}
	d = aV
	O = 0
	aX = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX != aT|-2147483648 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bx == 0)|base.B2i32(aY != k) != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	bA = Fn23706(m, aY, k)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bC == 0 {
		goto i
	}
e:
	aZ = O + (aU + 1)
	if aZ&N != 0 {
		goto F
	}
	P = aP
G:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		i = h
		goto a
	}
	a0 = O + 1
	if uint32(a0) <= uint32((aZ-Q)&N) {
		d = P
		O = a0
		aX = Q
		goto E
	}
	i = h
a:
	if i == 0 {
		ac = 0
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l1 == j) != 0 {
		l = j
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a1 == 0 {
		l = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a3 = base.I32_rotl(a2, int32(15))
	a4 = a2 ^ 15104
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a5 != 0 {
		goto H
	}
	T = a4
	bb = a3
I:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = T * 81
	be = 7
	U = 5
	V = base.I32_rotl(bd+base.I32_rotl(bb+T*9, be)*U, be) * U
	W = V ^ bd + base.I32_rotl(V, int32(14))
	X = W ^ V + base.I32_rotl(W, int32(26))
	bf = X ^ W + base.I32_rotl(X, U)
	bg = bf ^ X + base.I32_rotl(bf, int32(24))
	Y = a1 - 1
	bh = bg & Y
	bi = bc + bh*20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == 0 {
		l = j
		goto b
	}
	e = bi
	Z = 0
	bk = bj
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != bg|-2147483648 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bF == 0)|base.B2i32(bl != l1) != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bG != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bI = Fn23706(m, bl, l1)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bJ != 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bK == 0 {
		goto l
	}
f:
	bm = Z + (bh + 1)
	if bm&Y != 0 {
		goto K
	}
	aa = bc
L:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		l = j
		goto b
	}
	bn = Z + 1
	if uint32(bn) <= uint32((bm-ab)&Y) {
		e = aa
		Z = bn
		bk = ab
		goto J
	}
	l = j
b:
	ac = l
j:
	m.StepsLeft = b
	return ac
o:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
q:
	n = 1
	goto d
r:
	n = 0
	goto d
s:
	n = 0
	goto d
u:
	n = 0
	goto d
v:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l1 == f) != 0 {
		g = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if af == 0 {
		g = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ah = base.I32_rotl(ag, int32(15))
	ai = ag ^ 15104
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 0 {
		goto M
	}
	w = ai
	ap = ah
N:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = w * 81
	as = 7
	x = 5
	y = base.I32_rotl(ar+base.I32_rotl(ap+w*9, as)*x, as) * x
	z = y ^ ar + base.I32_rotl(y, int32(14))
	A = z ^ y + base.I32_rotl(z, int32(26))
	at = A ^ z + base.I32_rotl(A, x)
	au = at ^ A + base.I32_rotl(at, int32(24))
	B = af - 1
	av = au & B
	aw = aq + av*20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		g = f
		goto c
	}
	c = aw
	C = 0
	ay = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != au|-2147483648 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bp == 0)|base.B2i32(az != l1) != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq != 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bs = Fn23706(m, az, l1)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu == 0 {
		goto n
	}
g:
	aA = C + (av + 1)
	if aA&B != 0 {
		goto P
	}
	D = aq
Q:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		g = f
		goto c
	}
	aB = C + 1
	if uint32(aB) <= uint32((aA-E)&B) {
		c = D
		C = aB
		ay = E
		goto O
	}
	g = f
c:
	if g != 0 {
		ac = g
		goto j
	}
	goto w
M:
	ak = aj
	al = ai
	u = l1 + 1
	am = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = (al + ak&255) * 9
	an = base.I32_rotl(v+am, int32(7)) * 5
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ao != 0 {
		ak = ao
		al = v
		u = u + 1
		am = an
		goto R
	}
	w = v
	ap = an
	goto N
S:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bv
	goto c
n:
	goto S
P:
	D = c + 20
	goto Q
x:
	aD = -1
	goto y
z:
	m.StepsLeft = b
	return 0
A:
	k = l2
	goto B
C:
	aJ = aI
	aK = aH
	F = k + 1
	aL = aG
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = (aK + aJ&255) * 9
	aM = base.I32_rotl(G+aL, int32(7)) * 5
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aN != 0 {
		aJ = aN
		aK = G
		F = F + 1
		aL = aM
		goto T
	}
	H = G
	aO = aM
	goto D
U:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bD
	goto a
i:
	goto U
F:
	P = d + 20
	goto G
H:
	a6 = a5
	a7 = a4
	R = l1 + 1
	a8 = a3
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (a7 + a6&255) * 9
	a9 = base.I32_rotl(S+a8, int32(7)) * 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ba != 0 {
		a6 = ba
		a7 = S
		R = R + 1
		a8 = a9
		goto V
	}
	T = S
	bb = a9
	goto I
W:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bL
	goto b
l:
	goto W
K:
	aa = e + 20
	goto L
}
func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, h, i, c, l, f, g, n, j, o, p, q, r, e int32
	d = 0
	if l2 == d {
		e = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	if k == 1 {
		e = d
		goto b
	}
	if l1 == l2 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+48))
	if j&65536 != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+48)) = j | 65536
	o = *(*int32)(unsafe.Add(b, uint32(l2)+64))
	m.StepsLeft = a - 1
	p = Fn5919(m, l0, l1, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l2)+48))
	*(*int32)(unsafe.Add(b, uint32(l2)+48)) = r ^ 65536
	e = p
b:
	m.StepsLeft = a
	return e
e:
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch i - 2 {
	case 0, 19, 20, 21, 22:
		goto f
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		f = h
		goto d
	case 2, 3, 12:
		c = 36
		goto a
	case 4, 5, 6:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15, 23:
		goto j
	case 24:
		goto k
	default:
	}
	if i != 2000 {
		f = h
		goto d
	}
k:
	c = 20
a:
	l = *(*int32)(unsafe.Add(b, uint32(l1+c)))
	f = l
d:
	g = 0
	m.StepsLeft = a - 1
	Fn5896(m, l0, 3009, l1, f, 8552404, g, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = a
	return 3009
i:
	c = 32
	goto a
g:
	c = 16
	goto a
j:
	c = 24
	goto a
f:
	c = 12
	goto a
h:
	c = 52
	goto a
c:
	m.StepsLeft = a
	return 0
}
func Fn5974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, b, G, s, i, j, t, H, u, e, v, k, l, w, I, x int32
	var f, y, n, o, z, J, A, g, B, C, p, q, D, K, E, h int32
	var L, N, F, O, d, P, Q int32
	r = 1
	m.StepsLeft = a - 1
	b = Fn5489(m, l1)
	c = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 8660671
	if b == s {
		goto h
	}
	if b == 0 {
		goto i
	}
	i = b
	j = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if t != H {
		goto k
	}
	u = 1
	if t != 0 {
		i = i + u
		j = j + u
		goto j
	}
	e = 1
c:
	if e != 0 {
		d = r
		goto b
	}
	v = 8674610
	if b == v {
		goto l
	}
	if b == 0 {
		goto m
	}
	k = b
	l = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	I = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if w != I {
		goto o
	}
	x = 1
	if w != 0 {
		k = k + x
		l = l + x
		goto n
	}
	f = 1
d:
	if f != 0 {
		goto p
	}
	y = 8954789
	if b == y {
		goto q
	}
	if b == 0 {
		goto r
	}
	n = b
	o = y
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if z != J {
		goto t
	}
	A = 1
	if z != 0 {
		n = n + A
		o = o + A
		goto s
	}
	g = 1
e:
	if g != 0 {
		d = r
		goto b
	}
	B = 0
	C = 8959600
	if b == C {
		goto u
	}
	if b == 0 {
		goto v
	}
	p = b
	q = C
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	if D != K {
		goto x
	}
	E = 1
	if D != 0 {
		p = p + E
		q = q + E
		goto w
	}
	h = 1
f:
	if h != 0 {
		d = B
		goto b
	}
	m.StepsLeft = a - 1
	L = Fn6031(m, 15)
	c = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn5891(m, l0, 1714, l1, L, F, b, F)
	c = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = B
b:
	if b != 0 {
		goto y
	}
g:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
h:
	e = 1
	goto c
i:
	e = 0
	goto c
k:
	e = 0
	goto c
l:
	f = 1
	goto d
m:
	f = 0
	goto d
o:
	f = 0
	goto d
p:
	d = 0
	goto b
q:
	g = 1
	goto e
r:
	g = 0
	goto e
t:
	g = 0
	goto e
u:
	h = 1
	goto f
v:
	h = 0
	goto f
x:
	h = 0
	goto f
y:
	P = *(*int32)(unsafe.Add(c, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[P].(func(*base.Module, int32))(m, b)
	c = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, ad, bo, ae, n, o, f, af, ag, ah, ai, aj, ak, al int32
	var u, am, v, an, ao, w, ap, aq, ar, as, x, y, z, A, at, au int32
	var B, av, aw, ax, c, C, ay, bp, az, bq, br, bs, bt, bu, aA, D int32
	var E, aB, bv, g, aC, bw, aD, p, k, h, aE, aF, aG, aH, aI, aJ int32
	var aK, F, aL, G, aM, aN, H, aO, aP, aQ, aR, I, J, K, L, aS int32
	var aT, N, aU, aV, aW, d, O, aX, bx, aY, by, bz, bA, bB, bC, aZ int32
	var P, Q, a0, bD, i, bE, q, j, a1, a2, a3, a4, a5, a6, a7, R int32
	var a8, S, a9, ba, T, bb, bc, bd, be, U, V, W, X, bf, bg, Y int32
	var bh, bi, bj, e, Z, bk, bF, bl, bG, bH, bI, bJ, bK, bm, aa, ab int32
	var bn, bL, l, ac int32
	if l0 == 0 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == r {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	if r == 0 {
		goto s
	}
	s = l2
	t = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad != bo {
		goto u
	}
	ae = 1
	if ad != 0 {
		s = s + ae
		t = t + ae
		goto t
	}
	n = 1
d:
	if n != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aC == 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = bw
y:
	if aD < 2 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 != 0 {
		goto A
	}
	k = 8997934
B:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aE == 0 {
		i = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aG = base.I32_rotl(aF, int32(15))
	aH = aF ^ 15104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aI != 0 {
		goto C
	}
	H = aH
	aO = aG
D:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = H * 81
	aR = 7
	I = 5
	J = base.I32_rotl(aQ+base.I32_rotl(aO+H*9, aR)*I, aR) * I
	K = J ^ aQ + base.I32_rotl(J, int32(14))
	L = K ^ J + base.I32_rotl(K, int32(26))
	aS = L ^ K + base.I32_rotl(L, I)
	aT = aS ^ L + base.I32_rotl(aS, int32(24))
	N = aE - 1
	aU = aT & N
	aV = aP + aU*20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		i = h
		goto a
	}
	d = aV
	O = 0
	aX = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX != aT|-2147483648 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bx == 0)|base.B2i32(aY != k) != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	bA = Fn23706(m, aY, k)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bC == 0 {
		goto i
	}
e:
	aZ = O + (aU + 1)
	if aZ&N != 0 {
		goto F
	}
	P = aP
G:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		i = h
		goto a
	}
	a0 = O + 1
	if uint32(a0) <= uint32((aZ-Q)&N) {
		d = P
		O = a0
		aX = Q
		goto E
	}
	i = h
a:
	if i == 0 {
		ac = 0
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bE)+40))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l1 == j) != 0 {
		l = j
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a1 == 0 {
		l = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a3 = base.I32_rotl(a2, int32(15))
	a4 = a2 ^ 15104
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a5 != 0 {
		goto H
	}
	T = a4
	bb = a3
I:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = T * 81
	be = 7
	U = 5
	V = base.I32_rotl(bd+base.I32_rotl(bb+T*9, be)*U, be) * U
	W = V ^ bd + base.I32_rotl(V, int32(14))
	X = W ^ V + base.I32_rotl(W, int32(26))
	bf = X ^ W + base.I32_rotl(X, U)
	bg = bf ^ X + base.I32_rotl(bf, int32(24))
	Y = a1 - 1
	bh = bg & Y
	bi = bc + bh*20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == 0 {
		l = j
		goto b
	}
	e = bi
	Z = 0
	bk = bj
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != bg|-2147483648 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bF == 0)|base.B2i32(bl != l1) != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bG != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bI = Fn23706(m, bl, l1)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bJ != 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bK == 0 {
		goto l
	}
f:
	bm = Z + (bh + 1)
	if bm&Y != 0 {
		goto K
	}
	aa = bc
L:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		l = j
		goto b
	}
	bn = Z + 1
	if uint32(bn) <= uint32((bm-ab)&Y) {
		e = aa
		Z = bn
		bk = ab
		goto J
	}
	l = j
b:
	ac = l
j:
	m.StepsLeft = b
	return ac
o:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
q:
	n = 1
	goto d
r:
	n = 0
	goto d
s:
	n = 0
	goto d
u:
	n = 0
	goto d
v:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l1 == f) != 0 {
		g = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if af == 0 {
		g = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ah = base.I32_rotl(ag, int32(15))
	ai = ag ^ 15104
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 0 {
		goto M
	}
	w = ai
	ap = ah
N:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = w * 81
	as = 7
	x = 5
	y = base.I32_rotl(ar+base.I32_rotl(ap+w*9, as)*x, as) * x
	z = y ^ ar + base.I32_rotl(y, int32(14))
	A = z ^ y + base.I32_rotl(z, int32(26))
	at = A ^ z + base.I32_rotl(A, x)
	au = at ^ A + base.I32_rotl(at, int32(24))
	B = af - 1
	av = au & B
	aw = aq + av*20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		g = f
		goto c
	}
	c = aw
	C = 0
	ay = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != au|-2147483648 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bp == 0)|base.B2i32(az != l1) != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq != 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bs = Fn23706(m, az, l1)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu == 0 {
		goto n
	}
g:
	aA = C + (av + 1)
	if aA&B != 0 {
		goto P
	}
	D = aq
Q:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		g = f
		goto c
	}
	aB = C + 1
	if uint32(aB) <= uint32((aA-E)&B) {
		c = D
		C = aB
		ay = E
		goto O
	}
	g = f
c:
	if g != 0 {
		ac = g
		goto j
	}
	goto w
M:
	ak = aj
	al = ai
	u = l1 + 1
	am = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = (al + ak&255) * 9
	an = base.I32_rotl(v+am, int32(7)) * 5
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ao != 0 {
		ak = ao
		al = v
		u = u + 1
		am = an
		goto R
	}
	w = v
	ap = an
	goto N
S:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bv
	goto c
n:
	goto S
P:
	D = c + 20
	goto Q
x:
	aD = -1
	goto y
z:
	m.StepsLeft = b
	return 0
A:
	k = l2
	goto B
C:
	aJ = aI
	aK = aH
	F = k + 1
	aL = aG
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = (aK + aJ&255) * 9
	aM = base.I32_rotl(G+aL, int32(7)) * 5
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aN != 0 {
		aJ = aN
		aK = G
		F = F + 1
		aL = aM
		goto T
	}
	H = G
	aO = aM
	goto D
U:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bD
	goto a
i:
	goto U
F:
	P = d + 20
	goto G
H:
	a6 = a5
	a7 = a4
	R = l1 + 1
	a8 = a3
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (a7 + a6&255) * 9
	a9 = base.I32_rotl(S+a8, int32(7)) * 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ba != 0 {
		a6 = ba
		a7 = S
		R = R + 1
		a8 = a9
		goto V
	}
	T = S
	bb = a9
	goto I
W:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bL
	goto b
l:
	goto W
K:
	aa = e + 20
	goto L
}
func Fn6011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, ad, bo, ae, n, o, f, af, ag, ah, ai, aj, ak, al int32
	var u, am, v, an, ao, w, ap, aq, ar, as, x, y, z, A, at, au int32
	var B, av, aw, ax, c, C, ay, bp, az, bq, br, bs, bt, bu, aA, D int32
	var E, aB, bv, g, aC, bw, aD, p, k, h, aE, aF, aG, aH, aI, aJ int32
	var aK, F, aL, G, aM, aN, H, aO, aP, aQ, aR, I, J, K, L, aS int32
	var aT, N, aU, aV, aW, d, O, aX, bx, aY, by, bz, bA, bB, bC, aZ int32
	var P, Q, a0, bD, i, bE, q, j, a1, a2, a3, a4, a5, a6, a7, R int32
	var a8, S, a9, ba, T, bb, bc, bd, be, U, V, W, X, bf, bg, Y int32
	var bh, bi, bj, e, Z, bk, bF, bl, bG, bH, bI, bJ, bK, bm, aa, ab int32
	var bn, bL, l, ac int32
	if l0 == 0 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == r {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	if r == 0 {
		goto s
	}
	s = l2
	t = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad != bo {
		goto u
	}
	ae = 1
	if ad != 0 {
		s = s + ae
		t = t + ae
		goto t
	}
	n = 1
d:
	if n != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aC == 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = bw
y:
	if aD < 2 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 != 0 {
		goto A
	}
	k = 8997934
B:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aE == 0 {
		i = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aG = base.I32_rotl(aF, int32(15))
	aH = aF ^ 15104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aI != 0 {
		goto C
	}
	H = aH
	aO = aG
D:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = H * 81
	aR = 7
	I = 5
	J = base.I32_rotl(aQ+base.I32_rotl(aO+H*9, aR)*I, aR) * I
	K = J ^ aQ + base.I32_rotl(J, int32(14))
	L = K ^ J + base.I32_rotl(K, int32(26))
	aS = L ^ K + base.I32_rotl(L, I)
	aT = aS ^ L + base.I32_rotl(aS, int32(24))
	N = aE - 1
	aU = aT & N
	aV = aP + aU*20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		i = h
		goto a
	}
	d = aV
	O = 0
	aX = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX != aT|-2147483648 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bx == 0)|base.B2i32(aY != k) != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	bA = Fn23706(m, aY, k)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bC == 0 {
		goto i
	}
e:
	aZ = O + (aU + 1)
	if aZ&N != 0 {
		goto F
	}
	P = aP
G:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		i = h
		goto a
	}
	a0 = O + 1
	if uint32(a0) <= uint32((aZ-Q)&N) {
		d = P
		O = a0
		aX = Q
		goto E
	}
	i = h
a:
	if i == 0 {
		ac = 0
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bE)+44))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l1 == j) != 0 {
		l = j
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a1 == 0 {
		l = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a3 = base.I32_rotl(a2, int32(15))
	a4 = a2 ^ 15104
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a5 != 0 {
		goto H
	}
	T = a4
	bb = a3
I:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = T * 81
	be = 7
	U = 5
	V = base.I32_rotl(bd+base.I32_rotl(bb+T*9, be)*U, be) * U
	W = V ^ bd + base.I32_rotl(V, int32(14))
	X = W ^ V + base.I32_rotl(W, int32(26))
	bf = X ^ W + base.I32_rotl(X, U)
	bg = bf ^ X + base.I32_rotl(bf, int32(24))
	Y = a1 - 1
	bh = bg & Y
	bi = bc + bh*20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == 0 {
		l = j
		goto b
	}
	e = bi
	Z = 0
	bk = bj
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != bg|-2147483648 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bF == 0)|base.B2i32(bl != l1) != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bG != 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bI = Fn23706(m, bl, l1)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bJ != 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bK == 0 {
		goto l
	}
f:
	bm = Z + (bh + 1)
	if bm&Y != 0 {
		goto K
	}
	aa = bc
L:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		l = j
		goto b
	}
	bn = Z + 1
	if uint32(bn) <= uint32((bm-ab)&Y) {
		e = aa
		Z = bn
		bk = ab
		goto J
	}
	l = j
b:
	ac = l
j:
	m.StepsLeft = b
	return ac
o:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
q:
	n = 1
	goto d
r:
	n = 0
	goto d
s:
	n = 0
	goto d
u:
	n = 0
	goto d
v:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l1 == f) != 0 {
		g = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if af == 0 {
		g = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ah = base.I32_rotl(ag, int32(15))
	ai = ag ^ 15104
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 0 {
		goto M
	}
	w = ai
	ap = ah
N:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = w * 81
	as = 7
	x = 5
	y = base.I32_rotl(ar+base.I32_rotl(ap+w*9, as)*x, as) * x
	z = y ^ ar + base.I32_rotl(y, int32(14))
	A = z ^ y + base.I32_rotl(z, int32(26))
	at = A ^ z + base.I32_rotl(A, x)
	au = at ^ A + base.I32_rotl(at, int32(24))
	B = af - 1
	av = au & B
	aw = aq + av*20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		g = f
		goto c
	}
	c = aw
	C = 0
	ay = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != au|-2147483648 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bp == 0)|base.B2i32(az != l1) != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq != 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bs = Fn23706(m, az, l1)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu == 0 {
		goto n
	}
g:
	aA = C + (av + 1)
	if aA&B != 0 {
		goto P
	}
	D = aq
Q:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		g = f
		goto c
	}
	aB = C + 1
	if uint32(aB) <= uint32((aA-E)&B) {
		c = D
		C = aB
		ay = E
		goto O
	}
	g = f
c:
	if g != 0 {
		ac = g
		goto j
	}
	goto w
M:
	ak = aj
	al = ai
	u = l1 + 1
	am = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = (al + ak&255) * 9
	an = base.I32_rotl(v+am, int32(7)) * 5
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ao != 0 {
		ak = ao
		al = v
		u = u + 1
		am = an
		goto R
	}
	w = v
	ap = an
	goto N
S:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bv
	goto c
n:
	goto S
P:
	D = c + 20
	goto Q
x:
	aD = -1
	goto y
z:
	m.StepsLeft = b
	return 0
A:
	k = l2
	goto B
C:
	aJ = aI
	aK = aH
	F = k + 1
	aL = aG
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = (aK + aJ&255) * 9
	aM = base.I32_rotl(G+aL, int32(7)) * 5
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aN != 0 {
		aJ = aN
		aK = G
		F = F + 1
		aL = aM
		goto T
	}
	H = G
	aO = aM
	goto D
U:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bD
	goto a
i:
	goto U
F:
	P = d + 20
	goto G
H:
	a6 = a5
	a7 = a4
	R = l1 + 1
	a8 = a3
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (a7 + a6&255) * 9
	a9 = base.I32_rotl(S+a8, int32(7)) * 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ba != 0 {
		a6 = ba
		a7 = S
		R = R + 1
		a8 = a9
		goto V
	}
	T = S
	bb = a9
	goto I
W:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bL
	goto b
l:
	goto W
K:
	aa = e + 20
	goto L
}
func Fn6041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((e-58)&255) < 246 {
		b = d
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		if uint32((f-58)&255) < 246 {
			b = d
		} else {
			g = e*10 + f
			if 30 < uint32(g-529) {
				b = 2
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h&-497 + g<<4 - 8448
				*(*int32)(unsafe.Add(a, uint32(l1))) = c + 2
				b = 0
			}
		}
	}
	return b
}
func Fn6080(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, k, e, f, l, g, n, o, p int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		goto j
	}
c:
	o = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
f:
	h = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	j = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn5313(m, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(b, uint32(d)+16))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if f != 0 {
		g = f
	} else {
		g = l1
	}
	c = e + g
	m.StepsLeft = a - 1
	h = Fn23721(m, c, l2)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(d)+20))
		j = i - l3
		if uint32(i-c) < uint32(l3) {
			k = c
		} else {
			k = j + 1
		}
		l = k - e
		if 0 <= l {
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = l
			m.StepsLeft = a
			return 0
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
		m.StepsLeft = a
		return j
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
	m.StepsLeft = a
	return h
}
func Fn6246(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	n := m.M
	var c, i, d, b, e, f, j, k, g, l, h int32
	c = 0
	if l0 == c {
		h = c
	} else {
		i = int32(*(*uint8)(unsafe.Add(n, uint32(l0))))
		if i == 0 {
			h = c
		} else {
			d = 0
			b = i
			e = l0 + 1
			f = 256
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				j = f | base.I32_extend8_s(b)
				k = (int32(uint32(b)>>2) ^ b) & 15
				g = j*j ^ int32(int64(d<<(uint(k)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(d))>>(uint(base.I64_extend_i32_u(32-k))%64)))))
				l = int32(*(*uint8)(unsafe.Add(n, uint32(e))))
				if l != 0 {
					d = g
					b = l
					e = e + 1
					f = f + 256
					continue
				}
				break
				break
			}
			h = int32(uint32(g)>>16) ^ g
		}
	}
	m.StepsLeft = a
	return h
}
func Fn6248(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, c, i, d, j, k, e, l, p, q, r, f, g, n int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = 0
	goto b
c:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = o
	i = h
	d = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = d << 2
	k = *(*int32)(unsafe.Add(b, uint32(c+j)))
	if k != 0 {
		goto f
	}
	f = c
	g = i
g:
	*(*int32)(unsafe.Add(b, uint32(f+j))) = 0
	n = d + 1
	if uint32(n) < uint32(g) {
		c = f
		i = g
		d = n
		goto e
	}
	goto d
f:
	e = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	if l != 0 {
		e = l
		goto h
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = r
	g = q
	goto g
i:
	m.StepsLeft = a
	return
}
func Fn6253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, c, j, g, d, h, e, k, l int32
	if l0 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = i - 1
	if f < 0 {
		goto a
	}
	c = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(j+c<<2)))
	if g == 0 {
		goto b
	}
	d = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, h, l3, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if e != 0 {
		d = e
		goto c
	}
b:
	if 0 < c {
		c = c - 1
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32, int32))(m, h, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if e != 0 {
		d = e
		goto c
	}
	goto b
d:
	m.StepsLeft = a
	return
}
func Fn6295(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, d, j, k, l, n, o, p, q int32
	var e int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11768(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6261(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn6261(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = e
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = e
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn6252(m, c, 3065)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6247(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn6252(m, d, 3065)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6247(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto g
}
func Fn6308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var e, i, b, l, j, k, f, c, d, n, o, g int32
	e = 0
	if l0 == e {
		g = e
		goto a
	}
	if l1 == 0 {
		f = l0
		goto b
	}
	i = l1
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	if l == 0 {
		f = b
		goto b
	}
	j = 1
	k = i - j
	if k != 0 {
		i = k
		b = b + j
		goto c
	}
	f = l1 + l0
b:
	c = f - l0
	m.StepsLeft = a - 1
	d = Fn11754(m, c+1, 9059171, 0)
	h = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if d == 0 {
		g = e
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	o = 0
	*(*uint8)(unsafe.Add(h, uint32(d+c))) = uint8(o)
	g = d
a:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, d, l0, c)
	goto f
}
func Fn6350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, c, f, g, h, d int32
	if l0 == 0 {
		goto d
	}
	c = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if l1&255 == 0 {
		goto f
	}
	if l1 == g {
		d = c
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if h != 0 {
		c = h
		goto e
	}
	d = 0
b:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8681361)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 32, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 0
f:
	if l1&g == 0 {
		goto a
	}
	d = c
	goto b
}
func Fn6479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, l, n, o, p, q, r, s, d, e int32
	m.StepsLeft = a - 1
	f = Fn6474(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if l0 == l3 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn6473(m, 0, l0, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	e = 0
e:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8734432)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 3, 524550, c, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if o != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	r = Fn6474(m, l0, l0, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
h:
	e = d
	goto e
f:
	m.StepsLeft = a
	return 1
g:
	m.StepsLeft = a - 1
	p = Fn6477(m, l0, l0, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
	goto h
}
func Fn6509(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g, h, i, j, k int32
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d&2 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = f << 2
	if d&8 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11760(m, c, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if i&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6420(m, l0, 20)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn6439(m, c, e, 9059171, 0)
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
func Fn6514(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, e, c, j, k, l, f, g, n, o, p, h, q int32
	if l0 != l1 {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	d = 4
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if i&d != 0 {
		goto c
	}
	e = d
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= j {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn6512(m, l0, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if k == 0 {
		m.StepsLeft = b
		return 0
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < f {
		goto g
	}
	h = f
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	goto b
c:
	e = 8
	goto d
f:
	m.StepsLeft = b
	return 0
g:
	g = c << 2
	if g != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = p
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, n, o, g)
	goto j
}
func Fn6744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, j, k, e, l, n, o, p int32
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	if c == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l3 != i {
		goto e
	}
	if l2 != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a
	return 1
b:
	c = l0
	goto c
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8619843)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, d, d)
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
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8619843)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 129, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = n
	goto g
}
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, k, d, l, e int32
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 7 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l2
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8524851)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, c, c)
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
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8619826)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 129, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(e))) = l1
	goto e
}
func Fn6752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, j, k, e, l, n, o int32
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	if c == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l3 != i {
		goto e
	}
	if l2 != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	m.StepsLeft = a
	return 1
b:
	c = l0
	goto c
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8619860)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, d, d)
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
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8619860)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 129, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = n
	goto g
}
func Fn6774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, k, l, n, o, c, g, p, d, q, r, s, h, i, j int32
	var t, u int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+56))
	if f != 0 {
		goto c
	}
	c = e
d:
	g = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = 0
	m.StepsLeft = a - 1
	q = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, p, d, d, d, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = q
	i = s
f:
	j = *(*int32)(unsafe.Add(b, uint32(i)+60))
	if j != 0 {
		goto g
	}
b:
	m.StepsLeft = a
	return h
c:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module, int32) int32)(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = o
	goto d
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
e:
	h = 1
	i = c
	goto f
g:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, g, c, h, i, j, d, e, k, f, l, n, o, p, q int32
	_ = p
	m.StepsLeft = a - 1
	b = Fn6792(m, l1, 8797458)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6804(m, l0, b, l2)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn6327(m, b)
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return n
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn11744(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8778478)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c < 0 {
		goto c
	}
	d = 8388607
d:
	if c&d == 128 {
		goto e
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 524290, f, f)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	d = 2147483647
	goto d
e:
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 114, e, e)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn6815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, j, e, k, f, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn6782(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8642805)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	if l1 != 0 {
		goto d
	}
	f = 9059171
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn11752(m, 14, 108, 8512684, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 106, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	f = l1
	goto e
}
func Fn6835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, i, e, j, f, k, l, g, n int32
	if 128 <= uint32(l0) {
		goto d
	}
	c = 1
b:
	if c <= 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c^2147483647 <= f {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + f
	m.StepsLeft = a
	return 1
d:
	if uint32(l0) <= 2047 {
		goto g
	}
	if uint32(l0) <= 65535 {
		goto h
	}
	if 1114111 < uint32(l0) {
		goto i
	}
	d = 4
c:
	c = d
	goto b
g:
	d = 2
	goto c
h:
	if l0&63488 != 55296 {
		d = 3
		goto c
	}
	c = -2
	goto b
i:
	c = -2
	goto b
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8915525)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 134, e, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8915525)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 151, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn6915(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d, h, k, i, l, j, n, o int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = e - f
	if f < e {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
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
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != 0 {
		goto e
	}
	j = c
f:
	m.StepsLeft = a - 1
	Fn11758(m, j, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	d = c + 4
	h = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn8063(m, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i != 0 {
		d = d + 4
		h = i
		goto g
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = l
	goto f
a:
	m.StepsLeft = a
	return
}
func Fn6970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, E, F, G, v, H, w, d, f, I, l, J, K, L, N int32
	var O, c, g, h, x, P, y, n, Q, i, o, j, p, z, q, A int32
	var R, S, r, s, B, t, T, U, u, V, W, C, D, X int32
	e = 0
	if l1 != 0 {
		d = l1
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn6441(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		d = k
		f = k
		goto c
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8446755)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 524291, v, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 0
	c = w
	g = w
	h = e
b:
	if c != 0 {
		goto g
	}
d:
	m.StepsLeft = b - 1
	Fn6444(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b - 1
	Fn6445(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn6447(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	L = Fn6933(m, l, K, l0+44)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = d
	g = f
	h = base.B2i32(base.B2i32(O == 0) == 0)
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(Q+y<<2)))
	if uint32(n) <= uint32(i) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = n - i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o - j
	p = 1
	z = (o - p) & 15
	if j&p == 0 {
		r = j
		s = z
		goto f
	}
	q = 1
	A = j - q
	if o&15 != q {
		r = A
		s = z - q
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	r = A
	s = 15
f:
	if n == i+p {
		goto e
	}
	B = r
	t = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto j
	}
	u = t - 1
k:
	if u != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	C = 15
m:
	D = B - 2
	if D != 0 {
		B = D
		t = C
		goto i
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x - 1
	goto d
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	u = 15
	goto k
l:
	C = u - 1
	goto m
}
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, k, d, l, f, g, n, o, p, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	if l6 != 0 {
		goto b
	}
	e = 0
c:
	if e|l3 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn7026(m, l1, l2, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if l3 != 0 {
		goto f
	}
	g = 0
g:
	m.StepsLeft = a - 1
	n = Fn7019(m, d, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = n
	m.StepsLeft = a - 1
	Fn7017(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
h:
	h = 1
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	e = l5
	goto c
d:
	m.StepsLeft = a - 1
	j = Fn7021(m, l7)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(b, uint32(l4))) = j
		goto h
	}
a:
	m.StepsLeft = a
	return 0
e:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l4))) = f
	h = f
	goto i
f:
	g = c + 12
	goto g
}
func Fn7104(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, d, e, b, Q, q, R, r, S, s, j, t, T, U, V int32
	var f, k, g, l, W, u, v, w, X, x, Y, y, Z, aa, ab, z int32
	var A, B, C, D, E, F, G, ac, H, I, J, K, ad, n, L, ae int32
	var N, O, P, af, o, ag, ah, p int32
	var ai, aj, ak, al, am, an int64
	h = m.G0
	i = h + -64
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = l1
	d = h + -56
	m.StepsLeft = c - 1
	e = Fn23576(m, h+-8)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = an
	b = d
g:
	if b == 0 {
		goto h
	}
	if l2 == 0 {
		goto b
	}
	s = 86400
	j = base.I32_div_s(l2, s)
	t = j + 0
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = T + (j*-86400 + l2 + U*3600 + V*60)
	if s <= f {
		goto i
	}
	if 0 <= f {
		k = t
		g = f
		goto c
	}
	k = t - 1
	g = f + 86400
c:
	l = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = 12
	w = base.I32_div_s(u-13, v)
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = w + X
	Y = base.I32_div_s(x*1461+9788700, int32(4))
	y = 367
	Z = base.I32_div_s((u+w*-12)*y-y, v)
	aa = base.I32_div_s(x+6800, int32(100))
	ab = base.I32_div_s(aa*3, int32(-4))
	z = k + W + Y + Z + ab - 32075
	if z < l {
		o = l
		goto d
	}
	A = z + 68569
	B = 2
	C = 146097
	D = base.I32_div_u_s(A<<(uint(B)%32), C)
	E = A - int32(uint32(D*C+3)>>(uint(B)%32))
	F = 4000
	G = base.I32_div_s(E*F+F, int32(1461001))
	ac = base.I32_div_s(G*1461, int32(-4))
	H = E + ac + 31
	I = H * 80
	J = base.I32_div_s(I, int32(26917))
	K = D*100 + G + J
	if uint32(K-14900) < 4294959196 {
		o = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K - 6800
	ad = base.I32_div_s(g, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	n = 60
	L = base.I32_div_s(g, n)
	ae = base.I32_rem_s(L, n)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	N = 1
	O = 2447
	P = base.I32_div_s(I, O)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + J*-12 + N
	*(*int32)(unsafe.Add(a, uint32(b))) = g - L*n
	af = base.I32_div_s(P*O, int32(-80))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + H
	o = N
d:
	if o != 0 {
		goto b
	}
	p = 0
e:
	m.G0 = i - -64
	m.StepsLeft = c
	return p
f:
	b = 0
	goto g
h:
	m.StepsLeft = c - 1
	Fn11750(m)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = c - 1
	Fn11751(m, 9059171, q, 8626307)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = c - 1
	Fn11752(m, 13, 173, r, r)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		p = q
		goto e
	}
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	ag = Fn7103(m, l0, b, -1)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = ag
	goto e
i:
	k = j + 1
	g = f - 86400
	goto c
}
func Fn7197(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, d int32
	var c int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6511(m, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn6511(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6511(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6511(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11758(m, n, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l0))) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 3
		d = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn7237(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, j, b, d, k, g, e, h, l, n, o int32
	var i, p, q int64
	f = 0
	j = m.G0
	b = j - 96
	m.G0 = b
	d = b + 32
	if base.B2i32(l1 == f)|f == f {
		m.StepsLeft = c - 1
		k = Fn23713(m, l1)
		a = m.M
		c = m.StepsLeft
		g = k
	} else {
		g = f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8546183
	e = b + 12
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505588
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = q
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	m.StepsLeft = c - 1
	n = Fn7229(m, l0, d)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 96
	m.StepsLeft = c
	return n
}
func Fn7243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, e, c, k, l, n, o, p, q, f, r, s, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		goto b
	}
	i = d
c:
	m.StepsLeft = b
	return i
b:
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = j
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	n = Fn7225(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l != n {
		goto f
	}
	g = c + 60
g:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h
	i = h
	goto c
d:
	e = 0
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l0
	p = *(*int32)(unsafe.Add(a, uint32(c)+56))
	q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	r = Fn8282(m, p, q, f<<1&2|f, 3374, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		g = l1 + 16
		goto g
	}
	m.StepsLeft = b
	return 0
}
func Fn7271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, H, I, J, K, n, L, s, o, e, N, f, t, g, u, v int32
	var O, w, P, x, y, h, p, Q, R, z, A, q, i, S, j, B int32
	var k, C, D, T, E, U, F, G, l, r, V, W, c int32
	_ = L
	d = 0
	m.StepsLeft = a - 1
	H = Fn6518(m, l3, 2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn6927(m, l2, l3, l5, l4, l0, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = d
		goto a
	}
	n = 2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 45600040
	if l2 == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if o != 0 {
		goto i
	}
	e = 1
j:
	N = *(*int32)(unsafe.Add(b, _consts[58]))
	if o != N {
		h = e
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(b, _consts[59]))
	if t < f {
		h = e
		goto c
	}
	if t <= f {
		goto k
	}
l:
	if o != 0 {
		goto m
	}
	y = -1
n:
	h = y
c:
	p = h
e:
	if p <= 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l7))) = n
	c = 1
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
h:
	if l2 != 0 {
		goto p
	}
	s = 1
q:
	p = s
	goto e
p:
	s = -1
	goto q
i:
	e = -1
	goto j
k:
	g = f<<2 - 4
	u = f + 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = u - 1
	if v <= 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(b, uint32(l2)))
	w = *(*int32)(unsafe.Add(b, uint32(O+g)))
	P = *(*int32)(unsafe.Add(b, _consts[60]))
	x = *(*int32)(unsafe.Add(b, uint32(P+g)))
	if uint32(x) < uint32(w) {
		h = e
		goto c
	}
	if uint32(x) <= uint32(w) {
		g = g - 4
		u = v
		goto r
	}
	goto l
s:
	p = 0
	goto e
m:
	y = 1
	goto n
o:
	m.StepsLeft = a - 1
	Q = Fn6490(m, l3, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = d
		goto a
	}
	if l6 != 0 {
		goto t
	}
	z = 0
u:
	if z == 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if q != 0 {
		goto w
	}
	i = 1
x:
	S = *(*int32)(unsafe.Add(b, uint32(l6)+12))
	if q != S {
		l = i
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	B = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	if B < j {
		l = i
		goto d
	}
	if B <= j {
		goto y
	}
z:
	if q != 0 {
		goto A
	}
	G = -1
B:
	l = G
d:
	r = l
f:
	if 0 <= r {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn6927(m, l2, l3, l5, l4, l0, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		n = n + 1
		goto g
	}
	c = d
	goto a
t:
	z = l3
	goto u
v:
	if l3 != 0 {
		goto C
	}
	A = base.B2i32(l6 != 0)
D:
	r = A
	goto f
C:
	A = -1
	goto D
w:
	i = -1
	goto x
y:
	k = j<<2 - 4
	C = j + 1
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = C - 1
	if D <= 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(b, uint32(l3)))
	E = *(*int32)(unsafe.Add(b, uint32(T+k)))
	U = *(*int32)(unsafe.Add(b, uint32(l6)))
	F = *(*int32)(unsafe.Add(b, uint32(U+k)))
	if uint32(F) < uint32(E) {
		l = i
		goto d
	}
	if uint32(F) <= uint32(E) {
		k = k - 4
		C = D
		goto E
	}
	goto z
F:
	r = 0
	goto f
A:
	G = 1
	goto B
}
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, d, j, k, e, l, n, o, p, q, r, s int32
	var t, u int32
	var v, w int64
	m.StepsLeft = b - 1
	c = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if g&1 == 0 {
		e = 0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	d = Fn6506(m, l1+80, h, i, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn6509(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
b:
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l&-4 | (n&1 | 4) | 2
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l3, o, c, p, l0, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6509(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return base.B2i32(s != 0)
}
func Fn7289(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_ = g
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn6289(m, 6, l0, l0+88)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	Fn11768(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7197(m, l0+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn6509(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn6509(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7316(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_ = g
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn6289(m, 7, l0, l0+84)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn11768(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7197(m, l0+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	Fn6509(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn6509(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7348(m *base.Module, l0 int32) int64 {
	b := m.M
	var g, e, P, Q, R, S, T int32
	var i, az, aA, U, aB, aC, aD, j, c, V, a, W, k, X, f, Y int64
	var d, Z, aa, l, n, ab, ac, ad, o, p, ae, af, ag, q, r, ah int64
	var ai, aj, s, ak, t, al, am, an, u, v, ao, ap, aq, w, x, ar int64
	var as, y, z, A, h, B, at, C, D, au, E, F, av, G, H, aw int64
	var I, J, ax, K, L, ay, N, O, aE int64
	g = m.G0
	e = g + -64
	m.G0 = e
	i = *(*int64)(unsafe.Add(b, uint32(l0)+56))
	*(*int64)(unsafe.Add(b, uint32(e)+56)) = i
	az = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	*(*int64)(unsafe.Add(b, uint32(e)+48)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+40)) = aA
	U = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = U
	aB = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = aD
	j = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(e))) = j
	c = 56
	V = int64(uint64(i) >> (uint(c) % 64))
	a = 72057594037927935
	W = V + j&a
	k = W - a
	X = k & a
	f = 1
	Y = base.I64_extend_i32_u(base.B2i32(uint64(k) < uint64(W))) - f
	d = 8
	Z = Y<<(uint(d)%64) | int64(uint64(k)>>(uint(c)%64))
	P = g + -56
	aa = *(*int64)(unsafe.Add(b, uint32(P)))
	l = Z + (aa&a + int64(uint64(j)>>(uint(c)%64)))
	n = l - a
	ab = Y + base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(Z))) + base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(l))) - f
	ac = ab<<(uint(d)%64) | int64(uint64(n)>>(uint(c)%64))
	Q = g + -48
	ad = *(*int64)(unsafe.Add(b, uint32(Q)))
	o = ac + (ad&a + int64(uint64(aa)>>(uint(c)%64)))
	p = o - a
	ae = ab>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(ac))) + base.I64_extend_i32_u(base.B2i32(uint64(p) < uint64(o))) - f
	af = ae<<(uint(d)%64) | int64(uint64(p)>>(uint(c)%64))
	R = g + -40
	ag = *(*int64)(unsafe.Add(b, uint32(R)))
	q = af + (ag&a + int64(uint64(ad)>>(uint(c)%64)))
	r = q - a
	ah = ae>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(af))) + base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(q))) - f
	ai = ah<<(uint(d)%64) | int64(uint64(r)>>(uint(c)%64))
	aj = U + V
	s = ai + (aj&a + int64(uint64(ag)>>(uint(c)%64)))
	ak = 72057594037927934
	t = s - ak
	al = ah>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(ai))) + base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(s))) - f
	am = al<<(uint(d)%64) | int64(uint64(t)>>(uint(c)%64))
	S = g + -24
	an = *(*int64)(unsafe.Add(b, uint32(S)))
	u = am + (an&a + int64(uint64(aj)>>(uint(c)%64)))
	v = u - a
	ao = al>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(am))) + base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(u))) - f
	ap = ao<<(uint(d)%64) | int64(uint64(v)>>(uint(c)%64))
	T = g + -16
	aq = *(*int64)(unsafe.Add(b, uint32(T)))
	w = ap + (aq&a + int64(uint64(an)>>(uint(c)%64)))
	x = w - a
	ar = ao>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(ap))) + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(w))) - f
	as = ar<<(uint(d)%64) | int64(uint64(x)>>(uint(c)%64))
	y = as + (i&a + int64(uint64(aq)>>(uint(c)%64)))
	z = y - a
	A = (ar>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(as)))+base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y))))<<(uint(d)%64) | int64(uint64(z)>>(uint(c)%64)) - 256
	h = A & a
	B = X + h
	*(*int64)(unsafe.Add(b, uint32(e))) = B & a
	at = base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(X)))<<(uint(d)%64) | int64(uint64(B)>>(uint(c)%64))
	C = at + n&a
	D = C + h
	*(*int64)(unsafe.Add(b, uint32(P))) = D & a
	au = (base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(at)))+base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(C))))<<(uint(d)%64) | int64(uint64(D)>>(uint(c)%64))
	E = au + p&a
	F = E + h
	*(*int64)(unsafe.Add(b, uint32(Q))) = F & a
	av = (base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(au)))+base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(E))))<<(uint(d)%64) | int64(uint64(F)>>(uint(c)%64))
	G = av + r&a
	H = G + h
	*(*int64)(unsafe.Add(b, uint32(R))) = H & a
	aw = (base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(av)))+base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(G))))<<(uint(d)%64) | int64(uint64(H)>>(uint(c)%64))
	I = aw + t&a
	J = I + A&ak
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = J & a
	ax = (base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(aw)))+base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(I))))<<(uint(d)%64) | int64(uint64(J)>>(uint(c)%64))
	K = ax + v&a
	L = K + h
	*(*int64)(unsafe.Add(b, uint32(S))) = L & a
	ay = (base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(ax)))+base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(K))))<<(uint(d)%64) | int64(uint64(L)>>(uint(c)%64))
	N = ay + x&a
	O = h + N
	*(*int64)(unsafe.Add(b, uint32(T))) = O & a
	*(*int64)(unsafe.Add(b, uint32(e)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(ay)))+base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(N))))<<(uint(d)%64) | int64(uint64(O)>>(uint(c)%64)) + z + A) & a
	aE = *(*int64)(unsafe.Add(b, uint32(e)))
	m.G0 = e - -64
	return 0 - aE&1
}
func Fn7351(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var j, b, W, X, Y, Z, aa int32
	var aW, aX, h, l, aY, aZ, n, a0, a1, o, a2, a3, p, a4, a5, ab int64
	var a6, a7, q, a8, a9, r, ba, bb, e, f, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, d, ap, aq, c, ar, s, as, i, at int64
	var g, au, av, t, u, aw, ax, ay, v, w, az, aA, aB, x, y, aC int64
	var aD, bc, aE, z, aF, A, aG, aH, aI, B, C, aJ, aK, aL, D, E int64
	var aM, aN, F, G, H, k, I, aO, J, K, aP, L, N, aQ, O, P int64
	var aR, Q, R, aS, S, T, aT, U, V, bd, be, bf, bg, bh, bi, bj int64
	var bk, aU, aV int64
	j = m.G0
	b = j + -64
	m.G0 = b
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = 144115188075855870
	l = aW - aX + h
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = aY - aZ + h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	o = a0 - a1 + h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	p = a2 - a3 + h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	ab = a4 - a5 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	q = a6 - a7 + h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	r = a8 - a9 + h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e = 72057594037927935
	f = 56
	ac = p&e + int64(uint64(o)>>(uint(f)%64))
	ad = o&e + int64(uint64(n)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac&e + int64(uint64(ad)>>(uint(f)%64))
	ae = n&e + int64(uint64(l)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad&e + int64(uint64(ae)>>(uint(f)%64))
	af = bb - ba + h
	ag = af&e + int64(uint64(r)>>(uint(f)%64))
	ah = r&e + int64(uint64(q)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag&e + int64(uint64(ah)>>(uint(f)%64))
	ai = int64(uint64(af) >> (uint(f) % 64))
	aj = ai + l&e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae&e + int64(uint64(aj)>>(uint(f)%64))
	ak = int64(uint64(ag) >> (uint(f) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak + aj&e
	al = ai + ab
	am = q&e + int64(uint64(al)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah&e + int64(uint64(am)>>(uint(f)%64))
	an = al&e + int64(uint64(p)>>(uint(f)%64)) + ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am&e + int64(uint64(an)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an&e + int64(uint64(ac)>>(uint(f)%64))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 56
	ap = int64(uint64(ao) >> (uint(d) % 64))
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	c = 72057594037927935
	ar = ap + aq&c
	s = ar - c
	as = s & c
	i = 1
	at = base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(ar))) - i
	g = 8
	au = at<<(uint(g)%64) | int64(uint64(s)>>(uint(d)%64))
	W = j + -56
	av = *(*int64)(unsafe.Add(a, uint32(W)))
	t = au + (av&c + int64(uint64(aq)>>(uint(d)%64)))
	u = t - c
	aw = at + base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(au))) + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(t))) - i
	ax = aw<<(uint(g)%64) | int64(uint64(u)>>(uint(d)%64))
	X = j + -48
	ay = *(*int64)(unsafe.Add(a, uint32(X)))
	v = ax + (ay&c + int64(uint64(av)>>(uint(d)%64)))
	w = v - c
	az = aw>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(ax))) + base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(v))) - i
	aA = az<<(uint(g)%64) | int64(uint64(w)>>(uint(d)%64))
	Y = j + -40
	aB = *(*int64)(unsafe.Add(a, uint32(Y)))
	x = aA + (aB&c + int64(uint64(ay)>>(uint(d)%64)))
	y = x - c
	aC = az>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(aA))) + base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(x))) - i
	aD = aC<<(uint(g)%64) | int64(uint64(y)>>(uint(d)%64))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aE = bc + ap
	z = aD + (aE&c + int64(uint64(aB)>>(uint(d)%64)))
	aF = 72057594037927934
	A = z - aF
	aG = aC>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(aD))) + base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(z))) - i
	aH = aG<<(uint(g)%64) | int64(uint64(A)>>(uint(d)%64))
	Z = j + -24
	aI = *(*int64)(unsafe.Add(a, uint32(Z)))
	B = aH + (aI&c + int64(uint64(aE)>>(uint(d)%64)))
	C = B - c
	aJ = aG>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(aH))) + base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))) - i
	aK = aJ<<(uint(g)%64) | int64(uint64(C)>>(uint(d)%64))
	aa = j + -16
	aL = *(*int64)(unsafe.Add(a, uint32(aa)))
	D = aK + (aL&c + int64(uint64(aI)>>(uint(d)%64)))
	E = D - c
	aM = aJ>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(aK))) + base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(D))) - i
	aN = aM<<(uint(g)%64) | int64(uint64(E)>>(uint(d)%64))
	F = aN + (ao&c + int64(uint64(aL)>>(uint(d)%64)))
	G = F - c
	H = (aM>>(uint(d)%64)+base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(aN)))+base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(F))))<<(uint(g)%64) | int64(uint64(G)>>(uint(d)%64)) - 256
	k = H & c
	I = as + k
	*(*int64)(unsafe.Add(a, uint32(b))) = I & c
	aO = base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(as)))<<(uint(g)%64) | int64(uint64(I)>>(uint(d)%64))
	J = aO + u&c
	K = J + k
	*(*int64)(unsafe.Add(a, uint32(W))) = K & c
	aP = (base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(aO)))+base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(J))))<<(uint(g)%64) | int64(uint64(K)>>(uint(d)%64))
	L = aP + w&c
	N = L + k
	*(*int64)(unsafe.Add(a, uint32(X))) = N & c
	aQ = (base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(aP)))+base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(L))))<<(uint(g)%64) | int64(uint64(N)>>(uint(d)%64))
	O = aQ + y&c
	P = O + k
	*(*int64)(unsafe.Add(a, uint32(Y))) = P & c
	aR = (base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(aQ)))+base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(O))))<<(uint(g)%64) | int64(uint64(P)>>(uint(d)%64))
	Q = aR + A&c
	R = Q + H&aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R & c
	aS = (base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(aR)))+base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(Q))))<<(uint(g)%64) | int64(uint64(R)>>(uint(d)%64))
	S = aS + C&c
	T = S + k
	*(*int64)(unsafe.Add(a, uint32(Z))) = T & c
	aT = (base.I64_extend_i32_u(base.B2i32(uint64(S) < uint64(aS)))+base.I64_extend_i32_u(base.B2i32(uint64(T) < uint64(S))))<<(uint(g)%64) | int64(uint64(T)>>(uint(d)%64))
	U = aT + E&c
	V = k + U
	*(*int64)(unsafe.Add(a, uint32(aa))) = V & c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(aT)))+base.I64_extend_i32_u(base.B2i32(uint64(V) < uint64(U))))<<(uint(g)%64) | int64(uint64(V)>>(uint(d)%64)) + G + H) & c
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	m.G0 = b - -64
	aU = 0
	if bk|(bj|(bi|(bh|(bg|(bf|(bd|be)))))) == aU {
		aV = -1
	} else {
		aV = aU
	}
	return aV
}
func Fn7384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, g, h, f, i, j, c, k, l, n, o, p, q, r, s int32
	var t int32
	_, _ = o, s
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) == d {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8801003)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 60, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	c = Fn7114(m, e, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn7382(m, l0, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn6341(m, c, 3, 0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	m.StepsLeft = a - 1
	s = Fn6327(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	o = Fn6327(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7407(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var J, c, g, K, h, i, j, k, L, N, O, l, P, n, Q, d int32
	var o, R, p, q, r, s, S, T, U, t, V, u, W, e, v, X int32
	var w, x, y, z, Y, Z, aa, A, ab, B, ac, f, C, ad, D, E int32
	var F, G, ae, af, ag, H, ah, I, ai, ak, aj int32
	J = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		g = 0
		if c == g {
			n = g
		} else {
			K = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			if K == 0 {
				n = g
			} else {
				h = 0
				i = K
				j = c + 1
				k = 256
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					L = i & 223
					N = (i ^ int32(uint32(L)>>2)) & 15
					O = k | base.I32_extend8_s(L)
					l = int32(int64(h<<(uint(N)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(h))>>(uint(base.I64_extend_i32_u(32-N))%64))))) ^ O*O
					P = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
					if P != 0 {
						h = l
						i = P
						j = j + 1
						k = k + 256
						continue
					}
					break
					break
				}
				n = int32(uint32(l)>>16) ^ l
			}
		}
		Q = n*23 + 8993
	} else {
		Q = 8993
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		o = 0
		if d == o {
			u = o
		} else {
			R = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if R == 0 {
				u = o
			} else {
				p = 0
				q = R
				r = d + 1
				s = 256
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					S = q & 223
					T = (q ^ int32(uint32(S)>>2)) & 15
					U = s | base.I32_extend8_s(S)
					t = int32(int64(p<<(uint(T)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(p))>>(uint(base.I64_extend_i32_u(32-T))%64))))) ^ U*U
					V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
					if V != 0 {
						p = t
						q = V
						r = r + 1
						s = s + 256
						continue
					}
					break
					break
				}
				u = int32(uint32(t)>>16) ^ t
			}
		}
		W = u
	} else {
		W = J
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		v = 0
		if e == v {
			B = v
		} else {
			X = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
			if X == 0 {
				B = v
			} else {
				w = 0
				x = X
				y = e + 1
				z = 256
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					Y = x & 223
					Z = (x ^ int32(uint32(Y)>>2)) & 15
					aa = z | base.I32_extend8_s(Y)
					A = int32(int64(w<<(uint(Z)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(w))>>(uint(base.I64_extend_i32_u(32-Z))%64))))) ^ aa*aa
					ab = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
					if ab != 0 {
						w = A
						x = ab
						y = y + 1
						z = z + 256
						continue
					}
					break
					break
				}
				B = int32(uint32(A)>>16) ^ A
			}
		}
		ac = B
	} else {
		ac = J
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		C = 0
		if f == C {
			I = C
		} else {
			ad = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
			if ad == 0 {
				I = C
			} else {
				D = 0
				E = ad
				F = f + 1
				G = 256
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					ae = E & 223
					af = (E ^ int32(uint32(ae)>>2)) & 15
					ag = G | base.I32_extend8_s(ae)
					H = int32(int64(D<<(uint(af)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(D))>>(uint(base.I64_extend_i32_u(32-af))%64))))) ^ ag*ag
					ah = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
					if ah != 0 {
						D = H
						E = ah
						F = F + 1
						G = G + 256
						continue
					}
					break
					break
				}
				I = int32(uint32(H)>>16) ^ H
			}
		}
		ai = I
	} else {
		ai = 0
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aj = 23
	m.StepsLeft = a
	return ak ^ (ai + (ac+(Q+W)*aj)*aj)
}
func Fn7457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, c, h, b, i, j, k, d, l, n, o, p, q, e int32
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn6432(m, 22)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn23713(m, l2)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn6427(m, b, l2, n)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6430(m, b)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
e:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8868224)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 107, c, c)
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
	m.StepsLeft = a - 1
	Fn11750(m)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8868224)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, d, d)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	e = b
	goto e
}
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, j, k, f, l, g, n, h, o, p, q, e int32
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn6432(m, 4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn6315(m, l2, d+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	e = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, f, 8867726)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = f
	goto b
d:
	m.StepsLeft = a - 1
	Fn6430(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn7594(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, h, k, l, d, n, e, f, o, p, q, g, r, s, i int32
	j = m.G0
	c = j - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(b, _consts[61]))
	if h == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6280(m, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	d = Fn6270(m, l, c+8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[61]))
	f = 0
	if base.B2i32(e == f)|base.B2i32(d < f) != 0 {
		g = f
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	if o <= d {
		g = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+4))
	q = *(*int32)(unsafe.Add(b, uint32(p+d<<2)))
	g = q
c:
	i = g
d:
	m.G0 = c + 80
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a - 1
	r = Fn6583(m, c+8, 45649536, 6, 72, 3541)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = r
		goto d
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn7724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, f, j, c, k, d, l, n, g int32
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8868184)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	c = Fn11754(m, e+1, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	g = 0
f:
	m.StepsLeft = a
	return g
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d != 0 {
		goto g
	}
h:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(n)
	g = c
	goto f
g:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	base.MemoryCopy(m, c, l, d)
	goto h
}
func Fn7896(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	switch l0 - 672 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	switch l0 - 1094 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if l0 != 64 {
		b = 0
		goto h
	}
	a = 45659408
a:
	c = *(*int32)(unsafe.Add(d, uint32(a)+4))
	b = c
h:
	return b
g:
	a = 45659456
	goto a
f:
	a = 45659448
	goto a
d:
	a = 45659440
	goto a
c:
	a = 45659432
	goto a
b:
	a = 45659424
	goto a
e:
	a = 45659416
	goto a
}
func Fn7930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j int32
	var k, l int64
	m.StepsLeft = b - 1
	c = Fn8590(m, l1, 8951619)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if e&1048832 != 256 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)+188))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(l2))) = l
	m.StepsLeft = b
	return 1
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	i = Fn7858(m, 45658312, l1, l0, l2, l3, g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return i
	}
b:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 20
	goto d
}
func Fn7935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var f, g, d int32
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	if l0 == e {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	j = Fn6581(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn7578(m, j, 0, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	p = Fn6573(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn8255(m, l0, p)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn8255(m, l0, 8891480)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v != 912 {
		goto e
	}
	f = 0
f:
	if t != 0 {
		goto g
	}
	g = 77
h:
	d = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	d = 24
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	d = 76
	goto b
e:
	f = 77
	goto f
g:
	g = f
	goto h
}
func Fn7947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, g, b, h, e, i, f int32
	if l2 == 0 {
		goto c
	}
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	d = a & 2
	if d != 0 {
		goto d
	}
e:
	if a&1 != 0 {
		goto f
	}
	b = 8256
	h = base.B2i32(a&b == b)
	if a&b == b {
		goto g
	}
	e = 4
h:
	if d|h != 0 {
		f = e
		goto b
	}
	if a&8 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if i&7 == 0 {
		goto a
	}
	return 5
c:
	return 1
b:
	return f
a:
	f = 0
	goto b
d:
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if g&4 == 0 {
		goto a
	}
	goto e
f:
	return int32(uint32(a)>>4) & 1
g:
	e = 3
	goto h
}
func Fn8041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, j, k, e, l, n, o, f, p, q, c int32
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	if l2 == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k == 0 {
		goto e
	}
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6561(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = 1
	if l2 == 0 {
		c = f
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6666(m, p, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
b:
	m.StepsLeft = a
	return c
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6561(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6625(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	e = Fn6600(m, 45636036)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	if e == 0 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn8137(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, k, e, l, n, f, o, p, q int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402865)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(k)+172))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return p
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402865)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786689, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8140(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, L, c, u, N, v, q, g, O, h, w, i, x, y, P, z int32
	var Q, A, B, j, r, d, R, e, C, D, s, k, S, l, E, n int32
	var F, G, T, H, U, I, J, o, t, f, V, W, K, X int32
	_ = N
	p = 786690
	if l0 == 0 {
		f = p
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L == 0 {
		f = p
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		f = p
		goto a
	}
	u = 123
	N = 45600040
	if c == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto h
	}
	g = 1
i:
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	if q != O {
		j = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, _consts[59]))
	if w < h {
		j = g
		goto b
	}
	if w <= h {
		goto j
	}
k:
	if q != 0 {
		goto l
	}
	B = -1
m:
	j = B
b:
	r = j
e:
	if r < 0 {
		f = u
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if e != 0 {
		goto n
	}
	C = 0
o:
	if C == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto q
	}
	k = 1
r:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s != S {
		o = k
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E < l {
		o = k
		goto c
	}
	if E <= l {
		goto s
	}
t:
	if s != 0 {
		goto u
	}
	J = -1
v:
	o = J
c:
	t = o
f:
	if 0 <= t {
		f = u
		goto a
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8624871)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	K = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, f, K, K)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
g:
	if c != 0 {
		goto w
	}
	v = 1
x:
	r = v
	goto e
w:
	v = -1
	goto x
h:
	g = -1
	goto i
j:
	i = h<<2 - 4
	x = h + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x - 1
	if y <= 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(P+i)))
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	A = *(*int32)(unsafe.Add(a, uint32(Q+i)))
	if uint32(A) < uint32(z) {
		j = g
		goto b
	}
	if uint32(A) <= uint32(z) {
		i = i - 4
		x = y
		goto y
	}
	goto k
z:
	r = 0
	goto e
l:
	B = 1
	goto m
n:
	C = d
	goto o
p:
	if d != 0 {
		goto A
	}
	D = base.B2i32(e != 0)
B:
	t = D
	goto f
A:
	D = -1
	goto B
q:
	k = -1
	goto r
s:
	n = l<<2 - 4
	F = l + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F - 1
	if G <= 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(T+n)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(U+n)))
	if uint32(I) < uint32(H) {
		o = k
		goto c
	}
	if uint32(I) <= uint32(H) {
		n = n - 4
		F = G
		goto C
	}
	goto t
D:
	t = 0
	goto f
u:
	J = 1
	goto v
d:
	m.StepsLeft = b
	return 0
}
func Fn8142(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, f, i, j, d, k, l, n, o, p, q, r, s, e int32
	var t int32
	c = 0
	if l0 == c {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	d = Fn6440(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn8139(m, l0, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o != 0 {
		goto f
	}
c:
	e = 1
b:
	m.StepsLeft = a - 1
	Fn6444(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402836)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786690, f, f)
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
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	p = Fn8140(m, l0)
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
	m.StepsLeft = a - 1
	r = Fn8141(m, l0, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		e = c
		goto b
	}
	goto c
	goto c
}
func Fn8143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, f, g, h, i, c, j, k, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		m.StepsLeft = b
		return 0
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn8062(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn8068(m, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 1172 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l | 4
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n + 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b
	return base.B2i32(p != 0)
a:
	m.StepsLeft = b
	return 0
}
func Fn8148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, f, k, l, i, j, n, o, g, p, q, r, s, t int32
	var c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn8066(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	if f == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = f
	j = l
d:
	m.StepsLeft = b - 1
	n = Fn6941(m, j, i, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = d
		goto a
	}
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p + g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s&2 != 0 {
		c = g
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t & 254
	c = g
a:
	m.StepsLeft = b
	return c
c:
	i = h
	j = e
	goto d
b:
	m.StepsLeft = b
	return 0
}
func Fn8180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, j, k, g, h, b, l, d, n, o, i, p, q, r, e int32
	m.StepsLeft = a - 1
	f = Fn8170(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f <= 0 {
		e = f
		goto c
	}
	k = *(*int32)(unsafe.Add(c, uint32(l2)+4))
	if k != 2 {
		e = 0
		goto c
	}
	if l0 == 1 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	q = Fn8169(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
e:
	g = *(*int32)(unsafe.Add(c, uint32(l2)+20))
	switch g - 1126 {
	case 0:
		h = 45642720
		goto d
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto k
	case 86:
		goto l
	case 87:
		goto m
	case 88:
		goto n
	case 89:
		goto o
	case 90:
		goto p
	case 91:
		goto q
	default:
	}
	switch g - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
k:
	b = 0
a:
	if b == 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)))
	d = l
v:
	*(*int32)(unsafe.Add(c, uint32(l2)+24)) = d
	if d == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(c, uint32(l2)+20)) = 0
	goto f
d:
	b = h
	goto a
t:
	h = 45643084
	goto d
s:
	b = 45643056
	goto a
r:
	b = 45643028
	goto a
q:
	b = 45643000
	goto a
p:
	b = 45642972
	goto a
o:
	b = 45642944
	goto a
n:
	b = 45642916
	goto a
m:
	b = 45642888
	goto a
l:
	b = 45642860
	goto a
j:
	b = 45642832
	goto a
i:
	b = 45642804
	goto a
h:
	b = 45642776
	goto a
g:
	b = 45642748
	goto a
u:
	d = 0
	goto v
w:
	m.StepsLeft = a - 1
	Fn11750(m)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8743439)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 222, i, i)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn8250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, f, o, p, q, g, r, h, s, c, t, i, j, k int32
	var e int32
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn8846(m, d+12, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, g, 8811387)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 219, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = g
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a - 1
	c = Fn8247(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(c)+80))
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = j + 1
	if i < j {
		goto g
	}
	k = i
h:
	e = k
	goto b
a:
	m.StepsLeft = a
	return 0
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if p == l1 {
		goto e
	}
	goto d
f:
	e = 0
	goto b
g:
	k = c
	goto h
}
func Fn8258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, h, s, t, u, v, i, j, g, w, x, k, y, d, l int32
	var n, o, e, p, q, z, A, f int32
	_ = A
	r = m.G0
	c = r - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h == 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	j = *(*int32)(unsafe.Add(b, uint32(h)+92))
	if j == i {
		goto d
	}
	m.StepsLeft = a - 1
	g = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, 0, c+12)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if g <= 0 {
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn6573(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = l1 + d
	n = k + d
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if o == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(o)
	e = d + 1
	if 79 != e {
		d = e
		goto e
	}
	p = l1 + e
	q = k + e
g:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(z)
	m.StepsLeft = a - 1
	A = Fn23713(m, q)
	b = m.M
	a = m.StepsLeft
	f = g
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	u = Fn6892(m, s, t, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		f = u
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	f = -2
	goto a
f:
	p = l
	q = n
	goto g
}
func Fn8335(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, e, d, h, i, f int32
	var j int64
	m.StepsLeft = c - 1
	b = Fn11754(m, 24, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
		*(*int64)(unsafe.Add(a, uint32(b))) = 962072676352
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 12
		d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		h = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
		j = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b))) = j
		i = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		f = 1
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn8339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, f, g, o, d, h, p, q, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	l = Fn8248(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if f != 0 {
		goto d
	}
b:
	d = 0
	m.StepsLeft = a - 1
	h = Fn7305(m, l3, l4, l1, c+12, l, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h <= 0 {
		e = h
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	e = 1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	g = Fn8593(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.B2i32(g <= 0)|base.B2i32(l4 != g) != 0 {
		e = 0
		goto c
	}
	goto b
	goto b
}
func Fn8441(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o, d, p, q, r, s int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f&2 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if n <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o&4 != 0 {
		goto d
	}
	d = 1
e:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = b - 1
	Fn11760(m, p, r, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	d = l1
	goto e
}
func Fn8458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, k, h, l, n, d, i, j, o, p, q, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(f != 256)&base.B2i32(f != 128) != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	h = *(*int32)(unsafe.Add(b, uint32(k)+136))
	if h == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = m.T0[h].(func(*base.Module, int32, int32) int32)(m, g, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return l
a:
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == d {
		e = d
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+112))
	if j == 0 {
		e = d
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	p = m.T0[j].(func(*base.Module, int32, int32) int32)(m, o, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = p
c:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn8466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, k, h, l, n, d, i, j, o, p, q, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(f != 256)&base.B2i32(f != 128) != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	h = *(*int32)(unsafe.Add(b, uint32(k)+128))
	if h == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = m.T0[h].(func(*base.Module, int32, int32) int32)(m, g, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return l
a:
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == d {
		e = d
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+116))
	if j == 0 {
		e = d
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	p = m.T0[j].(func(*base.Module, int32, int32) int32)(m, o, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = p
c:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, f, k, l, g, n, o, p, q, h, d, r int32
	i = m.G0
	c = i - 32
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn8464(m, l1, 8951619, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn6870(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
d:
	g = 0
	if base.B2i32(e == g)|base.B2i32(k < g) != 0 {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	p = Fn8462(m, n, o, c, 0, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = f
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if l3 == 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	d = h
b:
	m.StepsLeft = a - 1
	Fn8442(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	goto d
}
func Fn8499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, f, c, g, d, h, i, e, j, k, l, n, o, p, q int32
	_ = o
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn6640(m, l1, 0)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	d = 524301
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8845167)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, d, e, e)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, b)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6511(m, b)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn23713(m, c)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn8493(m, l0, c, n, l2)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn8496(m, b)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	d = 524322
	goto d
}
func Fn8676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, d int32
	e = m.G0
	c = e - 80
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	h = Fn8456(m, g, c, c+76)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	l = Fn8461(m, j, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(b, uint32(c)+76))
	m.StepsLeft = a - 1
	q = Fn8454(m, o, c, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	t = Fn8456(m, s, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		d = 1
		goto c
	}
a:
	d = 0
c:
	m.G0 = c + 80
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, g, h, i, j, k, l, n, f, o, d int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1|e == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l2|g == 0 {
		d = c
		goto a
	}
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
b:
	f = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = o + f
	d = f
a:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b - 1
	Fn6511(m, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
		goto e
	}
c:
	m.StepsLeft = b
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn6511(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn6509(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	n = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = n | 4
	goto b
	goto b
}
func Fn8704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, o, e, f, g, c, h, i, p, q, r, d, s, t, l int32
	var n int32
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if k == j {
		e = -1
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(k)))
		e = o
	}
	if e <= 0 {
		m.StepsLeft = b
		return 0
	}
	if l1|l2 != 0 {
		f = l1
		g = l2
		c = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			i = 0
			if base.B2i32(h == i)|base.B2i32(c < i) != 0 {
				d = i
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(h)))
				if p <= c {
					d = 0
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(h)+4))
					r = *(*int32)(unsafe.Add(a, uint32(q+c<<2)))
					d = r
				}
			}
			if l1 != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(d)+4))
				*(*int32)(unsafe.Add(a, uint32(f))) = s
			} else {
			}
			if l2 != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(d)+8))
				*(*int32)(unsafe.Add(a, uint32(g))) = t
			} else {
			}
			l = 4
			n = c + 1
			if e != n {
				f = f + l
				g = g + l
				c = n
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
func Fn8731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, j, k, l, e, n, o, p, q, r, f int32
	m.StepsLeft = a - 1
	c = Fn6600(m, 45674692)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l2 != 20 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	k = Fn8046(m, c, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	e = l0
f:
	m.StepsLeft = a - 1
	n = Fn8049(m, c+4, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn8046(m, c+16, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		f = c
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn8721(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
g:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn6432(m, 2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn6637(m, d, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	goto d
e:
	e = l1
	goto f
}
func Fn8812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, d, l, n, o, e, p, q, r, s, t int32
	var f int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	c = Fn7315(m, h)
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
	n = Fn7321(m, c, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	p = Fn8153(m, c, l0, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8245(m, g, 116, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = e
		goto d
	}
b:
	m.StepsLeft = a - 1
	Fn7316(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
d:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8606092)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 10, 524298, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, g, h, i, j, k, l, n, o, p, c int32
	switch l1 - 3 {
	case 0:
		goto c
	default:
		c = -2
	case 6:
		goto d
	case 7:
		goto e
	}
b:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	l = Fn7248(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn8147(m, l, 4, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
	goto b
d:
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == d {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if g != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn7248(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn8148(m, h, l3, l2, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 1172 {
		*(*int32)(unsafe.Add(b, uint32(l3))) = 672
		m.StepsLeft = a
		return 1
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1143
	m.StepsLeft = a
	return 2
a:
	m.StepsLeft = a
	return 0
}
func Fn8878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, j, h, f, k, l, c, n, o, p, q, r, s, t int32
	var u, v, g int32
	d = l1
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	switch i {
	case 0:
		goto d
	default:
		h = e
	case 4:
		goto e
	}
f:
	d = d + 8
	e = h
	goto c
d:
	f = 0
	if e == f {
		g = f
		goto b
	}
	m.StepsLeft = a - 1
	k = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn11564(m, k, 18)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		g = f
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, o)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = q
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	t = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = u
	g = 1
b:
	m.StepsLeft = a
	return g
e:
	j = *(*int32)(unsafe.Add(b, uint32(d+4)))
	h = j
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn8927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, j, k, d, e int32
	if uint32(l2) <= 16 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8416903)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 109, c, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	k = j | 4
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(k)
	d = 0
	e = base.B2i32(l2 == d)
	if e == d {
		goto e
	}
f:
	if e == 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return 1
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if l2 == f {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, l0+32, l1, l2)
	goto f
g:
	base.MemoryCopy(m, l0, l1, l2)
	goto h
}
func Fn8952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, e, f, g, k, l, n int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if c != 0 {
		goto b
	}
	e = l0 + 32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if k&2 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8944(m, l2, l1, l3, g, e, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	d = 1
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, l1, l3, h, l0+32, int32(uint32(i)>>(uint(d)%32))&d)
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
c:
	m.StepsLeft = a - 1
	Fn8943(m, l2, l1, l3, g, e, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn9032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, c, i, j, f, k, d int32
	base.MemoryCopy(m, l0, l1, int32(152))
	if l2 != 0 {
		goto b
	}
c:
	if l3 != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if g == 0 {
		d = 1
		goto a
	}
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	c = Fn11754(m, h<<4, 9059171, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = j<<4 + 16
	if f != 0 {
		goto g
	}
h:
	d = 1
a:
	m.StepsLeft = b
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	goto e
f:
	m.StepsLeft = b
	return 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	base.MemoryCopy(m, c, k, f)
	goto h
}
func Fn9127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = l0 + 208
	d = *(*int32)(unsafe.Add(b, uint32(l0)+640))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if e&1 != 0 {
		goto c
	}
	if d != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn9091(m, c, l1, l3, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 1
c:
	if d != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn9090(m, c, l1, l3, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	f = Fn9092(m, c, l1, l3, l2, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	j = Fn9093(m, c, l1, l3, l2, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn9135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, l, d, n, e, o, f int32
	if l5 == 0 {
		goto b
	}
	if uint32(l3) < uint32(l5) {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn9136(m, l0, l1, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	f = 1
e:
	m.StepsLeft = a
	return f
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8669699)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 106, c, c)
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
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, d, 8669699)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 102, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn9160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, c, o, p, H, I, J, K, q, L, r, s, d, t, e, u int32
	var f, N, g, O, v, P, Q, w, R, S, x, T, U, h, i, j int32
	var y, k, l, z, A, V, W, B, n, C, D, E, X, F int32
	G = m.G0
	c = G - 16
	m.G0 = c
	o = l0 + 56
	p = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	if p != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	J = Fn9151(m, o, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	q = J
d:
	if q != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0+56))))
	r = 2
	if int32(uint32(L)>>(uint(r)%32))&14+r == l5 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto a
	}
	d = 0
	if l5 == d {
		goto g
	}
	t = l5 & 3
	if 4 <= uint32(l5) {
		goto h
	}
	j = d
	y = d
i:
	k = c + j
	l = l4 + j
	z = y
	A = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	B = V ^ W | z
	n = 1
	C = A - n
	if C != 0 {
		k = k + n
		l = l + n
		z = B
		A = C
		goto j
	}
	D = B
k:
	E = D & 255
l:
	if E != 0 {
		goto a
	}
	F = 1
m:
	m.G0 = c + 16
	m.StepsLeft = a
	return F
a:
	m.StepsLeft = a - 1
	Fn6420(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	F = 0
	goto m
c:
	m.StepsLeft = a - 1
	H = Fn9154(m, o, l1, l2, l3, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		q = H
		goto d
	}
b:
	m.StepsLeft = a
	return 0
e:
	if l5 != 0 {
		goto n
	}
o:
	s = l5
	goto f
n:
	base.MemoryCopy(m, c, l0+72, l5)
	goto o
g:
	E = 0
	goto l
h:
	e = d
	u = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = c + e
	N = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	g = l4 + e
	O = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	v = 1
	P = int32(*(*uint8)(unsafe.Add(b, uint32(f+v))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(g+v))))
	w = 2
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f+w))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g+w))))
	x = 3
	T = int32(*(*uint8)(unsafe.Add(b, uint32(f+x))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(g+x))))
	h = u | (N ^ O) | (P ^ Q) | (R ^ S) | (T ^ U)
	i = e + 4
	if l5&-4 != i {
		e = i
		u = h
		goto p
	}
	if t == 0 {
		D = h
		goto k
	}
	j = i
	y = h
	goto i
}
func Fn9471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, u, i, e, j, v, k, l, f, n, g, o, w, p, q, h int32
	var r, x, y, z, s, A, t, B, c int32
	if l0 == 0 {
		goto e
	}
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		c = d
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		goto c
	}
	e = l1
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn23706(m, 8600831, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto g
	}
	k = e + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		e = k
		j = l
		goto f
	}
c:
	f = 0
h:
	if f == 0 {
		goto i
	}
	r = f
j:
	m.StepsLeft = a - 1
	x = Fn6722(m, r, l0+372)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, s, 8490567)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 103, t, t)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = s
a:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
g:
	f = e
	goto h
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto d
	}
	g = l1
	o = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn23706(m, 8656227, o)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto l
	}
	p = g + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		g = p
		o = q
		goto k
	}
d:
	h = 0
m:
	if h == 0 {
		c = d
		goto a
	}
	r = h
	goto j
l:
	h = g
	goto m
b:
	m.StepsLeft = a
	return 0
}
func Fn9611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, j, e, k, l, n, o, f int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	l = Fn8676(m, k, l1, c+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l == 0 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
b:
	f = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d == 0 {
		f = g
		goto a
	}
	if l2 != 0 {
		goto e
	}
	e = d
f:
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, l0+52, e)
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	e = j
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn9616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, j, k, f, l, n, o, p, q, r, s int32
	var t, u int32
	m.StepsLeft = a - 1
	c = Fn9618(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = c + 8
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = h
e:
	m.StepsLeft = a - 1
	i = Fn8897(m, d, l1, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	f = Fn8593(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn8447(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8894(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn6420(m, c+36, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn6420(m, c+708, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	e = 0
	goto e
}
func Fn9702(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8894(m, l0+4)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11760(m, f, g, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11760(m, i, j, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn11760(m, l, n, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9709(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p int32
	var c int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn7028(m, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn7028(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11760(m, i, j, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11760(m, l, n, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b - 1
	Fn11758(m, l0, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn9730(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, g, k, h, l, n, o, i, p, q, f, r, s, e int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	g = c + 4
	if g == d {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	h = 1
d:
	if h == 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn6703(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		e = d
		goto a
	}
	if c == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	i = 1
f:
	if i == 0 {
		e = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == q {
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn6711(m, l0, 48, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = d
		goto a
	}
h:
	e = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	h = 0
	goto d
b:
	m.StepsLeft = b
	return 0
e:
	i = 0
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto i
	}
j:
	if f != 0 {
		goto h
	}
	e = d
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 2
	goto j
}
func Fn9752(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, l, d, n int32
	var c int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8891(m, l0+4)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11760(m, g, h, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11760(m, j, k, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.StepsLeft = b - 1
	Fn11758(m, l0, 9059171, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn9801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, l, n, e, f, g, h, i, o, p, j, q, r, c int32
	d = 0
	m.StepsLeft = a - 1
	k = Fn9802(m, l0, l3)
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
	n = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if n == 0 {
		goto c
	}
d:
	j = 0
	m.StepsLeft = a - 1
	q = Fn9779(m, l0, l1, l2, j, j)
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
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if e == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if f == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if g == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if h == 0 {
		c = d
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	o = Fn9777(m, l0, e, f, g, h, i, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+168)) = 1
	goto d
}
func Fn9813(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, e int32
	m.StepsLeft = a - 1
	c = Fn11755(m, 104, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = j
d:
	base.MemoryFill(m, c, int32(0), int32(104))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 19
	*(*int64)(unsafe.Add(b, uint32(c)+48)) = 4294967297
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = 34359738371
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 64
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = e
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8415833)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 786688, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	e = 0
	goto d
}
func Fn9819(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, e, f int32
	g = 0
	m.StepsLeft = b - 1
	c = Fn6437(m, 144, 9059171, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	if c == 0 {
		f = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
		d = 1
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 2147483647
		*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 9223372034707292159
		*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 2147483647
		*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 65536
		e = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if e == 0 {
			f = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+80)) = int32(uint32(e) >> 1)
			f = d
		}
	}
	m.StepsLeft = b
	return f
}
func Fn9974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, b, g, h, i, j, e, k, l int32
	if l0 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	d = f
e:
	if l1&135 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn11755(m, 80, 9059171, 0)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(c, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	h = Fn9948(m, b, l2)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if j != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	e = Fn6307(m, 8940829)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = e
	if e == 0 {
		goto c
	}
	m.StepsLeft = a
	return b
d:
	d = 0
	goto e
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn9949(m, b)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a
	return b
}
func Fn10010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l, n, o int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = e
c:
	m.StepsLeft = a - 1
	c = Fn11755(m, 24, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	g = Fn10011(m, c, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn11760(m, i, j, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11758(m, l, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return c
}
func Fn10042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, e, f, g, d, n, o, p, h, q, r, s int32
	_ = r
	i = m.G0
	c = i - 32
	m.G0 = c
	m.StepsLeft = a - 1
	j = Fn6705(m, c+4, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	r = Fn6709(m, c+4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	if l1 == 261888 {
		goto g
	}
	e = 5315
h:
	f = 0
	g = f
	d = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	o = m.T0[e].(func(*base.Module, int32, int32) int32)(m, n+d, c+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto j
	}
b:
	goto f
g:
	e = 5314
	goto h
j:
	h = g + 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(h) < uint32(q) {
		g = h
		d = d + 1024
		goto i
	}
	goto b
	goto b
}
func Fn10047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, e, d, f int32
	g = m.G0
	b = g - 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = base.B2i32(uint32(l0) < 15)
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		return 0
	}
	c = int32(uint32(l0*13109)>>16)*-5 + l0
	e = 2 - c
	d = e & (c - 8380420) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = d ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = f&e | d&(8380419-c)
	return 1
}
func Fn10118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e int32
	var f, g, h, i, j, k, l, n int64
	d = 0
	if l1 == d {
		e = d
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		if b == 0 {
			e = d
		} else {
			f = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
			g = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
			h = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
			i = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = i
			c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
			j = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = j
			k = *(*int64)(unsafe.Add(a, uint32(c)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = k
			l = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+56)) = l
			n = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
			e = 1
		}
	}
	return e
}
func Fn10125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, k, l, n, o, p, f, q, g, h, r, s, t int32
	var u, v, d int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	m.StepsLeft = a - 1
	k = Fn8453(m, l3, j, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 64
	m.StepsLeft = a - 1
	n = Fn8454(m, l3, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = e
		goto b
	}
	if l3 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l3)))
	f = p
d:
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = 1
	h = int32(uint32(q)>>(uint(g)%32)) & g
f:
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	t = Fn8456(m, l3, l0, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = base.B2i32(t != 0) & base.B2i32(v == 64)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	f = 0
	goto d
e:
	h = 0
	goto f
g:
	m.StepsLeft = a - 1
	r = Fn8457(m, l3, l0, 64)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = base.B2i32(r != 0)
	goto b
}
func Fn10137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, k, l, n, o, p, f, q, g, h, r, s, t int32
	var u, v, d int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	m.StepsLeft = a - 1
	k = Fn8453(m, l3, j, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	m.StepsLeft = a - 1
	n = Fn8454(m, l3, l2, 33)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = e
		goto b
	}
	if l3 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l3)))
	f = p
d:
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = 1
	h = int32(uint32(q)>>(uint(g)%32)) & g
f:
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	t = Fn8456(m, l3, l0, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = base.B2i32(t != 0) & base.B2i32(v == l1)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	f = 0
	goto d
e:
	h = 0
	goto f
g:
	m.StepsLeft = a - 1
	r = Fn8457(m, l3, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = base.B2i32(r != 0)
	goto b
}
func Fn10150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k int32
	if l1&5 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11755(m, 84, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	f = Fn10151(m, c, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if d != 0 {
		goto e
	}
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11758(m, i, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	Fn6420(m, d, 64)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, f, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, e int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+144))
	f = *(*int32)(unsafe.Add(b, uint32(h)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	i = Fn8448(m, d, c, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8454(m, d, l1, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn8454(m, d, l2, 32)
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
	p = Fn8454(m, d, l3, f)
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
	r = Fn8454(m, d, l4, f)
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
	t = Fn8457(m, d, l5, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = base.B2i32(t == 1)
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn10429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, g, d, h, o, i, j, e, k, p, q, r, s, c int32
	if l0 == 0 {
		goto e
	}
	f = 1
	if l1 == 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n != 32768 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto c
	}
	d = l1
	h = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn23706(m, 8677628, h)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto g
	}
	i = d + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		d = i
		h = j
		goto f
	}
c:
	e = 0
h:
	if e == 0 {
		goto b
	}
	k = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	m.StepsLeft = a - 1
	Fn11758(m, p, 9059171, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+156)) = 0
	m.StepsLeft = a - 1
	r = Fn6737(m, e, l0+156, 0, l0+160)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r == 0 {
		c = k
		goto a
	}
b:
	c = 1
a:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
g:
	e = d
	goto h
d:
	m.StepsLeft = a
	return 0
}
func Fn10648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, e, i, j, k, f, l, n, o int32
	m.StepsLeft = a - 1
	c = Fn11755(m, 584, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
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
	if l0 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = h
f:
	*(*int32)(unsafe.Add(b, uint32(c)+312)) = d
	if l2 != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+304)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+320)) = l1
	m.StepsLeft = a
	return c
e:
	d = 0
	goto f
h:
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn10221(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11758(m, f, 9059171, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, c+268, 32)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
g:
	m.StepsLeft = a - 1
	e = Fn6307(m, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+316)) = e
	if e == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn10689(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, f, g, h, d, e, i, n, o, j, p, q, k, r, s int32
	var t, u int32
	var v int64
	m.StepsLeft = b - 1
	c = Fn11755(m, 20, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto d
	}
e:
	h = 8
	d = c + h
	e = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != 0 {
		goto f
	}
	j = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	k = 1
h:
	if k != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8129(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8894(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g + 1
	if base.B2i32(0 < g) == 0 {
		goto j
	}
	goto e
f:
	m.StepsLeft = b - 1
	n = Fn8451(m, i)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(e)+4))
		j = o
		goto g
	}
	k = 0
	goto h
i:
	m.StepsLeft = b
	return c
}
func Fn10722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, c, d, j, g, k, e, l, n, o, p, q, h int32
	_ = p
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	d = Fn8890(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	h = f
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn7840(m, d, c+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 <= g {
		goto e
	}
b:
	m.StepsLeft = a - 1
	p = Fn6327(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = int32(uint32(g^-1) >> 31)
	goto d
e:
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, j, k, f, l, n, o, p, q, r, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	e = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, l6)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	o = Fn6338(m, l0, n, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11758(m, q, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = base.B2i32(0 < o)
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562516)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524345, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = d
	goto c
}
func Fn11254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, i, d, j, s, k, l, e, t, u, n, f, o, v, p int32
	var q, g, w, x, h int32
	r = m.G0
	c = r - 16
	m.G0 = c
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		goto a
	}
	d = l1
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn23706(m, 8505588, j)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto h
	}
	k = d + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		d = k
		j = l
		goto g
	}
a:
	e = 0
i:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 36
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn6735(m, e, c+12, 256)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t != 0 {
		goto b
	}
	h = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
h:
	e = d
	goto i
b:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto e
	}
	f = l1
	o = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn23706(m, 8676580, o)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto k
	}
	p = f + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		f = p
		o = q
		goto j
	}
e:
	g = 0
l:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 4
	if g == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn6735(m, g, c+12, 32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		goto f
	}
	h = 0
	goto d
c:
	m.StepsLeft = a
	return 0
k:
	g = f
	goto l
f:
	h = 1
	goto d
}
func Fn11274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, i, b, d, j, k, f, l, n, o, g int32
	var h, p, q int64
	e = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	if base.B2i32(l1&2 == e)|base.B2i32(l0 == e) == e {
		goto a
	}
	g = e
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return g
a:
	d = b + 32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8497946
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	p = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = q
	m.StepsLeft = c - 1
	n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, d, l3)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		g = n
		goto b
	}
	m.StepsLeft = c
	return 0
}
func Fn11289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, x, g, k, l, y, c, n, o, z, A, p, q, h int32
	var r, e, f, s, B, C, t, D, E, u, F, G, v, w int32
	var H, I int64
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if base.B2i32(d == i)&base.B2i32(j != 2) == i {
		if j == 2 {
			x = 128
			*(*uint8)(unsafe.Add(a, uint32(l1+d)+4)) = uint8(x)
			g = d + 1
		} else {
			g = d
		}
		k = l1 + 4
		l = 8 - g
		if l != 0 {
			base.MemoryFill(m, g+k, int32(0), l)
		} else {
		}
		y = m.G0
		c = y - 144
		m.G0 = c
		n = l1 + 20
		o = l1 + 12
		z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
		A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
		p = z
		q = A
		h = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			r = k + h
			e = *(*int32)(unsafe.Add(a, uint32(r+4)))
			f = *(*int32)(unsafe.Add(a, uint32(r)))
			s = 159
			B = p&s | 32
			*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(B)
			C = q&s | 64
			*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(C)
			*(*int32)(unsafe.Add(a, uint32(c)+128)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+136)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+132)) = e
			*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
			m.StepsLeft = b - 1
			Fn9286(m, o)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn9287(m, o, c)
			a = m.M
			b = m.StepsLeft
			t = 1
			m.StepsLeft = b - 1
			Fn9288(m, c+136, c, t)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn9286(m, n)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn9287(m, n, c)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn9288(m, c+128, c, t)
			a = m.M
			b = m.StepsLeft
			D = *(*int32)(unsafe.Add(a, uint32(c)+140))
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e ^ D
			E = *(*int32)(unsafe.Add(a, uint32(c)+128))
			u = f ^ E
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
			F = *(*int32)(unsafe.Add(a, uint32(c)+132))
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e ^ F
			G = *(*int32)(unsafe.Add(a, uint32(c)+136))
			v = f ^ G
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
			w = h + 8
			if uint32(w) < 8 {
				p = u
				q = v
				h = w
				continue
			}
			break
			break
		}
		m.G0 = c + 144
	} else {
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	m.StepsLeft = b
	return 1
}
func Fn11429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, w, x, j, y, k, p, z, q, b, d, r, s, A, g, l int32
	var t, h, i, e, u, B, v, f, n int32
	o = 0
	if l2 != 13 {
		n = o
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	j = w | x<<8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if y&2 == 0 {
		goto c
	}
	q = j
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = q
	b = l0 + 576
	base.MemoryCopy(m, b, l0+392, int32(92))
	d = 13
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = r + 104
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + base.B2i32(uint32(s) < uint32(r)) + 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g != 0 {
		goto e
	}
	i = l1
	e = d
f:
	u = int32(uint32(e) >> 6)
	if u != 0 {
		goto g
	}
	v = i
	f = e
h:
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+600, v, f)
a:
	n = 16
b:
	m.StepsLeft = c
	return n
c:
	if uint32(j) < 16 {
		n = o
		goto b
	}
	k = j - 16
	p = 8
	z = k<<(uint(p)%32) | int32(uint32(k&65280)>>(uint(p)%32))
	*(*uint16)(unsafe.Add(a, uint32(l1)+11)) = uint16(z)
	q = k
	goto d
g:
	m.StepsLeft = c - 1
	Fn7149(m, b, i, u)
	a = m.M
	c = m.StepsLeft
	v = i + e&-64
	f = e & 63
	goto h
i:
	base.MemoryCopy(m, t, l1, d)
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B + d
	goto a
e:
	l = l0 + 600
	t = l + g
	if uint32(d+g|d) < 64 {
		goto i
	}
	h = 64 - g
	if h != 0 {
		goto j
	}
k:
	m.StepsLeft = c - 1
	Fn7149(m, b, l, 1)
	a = m.M
	c = m.StepsLeft
	base.MemoryFill(m, l, int32(0), int32(68))
	i = l1 + h
	e = d - h
	goto f
j:
	base.MemoryCopy(m, t, l1, h)
	goto k
}
func Fn11463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, d, g, o, h, i, e, j, p, c, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var k, K int32
	m.StepsLeft = b - 1
	l = Fn8926(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		goto b
	}
	d = l1
	g = f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	o = Fn23706(m, 8402300, g)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto f
	}
	h = d + 20
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		d = h
		g = i
		goto e
	}
b:
	e = 0
g:
	if e == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	q = Fn8534(m, p, c, j, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(H)
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
f:
	e = d
	goto g
h:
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
	Fn11751(m, 9059171, 0, 8491118)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 121, k, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn11481(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, d, l, n, f, g, o, h, p, q, r, i int32
	var j int64
	e = 0
	k = m.G0
	c = k - 48
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn11755(m, 32, 9059171, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	i = e
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	if l0 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = n
f:
	g = 8951619
	m.StepsLeft = b - 1
	o = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8428640
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = j
	h = d + 20
	m.StepsLeft = b - 1
	p = Fn8897(m, h, c, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto g
	}
b:
	i = d
	goto d
e:
	f = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn8894(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11514(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, j, e, f, k, g, h, l, n, i, o, p int32
	d = 0
	m.StepsLeft = a - 1
	c = Fn11755(m, 8, 9059171, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	h = Fn6307(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	if h != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	i = n
h:
	m.StepsLeft = a - 1
	Fn11758(m, i, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	f = Fn6307(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == 0 {
		i = d
		goto h
	}
	goto e
f:
	m.StepsLeft = a
	return c
g:
	m.StepsLeft = a
	return c
}
func Fn11528(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn11750(m)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn11620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, h, c, i, j, e, b, k, l, n, o, g int32
	f = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	i = Fn8553(m, l0, 2, 0, c+12)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i <= 0 {
		b = f
		goto a
	}
	e = *(*int32)(unsafe.Add(d, uint32(c)+12))
	if e != 40 {
		goto e
	}
	b = 160
a:
	m.StepsLeft = a - 1
	k = Fn8580(m, l0)
	d = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn6698(m, l1, b, l0+16, k)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		g = n
		goto d
	}
b:
	m.StepsLeft = a
	return 0
e:
	if e == 128 {
		goto f
	}
	if e != 64 {
		b = f
		goto a
	}
	b = 120
	goto a
f:
	b = 58
	goto a
}
func Fn11660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	o := m.StepsLeft
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	a := m.M
	var bJ, aq, bK, aD, bL, bM, aE, z, b, aF, aG, bN, bO, P, aH, Q int32
	var aI, ar, bP, L, A, R, t, bQ, T, U, u, bR, V, bS, W, bT int32
	var X, bU, aJ, bV, aK, aL, as, bW, B, bX, Y, bY, bZ, b0, b1, aM int32
	var aN, b2, aO, aP, at, b3, C, b4, Z, b5, b6, b7, b8, aQ, aR, au int32
	var b9, aS, aT, av, ca, D, cb, aa, cc, cd, ce, cf, aU, aw, aV, aW int32
	var aX, aY, aZ, a0, ax, ay, az, cg, a1, a2, ab, a3, a4, a5, a6, a7 int32
	var a8, ac, a9, ba, bb, aA, e, f, aB, g, d, h, i, j, k, l int32
	var n, ch, ad, E, c, ci, F, cj, G, ck, H, I, cl, bc, cm, ae int32
	var cn, co, cp, cq, bd, be, cr, af, cs, ct, cu, cv, bf, bg, N, O int32
	var bh, cw, ag, cx, cy, cz, cA, bi, bj, bk, bl, bm, bn, bo, p, bp int32
	var bq, br, bs, q, r, s, cB, ah, cC, cD, cE, cF, bt, cG, ai, cH int32
	var cI, cJ, cK, bu, cL, aj, cM, cN, cO, cP, bv, bw, bx, by, cQ, ak int32
	var cR, cS, cT, cU, bz, bA, aC, bB, bC, v, bD, w, al, bE, x, y int32
	var J, K, am, an, ao, ap, S, cV, bF, cW, bG, cX, bH, cY, bI int32
	_ = cg
	if l0 == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = bJ
e:
	if aq == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	aD = bK & 983047
g:
	m.StepsLeft = o - 1
	bL = Fn8588(m, l0)
	a = m.M
	o = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aE = 3
	z = bL << (uint(aE) % 32)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aF = 0
	if base.B2i32(l3 == aF)&base.B2i32(4294967293 < uint32(aD-aE)) == aF {
		goto h
	}
	m.StepsLeft = o - 1
	cV = Fn9216(m, l1, z, b)
	a = m.M
	o = m.StepsLeft
	bF = cV
i:
	if bF < 0 {
		goto j
	}
	bI = 1
k:
	m.StepsLeft = o
	return bI
d:
	aq = 0
	goto e
f:
	aD = 0
	goto g
a:
	m.StepsLeft = o
	return 0
h:
	aG = 0
	bN = base.I32_div_s(z+256, int32(32))
	if base.B2i32(l1 == aG)|base.B2i32(b == aG) != 0 {
		S = -1
		goto b
	}
	if base.B2i32(z == 128)|base.B2i32(z == 256) == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	P = 16
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	Q = 24
	aI = bO<<(uint(P)%32) | aH<<(uint(Q)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	L = 8
	A = aI | (ar | bP<<(uint(L)%32))
	R = 2
	t = int32(uint32(z-128) >> (uint(R) % 32))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	T = A ^ bQ
	U = 14
	u = 1020
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&u)+uint32(_consts[64])))
	V = 22
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(V)%32))&u)+uint32(_consts[65])))
	W = 6
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(W)%32))&u)+uint32(_consts[66])))
	X = 255
	bU = *(*int32)(unsafe.Add(a, uint32(T&X<<(uint(R)%32))+uint32(_consts[67])))
	aJ = bR ^ bS ^ bT ^ bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aL = bV<<(uint(P)%32) | aK<<(uint(Q)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	B = aL | (as | bW<<(uint(L)%32))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	Y = B ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(U)%32))&u)+uint32(_consts[64])))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&u)+uint32(_consts[65])))
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(W)%32))&u)+uint32(_consts[66])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y&X<<(uint(R)%32))+uint32(_consts[67])))
	aM = bY ^ bZ ^ b0 ^ b1
	aN = aJ ^ aM
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aP = b2<<(uint(P)%32) | aO<<(uint(Q)%32)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	C = aP | (at | b3<<(uint(L)%32))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	Z = C ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(U)%32))&u)+uint32(_consts[64])))
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&u)+uint32(_consts[65])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&u)+uint32(_consts[66])))
	b8 = *(*int32)(unsafe.Add(a, uint32(Z&X<<(uint(R)%32))+uint32(_consts[67])))
	aQ = b5 ^ b6 ^ b7 ^ b8
	aR = aN ^ aQ
	au = 16711935
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aT = b9<<(uint(P)%32) | aS<<(uint(Q)%32)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	D = aT | (av | ca<<(uint(L)%32))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	aa = D ^ cb
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(U)%32))&u)+uint32(_consts[64])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&u)+uint32(_consts[65])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&u)+uint32(_consts[66])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa&X<<(uint(R)%32))+uint32(_consts[67])))
	aU = cc ^ cd ^ ce ^ cf ^ aM
	aw = aU ^ aQ
	aV = base.I32_rotl(aN^aw, P)
	aW = aR<<(uint(L)%32)&-16711936 | int32(uint32(aR)>>(uint(L)%32))&au ^ aV
	aX = aW ^ aw
	aY = aJ ^ aU
	aZ = base.I32_rotr(aY&au, L) | base.I32_rotr(aY, Q)&au
	a0 = aV ^ aZ
	ax = aX ^ a0
	ay = aZ ^ aW
	az = 0
	cg = base.B2i32(uint32(z) < 129)
	if uint32(z) < 129 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ab = 16711935
	a3 = 8
	a4 = 24
	a5 = base.I32_rotr(a2&ab, a3) | base.I32_rotr(a2, a4)&ab
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = base.I32_rotr(a6&ab, a3) | base.I32_rotr(a6, a4)&ab
	if uint32(z) < 193 {
		aA = a7
		e = ay
		f = ax
		aB = a5
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = 16711935
	a9 = 8
	ba = 24
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = a7
	e = ay ^ (base.I32_rotr(a8&ac, a9) | base.I32_rotr(a8, ba)&ac)
	f = base.I32_rotr(bb&ac, a9) | base.I32_rotr(bb, ba)&ac ^ ax
	aB = a5
c:
	g = 31
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f<<(uint(g)%32) | int32(uint32(e)>>(uint(d)%32)) ^ B
	h = 29
	i = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f<<(uint(h)%32) | int32(uint32(e)>>(uint(i)%32)) ^ D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f<<(uint(d)%32) | int32(uint32(e)>>(uint(g)%32)) ^ A
	j = 13
	k = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f<<(uint(j)%32) | int32(uint32(e)>>(uint(k)%32)) ^ A
	l = aA ^ aX
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e<<(uint(g)%32) | int32(uint32(l)>>(uint(d)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e<<(uint(h)%32) | int32(uint32(l)>>(uint(i)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e<<(uint(d)%32) | int32(uint32(l)>>(uint(g)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b))) = e<<(uint(j)%32) | int32(uint32(l)>>(uint(k)%32)) ^ C
	n = aB ^ aw ^ a0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n<<(uint(g)%32) | int32(uint32(f)>>(uint(d)%32)) ^ D
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l<<(uint(g)%32) | int32(uint32(n)>>(uint(d)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l<<(uint(h)%32) | int32(uint32(n)>>(uint(i)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n<<(uint(h)%32) | int32(uint32(f)>>(uint(i)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n<<(uint(d)%32) | int32(uint32(f)>>(uint(g)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l<<(uint(d)%32) | int32(uint32(n)>>(uint(g)%32)) ^ D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n<<(uint(j)%32) | int32(uint32(f)>>(uint(k)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l<<(uint(j)%32) | int32(uint32(n)>>(uint(k)%32)) ^ D
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	ad = ch ^ e
	E = 14
	c = 1020
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(E)%32))&c)+uint32(_consts[67])))
	F = 22
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(F)%32))&c)+uint32(_consts[66])))
	G = 6
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(G)%32))&c)+uint32(_consts[65])))
	H = 255
	I = 2
	cl = *(*int32)(unsafe.Add(a, uint32(ad&H<<(uint(I)%32))+uint32(_consts[64])))
	bc = ci ^ cj ^ ck ^ cl
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	ae = cm ^ f
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&c)+uint32(_consts[67])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(F)%32))&c)+uint32(_consts[66])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(G)%32))&c)+uint32(_consts[65])))
	cq = *(*int32)(unsafe.Add(a, uint32(ae&H<<(uint(I)%32))+uint32(_consts[64])))
	bd = cn ^ co ^ cp ^ cq
	be = bc ^ bd
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	af = cr ^ l
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[67])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[66])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(G)%32))&c)+uint32(_consts[65])))
	cv = *(*int32)(unsafe.Add(a, uint32(af&H<<(uint(I)%32))+uint32(_consts[64])))
	bf = cs ^ ct ^ cu ^ cv
	bg = be ^ bf
	N = 16711935
	O = 8
	bh = 24
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	ag = cw ^ n
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[67])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[66])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[65])))
	cA = *(*int32)(unsafe.Add(a, uint32(ag&H<<(uint(I)%32))+uint32(_consts[64])))
	bi = cx ^ cy ^ cz ^ cA ^ bd
	bj = bf ^ bi
	bk = be ^ bj
	bl = base.I32_rotr(bg&N, O) | base.I32_rotr(bg, bh)&N ^ bk
	bm = 16
	bn = base.I32_rotl(bj, bm)
	bo = bl ^ bn
	p = bo ^ C
	bp = bc ^ bi
	bq = -16711936
	br = bp<<(uint(O)%32)&bq | int32(uint32(bp)>>(uint(O)%32))&N
	bs = br ^ bk
	q = bs ^ (bn ^ D)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p<<(uint(h)%32) | int32(uint32(q)>>(uint(i)%32)) ^ e
	r = bl ^ A ^ br
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r<<(uint(h)%32) | int32(uint32(p)>>(uint(i)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p<<(uint(d)%32) | int32(uint32(q)>>(uint(g)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r<<(uint(d)%32) | int32(uint32(p)>>(uint(g)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p<<(uint(j)%32) | int32(uint32(q)>>(uint(k)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(j)%32) | int32(uint32(p)>>(uint(k)%32)) ^ l
	s = B ^ bo ^ bs
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s<<(uint(h)%32) | int32(uint32(r)>>(uint(i)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q<<(uint(h)%32) | int32(uint32(s)>>(uint(i)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s<<(uint(d)%32) | int32(uint32(r)>>(uint(g)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q<<(uint(d)%32) | int32(uint32(s)>>(uint(g)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s<<(uint(j)%32) | int32(uint32(r)>>(uint(k)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q<<(uint(j)%32) | int32(uint32(s)>>(uint(k)%32)) ^ f
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	ah = r ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[64])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[65])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[66])))
	cF = *(*int32)(unsafe.Add(a, uint32(ah&H<<(uint(I)%32))+uint32(_consts[67])))
	bt = cC ^ cD ^ cE ^ cF
	cG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[76])))
	ai = s ^ cG
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[64])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[65])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[66])))
	cK = *(*int32)(unsafe.Add(a, uint32(ai&H<<(uint(I)%32))+uint32(_consts[67])))
	bu = cH ^ cI ^ cJ ^ cK
	cL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77])))
	aj = q ^ cL
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[64])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[65])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[66])))
	cP = *(*int32)(unsafe.Add(a, uint32(aj&H<<(uint(I)%32))+uint32(_consts[67])))
	bv = bu ^ (cM ^ cN ^ cO ^ cP)
	bw = bt ^ bv
	bx = base.I32_rotr(bw&N, O) | base.I32_rotr(bw, bh)&N
	by = bt ^ bu
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	ak = p ^ cQ
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(E)%32))&c)+uint32(_consts[64])))
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(F)%32))&c)+uint32(_consts[65])))
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(G)%32))&c)+uint32(_consts[66])))
	cU = *(*int32)(unsafe.Add(a, uint32(ak&H<<(uint(I)%32))+uint32(_consts[67])))
	bz = cR ^ cS ^ cT ^ cU
	bA = by ^ bz
	aC = bv ^ bz
	bB = base.I32_rotl(by^aC, bm)
	bC = bA<<(uint(O)%32)&bq | int32(uint32(bA)>>(uint(O)%32))&N ^ bB
	v = bx ^ e ^ bC
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v ^ (at<<(uint(h)%32) | int32(uint32(D)>>(uint(i)%32)))
	bD = bB ^ bx
	w = bD ^ (n ^ aC)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w ^ (as<<(uint(h)%32) | int32(uint32(A)>>(uint(i)%32)))
	al = 7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v ^ (B<<(uint(d)%32) | int32(uint32(aH)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w ^ (C<<(uint(d)%32) | int32(uint32(aS)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v ^ (B<<(uint(j)%32) | int32(uint32(aI)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w ^ (C<<(uint(j)%32) | int32(uint32(aT)>>(uint(k)%32)))
	bE = aC ^ bC
	x = bE ^ (f ^ bD)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x ^ (ar<<(uint(h)%32) | int32(uint32(C)>>(uint(i)%32)))
	y = l ^ bE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y ^ (av<<(uint(h)%32) | int32(uint32(B)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x ^ (D<<(uint(d)%32) | int32(uint32(aK)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y ^ (A<<(uint(d)%32) | int32(uint32(aO)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x ^ (D<<(uint(j)%32) | int32(uint32(aL)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y ^ (A<<(uint(j)%32) | int32(uint32(aP)>>(uint(k)%32)))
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
	if uint32(z) < 129 {
		S = az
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
	if uint32(z) < 193 {
		S = az
		goto b
	}
	am = 19
	an = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e<<(uint(am)%32) | int32(uint32(l)>>(uint(an)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f<<(uint(am)%32) | int32(uint32(e)>>(uint(an)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n<<(uint(am)%32) | int32(uint32(f)>>(uint(an)%32)) ^ D
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l<<(uint(am)%32) | int32(uint32(n)>>(uint(an)%32)) ^ C
	ao = 31
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = v ^ (ar<<(uint(ao)%32) | int32(uint32(C)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x ^ (as<<(uint(ao)%32) | int32(uint32(A)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w ^ (av<<(uint(ao)%32) | int32(uint32(B)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y ^ (at<<(uint(ao)%32) | int32(uint32(D)>>(uint(ap)%32)))
	S = az
b:
	bF = S
	goto i
l:
	if z != 192 {
		S = -2
		goto b
	}
	goto m
n:
	a1 = 0
	aA = a1
	e = ay
	f = ax
	aB = a1
	goto c
j:
	m.StepsLeft = o - 1
	Fn11750(m)
	a = m.M
	o = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bG = 0
	m.StepsLeft = o - 1
	Fn11751(m, 9059171, bG, 8402762)
	a = m.M
	o = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = o - 1
	Fn11752(m, 6, 176, bH, bH)
	a = m.M
	o = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bI = bG
	goto k
}
func Fn11733(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, f, j, c, k, l, n, g, d int32
	e = 0
	m.StepsLeft = a - 1
	h = Fn11714(m, 262144)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn11766(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[80])) = f
	if f == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6245(m, 7578, 7579)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, _consts[81])) = c
	if c != 0 {
		d = 1
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	Fn11768(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, _consts[80])) = g
	d = g
b:
	*(*int32)(unsafe.Add(b, _consts[79])) = d
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 7583
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 7582
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 7580
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 7581
	goto d
}
func Fn11790(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7818(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn7622(m, f)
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
f:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn11758(m, s, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn8040(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6430(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8243(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if o != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	p = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn11758(m, p, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, e, n, f, u, g, o, h, i, v, p, w, q, c, j int32
	var r, s, x, y, z, A, t, B, C, D, k int32
	if l1 != 2 {
		k = 0
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l3 == 3 {
		goto d
	}
	m.StepsLeft = a - 1
	C = Fn11800(m, l, l2, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
c:
	m.StepsLeft = a
	return k
d:
	d = 8843240
	e = 0
	m.StepsLeft = a - 1
	Fn23540(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	n = Fn23705(m, d, 61)
	b = m.M
	a = m.StepsLeft
	if d == n {
		goto e
	}
	f = n - d
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[82]))))
	if u != 0 {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[38]))
	if g == 0 {
		c = e
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if o == 0 {
		c = e
		goto b
	}
	h = o
	i = g + 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn23715(m, d, h, f)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	if q != 0 {
		h = q
		i = i + 4
		goto f
	}
	c = e
b:
	j = c
i:
	if j == 0 {
		goto j
	}
	r = j
k:
	s = 1
	m.StepsLeft = a - 1
	x = Fn11800(m, l, r, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		k = s
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612560)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 103, t, t)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	j = 0
	goto i
l:
	c = p + 1
	goto b
g:
	p = h + f
	w = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if w == 61 {
		goto l
	}
	goto h
j:
	r = 8468378
	goto k
a:
	m.StepsLeft = a
	return 0
}
func Fn11900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, d, f, g int32
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 17179869188
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	d = l3 << 3
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = base.I32_rotr(d&16711928, int32(8)) | base.I32_rotr(d, int32(24))&16711935
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 16
	m.StepsLeft = c - 1
	f = Fn6595(m, a, l0, 45862132)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = a + 32
	m.StepsLeft = c
	return f
}
func Fn11946(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, e, l, f, g, n, o, h, p, i, q, j, r, d int32
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn6581(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 1059 {
		goto c
	}
	f = c
d:
	if e == 23 {
		goto e
	}
	g = f
f:
	switch g - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8681375)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 107, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return d
h:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j == 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(j)+12))
	d = r
	goto b
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a
	return 0
c:
	f = 2
	goto d
e:
	g = 1
	goto f
}
func Fn11957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, n, o, p, d, i, e, q, j, f, r, k, s, t, u int32
	var g, v, l int32
	h = 0
	if h < l2 {
		goto c
	}
	d = h
d:
	if d != 0 {
		goto e
	}
	i = -1
f:
	m.StepsLeft = a - 1
	e = Fn8042(m, l1, i, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		g = d
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
		goto g
	}
	k = j
h:
	m.StepsLeft = a - 1
	s = Fn6273(m, k, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		l = 1
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn8040(m, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
k:
	l = 0
i:
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a - 1
	Fn6430(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
c:
	m.StepsLeft = a - 1
	c = Fn6432(m, 2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		g = c
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn6637(m, c, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		g = c
		goto b
	}
	d = c
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	i = 2
	goto f
g:
	m.StepsLeft = a - 1
	f = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f == 0 {
		goto j
	}
	k = f
	goto h
}
func Fn12088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, f, j, k, l, n, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = 1
	m.StepsLeft = a - 1
	h = Fn8712(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h <= 0 {
		goto b
	}
	if l2 == 0 {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn11986(m, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	if l1 != 4 {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn8714(m, l0, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 < l {
		d = e
		goto c
	}
b:
	d = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	Fn23443(m, 0, 2, 8520309, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12172(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, f, r, b, s, c, t, u, v, w, x, g, y, h, z, i int32
	var A, j, B, k, l, C, D, E, F, G, H, n, e, I, o, J int32
	var K, L, N, O, p int32
	q = m.G0
	f = q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if r != 0 {
		goto c
	}
	if l0 != 0 {
		goto e
	}
	b = f + 12
	if 0|b == 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if s != 1346589253 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if c&1 == 0 {
		goto i
	}
	switch int32(4) {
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
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	case 21:
		goto E
	case 22:
		goto F
	case 23:
		goto G
	case 24:
		goto H
	case 25:
		goto I
	case 26:
		goto J
	default:
		n = -34
	}
K:
	e = n
b:
	if e < 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = I
L:
	if 32 < uint32(o+1) {
		goto c
	}
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[85]))
	p = K
M:
	m.G0 = f + 16
	m.StepsLeft = d
	return p
c:
	L = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = d - 1
	N = Fn12160(m, l1, L)
	a = m.M
	d = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto N
	}
	p = N
	goto M
e:
	o = l0
	goto L
f:
	e = 4
	goto b
g:
	e = -51
	goto b
h:
	e = -31
	goto b
i:
	e = -32
	goto b
d:
	e = -55
	goto b
a:
	n = 0
	goto K
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto a
D:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+98)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 + 112
	goto a
A:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	goto a
B:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	goto a
z:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+102)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	goto a
y:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	goto a
x:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == -1 {
		goto d
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>13) & 1
	goto a
u:
	if c&128 != 0 {
		goto O
	}
	k = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>7) & 1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>10) & 1
	goto a
I:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j == -1 {
		goto d
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>11) & 1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(c)>>22) & 1
	goto a
H:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A<<3 + 88
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = (l1 + 20) & (c << 25 >> 31)
	goto a
o:
	if c&16 != 0 {
		goto Q
	}
	i = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto a
p:
	if c&16 != 0 {
		goto S
	}
	h = int32(uint32(c)>>8) & 2
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	goto a
J:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	goto a
E:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != -1 {
		goto a
	}
	goto d
n:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto a
m:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	goto a
l:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	goto a
S:
	h = 1
	goto T
Q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	i = z
	goto R
O:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	k = B
	goto P
N:
	m.StepsLeft = d
	return 0
}
func Fn12262(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e, j, k, l, n int32
	_ = f
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn12228(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+56))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if h == 1 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(c)+64))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if j == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
f:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if l == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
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
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	goto d
e:
	m.StepsLeft = a - 1
	Fn23726(m, e)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, c, e, j, k, v, l, n, o, d, w, x, p, y, q int32
	var r, z, s, g, A, B, C, D, t, f, E, h int32
	i = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	m.StepsLeft = b - 1
	e = Fn4552(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if e == i {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 12 {
		goto f
	}
	l = j
	n = e
g:
	if l&255 != 0 {
		goto h
	}
	o = 0
i:
	d = o
j:
	if d == 0 {
		h = 1
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn4705(m, d, c+15)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	p = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if y != p {
		h = p
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto k
	}
	s = d
	g = q
l:
	switch g {
	case 0:
		t = 8615200
		goto d
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	D = Fn686(m, g)
	a = m.M
	b = m.StepsLeft
	f = D
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn697(m, 2, 8595391, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	h = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
e:
	d = 0
	goto j
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	l = v
	n = k
	goto g
h:
	o = n
	goto i
c:
	m.StepsLeft = b
	return 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	g = z
	goto l
d:
	f = t
	goto a
n:
	t = 8660671
	goto d
m:
	f = 8674610
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto a
}
func Fn12355(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, f, e, j, c, k, l, g, n int32
	h = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	d = Fn12352(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	f = 8
	e = *(*int32)(unsafe.Add(a, uint32(l0-f)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j + 1
	*(*int32)(unsafe.Add(a, uint32(d-f))) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if c != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if k&64 == 0 {
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(d-16))) = c
	} else {
	}
	g = 12
	n = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(d-g))) = n
	m.StepsLeft = b
	return d
}
func Fn12356(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, e, c, f, j, g, k, l int32
	d = l0 - 8
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h != 0 {
		goto c
	}
d:
	e = l0 - 16
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn4411(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn12312(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(d))) = 0
		goto d
	}
b:
	m.StepsLeft = a
	return
e:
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
		goto g
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn12402(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, e, f, j, k, g, l, c, n, o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto b
	}
	c = f
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d-8)))
	k = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	g = Fn12327(m, j, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	c = g
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn12445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, f, l int32
	var e int64
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	c = m.T0[g].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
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
	m.StepsLeft = b - 1
	d = Fn4606(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	f = k + 1
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	f = 1
	goto e
}
func Fn12470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, e, i, j, k, l, n, o, p, q, r, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12469(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(k) <= 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn12512(m, p, q, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l3
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8828203, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	Fn4522(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn12476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, i, d, j, k, f, l, n, o int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5012(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(96))
	m.StepsLeft = a - 1
	Fn115(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = j + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 11101488
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(k-16)))
	l = *(*int32)(unsafe.Add(b, uint32(f)+36))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, f, 0, c+72)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8728215, e)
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
func Fn12496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, e, h, i, j, k, l int32
	d = l0
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == c {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if f != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	i = Fn23713(m, e+16)
	b = m.M
	a = m.StepsLeft
	if h != i {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn12498(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	d = d + 16
	c = c + 1
	goto c
f:
	m.StepsLeft = a
	return base.B2i32(uint32(l1) <= uint32(c))
a:
	goto f
d:
	m.StepsLeft = a - 1
	Fn696(m, c+1, 4, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn698(m, c+1, 8498287, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12499(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, h, i, l, n, o, e, p, f, g, q, r, s int32
	var t int32
	_ = s
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if j&8 != 0 {
		goto c
	}
	h = l0 + 48
	if c != 0 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = a - 1
	l = Fn12496(m, i, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = o - 72
	m.StepsLeft = a - 1
	Fn12488(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = c
	g = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	s = Fn4610(m, e, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = f - 1
	g = g + 16
	goto f
c:
	d = 0
	m.StepsLeft = a - 1
	Fn691(m, 10, c, d, d, d)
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
b:
	m.StepsLeft = a
	return
d:
	i = h
	goto e
g:
	m.StepsLeft = a - 1
	Fn12497(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, p, n, d, q, c, r, s, o, e, t, i, f, u, v, j int32
	var g, w, x, h, k, y, z int32
	if l2 != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = n - 72
	m.StepsLeft = a - 1
	Fn12488(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5011(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn115(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	o = 0
	e = *(*int32)(unsafe.Add(b, uint32(d)+20))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if t&4 != 0 {
		goto e
	}
	j = 8
	g = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == e {
		h = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+j))))
	if x != 0 {
		goto c
	}
	j = j + 24
	g = g + 1
	goto f
d:
	l = 0
	m.StepsLeft = a - 1
	Fn4521(m, l, 8728215, l)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
g:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(k))) = y + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 11101520
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = k
	z = *(*int32)(unsafe.Add(b, uint32(n-24)))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = z
	m.StepsLeft = a
	return c
a:
	*(*int32)(unsafe.Add(b, uint32(c+72))) = h
	goto g
e:
	i = 8
	f = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == e {
		h = e
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u+i))))
	if v == 0 {
		i = i + 16
		f = f + 1
		goto h
	}
	h = f
	goto a
c:
	h = g
	goto a
	goto c
}
func Fn12517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, j, c, e, k, l, n, i, o, p, q, r, s, t int32
	var f int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == d {
		c = d
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		c = d
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	c = j
c:
	if c == 0 {
		f = d
		goto a
	}
	if l2 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if i == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i)+24)))
	if o != 2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn13563(m, c, l1+16, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a
	return f
e:
	m.StepsLeft = a - 1
	e = Fn5517(m, c, l1+16, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
f:
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if l == 16 {
		f = d
		goto a
	}
	goto g
d:
	m.StepsLeft = a - 1
	s = Fn5516(m, c, l1+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = s
	goto a
}
func Fn12519(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, d, g, h, p, c, q, i, f, r, j, k, s, l, t int32
	var u, v, w, x, y, n int32
	_ = w
	e = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	c = p
a:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if c != 0 {
		goto c
	}
	n = e
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch q - 9 {
	case 0, 4:
		goto e
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	w = Fn13540(m, c, l, t, u, v, d+12, 2147483646)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = y
	goto d
e:
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto b
	}
	f = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r == 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if j != 0 {
		f = j
		goto h
	}
b:
	k = 0
j:
	l = k
	goto f
i:
	k = f
	goto j
g:
	m.StepsLeft = b
	return 0
}
func Fn12562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, d, e, f, g, l, n, h, i int32
	if uint32(l3) < 17 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn2409(m, j, l3+1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	e = d
	f = l3
	g = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto e
	}
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+d))) = uint8(i)
	m.StepsLeft = a
	return i
b:
	d = l1
	goto a
c:
	m.StepsLeft = a
	return 0
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[87]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(n)
	h = 1
	e = e + h
	f = f - h
	g = g + h
	goto d
}
func Fn12569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, d, c, e, o, f, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = base.I32_rem_u_s(h, l)
	d = k + n<<2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 17 <= uint32(e) {
		goto e
	}
	f = c
f:
	if l3 == e {
		goto g
	}
c:
	d = c + 24
	goto d
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return c
b:
	goto h
e:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	f = o
	goto f
g:
	m.StepsLeft = a - 1
	p = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, f, l2, l3)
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
func Fn12602(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	switch c - 1 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(b, uint32(u)+84))
	m.StepsLeft = a - 1
	w = Fn2412(m, v, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return w
b:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	s = Fn12599(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
i:
	m.StepsLeft = a - 1
	q = Fn12597(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
h:
	m.StepsLeft = a - 1
	o = Fn12599(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
g:
	m.StepsLeft = a - 1
	l = Fn12590(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
f:
	m.StepsLeft = a - 1
	j = Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
e:
	m.StepsLeft = a - 1
	h = Fn12598(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a - 1
	f = Fn12590(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	d = Fn12582(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn12612(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, h, c, i, j, d, e, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if l0 == f {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
			h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			c = h
		} else {
			c = b
		}
		i = *(*int32)(unsafe.Add(a, uint32(c)+36))
		if i != l0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	} else {
	}
	if d != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	return
}
func Fn12646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, g, d, n, o, h, c, e, i, j, p, k int32
	_ = n
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = f - (l + g)
	m.StepsLeft = a - 1
	n = Fn2618(m, l1, l2, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = a
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		m.StepsLeft = a
		return 2
	}
	c = g
	e = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(c) < uint32(f) {
			i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
			j = c + 1
			if i == 0 {
				c = j
				continue
			}
			*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(i)
			c = j
			e = e + 1
			continue
			continue
		}
		break
		break
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(p+d))) = uint8(k)
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = d
	m.StepsLeft = a
	return k
}
func Fn12792(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, b, d, e, f, g, h, i, k int32
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+44)))
	if j&2 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(c, uint32(l1)+40))
	d = b - 100
	if int32(1)<<(uint(d)%32)&16810081 != 0 {
		goto b
	}
	e = 0
c:
	if e != 0 {
		goto a
	}
	f = b - 18
	if int32(1)<<(uint(f)%32)&4210721 != 0 {
		goto d
	}
	g = 0
e:
	if g != 0 {
		goto a
	}
	h = b - 168
	if int32(1)<<(uint(h)%32)&272629761 != 0 {
		goto f
	}
	i = 0
g:
	if base.B2i32(b == 55)|i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12814(m, l0, l1, 11)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
b:
	e = base.B2i32(uint32(d) <= 24)
	goto c
d:
	g = base.B2i32(uint32(f) <= 22)
	goto e
f:
	i = base.B2i32(uint32(h) <= 28)
	goto g
h:
	m.StepsLeft = a
	return
}
func Fn12823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, d, l, n, e, o, p, q, r, s, f int32
	_ = l
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+88))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = j - k
	m.StepsLeft = b - 1
	l = Fn2618(m, c+8, i, d+1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto b
	}
	f = 2
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
b:
	if d != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(p+d))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	r = Fn12824(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, e, o, d)
	goto e
}
func Fn12827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, f, c, g, h, j, k, l int32
	_ = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if e == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	f = *(*int32)(unsafe.Add(b, uint32(i+e<<2-4)))
	c = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g = c - 142
	if int32(1)<<(uint(g)%32)&61451 != 0 {
		goto d
	}
	h = 0
e:
	if base.B2i32(h|(base.B2i32(c == 44)|base.B2i32(c == 113)) == 0)&base.B2i32(c != 53) != 0 {
		goto a
	}
	if l1 == c {
		goto f
	}
b:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	l = Fn2390(m, k)
	b = m.M
	a = m.StepsLeft
	goto c
g:
	m.StepsLeft = a
	return
a:
	goto g
d:
	h = base.B2i32(uint32(g) <= 15)
	goto e
f:
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j == l2 {
		goto a
	}
	goto b
	goto b
}
func Fn12829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, p, c, j, k, l, d, e, f, n, q, o, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	c = p + i<<2 - 4
	j = i + 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	l = j - 1
	if l == k {
		g = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(l1 == f)&base.B2i32(e == 2) != 0 {
		g = d
		goto a
	}
	n = 0
	if base.B2i32(197 < uint32(f))|base.B2i32(7 < uint32(e)) == n {
		goto c
	}
	o = l2 & 1
d:
	if base.B2i32(o != 0) == 0 {
		c = c - 4
		j = l
		goto b
	}
	g = n
a:
	m.StepsLeft = b
	return g
c:
	q = *(*int32)(unsafe.Add(a, uint32(f<<5+45863440+e<<2)))
	o = q & l2
	goto d
}
func Fn12831(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, o, c, i, j, k, d, e, p, l, q, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	c = o + h<<2 - 4
	i = h + 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	k = i - 1
	if k == j {
		f = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e&-2 == 142 {
		goto c
	}
d:
	l = 0
	if base.B2i32(197 < uint32(e))|0 == l {
		goto e
	}
	n = 0
f:
	if base.B2i32(n != 0) == 0 {
		c = c - 4
		i = k
		goto b
	}
	f = l
a:
	m.StepsLeft = b
	return f
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 2 {
		f = d
		goto a
	}
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(e<<5)+uint32(_consts[88])))
	n = q & 8
	goto f
}
func Fn12904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, j, k, l, e, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(c) <= uint32(h) {
		e = f
		goto a
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn2622(m, l1, l2, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l
a:
	if c != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 2
d:
	m.StepsLeft = b - 1
	d = Fn2409(m, l2, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	e = d
	goto a
b:
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, e, n, c)
	goto f
}
func Fn13086(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, f, g, l, n, o, p, h, q int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if j&8 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = f - 16
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	if l == 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a - 1
	Fn13128(m, g, h, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn691(m, 10, d, e, e, e)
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
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8829032, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	h = l0 + 48
	goto f
}
func Fn13089(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, f, g, l, n, o, p, h, q int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if j&8 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = f - 16
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	if l == 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a - 1
	Fn13132(m, g, h, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn691(m, 10, d, e, e, e)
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
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8829032, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	h = l0 + 48
	goto f
}
func Fn13126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, c, e, f int32
	if l0 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		if d != 0 {
			b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			*(*int32)(unsafe.Add(a, uint32(l2)+28)) = b
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l2
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l3
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
		e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l2)+28)) = e
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0 == f {
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l2
	} else {
	}
	return
}
func Fn13143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, d, e, z, A, h, i, j, k, B, r, s, t, u, f, l int32
	var n, o, p, C, v, w, x, y, q, c int32
	if l0 == l1 {
		goto d
	}
	g = -1
	if l0 == 0 {
		c = g
		goto a
	}
	if l1 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if d != e {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if l != n {
		goto h
	}
i:
	y = 0
j:
	q = y
b:
	c = q
a:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 1
f:
	if d == 0 {
		c = g
		goto a
	}
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if z == 0 {
		c = g
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if A == 0 {
		c = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	i = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if h != i {
		goto l
	}
m:
	u = 0
n:
	f = u
c:
	if f != 0 {
		c = f
		goto a
	}
	goto g
k:
	m.StepsLeft = a
	return 1
l:
	if h == 0 {
		goto o
	}
	if i == 0 {
		goto p
	}
	j = h
	k = i
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	s = B - r
	if s != 0 {
		u = s
		goto n
	}
	t = 1
	if r != 0 {
		j = j + t
		k = k + t
		goto q
	}
	goto m
o:
	f = -1
	goto c
p:
	f = 1
	goto c
h:
	if l == 0 {
		goto r
	}
	if n == 0 {
		goto s
	}
	o = l
	p = n
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	w = C - v
	if w != 0 {
		y = w
		goto j
	}
	x = 1
	if v != 0 {
		o = o + x
		p = p + x
		goto t
	}
	goto i
r:
	q = -1
	goto b
s:
	q = 1
	goto b
}
func Fn13147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, i, f, g, j, h int32
	d = 1
	e = l2 + d
	m.StepsLeft = a - 1
	b = Fn5033(m, d, l0, e&-8+24)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0 + e
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = 94489280513
	f = b + 16
	if l2 != 0 {
		base.MemoryCopy(m, f, l3, l2)
	} else {
	}
	g = l2 + f
	j = 58
	*(*uint8)(unsafe.Add(c, uint32(g))) = uint8(j)
	h = l0 + 1
	if h != 0 {
		base.MemoryCopy(m, g+1, l1, h)
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn13180(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, p, j, d, q, c, k, r, l, e, s, n, f, o, g, h int32
	var t int32
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn13179(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if p != 1 {
		goto c
	}
	j = l0 + 44
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn13178(m, d, l1)
	b = m.M
	a = m.StepsLeft
	j = d + 24
	goto e
a:
	m.StepsLeft = a
	return
f:
	if i == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = q
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn13179(m, c, l1)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 1 {
		goto d
	}
	l = c + 44
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(l)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn13178(m, e, l1)
	b = m.M
	a = m.StepsLeft
	l = e + 24
	goto g
c:
	goto f
h:
	if k == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s == 1 {
		goto i
	}
j:
	f = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if o != 0 {
		c = o
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if l0 == g {
		goto l
	}
	if g != 0 {
		f = g
		goto k
	}
	h = 0
	m.StepsLeft = a - 1
	Fn4521(m, h, 8965688, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto m
	}
	c = h
	goto b
d:
	goto h
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n != 0 {
		c = n
		goto b
	}
	goto j
l:
	c = 0
	goto b
m:
	m.StepsLeft = a
	return
}
func Fn13195(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, e, n, o, p, f, g, q, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if (base.B2i32(14 < uint32(g))|int32(base.Ui32(int32(10855))>>(uint(g)%32)))&1 != 0 {
		goto d
	}
	i = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != 0 {
		goto g
	}
	h = 2
h:
	i = h
	goto e
g:
	h = 3
	goto h
}
func Fn13199(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, e, l, n, o, f, p, q, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p == 1 {
		goto d
	}
	h = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if q != 0 {
		goto g
	}
	g = 2
h:
	h = g
	goto e
g:
	g = 3
	goto h
}
func Fn13243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, i, j, d, k, g, l, n, o, p, q, r, s int32
	var t, u int32
	_ = r
	e = 0
	if l0 == e {
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		c = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	c = h
b:
	if c == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn13241(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn13556(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+24)))
	if l != 2 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+32))
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	p = Fn5468(m, n, d+16, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn5480(m, c, p)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
c:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn5508(m, c, d+16, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, c, j, k, l, f, g, n, o, h, p, q, r, s int32
	var t int32
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	c = i
b:
	if c == 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l + 16
	m.StepsLeft = a - 1
	g = Fn5289(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5293(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if h != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	r = Fn5074(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = r
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return -1
f:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4525(m, 8648629, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13276(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, f, k, l, n, o, g, p, q, r int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	g = Fn5465(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn13496(m, g, l1, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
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
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8829032, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, c, n, o, p, g, d, q, h, i, r, s, j, t, u int32
	var v, w, x, y, e, z, A, B, k int32
	_ = A
	m.StepsLeft = a - 1
	f = Fn5289(m, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5323(m, l0, f, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	d = Fn5345(m, p, g, l4, 32)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	e = -1
d:
	z = *(*int32)(unsafe.Add(b, uint32(g)+104))
	m.StepsLeft = a - 1
	A = Fn5315(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e < 0 {
		goto e
	}
	k = z
f:
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn5293(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	h = 0
	m.StepsLeft = a - 1
	i = Fn13490(m, l2)
	b = m.M
	a = m.StepsLeft
	if i == h {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	j = s
h:
	m.StepsLeft = a - 1
	t = Fn12547(m, d, c, l2, l3, h, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn5316(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn5360(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = t | v | x
	goto d
g:
	j = 0
	goto h
e:
	k = e
	goto f
}
func Fn13346(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, o, f, p, c, q, r, g, h, s, i, j, k, l, t int32
	var n, u, v int32
	d = 0
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != e {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn708(m, c, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto b
	}
	i = 9
	j = c
	k = g
	l = 4
e:
	m.StepsLeft = a - 1
	Fn691(m, i, k, 0, l, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn13347(m, l1, n, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn690(m, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = e
		j = d
		k = d
		l = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	n = r
	goto b
}
func Fn13350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, n, o, p, e, f, q, r, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn12469(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch i {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f < e {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn12510(m, l0-16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = base.B2i32(f < q)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn13348(m, c, n, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = base.B2i32(p != 0)
	goto b
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	Fn4522(m, k, l1, 3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn13376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, e, s, t, c, f, u, v, l, n, w, g, x, y, z int32
	var d, h, A, o, i, j, p, q int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = t
	f = s << 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if u != 0 {
		goto i
	}
j:
	p = 16
	c = c + p
	f = f - p
	goto h
c:
	m.StepsLeft = b
	return q
a:
	q = l0 + 24
	goto c
f:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r == l1 {
		goto a
	}
	goto g
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		i = 0
	}
d:
	j = i
m:
	if j != 0 {
		q = j
		goto c
	}
	goto j
b:
	i = 0
	goto d
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = y
	h = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if A != 0 {
		goto o
	}
e:
	d = d + (x<<1&8 ^ 24)
	h = h - 1
	goto n
l:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if n == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w != l1 {
		goto b
	}
	j = l - 16
	goto m
o:
	m.StepsLeft = b - 1
	o = Fn13388(m, d, l1)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		i = o
		goto d
	}
	goto e
	goto e
}
func Fn13383(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, k, e, l, n, o, p, f, q, r, s int32
	var t, u, v, w int32
	m.StepsLeft = a - 1
	c = Fn13386(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn13360(m, l0, l1, 1, c+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(k)+108))
	m.StepsLeft = a - 1
	l = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	n = Fn4552(m, j, e, l)
	b = m.M
	a = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(p)+104))
	m.StepsLeft = a - 1
	q = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn13362(m, c, o, l0, d, l1, f, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13361(m, c, d, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn13354(m, l0, l1)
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
	u = Fn5591(m, 9059171)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5573(m, l0, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13415(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, i, c, j, d, b, e, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 8 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(j) < uint32(d+b) {
		goto e
	}
	e = b << 2
	if e != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + b
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		goto a
	}
	goto c
d:
	return
e:
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, k+d<<2, c, e)
	goto g
}
func Fn13438(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, s, t, i, u, j, e, k, f, g, l, v, n, d, w int32
	var o, h, p, q int32
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = r
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s != 1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, _consts[89]))
	i = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if i == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn12436(m, i, t)
	b = m.M
	a = m.StepsLeft
	j = u
f:
	if j != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if w != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o != 0 {
		c = o
		goto a
	}
d:
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if p != 0 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if q != 0 {
		h = q
		goto i
	}
	c = 0
	goto a
j:
	m.StepsLeft = a
	return c
c:
	goto j
e:
	j = 0
	goto f
g:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = 8698146
	if e == k {
		goto k
	}
	if e == 0 {
		goto l
	}
	f = e
	g = k
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if l != v {
		goto n
	}
	n = 1
	if l != 0 {
		f = f + n
		g = g + n
		goto m
	}
	d = 1
b:
	if d != 0 {
		goto c
	}
	goto h
k:
	d = 1
	goto b
l:
	d = 0
	goto b
n:
	d = 0
	goto b
}
func Fn13462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, w, d, x, e, c, y, z, l, n, i, j, o, p, A int32
	var B, q, f, r, g, s, t, C, u, D, E, F, G, v, H int32
	_ = D
	h = 0
	if l0 == h {
		d = h
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		d = h
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	d = w
b:
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(b, _consts[90]))
	if e == c {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if z&1 != 0 {
		goto f
	}
	q = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(f == c)
	if f == c {
		g = r
		goto a
	}
	if f != 0 {
		q = f
		goto g
	}
	g = r
a:
	s = g
h:
	if s&1 != 0 {
		goto i
	}
	t = 46116780
j:
	C = *(*int32)(unsafe.Add(b, uint32(t)))
	u = C
k:
	m.StepsLeft = a - 1
	D = Fn737(m, l1, u)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	G = *(*int32)(unsafe.Add(b, uint32(d)+48))
	v = 0
	m.StepsLeft = a - 1
	Fn12511(m, l0, F-16, G, v, v, 11101672)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
e:
	y = *(*int32)(unsafe.Add(b, _consts[91]))
	u = y
	goto k
f:
	l = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if l == 0 {
		goto l
	}
	n = l + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		g = p
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+288))
	B = *(*int32)(unsafe.Add(b, uint32(A+i)))
	if B != c {
		n = j
		i = i + 4
		goto m
	}
	g = p
	goto a
l:
	s = 0
	goto h
i:
	t = 46116832
	goto j
}
func Fn13463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, w, d, x, e, c, y, z, l, n, i, j, o, p, A int32
	var B, q, f, r, g, s, t, C, u, D, E, F, G, v, H int32
	_ = D
	h = 0
	if l0 == h {
		d = h
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		d = h
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	d = w
b:
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(b, _consts[90]))
	if e == c {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if z&1 != 0 {
		goto f
	}
	q = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(f == c)
	if f == c {
		g = r
		goto a
	}
	if f != 0 {
		q = f
		goto g
	}
	g = r
a:
	s = g
h:
	if s&1 != 0 {
		goto i
	}
	t = 46116780
j:
	C = *(*int32)(unsafe.Add(b, uint32(t)))
	u = C
k:
	m.StepsLeft = a - 1
	D = Fn737(m, l1, u)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	G = *(*int32)(unsafe.Add(b, uint32(d)+36))
	v = 0
	m.StepsLeft = a - 1
	Fn12511(m, l0, F-16, G, v, v, 11101696)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
e:
	y = *(*int32)(unsafe.Add(b, _consts[91]))
	u = y
	goto k
f:
	l = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if l == 0 {
		goto l
	}
	n = l + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		g = p
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+288))
	B = *(*int32)(unsafe.Add(b, uint32(A+i)))
	if B != c {
		n = j
		i = i + 4
		goto m
	}
	g = p
	goto a
l:
	s = 0
	goto h
i:
	t = 46116832
	goto j
}
func Fn13474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, k, e, l, h, c, d, n, i, j int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	e = k
a:
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	c = Fn23713(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(j)
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
c:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn13508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, d, l, n, f, o, p, q, r, s, g, h, t int32
	var u, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 10 {
		goto c
	}
	d = l1
d:
	m.StepsLeft = a - 1
	l = Fn13531(m, d, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h < g {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn13389(m, l0-16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = base.B2i32(h < t)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + 8
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = *(*int32)(unsafe.Add(b, uint32(f)+36))
	q = *(*int32)(unsafe.Add(b, uint32(p)+12))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, f, o, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto b
}
func Fn13512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, e, j, k, l, f, n, o, p, q, r, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 10 {
		goto d
	}
	f = l1
e:
	m.StepsLeft = a - 1
	n = Fn13531(m, f, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn12512(m, p, q, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l3
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8453366, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l + 8
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 1
	d = l3
	goto b
}
func Fn13554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var o, g, c, p, q, h, d, f, i, j, k, r, l, e, n int32
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
f:
	g = l0 + 48
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		g = c
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if q == 0 {
		g = c
		goto c
	}
	n = c
g:
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a
	return 0
h:
	h = l0 + 48
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f == 0 {
		h = d
		goto d
	}
	if l1 == f {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	if f == 0 {
		goto k
	}
	i = l1
	j = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if k != r {
		goto m
	}
	l = 1
	if k != 0 {
		i = i + l
		j = j + l
		goto l
	}
	e = 1
a:
	if e == 0 {
		h = d
		goto d
	}
	n = d
	goto g
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if o != 0 {
		goto h
	}
	goto f
i:
	e = 1
	goto a
j:
	e = 0
	goto a
k:
	e = 0
	goto a
m:
	e = 0
	goto a
}
func Fn13577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, l, c, n, w, d, e, x, o, p, y, f, g, z, q, r int32
	var A, h, i, B, s, t, C, j, k, D, u, E int32
	v = m.G0
	l = 1024
	c = v - l
	m.G0 = c
	base.MemoryFill(m, c, int32(0), l)
	n = 8913626
	m.StepsLeft = a - 1
	w = Fn23713(m, n)
	b = m.M
	a = m.StepsLeft
	d = n
	e = w
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e != 0 {
			x = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			*(*int32)(unsafe.Add(b, uint32(c+x<<2))) = 1
			o = 1
			d = d + o
			e = e - o
			continue
		}
		break
		break
	}
	if l1&4096 != 0 {
		p = 8966392
		m.StepsLeft = a - 1
		y = Fn23713(m, p)
		b = m.M
		a = m.StepsLeft
		f = p
		g = y
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if g != 0 {
				z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
				*(*int32)(unsafe.Add(b, uint32(c+z<<2))) = 2
				q = 1
				f = f + q
				g = g - q
				continue
			}
			break
			break
		}
	} else {
	}
	if l1&8192 != 0 {
		r = 8966688
		m.StepsLeft = a - 1
		A = Fn23713(m, r)
		b = m.M
		a = m.StepsLeft
		h = r
		i = A
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if i != 0 {
				B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
				*(*int32)(unsafe.Add(b, uint32(c+B<<2))) = 3
				s = 1
				h = h + s
				i = i - s
				continue
			}
			break
			break
		}
	} else {
	}
	if l1&16384 != 0 {
		t = 8871508
		m.StepsLeft = a - 1
		C = Fn23713(m, t)
		b = m.M
		a = m.StepsLeft
		j = t
		k = C
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if k != 0 {
				D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
				*(*int32)(unsafe.Add(b, uint32(c+D<<2))) = 4
				u = 1
				j = j + u
				k = k - u
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a - 1
	Fn13574(m, l0, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = c + 1024
	m.StepsLeft = a
	return 0
}
func Fn13600(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, l, C, D, n, d, o, E, F, g, h int32
	var G, p, i, q, e, f, H, r, I, J, s, j, t, k, u, v int32
	var w int32
	_ = E
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	z = Fn728(m, y, 8831042, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	l = Fn13601(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	if D != 0 {
		goto b
	}
	if l != 0 {
		goto f
	}
	w = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto h
	}
	g = o
i:
	h = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h+(G|g)<<2)))
	if p == -1 {
		goto c
	}
	i = p + h
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == d {
		k = i
		goto d
	}
	e = i
	f = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(H != g) != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != I {
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn23700(m, f+16, d+16, r)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		k = e
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s == -1 {
		goto c
	}
	j = s + h
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t != d {
		e = j
		f = t
		goto j
	}
	k = j
d:
	u = k
k:
	if u != 0 {
		goto l
	}
	v = 2
m:
	w = v
	goto g
h:
	m.StepsLeft = b - 1
	E = Fn4536(m, d)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = F
	goto i
c:
	u = 0
	goto k
l:
	v = 3
	goto m
}
func Fn13611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, h, l, i, d, e, j, q, r, n, o, p, f, g, s int32
	var t, u, v, w int32
	c = -252
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[92])) = 516
b:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[93])))
	h = 0
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1+16))))
	if l == h {
		f = k
		g = h
		goto a
	}
	i = l1 + 17
	d = k
	e = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if j == 0 {
		goto g
	}
	if e == j {
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn23599(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn23599(m, j)
	b = m.M
	a = m.StepsLeft
	if q == r {
		goto c
	}
	f = d
	g = e
a:
	m.StepsLeft = a - 1
	s = Fn23599(m, g)
	b = m.M
	a = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	u = Fn23599(m, t)
	b = m.M
	a = m.StepsLeft
	if s-u != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(b, _consts[92])) = v
	if c == -84 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4515(m, 8192, 8758834, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	goto b
j:
	f = o
	g = h
	goto a
g:
	f = d
	g = e
	goto a
c:
	n = 1
	o = d + n
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if p != 0 {
		i = i + n
		d = o
		e = p
		goto f
	}
	goto j
h:
	c = c + 12
	goto d
i:
	m.StepsLeft = a
	return 0
}
func Fn13656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, o, c, d, f, e, g, h int32
	var i, b, j, k, l, n, p int64
	_ = o
	a = 0
	i = base.I64_extend_i32_s(l2)
	o = base.B2i32(l2 < a)
	if l2 < a {
		b = 0 - i
	} else {
		b = i
	}
	if b == 0 {
		c = 2147483647
	} else {
		j = base.I64_extend_i32_s(l1)
		if l1 < 0 {
			k = 0 - j
		} else {
			k = j
		}
		l = base.I64_extend_i32_s(l0)
		if l0 < 0 {
			n = 0 - l
		} else {
			n = l
		}
		p = base.I64_div_u_s(k*n+int64(uint64(b)>>1), b)
		c = base.I32_wrap_i64(p)
	}
	d = 0
	f = l0>>31 | 1
	if l1 < d {
		e = d - f
	} else {
		e = f
	}
	if l2 < a {
		g = d - e
	} else {
		g = e
	}
	if g < 0 {
		h = a - c
	} else {
		h = c
	}
	return h
}
func Fn13682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, i, g, j, n, o, p, h, q, r, s, k, e, f int32
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	if l0 == c {
		e = c
		f = c
		goto a
	}
	i = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if g == i {
		e = c
		f = i
		goto a
	}
	j = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if n == j {
		e = c
		f = j
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)+12))
	p = *(*int32)(unsafe.Add(b, uint32(o)+16))
	m.StepsLeft = a - 1
	h = m.T0[p].(func(*base.Module, int32, int32) int32)(m, g, d+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(r) <= uint32(h) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h != 0 {
		goto d
	}
	k = 0
e:
	e = h
	f = k
a:
	if l2 != 0 {
		goto f
	}
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
d:
	k = s
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	goto g
}
func Fn13695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, k, l, h, d, n, e, i, j int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(c) < uint32(f) {
		goto b
	}
	j = 85
c:
	m.StepsLeft = a
	return j
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto d
	}
	h = f - c
	if uint32(h) < uint32(l2) {
		goto e
	}
	d = l2
f:
	if base.B2i32(l2 == 0)|base.B2i32(d == 0) != 0 {
		e = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, l1, n+c, d)
	e = d
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e + c
	if uint32(e) < uint32(l2) {
		goto g
	}
	i = 0
h:
	j = i
	goto c
d:
	m.StepsLeft = a - 1
	k = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = k
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	d = h
	goto f
g:
	i = 85
	goto h
}
func Fn13702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, j, k, g, b, l, d, h, i int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if uint32(l1) < uint32(e) {
		goto b
	}
	i = 85
c:
	m.StepsLeft = a
	return i
b:
	f = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	if f != 0 {
		goto d
	}
	g = e - l1
	if uint32(g) < uint32(l3) {
		goto e
	}
	b = l3
f:
	if base.B2i32(l3 == 0)|base.B2i32(b == 0) != 0 {
		d = b
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(l0)))
	base.MemoryCopy(m, l2, l+l1, b)
	d = b
a:
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l1 + d
	if uint32(d) < uint32(l3) {
		goto g
	}
	h = 0
h:
	i = h
	goto c
d:
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	b = g
	goto f
g:
	h = 85
	goto h
}
func Fn13726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, d, g, i, b, j, h, e int32
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn23713(m, l1)
	c = m.M
	a = m.StepsLeft
	d = f + 1
	if 2147483647 <= uint32(f) {
		goto c
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	m.StepsLeft = a - 1
	b = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if b == 0 {
		goto e
	}
	if d == 0 {
		e = b
		goto a
	}
	base.MemoryCopy(m, b, l1, d)
	e = b
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 0
	m.StepsLeft = a
	return e
b:
	e = 0
	goto a
c:
	if d != 0 {
		goto f
	}
	g = 0
g:
	*(*int32)(unsafe.Add(c, uint32(l2))) = g
	m.StepsLeft = a
	return 0
f:
	g = 6
	goto g
d:
	m.StepsLeft = a
	return 0
e:
	if b != 0 {
		goto h
	}
	h = 64
i:
	*(*int32)(unsafe.Add(c, uint32(l2))) = h
	m.StepsLeft = a
	return b
h:
	h = 0
	goto i
}
func Fn13749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l int64
	var n, e, b, f, g, h, i, o, c, d, j int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0)+2756)) = l1
	k = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+500))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = n | e
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = 2
	g = base.B2i32(b&-2 == f)
	h = g | f
	if b == e {
		i = h
	} else {
		i = g
	}
	o = base.B2i32(b == 2)
	if b == 2 {
		c = h
	} else {
		c = i
	}
	if b&-3 == 1 {
		d = c
	} else {
		d = c | 4
	}
	if b == 2 {
		j = d | 8
	} else {
		j = d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2752)) = j
	return 0
}
func Fn13778(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, c, d, e, k, l, n, g, o, p, h, q, i, r int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(j)+100))
	c = 16
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = l0 + c
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto e
	}
f:
	i = c + 4
	if i != 364 {
		c = i
		goto d
	}
	m.StepsLeft = a - 1
	Fn13624(m, f, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[95])))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	n = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[96])))
	g = *(*int32)(unsafe.Add(b, uint32(n)+16))
	if g != 0 {
		goto g
	}
	h = e
h:
	m.StepsLeft = a - 1
	Fn13624(m, f, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	goto f
g:
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(d)))
		h = p
		goto h
	}
a:
	m.StepsLeft = a
	return
}
func Fn13842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if b != 0 {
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
	c = 0
	if l4 == c {
		goto a
	}
	d = c
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
a:
	return 0
b:
	if l1 != 0 {
		goto h
	}
i:
	if l2 != 0 {
		goto j
	}
k:
	if l3 != 0 {
		goto l
	}
m:
	if l4 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = h
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto i
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto k
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto f
}
func Fn13878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, h, c, i, d, j, e, k int32
	var f, g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		c = h + l2<<3
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		f = base.I64_extend_i32_s(b) * base.I64_extend_i32_s(l3)
		*(*int32)(unsafe.Add(a, uint32(c))) = i + base.I32_wrap_i64(int64(uint64(f+f>>63+32768)>>16))
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = j + l2<<3
		k = *(*int32)(unsafe.Add(a, uint32(e)+4))
		g = base.I64_extend_i32_s(d) * base.I64_extend_i32_s(l3)
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = k + base.I32_wrap_i64(int64(uint64(g+g>>63+32768)>>16))
	} else {
	}
	return
}
func Fn13901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, A, g, h, c, B, C, D, o, p, i, d, j, k, q int32
	var r, l, s, t, u, v, w, x, E, y, z, e int32
	f = 0
	if 65535 < uint32(l1) {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+288))
	if n <= 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l2)+292))
	g = A
	h = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if B != C {
		goto b
	}
	m.StepsLeft = a - 1
	D = Fn23713(m, c)
	b = m.M
	a = m.StepsLeft
	if D != l1 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o == 0 {
		goto e
	}
	p = 1
	i = c + p
	d = l0
	j = l1 - p
	k = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(j == q)|(base.B2i32(k != r)|base.B2i32(r == q)) != 0 {
		u = d
		v = k
		goto g
	}
	l = 1
	s = d + l
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t != 0 {
		i = i + l
		d = s
		j = j - l
		k = t
		goto f
	}
	u = s
	v = 0
g:
	w = u
	x = v
h:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	y = x - E
i:
	if y == 0 {
		e = h
		goto a
	}
b:
	z = h + 1
	if n != z {
		g = g + 4
		h = z
		goto c
	}
	e = 0
a:
	m.StepsLeft = a
	return e
d:
	y = 0
	goto i
e:
	w = l0
	x = 0
	goto h
}
func Fn13903(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var F, Q, R, aV, G, S, T, H, U, aW, aX, aY, V, i, W, X int32
	var aZ, a0, o, c, Y, b, a1, Z, aa, a2, a3, a4, a5, a6, a7, a8 int32
	var p, q, a9, ba, ab, r, s, ac, ad, ae, e, j, t, af, bb, g int32
	var u, ag, bc, f, ah, k, bd, ai, aj, v, be, ak, I, al, am, an int32
	var h, l, J, ao, ap, bf, aq, w, x, ar, y, z, n, as, at, au int32
	var av, aw, ax, A, ay, az, aA, K, B, aB, bg, bh, bi, bj, aC, bk int32
	var bl int32
	var L, aD, aE, N, bm, aF, aG, aH, bn, bo, aI, aJ, aK, bp, O, aL int64
	var aM, aN, aO, aP, aQ, P, bq, aR, C, D, E, br, aS, bs, aT, bt int64
	var aU int64
	_, _ = bd, be
	F = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+552))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+96))
	G = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if G == F {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if S == 0 {
		goto n
	}
	T = G + 20
	H = T
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	m.StepsLeft = d - 1
	aY = Fn23706(m, aX, 8539426)
	a = m.M
	d = m.StepsLeft
	if aY == 0 {
		goto p
	}
	V = H + 4
	if uint32(V) < uint32(T+S<<2) {
		H = V
		goto o
	}
	i = 0
b:
	W = 0
	if base.B2i32(i == W)|base.B2i32(R == W) != 0 {
		o = F
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if X == 0 {
		o = F
		goto d
	}
	m.StepsLeft = d - 1
	aZ = m.T0[X].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	d = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	o = aZ
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a1&1 != 0 {
		goto q
	}
	x = b + 12
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(x))) = O
	ar = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	az = 20
	aA = ar
r:
	*(*int32)(unsafe.Add(a, uint32(az+b))) = aA
	K = 0
f:
	B = K
g:
	aB = 0
	if B|base.B2i32(o == aB) == aB {
		goto s
	}
h:
	m.StepsLeft = d
	return B
m:
	i = 0
	goto b
n:
	i = 0
	goto b
p:
	i = U
	goto b
e:
	m.StepsLeft = d
	return 0
i:
	av = 23
	aw = (at + 32) >> 6
	if 65535 < aw {
		K = av
		goto f
	}
	ax = (au + 32) >> 6
	if 65535 < ax {
		K = av
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ax)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aw)
	P = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	bq = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	aR = P * bq
	C = 63
	D = 32768
	E = 16
	A = -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(aR+aR>>(uint(C)%64)+D)>>(uint(E)%64))) & A
	br = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	aS = P * br
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(aS+aS>>(uint(C)%64)+D)>>(uint(E)%64))) + 63) & A
	bs = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
	aT = P * bs
	ay = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(aT+aT>>(uint(C)%64)+D)>>(uint(E)%64))) + ay) & A
	bt = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	aU = bt * base.I64_extend_i32_s(as)
	az = 36
	aA = (base.I32_wrap_i64(int64(uint64(aU+aU>>(uint(C)%64)+D)>>(uint(E)%64))) + ay) & A
	goto r
a:
	aL = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	aM = aL * base.I64_extend_i32_s(z)
	aN = 63
	aO = 32768
	aP = 16
	aQ = base.I64_extend_i32_s(n) * aL
	as = n
	at = base.I32_wrap_i64(int64(uint64(aQ+aQ>>(uint(aN)%64)+aO) >> (uint(aP) % 64)))
	au = base.I32_wrap_i64(int64(uint64(aM+aM>>(uint(aN)%64)+aO) >> (uint(aP) % 64)))
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = y
	n = y
	goto a
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch Z {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
		e = Y
		j = Y
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if af != 0 {
		goto y
	}
	g = t
z:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ag != 0 {
		goto A
	}
	f = u
B:
	if t != 0 {
		goto C
	}
	ah = 1
D:
	if ah != 0 {
		goto E
	}
F:
	if e == 0 {
		goto G
	}
	v = 0
	aF = base.I64_extend_i32_s(g)
	be = base.B2i32(g < v)
	if g < v {
		goto H
	}
	aG = aF
I:
	aH = base.I64_extend_i32_u(e)
	bn = base.I64_div_u_s(aG<<16+int64(uint64(aH)>>1), aH)
	ak = base.I32_wrap_i64(bn)
	if g < v {
		goto J
	}
	I = ak
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	h = I
	l = g
L:
	if u == 0 {
		goto M
	}
	ap = f
N:
	switch Z {
	case 0:
		as = h
		at = l
		au = ap
		goto i
	default:
	case 3:
		goto O
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = bf
	n = h
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	z = w
	n = w
	goto a
c:
	ac = 31
	ad = s >> (uint(ac) % 32)
	ae = r >> (uint(ac) % 32)
	e = r ^ ae - ae
	j = ad ^ s - ad
	goto k
u:
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	ab = a9 - ba
	r = ab
	s = ab
	goto c
x:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if p == 0 {
		w = q
		goto l
	}
	if q != 0 {
		z = q
		n = p
		goto a
	}
	y = p
	goto j
w:
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	r = a6
	s = a7 - a8
	goto c
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	r = a2 - a3
	s = a4 - a5
	goto c
t:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	e = aa
	j = aa
	goto k
y:
	bb = base.I32_div_s(t*af+36, int32(72))
	g = bb
	goto z
A:
	bc = base.I32_div_s(ag*u+36, int32(72))
	f = bc
	goto B
P:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	bo = base.I64_div_u_s(N*base.I64_extend_i32_u(e)+aD, L)
	am = base.I32_wrap_i64(bo)
	if f < k {
		goto Q
	}
	an = am
R:
	h = al
	l = an
	goto L
C:
	ah = u
	goto D
E:
	if j == 0 {
		goto S
	}
	k = 0
	L = base.I64_extend_i32_u(j)
	aD = int64(uint64(L) >> 1)
	aE = base.I64_extend_i32_s(f)
	bd = base.B2i32(f < k)
	if f < k {
		goto T
	}
	N = aE
U:
	bm = base.I64_div_u_s(aD+N<<16, L)
	ai = base.I32_wrap_i64(bm)
	if f < k {
		goto V
	}
	aj = ai
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	if t == 0 {
		goto P
	}
	goto F
S:
	B = 133
	goto g
T:
	N = 0 - aE
	goto U
V:
	aj = k - ai
	goto W
G:
	B = 133
	goto g
H:
	aG = 0 - aF
	goto I
J:
	I = v - ak
	goto K
Q:
	an = 0 - am
	goto R
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if e != 0 {
		goto X
	}
	J = 2147483647
Y:
	if l < 0 {
		goto Z
	}
	ao = J
aa:
	ap = ao
	goto N
X:
	aI = base.I64_extend_i32_s(l)
	if l < 0 {
		goto ab
	}
	aJ = aI
ac:
	aK = base.I64_extend_i32_u(e)
	bp = base.I64_div_u_s(base.I64_extend_i32_u(j)*aJ+int64(uint64(aK)>>1), aK)
	J = base.I32_wrap_i64(bp)
	goto Y
ab:
	aJ = 0 - aI
	goto ac
Z:
	ao = 0 - J
	goto aa
O:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h < aq {
		y = h
		goto j
	}
	w = aq
	goto l
s:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 0
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = d - 1
	m.T0[bk].(func(*base.Module, int32, int32, int32, int32, int32))(m, bh, bi, bj, aC, aC)
	a = m.M
	d = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
	goto h
	goto h
}
func Fn14006(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ay, t, H, y, b, k, az, aA, aB, aC, aD, aE, u, p, I, J int32
	var K, L, N, O, P, Q, aF, R, aG, g, S, z, A, c, l, aH int32
	var aI, aJ, aK, aL, aM, v, q, T, U, V, W, X, Y, Z, aa, aN int32
	var ab, aO, h, ac, B, C, d, n, aP, aQ, aR, aS, aT, aU, w, r int32
	var ad, ae, af, ag, ah, ai, aj, ak, aV, al, aW, i, am, D, E, e int32
	var o, aX, aY, aZ, a0, a1, a2, x, s, an, ao, ap, aq, ar, as, at int32
	var au, a3, av, a4, j, aw, F, G, ax int32
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(t+16) <= uint32(ay) {
		goto i
	}
	ax = 161
j:
	m.StepsLeft = f
	return ax
i:
	H = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k != 255 {
		goto k
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	z = aB<<24 | (aC | aD<<16 | aE<<8)
e:
	A = z
l:
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = (A + A>>31 + 32768) & -65536
	c = *(*int32)(unsafe.Add(a, uint32(t+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != 255 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	B = aJ<<24 | (aK | aL<<16 | aM<<8)
f:
	C = B
n:
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = (C + C>>31 + 32768) & -65536
	d = *(*int32)(unsafe.Add(a, uint32(t+8)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 255 {
		goto o
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	D = aR<<24 | (aS | aT<<16 | aU<<8)
g:
	E = D
p:
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = (E + E>>31 + 32768) & -65536
	e = *(*int32)(unsafe.Add(a, uint32(t+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 255 {
		goto q
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	F = aZ<<24 | (a0 | a1<<16 | a2<<8)
h:
	G = F
r:
	*(*int32)(unsafe.Add(a, uint32(y)+92)) = (G + G>>31 + 32768) & -65536
	ax = H
	goto j
s:
	u = b + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch k - 28 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if uint32(k) <= 246 {
		g = k - 139
		goto a
	}
	P = base.B2i32(uint32(p) < uint32(u)) | base.B2i32(uint32(b+2) <= uint32(p))
	if uint32(k) <= 250 {
		goto v
	}
	R = 0
	if P == R {
		g = R
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	g = 64148 - (aG | k<<8)
a:
	if 32767 < g {
		z = 2147483647
		goto e
	}
	if g < -32767 {
		goto w
	}
	S = g << 16
x:
	z = S
	goto e
k:
	if k != 30 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = f - 1
	aA = Fn14004(m, b, az, H, 0)
	a = m.M
	f = m.StepsLeft
	A = aA
	goto l
u:
	L = 0
	if base.B2i32(uint32(p) < uint32(u))|base.B2i32(uint32(b+5) <= uint32(p)) == L {
		g = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+1))
	O = 16711935
	g = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
	goto a
t:
	I = 0
	if base.B2i32(uint32(p) < uint32(u))|base.B2i32(uint32(b+3) <= uint32(p)) == I {
		g = I
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	K = 8
	g = base.I32_extend16_s(J<<(uint(K)%32) | int32(uint32(J)>>(uint(K)%32)))
	goto a
v:
	Q = 0
	if P == Q {
		g = Q
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	g = aF | k<<8 - 63124
	goto a
w:
	S = -2147483647
	goto x
y:
	v = c + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l - 28 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if uint32(l) <= 246 {
		h = l - 139
		goto b
	}
	Z = base.B2i32(uint32(q) < uint32(v)) | base.B2i32(uint32(c+2) <= uint32(q))
	if uint32(l) <= 250 {
		goto B
	}
	ab = 0
	if Z == ab {
		h = ab
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	h = 64148 - (aO | l<<8)
b:
	if 32767 < h {
		B = 2147483647
		goto f
	}
	if h < -32767 {
		goto C
	}
	ac = h << 16
D:
	B = ac
	goto f
m:
	if l != 30 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = f - 1
	aI = Fn14004(m, c, aH, 0, 0)
	a = m.M
	f = m.StepsLeft
	C = aI
	goto n
A:
	W = 0
	if base.B2i32(uint32(q) < uint32(v))|base.B2i32(uint32(c+5) <= uint32(q)) == W {
		h = W
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+1))
	Y = 16711935
	h = base.I32_rotr(X&Y, int32(8)) | base.I32_rotr(X, int32(24))&Y
	goto b
z:
	T = 0
	if base.B2i32(uint32(q) < uint32(v))|base.B2i32(uint32(c+3) <= uint32(q)) == T {
		h = T
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	V = 8
	h = base.I32_extend16_s(U<<(uint(V)%32) | int32(uint32(U)>>(uint(V)%32)))
	goto b
B:
	aa = 0
	if Z == aa {
		h = aa
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	h = aN | l<<8 - 63124
	goto b
C:
	ac = -2147483647
	goto D
E:
	w = d + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch n - 28 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if uint32(n) <= 246 {
		i = n - 139
		goto c
	}
	aj = base.B2i32(uint32(r) < uint32(w)) | base.B2i32(uint32(d+2) <= uint32(r))
	if uint32(n) <= 250 {
		goto H
	}
	al = 0
	if aj == al {
		i = al
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	i = 64148 - (aW | n<<8)
c:
	if 32767 < i {
		D = 2147483647
		goto g
	}
	if i < -32767 {
		goto I
	}
	am = i << 16
J:
	D = am
	goto g
o:
	if n != 30 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = f - 1
	aQ = Fn14004(m, d, aP, 0, 0)
	a = m.M
	f = m.StepsLeft
	E = aQ
	goto p
G:
	ag = 0
	if base.B2i32(uint32(r) < uint32(w))|base.B2i32(uint32(d+5) <= uint32(r)) == ag {
		i = ag
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+1))
	ai = 16711935
	i = base.I32_rotr(ah&ai, int32(8)) | base.I32_rotr(ah, int32(24))&ai
	goto c
F:
	ad = 0
	if base.B2i32(uint32(r) < uint32(w))|base.B2i32(uint32(d+3) <= uint32(r)) == ad {
		i = ad
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	af = 8
	i = base.I32_extend16_s(ae<<(uint(af)%32) | int32(uint32(ae)>>(uint(af)%32)))
	goto c
H:
	ak = 0
	if aj == ak {
		i = ak
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	i = aV | n<<8 - 63124
	goto c
I:
	am = -2147483647
	goto J
K:
	x = e + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch o - 28 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	if uint32(o) <= 246 {
		j = o - 139
		goto d
	}
	at = base.B2i32(uint32(s) < uint32(x)) | base.B2i32(uint32(e+2) <= uint32(s))
	if uint32(o) <= 250 {
		goto N
	}
	av = 0
	if at == av {
		j = av
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	j = 64148 - (a4 | o<<8)
d:
	if 32767 < j {
		F = 2147483647
		goto h
	}
	if j < -32767 {
		goto O
	}
	aw = j << 16
P:
	F = aw
	goto h
q:
	if o != 30 {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = f - 1
	aY = Fn14004(m, e, aX, 0, 0)
	a = m.M
	f = m.StepsLeft
	G = aY
	goto r
M:
	aq = 0
	if base.B2i32(uint32(s) < uint32(x))|base.B2i32(uint32(e+5) <= uint32(s)) == aq {
		j = aq
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+1))
	as = 16711935
	j = base.I32_rotr(ar&as, int32(8)) | base.I32_rotr(ar, int32(24))&as
	goto d
L:
	an = 0
	if base.B2i32(uint32(s) < uint32(x))|base.B2i32(uint32(e+3) <= uint32(s)) == an {
		j = an
		goto d
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	ap = 8
	j = base.I32_extend16_s(ao<<(uint(ap)%32) | int32(uint32(ao)>>(uint(ap)%32)))
	goto d
N:
	au = 0
	if at == au {
		j = au
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	j = a3 | o<<8 - 63124
	goto d
O:
	aw = -2147483647
	goto P
}
func Fn14024(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var O, c, b, aT, P, Q, aU, aV, aW, aX, aY, aZ, a0, o, p, a1 int32
	var a2, R, q, r, S, T, U, e, i, s, V, a3, g, t, W, a4 int32
	var f, X, j, a5, Y, Z, u, a6, aa, E, ab, ac, ad, h, k, F int32
	var ae, af, a7, ag, v, w, ah, x, y, l, ai, aj, ak, al, am, an int32
	var z, ao, ap, aq, G, A, ar, as, a8, H, at, au, I, av, a9, ba int32
	var bb, aw, n, ax, ay, az, bc, bd, be, bf, bg, aA, bh, bi int32
	var J, aB, aC, K, bj, aD, aE, aF, bk, bl, aG, aH, aI, bm, L, aJ int64
	var aK, aL, aM, aN, aO, N, bn, aP, B, C, D, bo, aQ, bp, aR, bq int64
	var aS int64
	_, _ = a5, a6
	O = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aT&1 != 0 {
		goto l
	}
	w = b + 12
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	L = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(w))) = L
	ah = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ap = 20
	aq = ah
m:
	*(*int32)(unsafe.Add(a, uint32(ap+b))) = aq
	G = 0
e:
	A = G
f:
	if A != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+320))
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)+96))
	H = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if H == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if at == 0 {
		goto o
	}
	au = H + 20
	I = au
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	m.StepsLeft = d - 1
	bb = Fn23706(m, ba, 8539426)
	a = m.M
	d = m.StepsLeft
	if bb == 0 {
		goto q
	}
	aw = I + 4
	if uint32(aw) < uint32(au+at<<2) {
		I = aw
		goto p
	}
	n = 0
c:
	ax = 0
	if base.B2i32(n == ax)|base.B2i32(as == ax) != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(as)))
	if ay == 0 {
		goto a
	}
	m.StepsLeft = d - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	d = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto g
	}
	if az == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = 0
	bh = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.StepsLeft = d - 1
	m.T0[bh].(func(*base.Module, int32, int32, int32, int32, int32))(m, be, bf, bg, aA, aA)
	a = m.M
	d = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto g
	}
a:
	m.StepsLeft = d
	return A
h:
	al = 23
	am = (aj + 32) >> 6
	if 65535 < am {
		G = al
		goto e
	}
	an = (ak + 32) >> 6
	if 65535 < an {
		G = al
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(an)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(am)
	N = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	bn = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	aP = N * bn
	B = 63
	C = 32768
	D = 16
	z = -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(aP+aP>>(uint(B)%64)+C)>>(uint(D)%64))) & z
	bo = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	aQ = N * bo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(aQ+aQ>>(uint(B)%64)+C)>>(uint(D)%64))) + 63) & z
	bp = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
	aR = N * bp
	ao = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(aR+aR>>(uint(B)%64)+C)>>(uint(D)%64))) + ao) & z
	bq = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	aS = bq * base.I64_extend_i32_s(ai)
	ap = 36
	aq = (base.I32_wrap_i64(int64(uint64(aS+aS>>(uint(B)%64)+C)>>(uint(D)%64))) + ao) & z
	goto m
b:
	aJ = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	aK = aJ * base.I64_extend_i32_s(y)
	aL = 63
	aM = 32768
	aN = 16
	aO = base.I64_extend_i32_s(l) * aJ
	ai = l
	aj = base.I32_wrap_i64(int64(uint64(aO+aO>>(uint(aL)%64)+aM) >> (uint(aN) % 64)))
	ak = base.I32_wrap_i64(int64(uint64(aK+aK>>(uint(aL)%64)+aM) >> (uint(aN) % 64)))
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = x
	l = x
	goto b
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch P {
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
		e = O
		i = O
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if V != 0 {
		goto w
	}
	g = s
x:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W != 0 {
		goto y
	}
	f = t
z:
	if s != 0 {
		goto A
	}
	X = 1
B:
	if X != 0 {
		goto C
	}
D:
	if e == 0 {
		goto E
	}
	u = 0
	aD = base.I64_extend_i32_s(g)
	a6 = base.B2i32(g < u)
	if g < u {
		goto F
	}
	aE = aD
G:
	aF = base.I64_extend_i32_u(e)
	bk = base.I64_div_u_s(aE<<16+int64(uint64(aF)>>1), aF)
	aa = base.I32_wrap_i64(bk)
	if g < u {
		goto H
	}
	E = aa
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	h = E
	k = g
J:
	if t == 0 {
		goto K
	}
	af = f
L:
	switch P {
	case 0:
		ai = h
		aj = k
		ak = af
		goto h
	default:
	case 3:
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = a7
	l = h
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	y = v
	l = v
	goto b
d:
	S = 31
	T = r >> (uint(S) % 32)
	U = q >> (uint(S) % 32)
	e = q ^ U - U
	i = T ^ r - T
	goto j
s:
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	R = a1 - a2
	q = R
	r = R
	goto d
v:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if o == 0 {
		v = p
		goto k
	}
	if p != 0 {
		y = p
		l = o
		goto b
	}
	x = o
	goto i
u:
	aY = int32(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	q = aY
	r = aZ - a0
	goto d
t:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	q = aU - aV
	r = aW - aX
	goto d
r:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	e = Q
	i = Q
	goto j
w:
	a3 = base.I32_div_s(s*V+36, int32(72))
	g = a3
	goto x
y:
	a4 = base.I32_div_s(W*t+36, int32(72))
	f = a4
	goto z
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	bl = base.I64_div_u_s(K*base.I64_extend_i32_u(e)+aB, J)
	ac = base.I32_wrap_i64(bl)
	if f < j {
		goto O
	}
	ad = ac
P:
	h = ab
	k = ad
	goto J
A:
	X = t
	goto B
C:
	if i == 0 {
		goto Q
	}
	j = 0
	J = base.I64_extend_i32_u(i)
	aB = int64(uint64(J) >> 1)
	aC = base.I64_extend_i32_s(f)
	a5 = base.B2i32(f < j)
	if f < j {
		goto R
	}
	K = aC
S:
	bj = base.I64_div_u_s(aB+K<<16, J)
	Y = base.I32_wrap_i64(bj)
	if f < j {
		goto T
	}
	Z = Y
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if s == 0 {
		goto N
	}
	goto D
Q:
	A = 133
	goto f
R:
	K = 0 - aC
	goto S
T:
	Z = j - Y
	goto U
E:
	A = 133
	goto f
F:
	aE = 0 - aD
	goto G
H:
	E = u - aa
	goto I
O:
	ad = 0 - ac
	goto P
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if e != 0 {
		goto V
	}
	F = 2147483647
W:
	if k < 0 {
		goto X
	}
	ae = F
Y:
	af = ae
	goto L
V:
	aG = base.I64_extend_i32_s(k)
	if k < 0 {
		goto Z
	}
	aH = aG
aa:
	aI = base.I64_extend_i32_u(e)
	bm = base.I64_div_u_s(base.I64_extend_i32_u(i)*aH+int64(uint64(aI)>>1), aI)
	F = base.I32_wrap_i64(bm)
	goto W
Z:
	aH = 0 - aG
	goto aa
X:
	ae = 0 - F
	goto Y
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h < ag {
		x = h
		goto i
	}
	v = ag
	goto k
n:
	n = 0
	goto c
o:
	n = 0
	goto c
q:
	n = av
	goto c
g:
	m.StepsLeft = d
	return 0
}
func Fn14054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, j, k, d, g, l, h, n, o, p, e int32
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	if j != 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = l1 - l0
	m.StepsLeft = b - 1
	g = Fn13669(m, k, d+1, c+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		e = h
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(n+d))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = p
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
c:
	base.MemoryCopy(m, g, l0, d)
	goto d
}
func Fn14088(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, g, h, f, i, j, k, l int32
	var d int64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	g = Fn2146(m, c+12)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn13624(m, e, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn13624(m, e, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn14186(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, k, l, n, e, o, f, p, g, q, r, s, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if j != 0 {
		goto a
	}
b:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	h = s + 1
c:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = 0
d:
	m.StepsLeft = b
	return i
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(n) <= uint32(k+l) {
		goto e
	}
f:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if f == 0 {
		h = 1
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = 1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	r = q - g
	*(*uint16)(unsafe.Add(a, uint32(p+f<<(uint(g)%32)-2))) = uint16(r)
	goto b
e:
	m.StepsLeft = b - 1
	e = Fn13628(m, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if e != 0 {
		i = e
		goto d
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn14192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, v, w, x, g, y, q, z, h, i, c, A, B, j, r, s int32
	var k, l, n, d, t, o, p, u, e int32
	f = 0
	if 255 < uint32(l1) {
		e = f
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = int32(*(*uint16)(unsafe.Add(b, uint32(v+l1<<1))))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	g = m.T0[x].(func(*base.Module, int32) int32)(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if q == 0 {
		e = f
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	h = z
	i = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if c == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A != B {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(j == 0)|base.B2i32(j != r) != 0 {
		o = j
		p = r
		goto c
	}
	s = 1
	k = c + s
	l = g + s
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if d == 0 {
		o = d
		p = n
		goto c
	}
	t = 1
	if d == n {
		k = k + t
		l = l + t
		goto f
	}
	o = d
	p = n
c:
	if o-p == 0 {
		e = i
		goto a
	}
b:
	u = i + 1
	if q != u {
		h = h + 4
		i = u
		goto e
	}
	e = 0
a:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a
	return 0
}
func Fn14215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, d, e, i, g, b, j, c int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32((h-f)>>3) <= uint32(l1) {
		goto b
	}
	g = f + l1<<3
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch j - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = b
	}
a:
	return c
b:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == d {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 130
	return 0
c:
	c = (b + b>>31 - -8192) >> 14
	goto a
d:
	return b << 16
}
func Fn14216(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, f, g, l, h, n, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == i {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if k != 2 {
		goto c
	}
	h = c - 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	b = n
a:
	return b
b:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == d {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 161
	return 0
c:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == f {
		b = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 160
	return 0
}
func Fn14217(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, h, e, i, g, b, j, c int32
	f = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == h {
		goto b
	}
	g = d - 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	j = *(*int32)(unsafe.Add(a, uint32(d-4)))
	switch j - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = b
	}
a:
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 161
	return 0
c:
	c = (b + b>>31 - -8192) >> 14
	goto a
d:
	return b << 16
}
func Fn14292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = 16711935
	g = base.I32_rotr(e&f, int32(8)) | base.I32_rotr(e, int32(24))&f
	if uint32(l1) < uint32(g) {
		c = d
	} else {
		h = l1 - g
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		j = 16711935
		if uint32(base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j) <= uint32(h) {
			c = d
		} else {
			k = b + 20 + h<<1
			l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
			c = l<<8 | n
		}
	}
	return c
}
func Fn14350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var i, e, j, f, g, k, h, b, c int32
	i = *(*int32)(unsafe.Add(d, uint32(l0)+556))
	m.StepsLeft = a - 1
	e = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1886352244, l1, 0)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e != 0 {
		c = e
		goto a
	}
	f = l0 + 492
	m.StepsLeft = a - 1
	g = Fn13717(m, l1, 11403696, f)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto a
	}
	h = 154
	b = *(*int32)(unsafe.Add(d, uint32(f)))
	if b <= 151551 {
		goto d
	}
	if b == 196608 {
		goto c
	}
	if b != 151552 {
		c = h
		goto a
	}
c:
	c = 0
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
d:
	if base.B2i32(b == 65536)|base.B2i32(b == 131072) != 0 {
		goto c
	}
	c = h
	goto a
}
func Fn14380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, h, i, j, f, k, l, n, g, e, o, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b) < uint32(h) {
		c = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		f = i + j
		if uint32(f-4) < uint32(b) {
			c = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = b + 3
			k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
			l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			g = k | (l<<8 | n<<16)
			if g == 0 {
				c = d
			} else {
				e = l1 + g
				if uint32(f) <= uint32(e) {
					c = d
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
					if uint32(e) < uint32(o) {
						c = d
					} else {
						*(*int32)(unsafe.Add(a, uint32(l3))) = e
						c = 1
					}
				}
			}
		}
	}
	return c
}
func Fn14381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, i, j, b int32
	e = l3
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l1) < uint32(f) {
		b = c
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if uint32(g+h-3) < uint32(l1) {
			b = c
		} else {
			d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			if 2 < uint32(d) {
				b = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = d
				i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1 + 3
				*(*uint8)(unsafe.Add(a, uint32(l2)+16)) = uint8(e)
				*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
				*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i | j<<8
				b = 1
			}
		}
	}
	return b
}
func Fn14455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, c, g, d, k, h, l, e int32
	var i, n int64
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if g == f {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn13669(m, g, 16, c+12)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		e = h
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	e = 6
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn14599(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var e, f, d, c, h, i, g int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
	if 7 < uint32(e) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch e - 1 {
	case 0:
		d = 11408224
		goto b
	case 1:
		goto c
	default:
	case 3:
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	if f == 0 {
		goto a
	}
	c = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d+h))))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(i)
	g = c + 1
	if uint32(g) < uint32(l1+f) {
		c = g
		goto e
	}
	goto a
d:
	d = 11408736
	goto b
c:
	d = 11408480
	goto b
}
func Fn14604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
	} else {
		c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		if c&16 == 0 {
		} else {
			d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
			if d == 3 {
				if l2 != 0 {
					e = *(*int32)(unsafe.Add(a, uint32(l1)+116))
					*(*int32)(unsafe.Add(a, uint32(l2))) = e
				} else {
				}
				if l4 == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l4))) = l1 + 120
				}
			} else {
				if l4 != 0 {
					*(*int32)(unsafe.Add(a, uint32(l4))) = l1 + 120
				} else {
				}
				if l2 == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l2))) = 0
				}
			}
			if l3 == 0 {
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
				*(*int32)(unsafe.Add(a, uint32(l3))) = f
			}
		}
	}
	return
}
func Fn14680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, d, e, f, g, h, c, j, k, l int32
	i = m.G0
	d = i - 16
	e = 16711935
	*(*int32)(unsafe.Add(b, uint32(d)+11)) = base.I32_rotr(l1, int32(24))&e | base.I32_rotr(l1&e, int32(8))
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+724))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+728))
	h = 5
	c = g + f*h - h
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+11))
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if j == k {
		goto c
	}
	if uint32(g) < uint32(c) {
		c = c - 5
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	m.StepsLeft = a
	return l
}
func Fn14698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, f, i, j, k, l, n, o, g, p, e int32
	d = 0
	if l1 < d {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		e = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 <= f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn14467(m, f, 2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	n = Fn14702(m, c, l<<1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return e
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p < l1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	e = 1
	goto a
c:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	goto e
}
func Fn14754(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, i, c, s, j, k, t, u, v, w, d, f, x, l, n, y float64
	var z, A, B, e, o float64
	var C, g, p, D, E, h, q, F int32
	if base.F64_eq(l0, float64(0)) != 0 {
		o = float64(1)
	} else {
		r = float64(0)
		if base.F64_lt(l0, r) != 0 {
			i = base.F64_neg(l0)
		} else {
			i = l0
		}
		if base.F64_lt(i, l1) == 0 {
			o = r
		} else {
			c = base.F64_mul(i, float64(3.141592653589793))
			C = m.G0
			g = C - 16
			m.G0 = g
			p = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
			if uint32(p) <= 1072243195 {
				if uint32(p) < 1045430272 {
					d = c
				} else {
					m.StepsLeft = a - 1
					s = Fn23618(m, c, float64(0), 0)
					b = m.M
					a = m.StepsLeft
					d = s
				}
			} else {
				if 2146435072 <= uint32(p) {
					d = base.F64_sub(c, c)
				} else {
					m.StepsLeft = a - 1
					D = Fn23617(m, c, g)
					b = m.M
					a = m.StepsLeft
					j = *(*float64)(unsafe.Add(b, uint32(g)+8))
					k = *(*float64)(unsafe.Add(b, uint32(g)))
					switch D&3 - 1 {
					case 0:
						m.StepsLeft = a - 1
						u = Fn23616(m, k, j)
						b = m.M
						a = m.StepsLeft
						d = u
					case 1:
						m.StepsLeft = a - 1
						v = Fn23618(m, k, j, 1)
						b = m.M
						a = m.StepsLeft
						d = base.F64_neg(v)
					case 2:
						m.StepsLeft = a - 1
						w = Fn23616(m, k, j)
						b = m.M
						a = m.StepsLeft
						d = base.F64_neg(w)
					default:
						m.StepsLeft = a - 1
						t = Fn23618(m, k, j, 1)
						b = m.M
						a = m.StepsLeft
						d = t
					}
				}
			}
			m.G0 = g + 16
			f = base.F64_div(c, l1)
			E = m.G0
			h = E - 16
			m.G0 = h
			q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
			if uint32(q) <= 1072243195 {
				if uint32(q) < 1045430272 {
					e = f
				} else {
					m.StepsLeft = a - 1
					x = Fn23618(m, f, float64(0), 0)
					b = m.M
					a = m.StepsLeft
					e = x
				}
			} else {
				if 2146435072 <= uint32(q) {
					e = base.F64_sub(f, f)
				} else {
					m.StepsLeft = a - 1
					F = Fn23617(m, f, h)
					b = m.M
					a = m.StepsLeft
					l = *(*float64)(unsafe.Add(b, uint32(h)+8))
					n = *(*float64)(unsafe.Add(b, uint32(h)))
					switch F&3 - 1 {
					case 0:
						m.StepsLeft = a - 1
						z = Fn23616(m, n, l)
						b = m.M
						a = m.StepsLeft
						e = z
					case 1:
						m.StepsLeft = a - 1
						A = Fn23618(m, n, l, 1)
						b = m.M
						a = m.StepsLeft
						e = base.F64_neg(A)
					case 2:
						m.StepsLeft = a - 1
						B = Fn23616(m, n, l)
						b = m.M
						a = m.StepsLeft
						e = base.F64_neg(B)
					default:
						m.StepsLeft = a - 1
						y = Fn23618(m, n, l, 1)
						b = m.M
						a = m.StepsLeft
						e = y
					}
				}
			}
			m.G0 = h + 16
			o = base.F64_div(base.F64_mul(base.F64_mul(l1, d), e), base.F64_mul(base.F64_mul(i, c), float64(3.141592653589793)))
		}
	}
	m.StepsLeft = a
	return o
}
func Fn14954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, d, p, q, g, h, i, r, j, e, s, t int32
	var u, v, f, w int32
	k = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 10 {
		goto c
	}
	d = l0
d:
	m.StepsLeft = b - 1
	p = Fn4705(m, d, c+15)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if g == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return g ^ 1
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o + 8
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 10 {
		goto g
	}
	j = d
	e = h
h:
	if e == 0 {
		goto i
	}
	if e == 8 {
		goto j
	}
	m.StepsLeft = b - 1
	v = Fn686(m, e)
	a = m.M
	b = m.StepsLeft
	f = v
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn697(m, 2, 8595174, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = r
	goto h
i:
	f = 8615200
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = u + 16
	goto b
}
func Fn15091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, c, l, n, L, g, o, p, d, h, q, r, s, t, u, v int32
	var w, e, x, y, i, j, z, A, B, k, C, D, E, F, G, H int32
	var I, J, K int32
	if l2 == l4 {
		m.StepsLeft = a
		return 0
	}
	f = l0
	c = l1
	l = l2
	n = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		L = *(*int32)(unsafe.Add(b, uint32(c)))
		g = L * l5
		o = int32(uint32(g) >> 16)
		p = g & 65535
		d = c
		h = l3
		q = l4
		r = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			s = *(*int32)(unsafe.Add(b, uint32(d)))
			t = *(*int32)(unsafe.Add(b, uint32(h)))
			u = 65535
			v = t & u
			w = v * p
			e = 16
			x = int32(uint32(t) >> (uint(e) % 32))
			y = x * p
			i = y + v*o + int32(uint32(w)>>(uint(e)%32))
			j = s + w&u + i<<(uint(e)%32)
			z = r + j
			*(*int32)(unsafe.Add(b, uint32(d))) = z
			A = o * x
			if uint32(i) < uint32(y) {
				B = A + 65536
			} else {
				B = A
			}
			k = int32(uint32(i)>>(uint(e)%32)) + B + base.B2i32(uint32(j) < uint32(s)) + base.B2i32(uint32(z) < uint32(j))
			C = 4
			D = q - 1
			if D != 0 {
				d = d + C
				h = h + C
				q = D
				r = k
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(b, uint32(f))) = g
		E = c + l4<<2
		F = *(*int32)(unsafe.Add(b, uint32(E)))
		G = n + k
		H = F + G
		*(*int32)(unsafe.Add(b, uint32(E))) = H
		I = base.B2i32(uint32(G) < uint32(k)) + base.B2i32(uint32(H) < uint32(F))
		J = 4
		K = l - 1
		if l4 != K {
			f = f + J
			c = c + J
			l = K
			n = I
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return I
}
func Fn15134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, z, i, j, A, k, B, C, D, E, c, F, G, l, H int32
	var I, J, K, L, N, O, P, Q, d, n, R, S, T, U, V, W int32
	var X, e, Y, Z, o, p, aa, ab, ac, ad, ae, af, ag, ah, ai, q int32
	var r, aj, s, ak, al, am, an, f, ao, ap, t, aq, ar, as, at, au int32
	var av, aw, ax, ay, g, u, az, aA, aB, aC, aD, aE, aF, h, aG, aH int32
	var v, w, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	y = int32(uint32(x) >> 16)
	z = x & 65535
	i = l1
	j = l2
	A = l4
	k = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		B = *(*int32)(unsafe.Add(b, uint32(j)))
		C = 65535
		D = B & C
		E = D * z
		c = 16
		F = int32(uint32(B) >> (uint(c) % 32))
		G = F * z
		l = G + D*y + int32(uint32(E)>>(uint(c)%32))
		H = E&C + k + l<<(uint(c)%32)
		*(*int32)(unsafe.Add(b, uint32(i))) = H
		I = F * y
		if uint32(l) < uint32(G) {
			J = I + 65536
		} else {
			J = I
		}
		K = int32(uint32(l)>>(uint(c)%32)) + J + base.B2i32(uint32(H) < uint32(k))
		L = 4
		N = A - 1
		if N != 0 {
			i = i + L
			j = j + L
			A = N
			k = K
			continue
		}
		break
		break
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	P = int32(uint32(O) >> 16)
	Q = O & 65535
	d = l1
	n = l3
	R = l4
	S = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		T = *(*int32)(unsafe.Add(b, uint32(d)))
		U = *(*int32)(unsafe.Add(b, uint32(n)))
		V = 65535
		W = U & V
		X = W * Q
		e = 16
		Y = int32(uint32(U) >> (uint(e) % 32))
		Z = Y * Q
		o = Z + W*P + int32(uint32(X)>>(uint(e)%32))
		p = T + X&V + o<<(uint(e)%32)
		aa = S + p
		*(*int32)(unsafe.Add(b, uint32(d))) = aa
		ab = P * Y
		if uint32(o) < uint32(Z) {
			ac = ab + 65536
		} else {
			ac = ab
		}
		ad = int32(uint32(o)>>(uint(e)%32)) + ac + base.B2i32(uint32(p) < uint32(T)) + base.B2i32(uint32(aa) < uint32(p))
		ae = 4
		af = R - 1
		if af != 0 {
			d = d + ae
			n = n + ae
			R = af
			S = ad
			continue
		}
		break
		break
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ah = int32(uint32(ag) >> 16)
	ai = ag & 65535
	q = l3
	r = l3
	aj = l4
	s = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		ak = *(*int32)(unsafe.Add(b, uint32(r)))
		al = 65535
		am = ak & al
		an = am * ai
		f = 16
		ao = int32(uint32(ak) >> (uint(f) % 32))
		ap = ao * ai
		t = ap + am*ah + int32(uint32(an)>>(uint(f)%32))
		aq = an&al + s + t<<(uint(f)%32)
		*(*int32)(unsafe.Add(b, uint32(q))) = aq
		ar = ao * ah
		if uint32(t) < uint32(ap) {
			as = ar + 65536
		} else {
			as = ar
		}
		at = int32(uint32(t)>>(uint(f)%32)) + as + base.B2i32(uint32(aq) < uint32(s))
		au = 4
		av = aj - 1
		if av != 0 {
			q = q + au
			r = r + au
			aj = av
			s = at
			continue
		}
		break
		break
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ax = int32(uint32(aw) >> 16)
	ay = aw & 65535
	g = l3
	u = l2
	az = l4
	aA = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		aB = *(*int32)(unsafe.Add(b, uint32(g)))
		aC = *(*int32)(unsafe.Add(b, uint32(u)))
		aD = 65535
		aE = aC & aD
		aF = aE * ay
		h = 16
		aG = int32(uint32(aC) >> (uint(h) % 32))
		aH = aG * ay
		v = aH + aE*ax + int32(uint32(aF)>>(uint(h)%32))
		w = aB + aF&aD + v<<(uint(h)%32)
		aI = aA + w
		*(*int32)(unsafe.Add(b, uint32(g))) = aI
		aJ = ax * aG
		if uint32(v) < uint32(aH) {
			aK = aJ + 65536
		} else {
			aK = aJ
		}
		aL = int32(uint32(v)>>(uint(h)%32)) + aK + base.B2i32(uint32(w) < uint32(aB)) + base.B2i32(uint32(aI) < uint32(w))
		aM = 4
		aN = az - 1
		if aN != 0 {
			g = g + aM
			u = u + aM
			az = aN
			aA = aL
			continue
		}
		break
		break
	}
	aO = l4 << 2
	aP = K + ad
	*(*int32)(unsafe.Add(b, uint32(l1+aO))) = aP
	aQ = aL + at
	*(*int32)(unsafe.Add(b, uint32(aO+l3))) = aQ
	m.StepsLeft = a
	return l4 + base.B2i32(aQ|aP != 0)
}
func Fn15135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	d = base.I32_div_s(l1+c, int32(2))
	b = d + c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
	} else {
		e = d<<4 + 16
		if e == 0 {
		} else {
			base.MemoryFill(m, l2, int32(0), e)
		}
	}
	f = l2 + b*12
	g = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2 + b<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2 + b<<2
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	return
}
func Fn15190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, i, f, j, k, g, l, h, n, o int32
	if l4 <= 0 {
		goto a
	}
	d = l3 + l4<<2
	c = l4
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d - 4
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn15136(m, j, l3, c, l5, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	h = 3
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l<<(uint(h)%32)+11453936+l5<<2+n&h))))
	*(*int32)(unsafe.Add(b, uint32(g))) = o
a:
	m.StepsLeft = a
	return
c:
	f = 1
	if f < c {
		d = e
		c = c - f
		goto b
	}
	goto a
d:
	m.StepsLeft = a
	return
}
func Fn15309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, S, T, A, B, j, C, U, d, D, V, e, k, l, n, E int32
	var f, o, p, F, q, G, H, I, W, r, X, c, J, K, Y, g int32
	var L, Z, h, s, t, u, N, i, v, w, O, x, P, Q, R, aa int32
	var y int32
	_, _ = V, Z
	z = 1
	if l1 == 0 {
		y = z
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+208))
		if S != 0 {
			y = z
		} else {
			T = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			A = 3
			B = int32(uint32(T) >> (uint(A) % 32))
			j = *(*int32)(unsafe.Add(a, uint32(l0)+204))
			C = l0 + j&-8
			U = *(*int32)(unsafe.Add(a, uint32(C)))
			d = j & 7
			D = d << (uint(A) % 32)
			V = base.B2i32(uint32(d) < 4)
			if uint32(d) < 4 {
				e = l1 << (uint(D) % 32)
			} else {
				e = 0
			}
			k = (int32(uint32(e)>>1)^e)&572662306*3 ^ e
			l = (int32(uint32(k)>>2)^k)&202116108*5 ^ k
			n = (int32(uint32(l)>>4)^l)&15728880*17 ^ l
			E = (int32(uint32(n)>>8)^n)&65280*257 ^ n
			if uint32(d) < 4 {
				f = 0
			} else {
				f = l1 << (uint(D-32) % 32)
			}
			o = (int32(uint32(f)>>1)^f)&572662306*3 ^ f
			p = (int32(uint32(o)>>2)^o)&202116108*5 ^ o
			F = 4
			q = (int32(uint32(p)>>(uint(F)%32))^p)&15728880*17 ^ p
			G = (int32(uint32(q)>>8)^q)&65280*257 ^ q
			H = 16
			*(*int32)(unsafe.Add(a, uint32(C))) = U ^ (E&65535 | G<<(uint(H)%32))
			I = l0 + (j|F)&-4
			W = *(*int32)(unsafe.Add(a, uint32(I)))
			*(*int32)(unsafe.Add(a, uint32(I))) = W ^ (G&-65536 | int32(uint32(E)>>(uint(H)%32)))
			if 0 <= base.I32_extend8_s(l1) {
				c = B - 1
			} else {
				r = B - 1
				X = *(*int32)(unsafe.Add(a, uint32(l0)+204))
				if r != X {
					c = r
				} else {
					m.StepsLeft = b - 1
					Fn15307(m, l0)
					a = m.M
					b = m.StepsLeft
					c = r
				}
			}
			J = 128
			K = l0 + c&-8
			Y = *(*int32)(unsafe.Add(a, uint32(K)))
			g = c & 7
			L = g << 3
			Z = base.B2i32(uint32(g) < 4)
			if uint32(g) < 4 {
				h = J << (uint(L) % 32)
			} else {
				h = 0
			}
			s = (int32(uint32(h)>>1)^h)&572662306*3 ^ h
			t = (int32(uint32(s)>>2)^s)&202116108*5 ^ s
			u = (int32(uint32(t)>>4)^t)&15728880*17 ^ t
			N = (int32(uint32(u)>>8)^u)&65280*257 ^ u
			if uint32(g) < 4 {
				i = 0
			} else {
				i = J << (uint(L-32) % 32)
			}
			v = (int32(uint32(i)>>1)^i)&572662306*3 ^ i
			w = (int32(uint32(v)>>2)^v)&202116108*5 ^ v
			O = 4
			x = (int32(uint32(w)>>(uint(O)%32))^w)&15728880*17 ^ w
			P = (int32(uint32(x)>>8)^x)&65280*257 ^ x
			Q = 16
			*(*int32)(unsafe.Add(a, uint32(K))) = Y ^ (N&65535 | P<<(uint(Q)%32))
			R = l0 + (c|O)&-4
			aa = *(*int32)(unsafe.Add(a, uint32(R)))
			*(*int32)(unsafe.Add(a, uint32(R))) = aa ^ (P&-65536 | int32(uint32(N)>>(uint(Q)%32)))
			m.StepsLeft = b - 1
			Fn15307(m, l0)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967296
			y = 0
		}
	}
	m.StepsLeft = b
	return y
}
func Fn15358(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var n, d, b, e, g, h, i, o, f, j, k, l int32
	n = m.G0
	d = n - 32
	m.G0 = d
	b = -32
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b != 0 {
			g = 32
			h = *(*int32)(unsafe.Add(c, uint32(l1+b+g)))
			*(*int32)(unsafe.Add(c, uint32(b+d+g))) = h
			i = l0 + b - -64
			o = *(*int32)(unsafe.Add(c, uint32(i)))
			f = o + e
			j = h + f
			*(*int32)(unsafe.Add(c, uint32(i))) = j
			if f != 0 {
				k = 0
			} else {
				k = e
			}
			if uint32(j) < uint32(f) {
				l = 1
			} else {
				l = k
			}
			b = b + 4
			e = l
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	Fn15359(m, l0, d)
	c = m.M
	a = m.StepsLeft
	m.G0 = d + 32
	m.StepsLeft = a
	return
}
func Fn15362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	h := m.M
	var i, b, c, d, e, p, f, g, j, q, r, k, l, n, o, s int32
	var t int32
	i = *(*int32)(unsafe.Add(h, uint32(l0)))
	b = l1
	c = l2
	d = i & 65535
	e = int32(uint32(i) >> 16)
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			p = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
			f = d + p
			g = f + e
			if 2147483647 <= uint32(g) {
				j = 65521
				q = base.I32_rem_u_s(f, j)
				r = base.I32_rem_u_s(g, j)
				k = q
				l = r
			} else {
				k = f
				l = g
			}
			n = 1
			b = b + n
			c = c - n
			d = k
			e = l
			continue
		}
		break
		break
	}
	o = 65521
	s = base.I32_rem_u_s(d, o)
	t = base.I32_rem_u_s(e, o)
	*(*int32)(unsafe.Add(h, uint32(l0))) = s | t<<16
	m.StepsLeft = a
	return
}
func Fn15384(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, k, i, j, l, f, n, d int32
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4552(m, l1, 8775982, 4)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		d = e
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if g == 10 {
		goto b
	}
	i = c
	j = g
c:
	if j&255 == 4 {
		goto d
	}
	f = 0
	m.StepsLeft = a - 1
	Fn23443(m, f, 8192, 8959156, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = f
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	i = h + 8
	j = k
	goto c
d:
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	d = l
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn15425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var e, f, c, d, h, i, g int32
	var j, l, n, o, k int64
	e = l1
	f = l2
	c = l0
	d = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 8 {
			h = 1
			i = l0 + (d^h)<<3
			j = *(*int64)(unsafe.Add(a, uint32(e)))
			l = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(i))) = j + l
			n = *(*int64)(unsafe.Add(a, uint32(c)))
			o = *(*int64)(unsafe.Add(a, uint32(f)))
			k = j ^ o
			*(*int64)(unsafe.Add(a, uint32(c))) = n + k&4294967295*int64(uint64(k)>>32)
			g = 8
			e = e + g
			f = f + g
			c = c + g
			d = d + h
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn15552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, f, c, e, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	c = l1 + 9
	if d == c {
		e = l0 + 9
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		if b == 0 {
		} else {
			base.MemoryCopy(m, e, c, b)
		}
	} else {
		g = 0
		*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 40
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	return
}
func Fn15555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, d, e, n, f, c, o, b, g, p, h, q, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < k {
		goto b
	}
	d = 0
	if l1|base.B2i32(l2 == d) != 0 {
		goto c
	}
	e = d
d:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if base.B2i32(f == l1)|base.B2i32(c <= 0)|base.B2i32(l2 < c) != 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = o
i:
	g = 0
	if base.B2i32(l3 == g)|base.B2i32(b < g) != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < p {
		goto a
	}
	if b < l2 {
		goto j
	}
	if l2 == b {
		goto k
	}
	i = 15
l:
	j = i
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
a:
	return b
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	return l
c:
	e = base.B2i32(d <= l2)
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	return n
f:
	b = c
	goto i
g:
	base.MemoryCopy(m, l1, f, c)
	goto h
j:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(h)
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q == -124 {
		j = h
		goto m
	}
	goto a
k:
	i = -124
	goto l
}
func Fn15605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, p, d, h, q, c, i, j, e, k, l, n, o, r, s int32
	_ = r
	f = 0
	g = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11519572
	p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	d = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if d&g != 0 {
		h = l1 + 6
	} else {
		h = p
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d < 0 {
		c = q
	} else {
		c = d >> 5
	}
	if l2 < c {
		i = l2
	} else {
		i = c
	}
	j = 0
	if j <= l2 {
		e = i
	} else {
		e = j
	}
	k = c - e
	if l3 < k {
		l = l3
	} else {
		l = k
	}
	n = 0
	if n <= l3 {
		o = l
	} else {
		o = n
	}
	m.StepsLeft = a - 1
	r = Fn15604(m, l0, f, f, h, e, o)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l0
}
func Fn15636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, x, i, j, y, d, p, q, k, l, r, s, t, e, n int32
	var z, f, A, g, B, u, c, v, w int32
	h = l1
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if o&1 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = base.I32_extend16_s(o)
	if i&2 != 0 {
		goto c
	}
	j = x
d:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i < 0 {
		goto e
	}
	d = i >> 5
f:
	if l2 < d {
		goto g
	}
	p = d
h:
	q = 0
	if q <= l2 {
		goto i
	}
	k = q
j:
	l = j + k<<1
	r = d - k
	if l3 < r {
		goto k
	}
	s = r
l:
	t = 0
	if t <= l3 {
		goto m
	}
	e = t
n:
	n = 0
	z = m.G0
	f = z - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(b, uint32(f)+14)) = uint16(h)
	if e <= n {
		c = n
		goto a
	}
	if h&63488 == 55296 {
		goto o
	}
	g = e << 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint16)(unsafe.Add(b, uint32(g+(l-2)))))
	if h != B {
		goto q
	}
	c = l + g - 2
a:
	m.G0 = f + 16
	if c != 0 {
		goto r
	}
	v = -1
s:
	w = v
t:
	m.StepsLeft = a
	return w
b:
	w = -1
	goto t
c:
	j = l0 + 6
	goto d
e:
	d = y
	goto f
g:
	p = l2
	goto h
i:
	k = p
	goto j
k:
	s = l3
	goto l
m:
	e = s
	goto n
o:
	m.StepsLeft = a - 1
	A = Fn15536(m, l, e, f+14, 1)
	b = m.M
	a = m.StepsLeft
	c = A
	goto a
q:
	u = g - 2
	if u != 0 {
		g = u
		goto p
	}
	c = n
	goto a
r:
	v = (c - j) >> 1
	goto s
}
func Fn15644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, e, f, g, j, k, l, h, n, o, p int32
	_ = o
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c&17 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d < 0 {
		goto d
	}
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	o = Fn15604(m, l0, h, l1, n, h, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	if c&4 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = i - 4
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f - g
	if f != g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn15495(m, j-4)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn15646(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, e, f, g, i, j, k, l, n, o int32
	_ = n
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if d&17 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto a
	}
	if c < 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	n = Fn15588(m, l0, l, 0, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	if d&4 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = h - 4
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f - g
	if f != g {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn15495(m, i-4)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn15653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, h, i, e, j, k, l, n, f int32
	d = l1
	g = m.G0
	b = g - 16
	m.G0 = b
	if uint32(d) <= 65535 {
		goto a
	}
	if 1114111 < uint32(d) {
		f = 0
		goto b
	}
	h = d&1023 | 56320
	*(*uint16)(unsafe.Add(c, uint32(b)+14)) = uint16(h)
	i = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(c, uint32(b)+12)) = uint16(i)
	e = 2
c:
	j = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	m.StepsLeft = a - 1
	k = Fn15588(m, j, b+12, 0, e)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(k)+4)))
	f = base.B2i32(n&17 == 0)
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
a:
	*(*uint16)(unsafe.Add(c, uint32(b)+12)) = uint16(d)
	e = 1
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn15739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, c, d, k, l, f, e, g, r, n, o, p, h, i, s, q int32
	j = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == d {
		goto b
	}
	k = 0
	if base.B2i32(c == k)|base.B2i32(d == k) != 0 {
		goto c
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if l == 0 {
		h = d
		i = j
		goto a
	}
	f = l
	e = d
	g = c + 2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if r != f&65535 {
		goto e
	}
	n = 2
	o = e + n
	p = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if p != 0 {
		f = p
		e = o
		g = g + n
		goto d
	}
	h = o
	i = j
a:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	q = base.B2i32(s == i&65535)
f:
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return 1
c:
	q = 0
	goto f
e:
	h = e
	i = f
	goto a
}
func Fn15740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, c, d, k, l, f, e, g, r, n, o, p, h, i, s, q int32
	j = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == d {
		goto b
	}
	k = 0
	if base.B2i32(c == k)|base.B2i32(d == k) != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l == 0 {
		h = d
		i = j
		goto a
	}
	f = l
	e = d
	g = c + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r != f&255 {
		goto e
	}
	n = 1
	o = e + n
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if p != 0 {
		f = p
		e = o
		g = g + n
		goto d
	}
	h = o
	i = j
a:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = base.B2i32(s == i&255)
f:
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return 1
c:
	q = 0
	goto f
e:
	h = e
	i = f
	goto a
}
func Fn15741(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, c, d, k, l, q, e, r, g, n, s, h, o, i, p, t int32
	var f int32
	j = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		goto b
	}
	k = 0
	if base.B2i32(c == k)|base.B2i32(d == k) != 0 {
		f = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != q {
		f = j
		goto a
	}
	if l == 0 {
		goto c
	}
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(r+e))))
	if uint32((g-65)&255) < 26 {
		goto e
	}
	n = g
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(s+e))))
	if uint32((h-65)&255) < 26 {
		goto g
	}
	o = h
h:
	i = base.B2i32(n == o)
	if i == 0 {
		f = i
		goto a
	}
	p = e + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(p) < uint32(t) {
		e = p
		goto d
	}
	f = i
a:
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b
	return 1
e:
	n = g | 32
	goto f
g:
	o = h | 32
	goto h
}
func Fn15744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, e, g int32
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11521756
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f <= d {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	if uint32(l3-536870912) < 3758096385 {
		goto c
	}
	c = l3
d:
	m.StepsLeft = b - 1
	e = Fn15493(m, c<<2)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	goto b
c:
	c = 8
	goto d
e:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return l0
}
func Fn15747(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, f, g, d, h, l, i, n, o, p, e, j, q, r int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11521756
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
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn15495(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	m.StepsLeft = a
	return l0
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
e:
	m.StepsLeft = a
	return 0
}
func Fn15749(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, f, g, d, h, l, i, n, o, p, e, j, q, r, s int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11521756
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
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l+d)))
	if i != 0 {
		goto d
	}
	e = g
e:
	j = h + 1
	if j < e {
		g = e
		d = d + 4
		h = j
		goto c
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn15495(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	m.StepsLeft = a - 1
	Fn15508(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		e = p
		goto e
	}
b:
	m.StepsLeft = a
	return
}
func Fn15790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	c = 0
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if uint32(e) < 20 {
		b = c
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
		if f != 0 {
			b = c
		} else {
			g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
			if g != 0 {
				b = c
			} else {
				h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
				if h != 2 {
					b = c
				} else {
					i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
					if i != 82 {
						b = c
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
						if j != 101 {
							b = c
						} else {
							k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
							if k != 115 {
								b = c
							} else {
								l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+11)))
								if l != 66 {
									b = c
								} else {
									n = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
									b = base.B2i32(uint32((n-1)&255) < 3)
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn15793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c int32
	b = l1 & 268435455
	switch int32(uint32(l1) >> 28) {
	case 0, 1, 3, 6, 7, 14:
		c = 1
		goto b
	case 2:
		goto c
	case 4, 8:
		goto d
	case 5, 9:
		goto e
	default:
	}
a:
	c = 0
b:
	return c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h+b<<1))))
	return i
c:
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f+b<<2))))
	return g
d:
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d+b<<2)))
	return e
}
func Fn15814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, e, c, f, g, k, h, l, n, i, d int32
	b = 0
	if l1 < b {
		d = b
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if j <= l1 {
			d = b
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			if e != 0 {
				c = int32(*(*uint16)(unsafe.Add(a, uint32(e+l1<<1))))
				f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)+32))
				if g <= c {
					k = *(*int32)(unsafe.Add(a, uint32(f)+28))
					h = k + (c - g)
				} else {
					h = c
				}
				i = h | 1610612736
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				n = *(*int32)(unsafe.Add(a, uint32(l+l1<<2)))
				i = n
			}
			*(*int32)(unsafe.Add(a, uint32(l2)+12)) = i
			d = 1
		}
	}
	return d
}
func Fn15829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, l, A, B, C, n, i, v, p, w, D, E, c, j, F, G int32
	var H, I, J, q, K, e, f, x, r, L, N, o, y, s, z, O int32
	var P, d, k, Q, R, S, T, U, t, V, g, h int32
	if l1&-268435456 == 805306368 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = N + 20
	y = 0
	if l1&-268435456 == 1610612736 {
		goto e
	}
	if 268435455 < uint32(l1) {
		g = y
		h = y
		goto a
	}
	if l1 != 0 {
		goto f
	}
	t = 43373776
g:
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	g = t + 4
	h = V
a:
	if l3 != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return g
d:
	u = 0
	m.StepsLeft = b - 1
	l = Fn15830(m, l0, l2, u, l4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < B {
		r = u
		goto c
	}
	if l != 0 {
		goto k
	}
	x = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = x
	r = 0
c:
	m.StepsLeft = b - 1
	Fn15818(m, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = b
		return r
	}
j:
	m.StepsLeft = b
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = C + 20
	i = *(*int32)(unsafe.Add(a, uint32(l)+88))
	v = 0
	if i&-268435456 == 1610612736 {
		goto m
	}
	if 268435455 < uint32(i) {
		e = v
		f = v
		goto b
	}
	if i != 0 {
		goto n
	}
	q = 43373776
o:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	e = q + 4
	f = K
b:
	if l3 != 0 {
		goto p
	}
q:
	if e != 0 {
		r = e
		goto c
	}
	x = 17
	goto l
m:
	p = i & 268435455
	w = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if p < w {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = E + (p-w)<<1
s:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if j&64512 != 56320 {
		goto t
	}
	if uint32(j) <= 57326 {
		goto u
	}
	if uint32(j) <= 57342 {
		goto v
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = c + 6
	f = H | I<<16
	goto b
r:
	D = *(*int32)(unsafe.Add(a, uint32(n)+24))
	c = D + p<<1
	goto s
t:
	m.StepsLeft = b - 1
	F = Fn15534(m, c)
	a = m.M
	b = m.StepsLeft
	e = c
	f = F
	goto b
u:
	e = c + 2
	f = j & 1023
	goto b
v:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = c + 4
	f = G | j<<16 + 537985024
	goto b
n:
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	q = J + i<<2
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto q
e:
	s = l1 & 268435455
	z = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if s < z {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = P + (s-z)<<1
x:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if k&64512 != 56320 {
		goto y
	}
	if uint32(k) <= 57326 {
		goto z
	}
	if uint32(k) <= 57342 {
		goto A
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	g = d + 6
	h = S | T<<16
	goto a
w:
	O = *(*int32)(unsafe.Add(a, uint32(o)+24))
	d = O + s<<1
	goto x
y:
	m.StepsLeft = b - 1
	Q = Fn15534(m, d)
	a = m.M
	b = m.StepsLeft
	g = d
	h = Q
	goto a
z:
	g = d + 2
	h = k & 1023
	goto a
A:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	g = d + 4
	h = R | k<<16 + 537985024
	goto a
f:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	t = U + l1<<2
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto i
}
func Fn15864(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, f, k, g, l, e, n, h, c, i, o, p int32
	m.StepsLeft = a - 1
	Fn15791(m, l0+20)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = 0
	if base.B2i32(d == f)|base.B2i32(d == l0+60) == f {
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if h != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn15495(m, l0)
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
b:
	m.StepsLeft = a - 1
	Fn15495(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn15495(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	n = *(*int32)(unsafe.Add(b, uint32(e)+64))
	*(*int32)(unsafe.Add(b, uint32(e)+64)) = n - 1
	goto g
h:
	c = h
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i != 0 {
		c = i
		goto j
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+64))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = o - 1
	goto i
}
func Fn15877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, d, e, f int32
	var j, k int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = k
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b - 1
	Fn15495(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	f = 9059171
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	goto d
}
func Fn15941(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, e, h, i, f, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = l0 + 36
	if base.B2i32(d == g)|base.B2i32(d == e) == 0 {
		goto a
	}
	f = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 0
	if f != e {
		goto c
	}
d:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(k)
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn15495(m, d)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		f = i
		goto b
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn15495(m, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	goto d
}
func Fn15992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, q, g, r, e, b, i, j, s, t, d, u, k, v, l, w int32
	var n, o, h, p int32
	f = 0
	q = m.G0
	g = q - 32
	m.G0 = g
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r <= f {
		goto c
	}
	p = f
d:
	m.G0 = g + 32
	m.StepsLeft = c
	return p
c:
	e = 0
	b = g + 8
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11520320
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(e)
	if e < l2 {
		goto e
	}
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = 0
	m.StepsLeft = c - 1
	Fn15984(m, l0, e, e, b, j, j, l3)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		h = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if u != 0 {
		goto h
	}
	k = 0
	if base.B2i32(l3 == k)|base.B2i32(d < k) != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < v {
		goto a
	}
	if d < l2 {
		goto i
	}
	if l2 == d {
		goto j
	}
	n = 15
k:
	o = n
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
a:
	h = d
b:
	p = h
	goto d
e:
	i = l2
	goto f
g:
	m.StepsLeft = c
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	h = d
	goto b
i:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(l)
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w == -124 {
		o = l
		goto l
	}
	goto a
j:
	n = -124
	goto k
}
func Fn16031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c <= 0 {
		goto a
	}
b:
	return
a:
	switch l2 + 1 {
	case 0:
		goto c
	default:
	case 17:
		goto d
	case 18:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (l3^b)&l1 ^ b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e & (l1 ^ -1)
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d | l1
	return
}
func Fn16112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, h, x, l, O, i, P, n, o, Q, e, y, p, z, R int32
	var q, j, r, A, B, C, d, S, D, s, T, f, U, t, u, E int32
	var F, v, G, w, H, I, J, K, L, g, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if x&1 != 0 {
		goto b
	}
	l = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k < l {
		goto c
	}
	i = k >> 5
d:
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = base.I32_extend16_s(x)
	if n&2 != 0 {
		goto e
	}
	o = P
f:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 0 {
		goto g
	}
	e = n >> 5
h:
	y = 0
	if y < e {
		goto i
	}
	p = y
j:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if z&1 != 0 {
		g = 255
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = base.I32_extend16_s(z)
	if q < 0 {
		goto k
	}
	j = q >> 5
l:
	if l < j {
		goto m
	}
	r = j
n:
	A = j - r
	if i < A {
		goto o
	}
	B = A
p:
	C = 0
	if C <= i {
		goto q
	}
	d = C
r:
	if o == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = e >> 31 & e << 1
	s = o + D
	if p < 0 {
		goto t
	}
	f = p
u:
	U = base.B2i32(d < f)
	t = base.B2i32(f < d) - U
	if d < f {
		goto v
	}
	u = f
w:
	if u <= 0 {
		g = t
		goto a
	}
	if q&2 != 0 {
		goto x
	}
	E = S
y:
	F = r<<1 + E
	if F == s {
		g = t
		goto a
	}
	v = F
	G = u + 1
	w = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if H == I {
		goto A
	}
	g = int32(uint32(H-I)>>15) | 1
a:
	N = base.I32_extend8_s(g)
B:
	m.StepsLeft = b
	return N
b:
	m.StepsLeft = b
	return (k ^ -1) & 1
c:
	i = O
	goto d
e:
	o = h + 6
	goto f
g:
	e = Q
	goto h
i:
	p = e
	goto j
k:
	j = R
	goto l
m:
	r = l
	goto n
o:
	B = i
	goto p
q:
	d = B
	goto r
s:
	N = base.I32_extend8_s(base.B2i32(d != 0))
	goto B
t:
	m.StepsLeft = b - 1
	T = Fn15534(m, s+D)
	a = m.M
	b = m.StepsLeft
	f = T
	goto u
v:
	u = d
	goto w
x:
	E = c + 6
	goto y
A:
	J = 2
	K = 1
	L = G - K
	if K < L {
		v = v + J
		G = L
		w = w + J
		goto z
	}
	g = t
	goto a
}
func Fn16120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, l, b, c, h, e, f, i, j, k, n int32
	g = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	if g < l2 {
		goto a
	}
	c = g
b:
	h = 0
	if h < l1 {
		goto c
	}
	e = h
d:
	if 1114111 <= e {
		goto e
	}
	f = e
f:
	if uint32(f) <= uint32(c) {
		goto g
	}
h:
	m.G0 = b + 16
	m.StepsLeft = a
	return l0
a:
	c = l2
	goto b
c:
	e = l1
	goto d
e:
	f = 1114111
	goto f
g:
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = 1114112
	*(*int32)(unsafe.Add(d, uint32(b)+4)) = f
	i = 1114111
	if uint32(i) <= uint32(c) {
		goto i
	}
	j = c
j:
	*(*int32)(unsafe.Add(d, uint32(b)+8)) = j + 1
	k = 2
	m.StepsLeft = a - 1
	Fn16114(m, l0, b+4, k, k)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto k
	}
	goto h
i:
	j = i
	goto j
k:
	m.StepsLeft = a
	return 0
}
func Fn16200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, n, h, o, i, c, p, d, j, q, k, r, s, l, t int32
	var e int32
	f = 0
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g&1 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
		m.StepsLeft = b
		return n & 1
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if h&1 != 0 {
		e = f
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		i = base.I32_extend16_s(g)
		if i < 0 {
			c = o
		} else {
			c = i >> 5
		}
		p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		d = base.I32_extend16_s(h)
		if d < 0 {
			j = p
		} else {
			j = d >> 5
		}
		if c != j {
			e = f
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if d&2 != 0 {
				k = l0 + 10
			} else {
				k = q
			}
			r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
			if s&2 != 0 {
				l = l1 + 6
			} else {
				l = r
			}
			m.StepsLeft = b - 1
			t = Fn23700(m, l, k, c<<1)
			a = m.M
			b = m.StepsLeft
			e = base.B2i32(base.B2i32(t == 0) != 0)
		}
	}
	m.StepsLeft = b
	return e
}
func Fn16235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, d, p, q, r, s, t int32
	var u, v, w, x, y, z, e int32
	_, _ = s, y
	f = m.G0
	c = f - 208
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+24))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+40))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn15940(m, c+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+48))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+28))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, n, l2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn15938(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = w
c:
	m.G0 = c + 208
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	e = 0
	goto c
}
func Fn16252(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, e, j, k, f, l, n, g int32
	_, _, _ = h, j, l
	c = -144
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[97])))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[98])))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[99])))
	if f != 0 {
		goto g
	}
h:
	g = c + 12
	if g != 0 {
		c = g
		goto b
	}
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	h = m.T0[d].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[97]))) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	j = m.T0[e].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[98]))) = 0
	goto f
g:
	m.StepsLeft = a - 1
	l = m.T0[f].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[99]))) = 0
	goto h
}
func Fn16260(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, f, d, e, k, l, n, o, g int32
	c = *(*int32)(unsafe.Add(a, _consts[97]))
	if c != 0 {
		goto c
	}
d:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = f
	*(*int32)(unsafe.Add(a, _consts[97])) = f
	d = *(*int32)(unsafe.Add(a, _consts[98]))
	if d != 0 {
		goto e
	}
f:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = g
	*(*int32)(unsafe.Add(a, _consts[98])) = g
	m.StepsLeft = b
	return 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto g
	}
b:
	m.StepsLeft = b - 1
	Fn15508(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, c, f, d, j, g, h, k, l, n, o int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if i <= 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c < 0 {
		goto d
	}
	g = c >> 5
e:
	h = d + g<<1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+80))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, h, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	m.StepsLeft = a
	return base.B2i32(n == h)
b:
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if e&17 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	goto c
g:
	c = base.I32_extend16_s(e)
	if c&2 != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if f != 0 {
		d = f
		goto a
	}
	goto h
i:
	d = l1 + 6
	goto a
d:
	g = j
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn16279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, d, f, c, i, g, j, k, l, n int32
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	if h <= 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d < 0 {
		goto d
	}
	g = d >> 5
e:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+80))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, c+g<<1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	m.StepsLeft = a
	return (l - c) >> 1
b:
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if e&17 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	goto c
g:
	d = base.I32_extend16_s(e)
	if d&2 != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if f != 0 {
		c = f
		goto a
	}
	goto h
i:
	c = l1 + 6
	goto a
d:
	g = i
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn16368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, n, o, p, d, q, e, f, r, s int32
	var t int32
	_ = r
	g = m.G0
	c = g - 16
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+204)))
	if h&1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return l1
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+36))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(n)
	m.StepsLeft = a - 1
	o = Fn15588(m, k, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	e = int32(*(*int16)(unsafe.Add(b, uint32(l0)+204)))
	if e < d {
		goto d
	}
	f = e >> 5
e:
	m.StepsLeft = a - 1
	r = Fn15645(m, o, l0+200, d, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = q
	goto e
}
func Fn16380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p int32
	_ = g
	m.StepsLeft = b - 1
	c = Fn15493(m, 144)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l4
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c))) = 43452960
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l3
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 43492176
	m.StepsLeft = b - 1
	g = Fn16230(m, l2, c+76)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, l5)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return k
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, b, g, h, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if c == f {
		return -1
	}
	d = c - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = d
	b = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if base.B2i32(d == f)|base.B2i32(b&64512 != 56320) != 0 {
		e = b
	} else {
		g = c - 4
		h = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
		if h&64512 != 55296 {
			e = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+380)) = g
			e = b + h<<10 - 56613888
		}
	}
	return e
}
func Fn16465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d, g, h, i, j, k, l, n, o, p int32
	f = m.G0
	c = f - 112
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	e = l0 + 80
	m.StepsLeft = a - 1
	d = Fn16435(m, c+12, c+8, e)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	m.StepsLeft = a - 1
	i = Fn16437(m, d, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn16436(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.G0 = c + 112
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
	k = *(*int32)(unsafe.Add(b, uint32(d)+92))
	m.StepsLeft = a - 1
	Fn16467(m, l0, l1, d+24, l2, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn16437(m, d, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn16494(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if g != 3 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+408)))
	if c < 0 {
		d = h
	} else {
		d = c >> 5
	}
	if uint32(d) <= uint32(b) {
		return 65535
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	if c&2 != 0 {
		e = l0 + 410
	} else {
		e = i
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1+e))))
	if f&64512 == 56320 {
		*(*int32)(unsafe.Add(a, uint32(l0)+380)) = b + 1
	} else {
	}
	return f
}
func Fn16544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, n, h, o, i, c, p, d, j, q, k, r, s, l, t int32
	var e int32
	f = 0
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if g&1 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		m.StepsLeft = b
		return n & 1
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h&1 != 0 {
		e = f
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		i = base.I32_extend16_s(g)
		if i < 0 {
			c = o
		} else {
			c = i >> 5
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		d = base.I32_extend16_s(h)
		if d < 0 {
			j = p
		} else {
			j = d >> 5
		}
		if c != j {
			e = f
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			if d&2 != 0 {
				k = l1 + 6
			} else {
				k = q
			}
			r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
			if s&2 != 0 {
				l = l0 + 6
			} else {
				l = r
			}
			m.StepsLeft = b - 1
			t = Fn23700(m, l, k, c<<1)
			a = m.M
			b = m.StepsLeft
			e = base.B2i32(base.B2i32(t == 0) != 0)
		}
	}
	m.StepsLeft = b
	return e
}
func Fn16607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, f, d, i, g, j, e int32
	h = m.G0
	c = h - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f < 0)|base.B2i32(uint32(l1) < uint32(f)) != 0 {
		e = 1
	} else {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l3))) = d
		i = *(*int32)(unsafe.Add(a, uint32(l2)))
		m.StepsLeft = b - 1
		Fn15582(m, d, d, c+12, l0, i, -1, l3)
		a = m.M
		b = m.StepsLeft
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if base.B2i32(g != 15)&base.B2i32(0 < g) != 0 {
			e = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(l3))) = 0
			j = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(l2))) = j
			e = 1
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn16649(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, f, c, d, i, g, j int32
	e = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a - 1
	Fn16610(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l0 <= 0 {
		goto b
	}
	f = l0
c:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = f
	m.StepsLeft = a - 1
	c = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto d
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(j)
	*(*int32)(unsafe.Add(b, uint32(e))) = d
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	f = 7
	goto c
d:
	base.MemoryCopy(m, g, l1, c)
	goto e
}
func Fn16657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, c, l, g, n, h, d, o, i, p, j, e, q, r, s int32
	var t int32
	f = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if l == 6 {
		goto c
	}
	h = l1
	d = f
d:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if o == 6 {
		goto e
	}
	j = l2
	e = f
f:
	m.StepsLeft = a - 1
	q = Fn4752(m, h, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	if d != 0 {
		goto g
	}
h:
	if e != 0 {
		goto i
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	g = Fn16652(m, l1, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		h = g
		d = g
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn16652(m, l2, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = i
	e = i
	goto f
g:
	m.StepsLeft = a - 1
	Fn4698(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4698(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16730(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, e, n, o, p, f, q, g, r, s, h, t, c int32
	var i int32
	_ = l
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= d {
		goto d
	}
	c = d
e:
	if c != 0 {
		goto f
	}
	i = 0
g:
	m.StepsLeft = b
	return i
d:
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	if k == 2 {
		goto b
	}
	l = 46121728
	e = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if n == e {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, _consts[103]))
	if p == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	if q != 1 {
		g = e
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = *(*int32)(unsafe.Add(a, _consts[105]))
	c = t
	goto e
b:
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	if h <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto a
k:
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16728(m, 8791886, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[104])) = s
	*(*int32)(unsafe.Add(a, _consts[103])) = 2
	goto a
h:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(o)
	goto i
c:
	goto k
j:
	f = 1
	*(*int32)(unsafe.Add(a, _consts[103])) = f
	g = f
	goto c
l:
	m.StepsLeft = b
	return 0
f:
	i = c + 4
	goto g
}
func Fn16750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, e, j, k, l, n, f, o, p, q, c, r int32
	if l1 <= 4095 {
		goto c
	}
	if uint32(l1) <= 4122 {
		goto d
	}
	if l1 != 8192 {
		goto e
	}
	if uint32(l0) <= 55295 {
		goto f
	}
	if uint32(l0) <= 65535 {
		goto g
	}
	if 1114111 < uint32(l0) {
		c = 4876
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[109]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+p<<1)+uint32(_consts[110]))))
	c = l0&31 + q<<2
a:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[110]))))
	m.StepsLeft = a
	return int32(1) << (uint(r&31) % 32)
c:
	if 75 < uint32(l1) {
		goto h
	}
	d = l1 * 12
	g = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[107])))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d+43706416, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a
	return h
h:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
d:
	e = l1 * 20
	j = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[108])))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, e+43625408, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return k
e:
	m.StepsLeft = a
	return 0
f:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[110]))))
	c = l0&31 + n<<2
	goto a
g:
	if uint32(l0) < 56320 {
		goto i
	}
	f = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+f)+uint32(_consts[110]))))
	c = l0&31 + o<<2
	goto a
i:
	f = 640
	goto j
}
func Fn16837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, p, f, q, r, s, d, t, u, g, v, w, h, i int32
	var e, j, k, l, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	c = b + 12
	if c != 0 {
		if uint32(l0) <= 55295 {
			p = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[111]))))
			d = l0&31 + p<<2
		} else {
			if uint32(l0) <= 65535 {
				if uint32(l0) < 56320 {
					f = 640
				} else {
					f = 0
				}
				q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+f)+uint32(_consts[111]))))
				d = l0&31 + q<<2
			} else {
				if 1114111 < uint32(l0) {
					d = 5364
				} else {
					r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[112]))))
					s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+r<<1)+uint32(_consts[111]))))
					d = l0&31 + s<<2
				}
			}
		}
		t = 0
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(t)
		u = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[111]))))
		g = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[113])))
		v = int32(uint32(g) >> 26)
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
		w = int32(uint32(g)>>24) & 3
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(w)
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if (h|base.I32_rotr(h, int32(24)))&16711935 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = 16711935
		j = 8
		k = 24
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = base.B2i32(uint32(base.I32_rotr(i&e, j)|base.I32_rotr(i, k)&e) <= uint32(base.I32_rotr(l&e, j)|base.I32_rotr(l, k)&e))
	} else {
		n = 0
	}
	m.G0 = b + 16
	return n
}
func Fn17041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, i, c, h, q, r, j, s, t, u, k, d, f, v, l, n int32
	var w, x, y, z, e, g, o, A int32
	_ = t
	p = m.G0
	i = 16
	c = p - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = l1 + i
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[114])))
	m.StepsLeft = b - 1
	j = Fn16848(m, h, q, r, c+12, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	k = 8
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	f = *(*int32)(unsafe.Add(a, uint32(c+k)))
	if f == 0 {
		goto f
	}
	l = -1
	n = base.B2i32(d == l)
	if n&0|base.B2i32(d < l) != 0 {
		goto b
	}
	if n|0 != 0 {
		goto g
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f+d<<1))))
	if w != 0 {
		goto b
	}
	e = d
	g = 8
c:
	if e <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	o = g | -32
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	t = Fn15595(m, l0, h, 3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
f:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	goto d
g:
	if d != -1 {
		e = d
		g = 8
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn15534(m, f)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	e = y
	g = z
	goto c
b:
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
h:
	o = g&31 | e<<5
	goto i
}
func Fn17173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, g, h, i, c, j, k, l, n, o int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < f {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 0 < d {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn15493(m, 136)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn17174(m, e, i, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k <= 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < h {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 7
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
}
func Fn17236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, i, g, j, k, l, n, e, o, h, p, q, r, s, c int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	switch f - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
e:
	m.StepsLeft = a
	return l0
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	goto e
d:
	e = 0
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if o == e {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn15493(m, 84)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if h == 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	r = Fn16680(m, h, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
	goto a
c:
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if i == d {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn15493(m, 2848)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	l = Fn16865(m, g, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn17268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var t, u, b int32
	c = 0
	if l0 == l1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(f-d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h != k {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != n {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if e != o {
		b = c
		goto a
	}
	if e != 0 {
		goto d
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != s {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = base.B2i32(t == u)
a:
	return b
c:
	return 1
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p != q {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn17304(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, c int32
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	Fn15495(m, d)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	Fn15495(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	Fn15495(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
	j = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	Fn15495(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
	l = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	Fn15495(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = 0
		*(*int32)(unsafe.Add(a, _consts[120])) = c
		*(*int32)(unsafe.Add(a, _consts[119])) = c
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn17325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, d, v, e, n, c, w, x, f, g, h, o, p, q, i, r int32
	var j, s, k int32
	var t, u int64
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 5
	k = 0
a:
	m.StepsLeft = a
	return k
c:
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	u = int64(uint64(t) >> 32)
	d = base.I32_wrap_i64(u)
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = v
	n = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	w = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if d == w {
		goto f
	}
g:
	s = n - 1
	if s != 0 {
		e = e + 4
		n = s
		goto e
	}
	goto d
f:
	if u == 0 {
		k = c
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = 0
	if d == f {
		j = f
		goto b
	}
	g = x
	h = base.I32_wrap_i64(t)
	o = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if p == q {
		goto i
	}
	j = p - q
b:
	if j == 0 {
		k = c
		goto a
	}
	goto g
i:
	i = 1
	r = o - i
	if r != 0 {
		g = g + i
		h = h + i
		o = r
		goto h
	}
	j = f
	goto b
}
func Fn17331(m *base.Module, l0 int32, l1 int32) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, h, a, e, i, f, j int32
	var g int64
	var k float64
	d = 0
	h = m.G0
	a = h - 48
	m.G0 = a
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	*(*uint16)(unsafe.Add(b, uint32(a)+40)) = uint16(d)
	e = 9059171
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = c - 1
	k = Fn16911(m, a+8, i, f, a+4)
	b = m.M
	c = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if j != f {
		*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	} else {
	}
	m.G0 = a + 48
	m.StepsLeft = c
	return k
}
func Fn17355(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, g, h, c, i, l, d, n, o, p, q, e, j, r, s int32
	var t int32
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43719508
	m.StepsLeft = a - 1
	Fn17356(m, l0+52)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 < g {
		goto c
	}
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if r != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
c:
	h = g
	c = f
	i = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l+c)))
	if d != 0 {
		goto g
	}
	e = h
h:
	j = i + 1
	if j < e {
		h = e
		c = c + 4
		i = j
		goto f
	}
	goto d
g:
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = q
	goto h
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn15495(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17357(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, g, h, c, i, l, d, n, o, p, q, e, j, r, s int32
	var t, u int32
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43719508
	m.StepsLeft = a - 1
	Fn17356(m, l0+52)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 < g {
		goto c
	}
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if r != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn15508(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	h = g
	c = f
	i = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l+c)))
	if d != 0 {
		goto g
	}
	e = h
h:
	j = i + 1
	if j < e {
		h = e
		c = c + 4
		i = j
		goto f
	}
	goto d
g:
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = q
	goto h
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn15495(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17373(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, i, j, k, e, l, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g == 1 {
		goto d
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	if c == -1 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if i != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j+k-1 <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l < e {
		goto f
	}
g:
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = b - 1
	Fn16925(m, l1, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
e:
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h < d {
		goto i
	}
j:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = e
	goto g
h:
	m.StepsLeft = b
	return
}
func Fn17419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43721004
	m.StepsLeft = a - 1
	Fn15590(m, l1)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1 - -64)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1+128)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1+192)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1+256)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1+320)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1+384)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1+448)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1+512)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1+576)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15590(m, l1+640)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn17426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, e, s, f, g, h, c, t, i, j, k, u, l, n, o, d int32
	var v, p, q, y, z, A, B, w, r int32
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch x - 100 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 12:
		goto g
	}
a:
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < B {
		r = 5
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn17034(m, l0)
	b = m.M
	a = m.StepsLeft
	if 0 <= w {
		r = w
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	r = 5
b:
	m.StepsLeft = a
	return r
g:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if y != 101 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if z != 114 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 9
f:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0+1))))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if base.B2i32(k == 0)|base.B2i32(k != u) != 0 {
		p = k
		q = u
		goto c
	}
	l = l0 + 2
	n = 8548374
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if d == 0 {
		p = d
		q = o
		goto c
	}
	v = 1
	if d == o {
		l = l + v
		n = n + v
		goto h
	}
	p = d
	q = o
c:
	if p-q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 10
e:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0+1))))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[122])))
	if base.B2i32(e == 0)|base.B2i32(e != s) != 0 {
		i = e
		j = s
		goto d
	}
	f = l0 + 2
	g = 8610616
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if c == 0 {
		i = c
		j = h
		goto d
	}
	t = 1
	if c == h {
		f = f + t
		g = g + t
		goto i
	}
	i = c
	j = h
d:
	if i-j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 8
}
func Fn17495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, n, d, o, p, q, r, e, s, h, i, j, k, l int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(c) < uint32(n) {
		goto a
	}
	h = 0
	if l1 == h {
		l = f
		goto b
	}
	i = h
	j = f
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	k = i
d:
	l = k
b:
	m.StepsLeft = b
	return l
a:
	d = 1
	o = c + d
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	q = *(*int32)(unsafe.Add(a, _consts[125]))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q+c<<(uint(d)%32)))))
	e = p + r<<(uint(d)%32)
	if l1 == 0 {
		k = e
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	i = e
	j = s
	goto c
}
func Fn17520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, d, l, n, e, f, g, h, q, c, i, o, p, r, s, j int32
	_ = q
	k = 65534
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		j = k
	} else {
		l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		n = 0
		if d != 1 {
			e = n
			f = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = int32(uint32(e+f) >> 1)
				h = *(*int32)(unsafe.Add(b, uint32(l+g<<3)))
				q = base.B2i32(uint32(l1) < uint32(h))
				if uint32(l1) < uint32(h) {
					c = e
				} else {
					c = g
				}
				if uint32(l1) < uint32(h) {
					i = g
				} else {
					i = f
				}
				if uint32(c) < uint32(i-1) {
					e = c
					f = i
					continue
				}
				break
				break
			}
			o = c
		} else {
			o = n
		}
		p = l + o<<3
		r = *(*int32)(unsafe.Add(b, uint32(p)))
		if l1 != r {
			j = k
		} else {
			s = *(*int32)(unsafe.Add(b, uint32(p)+4))
			j = s
		}
	}
	m.StepsLeft = a
	return j
}
func Fn17873(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, e, h, f, d, g, i, j, k, l, o int32
	n = m.G0
	c = n - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if e != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	h = 1
	if uint32(l1) <= uint32(h) {
		goto c
	}
	f = l1
d:
	d = f
	g = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 1 {
		goto f
	}
	i = 10
	j = base.I32_div_s(d, i)
	if d == j*i {
		d = j
		g = g + 1
		goto e
	}
	k = 0
	l = f
g:
	*(*int32)(unsafe.Add(b, uint32(e)+108)) = l
	*(*int32)(unsafe.Add(b, uint32(e)+72)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn17829(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	goto b
c:
	f = h
	goto d
f:
	k = g
	l = 1
	goto g
h:
	m.StepsLeft = a
	return
}
func Fn18049(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, h, i, j, k, g, d, l, n, o, f, p, q, r, s int32
	var t int32
	_ = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != c {
		goto c
	}
	d = e
d:
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if f != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	m.StepsLeft = b - 1
	s = Fn15607(m, l0+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return l0
c:
	if c != 0 {
		goto h
	}
	g = e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	d = g
	goto d
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		g = k
		goto i
	}
a:
	m.StepsLeft = b
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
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
	goto b
	goto b
}
func Fn18083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b int32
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
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		if k != l {
			b = c
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			if n != o {
				b = c
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				if p != q {
					b = c
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
					if r != s {
						b = c
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
						b = base.B2i32(t == u)
					}
				}
			}
		}
	}
	return b
}
func Fn18096(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= d {
		c = 65535
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		b = int32(*(*uint16)(unsafe.Add(a, uint32(f+d<<1))))
		if b&64512 != 55296 {
			c = b
		} else {
			g = d + 1
			if g == e {
				c = b
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1))))
				if h&64512 != 56320 {
					c = b
				} else {
					c = b<<10 + h - 56613888
				}
			}
		}
	}
	return c
}
func Fn18104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, b, c, e, f, d, g int32
	switch l2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = h
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e <= c {
		goto f
	}
	d = e
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	g = d
h:
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	c = b
	goto e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = k + l1
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = j + l1
	goto a
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = i + l1
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c <= f {
		g = c
		goto h
	}
	d = f
	goto g
}
func Fn18126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, e, j, k, l int32
	var n int64
	m.StepsLeft = a - 1
	c = Fn18127(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < g {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	n = m.T0[i].(func(*base.Module, int32) int64)(m, l1)
	b = m.M
	a = m.StepsLeft
	d = base.I32_wrap_i64(n) + 1
	m.StepsLeft = a - 1
	e = Fn15493(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = e
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l | 32
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	m.StepsLeft = a
	return c
d:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	base.MemoryCopy(m, e, k, d)
	goto e
}
func Fn18175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, d, k, l, n, o int32
	_ = k
	e = *(*int32)(unsafe.Add(b, uint32(l3)))
	if e <= 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	g = Fn15723(m, f, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn15493(m, 72)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 0
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+8)) = uint16(j)
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 11519572
	d = c + 4
	m.StepsLeft = a - 1
	k = Fn15613(m, d, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = l2
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn15725(m, n, d, c, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 66054
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	m.StepsLeft = a
	return
}
func Fn18246(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, f, b, i, j, g, k, l, n, o, p, q, r int32
	var e int64
	_ = q
	h = m.G0
	d = h - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto c
	}
	g = f
d:
	m.StepsLeft = c - 1
	k = Fn16092(m, g, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = c - 1
	n = Fn16750(m, l1, 4106)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	q = Fn16833(m, p, 4106, n, d+12)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	b = Fn15493(m, 152)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(b))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	g = b
	goto d
a:
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto b
}
func Fn18329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, c, i, j, e, k, l, n, o, p, q, r, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	if g <= 0 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	d = Fn15493(m, 64)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn15601(m, d, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if j <= 0 {
		goto f
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn15764(m, e, c, 11626, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	f = base.B2i32(r <= 0)
	goto d
f:
	e = l0 + 4
	m.StepsLeft = a - 1
	k = Fn15761(m, e, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		goto g
	}
	goto b
	goto b
}
func Fn18374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f <= 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	if 1114112 <= uint32(l1) {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 30
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	d = Fn18373(m, c, l1, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	if d < 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[127])))
	e = 2
	*(*int32)(unsafe.Add(b, uint32(i+d<<(uint(e)%32)+l1&31<<(uint(e)%32)))) = l2
	goto b
d:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[126]))))
	if g == 0 {
		goto f
	}
	goto e
g:
	m.StepsLeft = a
	return
h:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	m.StepsLeft = a
	return
}
func Fn18434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, e, p, q, g, r, s, t, c, u, v, I, J, K, w int32
	var L, N, O, P, Q, h, i, x, y, f, z, A, R, S, B, C int32
	var j, D, T, E, k, U, V, W, l, X, n, Y, F, Z, aa, G int32
	var ab, ac, o int32
	_, _, _ = Y, Z, ab
	d = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 2
	g = base.I32_div_s(p, q)
	if p < q {
		j = d
		goto b
	}
	r = 3
	s = g & r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(g-1) {
		goto d
	}
	x = d
	y = d
e:
	f = t + y<<3
	z = x
	A = s
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	B = R + z - S
	C = A - 1
	if C != 0 {
		f = f + 8
		z = B
		A = C
		goto f
	}
	j = B
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if D != 0 {
		goto g
	}
	E = 0
h:
	if E+j < 30 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	k = Fn16808(m, 34, e+12)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < V {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = base.I32_div_s(W, int32(2))
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = base.I32_div_s(X, int32(2))
	Y = base.B2i32(n < l)
	if n < l {
		goto k
	}
	F = l0
l:
	m.StepsLeft = b - 1
	Z = Fn16115(m, l1, F)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if n < l {
		goto m
	}
	G = k
n:
	m.StepsLeft = b - 1
	ab = Fn16115(m, l1, G)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = l1
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
d:
	c = t
	u = d
	v = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+28)))
	J = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = 4
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	N = *(*int32)(unsafe.Add(a, uint32(c+24)))
	O = *(*int32)(unsafe.Add(a, uint32(c+16)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = I + (J + (K + (L + u))) - (N + (O + (P + Q)))
	i = v + w
	if g&1073741820 != i {
		c = c + 32
		u = h
		v = i
		goto o
	}
	if s == 0 {
		j = h
		goto b
	}
	x = h
	y = i
	goto e
g:
	T = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = T
	goto h
i:
	o = l0
	goto c
a:
	m.StepsLeft = b
	return 0
j:
	o = l0
	goto c
k:
	F = k
	goto l
m:
	G = l0
	goto n
}
func Fn18444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, n, h, o, i, d, p, e, j, q, k, r, s, l, t int32
	var c int32
	f = 0
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if g&1 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		c = n & 1
	} else {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		if h&1 != 0 {
			c = f
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			i = base.I32_extend16_s(g)
			if i < 0 {
				d = o
			} else {
				d = i >> 5
			}
			p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			e = base.I32_extend16_s(h)
			if e < 0 {
				j = p
			} else {
				j = e >> 5
			}
			if d != j {
				c = f
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				if e&2 != 0 {
					k = l1 + 6
				} else {
					k = q
				}
				r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
				if s&2 != 0 {
					l = l0 + 6
				} else {
					l = r
				}
				m.StepsLeft = b - 1
				t = Fn23700(m, l, k, d<<1)
				a = m.M
				b = m.StepsLeft
				c = base.B2i32(base.B2i32(t == 0) != 0)
			}
		}
	}
	m.StepsLeft = b
	return base.B2i32(c == 0)
}
func Fn18470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, e, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = s
	f = m.G0
	c = f + -64
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l1)+600))
	if g != 0 {
		goto b
	}
	u = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11519572
	m.StepsLeft = a - 1
	Fn15590(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	d = Fn15601(m, c, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+600))
	m.StepsLeft = a - 1
	i = Fn15639(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+36))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+168))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, n, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn15607(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn18492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, e, h, i, j, f, k, l, c, n, o int32
	_ = i
	m.StepsLeft = a - 1
	d = Fn15493(m, 356)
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
	e = Fn15493(m, 2848)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	f = Fn17828(m, d, e, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 43755928
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < l {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)+352))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = -2
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(n)
	m.StepsLeft = a - 1
	Fn17829(m, f, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	i = Fn16862(m, e, l0, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18605(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g float64
	var e, c, h, i, j, k, l, n, o, f, d, p, q, r, s, t int32
	var u, v int32
	if l0 != l1 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
f:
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
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto g
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, h, l, n, o, p, q, r, s, t, u, b, c, e, v int32
	var i, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, d, j, Q, R, S, T, f int32
	g = 0
	if l0 == l1 {
		return 1
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	l = *(*int32)(unsafe.Add(a, uint32(k-h)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o-h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if n != q {
		f = g
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		s = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		if r != s {
			f = g
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			u = *(*int32)(unsafe.Add(a, uint32(l1)+72))
			if t != u {
				f = g
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
				c = *(*int32)(unsafe.Add(a, uint32(l1)+76))
				e = 0
				if b == c {
					j = 1
				} else {
					v = *(*int32)(unsafe.Add(a, uint32(b)))
					i = 4
					w = *(*int32)(unsafe.Add(a, uint32(v-i)))
					x = *(*int32)(unsafe.Add(a, uint32(w)+4))
					y = *(*int32)(unsafe.Add(a, uint32(c)))
					z = *(*int32)(unsafe.Add(a, uint32(y-i)))
					A = *(*int32)(unsafe.Add(a, uint32(z)+4))
					if x != A {
						d = e
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+4))
						C = *(*int32)(unsafe.Add(a, uint32(c)+4))
						if B != C {
							d = e
						} else {
							D = *(*int32)(unsafe.Add(a, uint32(b)+8))
							E = *(*int32)(unsafe.Add(a, uint32(c)+8))
							if D != E {
								d = e
							} else {
								F = *(*int32)(unsafe.Add(a, uint32(b)+12))
								G = *(*int32)(unsafe.Add(a, uint32(c)+12))
								if F != G {
									d = e
								} else {
									H = *(*int32)(unsafe.Add(a, uint32(b)+16))
									I = *(*int32)(unsafe.Add(a, uint32(c)+16))
									if H != I {
										d = e
									} else {
										J = *(*int32)(unsafe.Add(a, uint32(b)+20))
										K = *(*int32)(unsafe.Add(a, uint32(c)+20))
										if J != K {
											d = e
										} else {
											L = *(*int32)(unsafe.Add(a, uint32(b)+24))
											N = *(*int32)(unsafe.Add(a, uint32(c)+24))
											if L != N {
												d = e
											} else {
												O = *(*int32)(unsafe.Add(a, uint32(b)+28))
												P = *(*int32)(unsafe.Add(a, uint32(c)+28))
												d = base.B2i32(O == P)
											}
										}
									}
								}
							}
						}
					}
					j = d
				}
				if j == 0 {
					f = g
				} else {
					Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
					R = *(*int32)(unsafe.Add(a, uint32(l1)+80))
					if Q != R {
						f = g
					} else {
						S = *(*int32)(unsafe.Add(a, uint32(l0)+84))
						T = *(*int32)(unsafe.Add(a, uint32(l1)+84))
						f = base.B2i32(S == T)
					}
				}
			}
		}
	}
	return f
}
func Fn18655(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, e, i, j, f, k, l, n, o int32
	var p int64
	_ = i
	g = m.G0
	d = g - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn15493(m, 344)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 43762992
	e = 4
	m.StepsLeft = b - 1
	i = Fn15601(m, c+e, l0+e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 43763152
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	p = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = p
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn18651(m, c, l, n, d+12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, f, e int32
	var d int64
	m.StepsLeft = c - 1
	a = Fn18662(m, l0, l2)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+70)) = uint8(e)
	*(*uint16)(unsafe.Add(b, uint32(a)+68)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a))) = 43763520
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+79)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*uint8)(unsafe.Add(b, uint32(a)+116)) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 3600000
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 4294967297
	*(*uint8)(unsafe.Add(b, uint32(a)+100)) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = l1
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	m.StepsLeft = c
	return a
}
func Fn18715(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, p, q, e int32
	_, _ = k, p
	f = m.G0
	c = f - 80
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn15498(m, l0, 43766676, 43763772, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = 0
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+16)) = uint16(j)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 11519572
	d = c + 12
	m.StepsLeft = a - 1
	k = Fn15613(m, d, l0+4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn18712(m, d, c+76)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn15607(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = n
c:
	m.G0 = c + 80
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	e = i
	goto c
}
func Fn18756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, n, o, p, q, e, r, f, s, g int32
	var t, u int32
	_ = p
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn15590(m, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 46124892
	j = *(*int32)(unsafe.Add(a, _consts[128]))
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[128]))
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if l == 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	if o != 0 {
		goto b
	}
	p = 46120644
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = d
	*(*int32)(unsafe.Add(a, _consts[130])) = q
	*(*int32)(unsafe.Add(a, _consts[128])) = d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	e = Fn18744(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(e == f)|base.B2i32(f < s) != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	m.StepsLeft = b - 1
	Fn15600(m, l2, 1, c+8, -1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return l2
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(n)
	goto e
}
func Fn18801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, d, e, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _, _, _ = i, q, u, w
	f = m.G0
	c = f - 128
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if uint32(k) <= 31 {
		goto b
	}
c:
	m.G0 = c + 128
	m.StepsLeft = b
	return l4
a:
	m.StepsLeft = b
	return 0
b:
	d = c - -64
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	if d == e {
		goto d
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, float64, int32) int32)(m, l0, l1, l3, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
d:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	goto e
}
func Fn18817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, i, j, p, e, f, q, g, c, k, d, l, r, s, t int32
	var u, n, v, w, x, y, z, A, B, C, D int32
	_ = A
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if h < 0 {
		goto d
	}
	i = h >> 5
e:
	if i <= 0 {
		goto a
	}
	j = 0
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if e < j {
		goto f
	}
	f = e >> 5
g:
	if uint32(f) <= uint32(j) {
		d = 65535
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e&2 != 0 {
		goto h
	}
	g = q
i:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(g+0))))
	if c&63488 != 55296 {
		d = c
		goto b
	}
	if c&1024 == 0 {
		goto j
	}
	d = c
b:
	l = d
k:
	m.StepsLeft = b - 1
	r = Fn23874(m, l, 2)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+832))
	if t != 258 {
		goto l
	}
m:
	n = 46124944
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[131]))
	if w != 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if x == 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, _consts[131]))
	if z != 0 {
		goto c
	}
	A = 46120644
	B = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = n
	*(*int32)(unsafe.Add(a, _consts[132])) = B
	*(*int32)(unsafe.Add(a, _consts[131])) = n
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	m.StepsLeft = b - 1
	Fn18363(m, l2, C, l0+4, 768)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return l2
d:
	i = o
	goto e
f:
	f = p
	goto g
h:
	g = l2 + 6
	goto i
j:
	if 1 == f {
		d = c
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if k&64512 != 56320 {
		d = c
		goto b
	}
	l = c<<10 + k - 56613888
	goto k
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1)+1104)))
	if u != 1 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(y)
	goto o
p:
	m.StepsLeft = b
	return 0
}
func Fn18843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var s, c, h, t, a, e, u, v, f, w, i, x, y, z, j, g int32
	var k, A, B, C, l, D, n, o int32
	var p, q, r, E int64
	s = m.G0
	c = s - 16
	m.G0 = c
	h = 0
	t = *(*int32)(unsafe.Add(d, uint32(l8)))
	if t <= h {
		goto b
	}
	o = h
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
b:
	if l1 != 0 {
		goto d
	}
	a = 1 - l2
e:
	e = a - 1
	p = base.I64_extend_i32_s(e) * 365
	if 0 < a {
		goto f
	}
	f = 0 - a
	w = base.I32_div_u_s(f, int32(400))
	i = -1
	x = base.I32_div_u_s(f, int32(100))
	q = base.I64_extend_i32_s(1721422-int32(uint32(f)>>2)) + base.I64_extend_i32_s(w^i) + p
	r = base.I64_extend_i32_s(x ^ i)
g:
	if a&3 != 0 {
		g = 0
		goto a
	}
	y = base.I32_rem_s(a, int32(100))
	if y != 0 {
		g = 12
		goto a
	}
	z = base.I32_rem_s(a, int32(400))
	if z != 0 {
		goto h
	}
	j = 12
i:
	g = j
a:
	E = int64(*(*int16)(unsafe.Add(d, uint32(l3<<1+g<<1)+uint32(_consts[133]))))
	k = 1
	m.StepsLeft = b - 1
	Fn18844(m, l0, base.F64_add(base.F64_mul(base.F64_convert_i64_s(E+(base.I64_extend_i32_s(l4)+q-r)-2440586), float64(8.64e+07)), base.F64_convert_i32_s(l6)), k, 3, k, c+12, c+8, l8)
	d = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(d, uint32(c)+8))
	C = *(*int32)(unsafe.Add(d, uint32(c)+12))
	l = 0
	D = *(*int32)(unsafe.Add(d, uint32(l8)))
	if D <= l {
		goto k
	}
	n = l
l:
	o = n
	goto c
d:
	a = l2
	goto e
f:
	u = base.I32_div_u_s(e, int32(400))
	v = base.I32_div_u_s(e, int32(100))
	q = base.I64_extend_i32_u(u) + (p + base.I64_extend_i32_u(int32(uint32(e)>>2)+1721423))
	r = base.I64_extend_i32_u(v)
	goto g
h:
	j = 0
	goto i
j:
	m.StepsLeft = b
	return 0
k:
	n = B + C
	goto l
}
func Fn18848(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var j, a, k, f, d, l, n, o, p, g, q, r, s, t, u, e int32
	var v, w, h, x int64
	var i float64
	_ = l
	j = m.G0
	a = j - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = 0
	k = m.G0
	f = 16
	d = k - f
	m.G0 = d
	m.StepsLeft = b - 1
	l = Fn23514(m, d)
	c = m.M
	b = m.StepsLeft
	v = *(*int64)(unsafe.Add(c, uint32(d)))
	w = *(*int64)(unsafe.Add(c, uint32(d)+8))
	m.G0 = d + f
	h = 1000
	x = base.I64_div_s(w, h)
	i = base.F64_convert_i64_s(v*h + x)
	n = *(*int32)(unsafe.Add(c, uint32(l0)))
	o = *(*int32)(unsafe.Add(c, uint32(n)+24))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, i, 0, a+24, a+20, a+28)
	c = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 1
	q = *(*int32)(unsafe.Add(c, uint32(a)+20))
	if q != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn18849(m, l0, i, 0, a+8, a+4, a)
	c = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
c:
	e = 0
b:
	m.G0 = a + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(c, uint32(a)))
	u = *(*int32)(unsafe.Add(c, uint32(t)+72))
	if u != 0 {
		e = g
		goto b
	}
	goto c
	goto c
}
func Fn18961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, p, b, q, r, s, e, t, g, h, u, v, w, d, i, j int32
	var x, y, k, l, z, n, o int32
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q <= f {
		goto b
	}
	o = f
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return o
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+224))
	m.StepsLeft = c - 1
	e = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, _consts[134]))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u <= g {
		goto e
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == y {
		goto f
	}
	k = 0
g:
	l = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z <= l {
		goto h
	}
	n = l
i:
	o = n
	goto c
d:
	m.StepsLeft = c
	return 0
e:
	if 0 <= e {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(w+e<<2)))
	i = 255
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d & i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(d)>>8) & i
	if d == -2147483391 {
		goto m
	}
	j = d >> 16
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if e < v {
		goto l
	}
	goto k
m:
	j = -1
	goto n
f:
	k = x - 1
	goto g
h:
	n = k
	goto i
}
func Fn19018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, e, f, l, g, h, n, o, p int32
	var i, d int64
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < k {
		d = 0
		goto a
	}
	e = b + 8
	f = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if 1^base.B2i32(f < l1) != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = base.I64_extend_i32_s(int32(12)) * base.I64_extend_i32_s(l)
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(i)
	if uint64(i-2147483648) < 18446744069414584320 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = g + l2
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	if base.B2i32(l2 < 0)^base.B2i32(h < g) == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = 0
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	o = Fn19016(m, n, l3)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = base.I64_extend_i32_s(o)
		goto a
	}
	m.StepsLeft = c
	return 0
}
func Fn19025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l := m.M
	var b, n, o, c, d, e, f, g, h, i, j, k int32
	m.StepsLeft = a - 1
	b = Fn19199(m, l0, 19, l1)
	l = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = a
		return 0
	}
	o = *(*int32)(unsafe.Add(l, uint32(l1)))
	if o <= 0 {
		if 1397 <= b {
			c = b - 1397
			d = 67
			e = base.I32_div_u_s(c, d)
			if 32 < uint32(c-e*d) {
				f = -1
			} else {
				f = 0
			}
			j = f - e<<1
		} else {
			g = 1396 - b
			h = 67
			i = base.I32_div_u_s(g, h)
			j = i<<1 - base.B2i32(uint32(g-i*h) < 34) + 2
		}
		k = j + b + 579
	} else {
		k = 0
	}
	m.StepsLeft = a
	return k
}
func Fn19067(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, l, n, o, p int32
	var c, d, e int64
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+168))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = 12
	d = base.I64_rem_s(base.I64_extend_i32_s(h)*c+17, int64(19))
	if d < 0 {
		goto c
	}
	e = c
d:
	if e <= d {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+136))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 5 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	if !(0 < o) {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 1
		m.StepsLeft = a
		return
	}
e:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn19232(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	e = -7
	goto d
}
func Fn19094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, d, o, p, q, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < f {
		goto c
	}
	c = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c < l1 {
		goto e
	}
	m.StepsLeft = a - 1
	g = Fn19112(m, l0, c, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn19087(m, l0, base.F64_convert_i32_s(c+25), 1, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn19112(m, l0, i, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == k {
		goto f
	}
b:
	d = 0
	m.StepsLeft = a - 1
	o = Fn19087(m, l0, base.F64_convert_i32_s(c-25), d, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	if q <= 0 {
		c = o
		goto d
	}
	e = d
g:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
f:
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	if n <= 0 {
		e = 1
		goto g
	}
	goto b
	goto b
}
func Fn19095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l int32
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn19213(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn19199(m, l0, 5, l3)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < e {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn19199(m, l0, 20, l3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+224))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, f-c-2440587, c, l2, l3)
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
func Fn19116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var o, a, b, h, p, i, q, c, j, d, r, s, e, k, f, l int32
	var n int32
	o = m.G0
	a = o - 16
	m.G0 = a
	*(*int32)(unsafe.Add(g, uint32(a)+12)) = l2
	if 12 <= uint32(l2) {
		b = 12
		h = a + b
		if 0 <= l2 {
			p = base.I32_div_s(l2, b)
			c = p
		} else {
			i = 1
			q = base.I32_div_s(l2+i, b)
			c = q - i
		}
		if h != 0 {
			*(*int32)(unsafe.Add(g, uint32(h))) = l2 - b*c
		} else {
		}
		j = c + l1
	} else {
		j = l1
	}
	d = j + 78
	if d&3 != 0 {
		e = 0
	} else {
		r = base.I32_rem_s(d, int32(100))
		if r != 0 {
			e = 1
		} else {
			s = base.I32_rem_s(d, int32(400))
			e = base.B2i32(s == 0)
		}
	}
	k = *(*int32)(unsafe.Add(g, uint32(a)+12))
	m.G0 = a + 16
	if uint32(k-1) < 5 {
		f = 31
	} else {
		f = 30
	}
	if k != 0 {
		l = f
	} else {
		l = 31
	}
	if e != 0 {
		n = l
	} else {
		n = f
	}
	return n
}
func Fn19128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, i, j, p, q, r, s int32
	var k, b, l, t, n, u, o int64
	if 0 <= l2 {
		d = 13
		e = base.I32_div_u_s(l2, d)
		j = l2 - e*d
		k = base.I64_extend_i32_u(e)
	} else {
		f = -1
		g = l2 ^ f
		h = 13
		i = base.I32_div_u_s(g, h)
		j = i*h - g + 12
		k = base.I64_extend_i32_s(i ^ f)
	}
	b = k + base.I64_extend_i32_s(l1)
	p = *(*int32)(unsafe.Add(c, uint32(l0)))
	q = *(*int32)(unsafe.Add(c, uint32(p)+224))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = a
		return 0
	}
	l = 4
	if 0 <= b {
		t = base.I64_div_s(b, l)
		o = t
	} else {
		n = 1
		u = base.I64_div_s(b+n, l)
		o = u - n
	}
	m.StepsLeft = a
	return base.I64_extend_i32_u(j*30) + b*365 + base.I64_extend_i32_s(r) + o - 1
}
func Fn19309(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, h, i, j, d, g, k, l, c, n, o int32
	_ = n
	e = 0
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if l1|base.B2i32(f&1 == e) == e {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if h&1 != 0 {
			i = 2
			*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
		} else {
		}
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = base.I32_extend16_s(f)
		if d < 0 {
			g = j
		} else {
			g = d >> 5
		}
		if uint32(g) <= uint32(l1) {
		} else {
			if l1 <= 1023 {
				k = d&31 | l1<<5
				*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
				l = d | 65504
				*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l)
			}
		}
	}
	c = 0
	m.StepsLeft = b - 1
	n = Fn15604(m, l0, c, c, c, c, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn19365(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, j, e, k, l, n, f, o, p, q, r, g int32
	c = *(*int32)(unsafe.Add(b, _consts[135]))
	if c != 0 {
		goto c
	}
d:
	g = 0
	*(*int32)(unsafe.Add(b, _consts[136])) = g
	*(*int32)(unsafe.Add(b, _consts[135])) = g
	m.StepsLeft = a
	return 1
c:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn15508(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	h = Fn16079(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	k = Fn16079(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn16079(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19452(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, e, j, f, g, h, k, l, n, o, p, q, r, s, d int32
	i = m.G0
	c = i - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
d:
	g = 0
	h = c + 12
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+112))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = g
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+112))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = base.B2i32(r != 0)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(e)+240)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if j != 0 {
		goto d
	}
	d = f
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn19521(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, e, b, h, i, j, f, k, l, n, o, p int32
	d = 0
	g = m.G0
	e = 16
	b = g - e
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	j = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if i == 8 {
		f = l0 + e
	} else {
		f = d
	}
	m.StepsLeft = c - 1
	k = Fn729(m, h, f, 8849953, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = c
		return
	}
	if k != -1 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		o = *(*int32)(unsafe.Add(a, uint32(n)))
		p = *(*int32)(unsafe.Add(a, uint32(o-28)))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = p
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn19540(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, d, e, l, f, c, n, o, p, q, r, s int32
	var t, u, v int32
	m.StepsLeft = a - 1
	Fn16610(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if h != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	e = d - 16
	m.StepsLeft = a - 1
	Fn16610(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	c = d - 12
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+32))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, f, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[138])) = q
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	if 0 < r {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	j = *(*int32)(unsafe.Add(b, uint32(i)+24))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn16618(m, e, 8582430)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn19573(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, k, l, d, n, o, e, p, q, f, r, g, s int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, _consts[139]))
	j = *(*int32)(unsafe.Add(b, uint32(i)+252))
	m.StepsLeft = a - 1
	c = m.T0[j].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4415(m, c, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if d != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn4521(m, g, 8689486, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
b:
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+48))
	m.StepsLeft = a - 1
	e = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(b, uint32(c-4))) = uint8(q)
	if e != 0 {
		*(*int32)(unsafe.Add(b, uint32(c-8))) = e
		m.StepsLeft = a
		return c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8689457, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
}
func Fn19711(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, e, k, l, n, o, f, p, q, r int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn15830(m, h, i, j, c+12)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if n == 1 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn19705(m, l0+88, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	if e == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o
g:
	m.StepsLeft = b - 1
	p = Fn5039(m, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	goto e
f:
	f = 0
	goto g
}
func Fn19741(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, l, d, n, o, p, q, e, j, r, k, s int32
	var t, u int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43798192
	f = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if f != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+76)) = 0
	m.StepsLeft = a - 1
	t = Fn19935(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return t
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if 0 < g {
		goto d
	}
	k = f
e:
	m.StepsLeft = a - 1
	Fn15495(m, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	c = 0
	h = g
	i = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	d = *(*int32)(unsafe.Add(b, uint32(l+c)))
	if d != 0 {
		goto g
	}
	e = h
h:
	j = i + 1
	if j < e {
		c = c + 4
		h = e
		i = j
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	k = r
	goto e
g:
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(b, uint32(l0)+80))
		e = q
		goto h
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn19747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, d, c, l, n, o, f, h, p, i, q, r, s, t, u int32
	var v, j, w, x, y int32
	var g int64
	_, _, _ = l, u, x
	e = 0
	k = m.G0
	d = k - 160
	m.G0 = d
	c = d + 8
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(c))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 60
	m.StepsLeft = b - 1
	l = Fn16108(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < o {
		goto c
	}
b:
	m.StepsLeft = b - 1
	x = Fn16079(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = d + 160
		m.StepsLeft = b
		return l1
	}
a:
	m.StepsLeft = b
	return 0
c:
	f = e
	h = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = *(*int32)(unsafe.Add(a, uint32(p+f)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+64))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, i, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn16103(m, l1, s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = h + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if j < w {
		f = f + 4
		h = j
		goto d
	}
	goto b
	goto b
}
func Fn19795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, g, i, j, k, l, n, f, o, p, q, r, s int32
	var t int32
	_ = s
	d = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e < d {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e == g {
		f = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32, int32))(m, l1, e, g, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	f = l - n
a:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2, l3, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.G0 = c - -64
		m.StepsLeft = b
		return f
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn19796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, g, i, j, k, l, n, f, o, p, q, r, s int32
	var t int32
	_ = s
	d = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e < d {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e == g {
		f = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32, int32))(m, l1, e, g, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = l - n
a:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2, l3, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.G0 = c - -64
		m.StepsLeft = b
		return f
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn19797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, d, f, k, l, n, o, p, q int32
	_ = n
	g = m.G0
	c = g - 16
	m.G0 = c
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if e&1 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = base.I32_extend16_s(e)
	if d < 0 {
		goto d
	}
	f = d >> 5
e:
	if f == 0 {
		goto a
	}
	k = d & 30
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(k)
a:
	l = 36
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(l)
	m.StepsLeft = a - 1
	n = Fn15588(m, l1, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn15663(m, l1, p, 10, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return l1
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if h&1 != 0 {
		goto f
	}
g:
	goto a
f:
	i = 2
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(i)
	goto g
d:
	f = j
	goto e
b:
	m.StepsLeft = a
	return 0
}
func Fn19798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, d, f, k, l, n, o, p, q int32
	_ = n
	g = m.G0
	c = g - 16
	m.G0 = c
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if e&1 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = base.I32_extend16_s(e)
	if d < 0 {
		goto d
	}
	f = d >> 5
e:
	if f == 0 {
		goto a
	}
	k = d & 30
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(k)
a:
	l = 36
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(l)
	m.StepsLeft = a - 1
	n = Fn15588(m, l1, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn15663(m, l1, p, 10, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return l1
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if h&1 != 0 {
		goto f
	}
g:
	goto a
f:
	i = 2
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(i)
	goto g
d:
	f = j
	goto e
b:
	m.StepsLeft = a
	return 0
}
func Fn19926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, c, e, j, k, l, n, o, h, p, f, q, g int32
	d = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	j = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	k = int32(*(*int8)(unsafe.Add(b, uint32(j+e)+1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	l = Fn16731(m, e, k, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < o {
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn15493(m, 80)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h == 0 {
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn19934(m, h, l0, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+76)) = l
	*(*int32)(unsafe.Add(b, uint32(f))) = 43802248
	g = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
}
func Fn19938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, e, g, h, i, j, k, l, n, o, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	e = -1
	if base.B2i32(l2 < 0)|base.B2i32(l3 < l2) != 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i < l3 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, c, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = o
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
}
func Fn19983(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, h, i, j, f, k, l, g int32
	c = *(*int32)(unsafe.Add(a, _consts[140]))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 1
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d - e
	if d == e {
		goto e
	}
f:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = g
	*(*int32)(unsafe.Add(a, _consts[140])) = g
	goto d
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if h != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn15508(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn15495(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto h
	}
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn15776(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, i, f, j, g, k, h, l, c, n, o, p, q, r, s int32
	_, _, _ = i, j, k
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43753612
	e = 4
	d = 157
	m.StepsLeft = a - 1
	i = Fn23716(m, l0+e, l1+e, d)
	b = m.M
	a = m.StepsLeft
	f = 161
	m.StepsLeft = a - 1
	j = Fn23716(m, l0+f, l1+f, d)
	b = m.M
	a = m.StepsLeft
	g = 318
	m.StepsLeft = a - 1
	k = Fn23716(m, l0+g, l1+g, d)
	b = m.M
	a = m.StepsLeft
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+484)) = h
	*(*int64)(unsafe.Add(b, uint32(l0)+476)) = -4294967296
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43805624
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if l0 != l1 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return l0
a:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+476))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+476))
	m.StepsLeft = a - 1
	p = Fn18119(m, n, o, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+476)) = p
	m.StepsLeft = a - 1
	Fn20040(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(b, uint32(l1)+480))
		*(*int32)(unsafe.Add(b, uint32(l0)+480)) = s
		goto b
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn20077(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, k, d, e, f, l, n, o int32
	m.StepsLeft = a - 1
	Fn16610(m, 0)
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
	m.StepsLeft = a - 1
	c = Fn15493(m, 488)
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
	m.StepsLeft = a - 1
	Fn20100(m, l1, c, 1)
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
	k = m.G0
	d = k - 16
	m.G0 = d
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+318)) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(c))) = 43753612
	*(*uint8)(unsafe.Add(b, uint32(c)+161)) = uint8(e)
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(e)
	*(*int64)(unsafe.Add(b, uint32(c)+480)) = 4294967295
	*(*int32)(unsafe.Add(b, uint32(c))) = 43805624
	f = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	m.StepsLeft = a - 1
	l = Fn18124(m, f, f, 0, d+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+476)) = l
	m.G0 = d + 16
	goto d
}
func Fn20136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, c, E, d, F, l, n, o, p, G, q, H, I, r, i int32
	var J, e, f, s, K, j, t, u, L, v, N, w, x, g, h, y int32
	var k, z, A, B, O, P int32
	var Q, R int64
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5030(m, (C-int32(uint32(D^-1)>>30)&1)<<4+112)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(64))
	d = c - -64
	m.StepsLeft = b - 1
	Fn4407(m, d, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto b
	}
	o = d + 32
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
	g = i
	h = o
	y = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = R
	k = 16
	z = y - k
	if z != 0 {
		g = g + k
		h = h + k
		y = z
		goto f
	}
b:
	A = c + 48
	if A != 0 {
		goto g
	}
	B = 46127340
h:
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	m.StepsLeft = b - 1
	Fn20142(m, c+8, d, 8625882, 11)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20142(m, c+28, d, 8625894, 13)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		m.StepsLeft = b
		return d
	}
a:
	m.StepsLeft = b
	return 0
c:
	r = l0 + 32
	goto d
e:
	e = i
	f = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	K = *(*int32)(unsafe.Add(a, uint32(e+s)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(f+t))) = u
	*(*int32)(unsafe.Add(a, uint32(f+s))) = K
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	N = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = N
	w = 16
	x = e + w
	if x != i+p {
		e = x
		f = f + w
		goto i
	}
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	goto k
g:
	B = A
	goto h
}
func Fn20167(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, i, j, f, k, l, d, n, o int32
	e = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn16610(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	f = c + 12
	if f != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	k = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	d = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 4 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+12+d))))
	m.StepsLeft = a - 1
	Fn753(m, l1, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		d = d + 1
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(f))) = 16
	goto e
}
func Fn20295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b int32
	var c, d, e, f int64
	b = 0
	base.MemoryFill(m, l0, b, int32(128))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	c = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = f
	return
}
func Fn20310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, b, d, e, h, j, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = f
	d = 0
	e = g
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(f+g) <= uint32(b) {
			break
		}
		h = l2 + d
		if uint32(l2+l3<<2) <= uint32(h) {
			break
		}
		j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		*(*int32)(unsafe.Add(a, uint32(h))) = j
		i = 1
		b = b + i
		d = d + 4
		e = e - i
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn20378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var c, f, b, d, g, e, j, k, h int32
	c = l2
	f = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c <= b {
		goto d
	}
	d = b + (c - 1)
	g = 1
	e = d >> (uint(g) % 32)
	j = int32(*(*uint16)(unsafe.Add(i, uint32(l1+d&2147483646<<(uint(g)%32)))))
	if uint32(l0) < uint32(j) {
		goto e
	}
	k = int32(*(*uint16)(unsafe.Add(i, uint32(l1+(d<<1|2)))))
	if uint32(l0&65535) <= uint32(k) {
		h = e
		goto a
	}
	b = e + 1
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
	c = e
	f = b
	goto b
}
func Fn20439(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, i, j, k, l, n, o, p, q, r, s, t, e, f int32
	var u, v, w, c int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if g != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		c = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	v = m.T0[f].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
a:
	m.StepsLeft = b
	return c
c:
	d = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, 27, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 40, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 66, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		c = d
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
}
func Fn20457(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, i, j, k, l, n, o, p, q, r, s, t, d, f int32
	var u, v, w, c int32
	_ = v
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if g != 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == d {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	v = m.T0[f].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = d
a:
	m.StepsLeft = b
	return c
c:
	e = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, 27, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 40, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 66, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		c = e
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
}
func Fn20492(m *base.Module, l0 int32) int32 {
	var b, c, d, a int32
	b = l0 - 65
	if uint32(b&255) < 26 {
		a = b
	} else {
		if uint32((l0-97)&255) <= 25 {
			a = l0 - 71
		} else {
			c = 255
			if uint32((l0-48)&c) <= 9 {
				a = l0 + 4
			} else {
				d = l0 - 43
				if 2 < uint32(d&255) {
					a = c
				} else {
					a = int32(base.Ui32(int32(16531262)) >> (uint(d<<3&248) % 32))
				}
			}
		}
	}
	return a & 255
}
func Fn20593(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, f, i, d int32
	e = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto b
	}
	if l0 == 0 {
		d = 44498688
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn23443(m, 8642611, 2, 8640740, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	d = 44498688
a:
	*(*int32)(unsafe.Add(b, _consts[142])) = d
	*(*int32)(unsafe.Add(b, _consts[143])) = d
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	h = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn20546(m, l0, h)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto c
	}
	d = f
	goto a
d:
	m.StepsLeft = a
	return
}
func Fn20695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, i, j, k, l, e, n int32
	_ = k
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn344(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(f)
	d = int32(*(*uint8)(unsafe.Add(b, _consts[144])))
	if d != 0 {
		goto c
	}
	c = 44601744
d:
	g = int32(*(*uint8)(unsafe.Add(b, _consts[145])))
	if g == 1 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	k = Fn4612(m, 46009752, i, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
g:
	if d != 0 {
		goto h
	}
	e = 44604416
i:
	m.StepsLeft = a - 1
	Fn1386(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
c:
	c = 44604416
	goto d
e:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if h != 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	e = 44601744
	goto i
}
func Fn20749(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, g, a, e, h, i, f, j, k, l, n int32
	d = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == d {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	m.StepsLeft = c - 1
	h = Fn728(m, e, 8621630, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(a)+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(a)+12))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = c - 1
	Fn20727(m, l0+16, j-56, k, f, base.B2i32(l == 1))
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
}
func Fn20768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, l, d, n, o, e, p, f, q, g, r, s, t int32
	var u, v, h int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if i != 8 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(k)+96))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+20))
	o = *(*int32)(unsafe.Add(b, uint32(n)+96))
	if l != o {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn20708(m, c-56)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn20708(m, d-56)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn4759(m, e, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g != 0 {
		h = g
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if e != s {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if f != t {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a - 1
	u = Fn4485(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		h = u
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn20853(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, f, l, n, o, p int32
	_ = o
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if i == -1 {
		goto d
	}
	e = c - 120
	m.StepsLeft = a - 1
	Fn20826(m, e, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c-36)))
	if f != -1 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	o = Fn20820(m, e, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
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
	Fn4521(m, d, 8767551, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, uint32(c-56)))
	n = *(*int32)(unsafe.Add(b, uint32(c-40)))
	if f <= l-n {
		goto f
	}
	goto b
	goto b
}
func Fn20973(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, l, f, g, n, o, d, p, h, q, r, s, t, e int32
	var i int32
	_ = n
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(c-4144)))
	*(*int32)(unsafe.Add(b, uint32(c-4120))) = 0
	f = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if f != 0 {
		goto d
	}
e:
	d = c - 4104
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn20923(m, c-4168)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l&4096 == 0 {
		goto g
	}
	h = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if q != 46 {
		e = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if r == 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if s != 46 {
		e = h
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	e = base.B2i32(t == 0)
b:
	i = e
i:
	if i != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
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
d:
	g = 0
	m.StepsLeft = a - 1
	n = Fn3190(m, f, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
h:
	i = 1
	goto i
}
func Fn21024(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, e, k, l, f, c, n, g, o, p, h int32
	_, _ = k, o
	m.StepsLeft = a - 1
	Fn4412(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0-4148)))
	switch j - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = l0 - 4128
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c)+64)))
	if n&1 != 0 {
		goto e
	}
	g = 3
f:
	m.StepsLeft = a - 1
	o = Fn3171(m, c, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0-4072))) = h
	*(*int32)(unsafe.Add(b, uint32(f))) = h
	goto b
c:
	d = l0 - 4128
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn3171(m, e, 3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	m.StepsLeft = a
	return
e:
	g = 19
	goto f
}
func Fn21038(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, l, e, n, f, g, h, i, o, p, j, q, k, r, s int32
	_ = r
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(c-3) <= 4294967293 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto c
	}
	f = 9
	g = l0 + 48
	h = 1
	i = 18
d:
	m.StepsLeft = a - 1
	Fn691(m, f, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = -64
	q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c != 1 {
		goto e
	}
	k = 0
f:
	m.StepsLeft = a - 1
	r = Fn21039(m, p+j, q, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn690(m, d, 2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = 0
		f = d
		g = e
		h = 0
		i = e
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	k = l0 - j
	goto f
}
func Fn21059(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, p, d, i, c, j, v, q, e, k, w, x, f, l, y int32
	var z, g, r, h, n, o, A, s, B int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p + -64
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if uint32(c) < uint32(i) {
		goto e
	}
	j = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = v & 4
	if q != 0 {
		goto g
	}
	f = c
	l = c*24 + 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == j {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+l))))
	if z != 0 {
		g = f
		goto c
	}
	f = f + 1
	l = l + 24
	goto h
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
b:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if s&65280 != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
e:
	j = i
	goto f
a:
	h = 0
	goto b
c:
	if uint32(i) <= uint32(g) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q != 0 {
		goto l
	}
	h = r + g*24
	goto b
g:
	e = c
	k = c<<4 | 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == j {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+k))))
	if x != 0 {
		g = e
		goto c
	}
	e = e + 1
	k = k + 16
	goto m
l:
	h = r + g<<4
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
j:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	goto k
}
func Fn21154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, c, l, n, o, p, q, e int32
	_ = o
	if l1 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if g == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn21152(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[30]))
	if k != 0 {
		e = 0
		goto d
	}
	c = i
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(l) <= uint32(c) {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = q + c<<4
d:
	m.StepsLeft = a
	return e
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4521(m, d, 8408855, d)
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
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = h
	goto e
f:
	n = *(*int32)(unsafe.Add(b, _consts[146]))
	m.StepsLeft = a - 1
	o = Fn524(m, n, 8708153, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn21167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, j, f, k, g, l, n, o, p, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[147]))
	if d == e {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+248))
	f = *(*int32)(unsafe.Add(b, uint32(j)+4))
	k = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if e == k {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn3256(m, f, l0, d, c, 1, l1, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4737(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4698(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = n
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	q = Fn21151(m, l0-16, l1, base.B2i32(l2 != 0))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		h = q
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn21178(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, c, j, k, e, l, n, f, o, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = k - 16
	m.StepsLeft = a - 1
	l = Fn21179(m, e, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn690(m, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, c, c, c, c)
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
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if o != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn21180(m, q, f, l0+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto d
e:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = p + 1
	goto f
}
func Fn21187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, p, d, q, e int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	i = Fn131(m, g, h, l1+8, 8680273, 7, c, 2, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[30]))
	if k == 0 {
		goto b
	}
	e = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if l == 4 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn4711(m, c, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
e:
	*(*int32)(unsafe.Add(b, uint32(l4))) = d
	m.StepsLeft = a - 1
	Fn4698(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	goto c
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	d = n
	goto e
}
func Fn21188(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, f, g, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = r
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	d = 16
	e = l0 + d
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = f - d
	m.StepsLeft = a - 1
	k = Fn21179(m, g, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	o = Fn21182(m, n, c, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(f-12)))
	m.StepsLeft = a - 1
	Fn21189(m, l1, c, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21190(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, _consts[148]))
	m.StepsLeft = a - 1
	r = Fn524(m, q, 8559978, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, f, k, l, n, g, h, o, p, d int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[30]))
	if j != 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = *(*int32)(unsafe.Add(b, uint32(f-8)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	l = Fn21187(m, l2, f-16, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = 0
	d = base.B2i32(h < g) - base.B2i32(g < h)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	o = Fn4754(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn21199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, f, k, l, n, g, h, o, p, d int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[30]))
	if j != 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = *(*int32)(unsafe.Add(b, uint32(f-8)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	l = Fn21187(m, l2, f-16, l0, l1, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = 0
	d = base.B2i32(h < g) - base.B2i32(g < h)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	o = Fn4754(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn21218(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p int32
	m.StepsLeft = a - 1
	Fn4411(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f | 2
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(g) <= uint32(d) {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(c)+28))
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, l+n*d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = d + 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h & -3
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4982(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, e, n, f, g, h, o, p, q, r, i, j, k, s, t int32
	var u, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	e = Fn4553(m, l+44, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto c
	}
	f = c - 24
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+56))
	if h == 0 {
		goto d
	}
	j = h
e:
	m.StepsLeft = a - 1
	k = Fn4553(m, j, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto c
	}
b:
	m.StepsLeft = a - 1
	t = Fn4479(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(c-20)))
	m.StepsLeft = a - 1
	p = Fn21340(m, o-8, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	i = *(*int32)(unsafe.Add(b, uint32(r)+56))
	if i == 0 {
		goto b
	}
	j = i
	goto e
}
func Fn21339(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, c, d, n, e, o, p, q, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	k = *(*int32)(unsafe.Add(b, _consts[149]))
	l = *(*int32)(unsafe.Add(b, _consts[150]))
	c = l
	d = k * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if n != 0 {
		goto f
	}
c:
	f = 24
	c = c + f
	d = d - f
	goto e
b:
	m.StepsLeft = a
	return
d:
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
f:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	p = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	Fn757(m, l1, o, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, e, j, f, k, g, h, l, n int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if base.B2i32(d == c)&base.B2i32(l1 != 3082) == c {
		if d == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+220))
			if i != 0 {
			} else {
				e = 0
				*(*int32)(unsafe.Add(a, uint32(l0)+304)) = e
				*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(e)
				j = *(*int32)(unsafe.Add(a, uint32(l0)+312))
				f = j - 1
				*(*int32)(unsafe.Add(a, uint32(l0)+312)) = f
				if f != 0 {
					g = 0
				} else {
					k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+318)))
					g = k
				}
				*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(g)
			}
		}
		h = 7
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
		m.StepsLeft = b - 1
		Fn21422(m, l0, h)
		a = m.M
		b = m.StepsLeft
		l = m.ExcPending
		if l != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return 7
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b
	return n & l1
}
func Fn21474(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, e, j, f, k, l, g, n, o, p, q, r, s, c int32
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = h + i
	if e <= d {
		goto b
	}
	f = e
c:
	m.StepsLeft = b - 1
	k = Fn21415(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k != 0 {
		c = 7
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + q
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	s = r & 63999
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(s)
	c = 0
a:
	m.StepsLeft = b
	return c
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j&16 == 0 {
		c = d
		goto a
	}
	f = 1
	goto c
d:
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, n+o, int32(0), g)
	goto f
}
func Fn21486(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o int32
	var d int64
	_, _ = i, k
	c = l0 - 8
	d = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2 <= uint64(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[151]))
	if e != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = d - 1
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 46129364
		j = *(*int32)(unsafe.Add(a, _consts[153]))
		*(*int32)(unsafe.Add(a, _consts[153])) = j - g
		k = 46129400
		l = *(*int32)(unsafe.Add(a, _consts[154]))
		*(*int32)(unsafe.Add(a, _consts[154])) = l - 1
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn21557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, f, c, d, g, h, i, l, n, o int32
	_ = n
	e = *(*int32)(unsafe.Add(b, uint32(l0)+508))
	if l1 <= 11 {
		goto b
	}
	f = 100
	c = l1*f - 872
	d = f
c:
	if d+c <= e {
		h = d
		goto a
	}
	g = e - c
	if 0 < g {
		h = g
		goto a
	}
	m.StepsLeft = a
	return 0
a:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(i)+60))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, i, h*1000)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
b:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[156]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[157]))))
	c = j
	d = k
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn21611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var b, d, e, g, h, c int32
	var i, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int64)(unsafe.Add(a, uint32(b)))
	if i < l3+base.I64_extend_i32_s(l2) {
		goto b
	}
	if l2 != 0 {
		goto c
	}
d:
	c = 0
a:
	return c
b:
	if l2 != 0 {
		goto e
	}
f:
	d = 522
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	if f <= l3 {
		c = d
		goto a
	}
	e = base.I32_wrap_i64(f - l3)
	if e == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, l1, g+base.I32_wrap_i64(l3), e)
	return 522
e:
	base.MemoryFill(m, l1, int32(0), l2)
	goto f
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, l1, h+base.I32_wrap_i64(l3), l2)
	goto d
}
func Fn21899(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, f, g, h, e int32
	var d int64
	m.StepsLeft = c - 1
	a = Fn21377(m, l0, 52)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = c
		return 0
	}
	if a != 0 {
		d = 0
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
		*(*int64)(unsafe.Add(b, uint32(a))) = d
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
		g = 65535
		*(*uint16)(unsafe.Add(b, uint32(a)+34)) = uint16(g)
		h = 156
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(h)
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = 1
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		if l1 != 0 {
			e = 276826112
		} else {
			e = 545261568
		}
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn21950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, e, c, j, f, k, d, l, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(i)+300))
	if e == 0 {
		goto a
	}
	c = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 == j {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		c = f
		goto b
	}
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+7)))
	if k&3 != 0 {
		goto a
	}
	d = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1+44 == l {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h != 0 {
		d = h
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto d
f:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	m.StepsLeft = a
	return g
}
func Fn22142(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, d, e, i, j, k, l, n, f int32
	_ = k
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == i {
		f = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b - 1
	k = Fn21798(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n & -1073741825
	f = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
}
func Fn22155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	_, _ = i, o
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if e == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(5 <= uint32(d-54))&base.B2i32(d != 45) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	g = Fn22028(m, f)
	b = m.M
	a = m.StepsLeft
	if g != 66 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	l = Fn22028(m, k)
	b = m.M
	a = m.StepsLeft
	if l == 66 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	o = Fn22187(m, c, n, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	r = Fn22187(m, c, l1, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return r
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	i = Fn22187(m, c, h, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn22231(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, b, f, g, h, i, j, k int32
	var l, n, o int64
	_ = g
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14217
	m.StepsLeft = c - 1
	g = Fn21798(m, b, l1)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if i != 0 {
		j = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(j)
		k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k | 536870912
	} else {
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return 0
}
func Fn22327(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, k, l, c, d, n, o, p int32
	var g, q, h, e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= i {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = l
b:
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	j = Fn21498(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto b
	}
e:
	m.StepsLeft = b
	return
c:
	g = *(*int64)(unsafe.Add(a, uint32(c)))
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(q == 0) == 0 {
		goto f
	}
	e = g
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if n&144 != 0 {
		goto h
	}
	p = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	h = g + 1
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	e = h
	goto g
h:
	m.StepsLeft = b - 1
	Fn21417(m, d, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	m.StepsLeft = b
	return
}
func Fn22333(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, d, c, k, l, n, o int32
	var p, q int64
	var e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= g {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = j
d:
	if d == 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	e = base.F64_div(base.F64_convert_i64_s(p), base.F64_convert_i64_s(q))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if k&144 != 0 {
		goto e
	}
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(n)
b:
	if base.F64_ne(e, e) != 0 {
		goto a
	}
	o = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(o)
	*(*float64)(unsafe.Add(a, uint32(c))) = e
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	h = Fn21498(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto d
	}
f:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn21419(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn22430(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, t, u, g, c, h, d, i, v, D, E, j, w, x, y, k int32
	var l, F, G, H, z, I, n, A, o, p, q, e, B, r, s, f int32
	var J, K, L, N, O, P int32
	if l0 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if C == 0 {
		goto a
	}
	t = 8913035
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u != 0 {
		goto f
	}
	y = t
g:
	k = y
	l = 0
d:
	m.StepsLeft = a - 1
	F = Fn23599(m, l)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	H = Fn23599(m, G)
	b = m.M
	a = m.StepsLeft
	if F-H == 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	A = int32(*(*uint8)(unsafe.Add(b, _consts[158])))
	if base.B2i32(n == 0)|base.B2i32(n != A) != 0 {
		r = n
		s = A
		goto e
	}
	o = l0 + 1
	p = 8912282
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
		goto e
	}
	B = 1
	if e == q {
		o = o + B
		p = p + B
		goto i
	}
	r = e
	s = q
e:
	if r-s == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn1442(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	K = Fn1445(m, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	O = Fn5039(m, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	m.StepsLeft = a
	return O
f:
	g = l0 + 1
	c = t
	h = 4
	d = u
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	v = 0
	if base.B2i32(i == v)|base.B2i32(h == v) != 0 {
		k = c
		l = d
		goto d
	}
	if d != i {
		goto l
	}
m:
	j = 1
	w = c + j
	x = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if x != 0 {
		g = g + j
		c = w
		h = h - j
		d = x
		goto k
	}
	y = w
	goto g
l:
	m.StepsLeft = a - 1
	D = Fn23599(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	E = Fn23599(m, i)
	b = m.M
	a = m.StepsLeft
	if D != E {
		k = c
		l = d
		goto d
	}
	goto m
h:
	z = *(*int32)(unsafe.Add(b, _consts[159]))
	if z == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if I != 0 {
		goto c
	}
	goto a
b:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return f
}
func Fn22432(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, g, d, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn22433(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d != 0 {
		goto f
	}
g:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if j&1 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto c
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn21554(m, e, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto e
f:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if h&1 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	goto g
j:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	goto k
h:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto i
}
func Fn22487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, h, i, j, k, l, n, f, o, p, e int32
	_ = o
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	m.StepsLeft = a - 1
	h = Fn22480(m, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn22468(m, l1, 0, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n + f
	*(*int32)(unsafe.Add(b, uint32(c))) = l + f
	m.StepsLeft = a - 1
	o = Fn4496(m, l2, 4096, 9000340, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	e = l1
	goto b
}
func Fn22537(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, h, i, j, d, k, l, n, o, p, e int32
	f = m.G0
	a = f - 32
	m.G0 = a
	g = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(g)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 15
	m.StepsLeft = c - 1
	i = Fn728(m, h, 8796306, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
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
	d = 2
	k = *(*int32)(unsafe.Add(b, uint32(a)+28))
	l = *(*int32)(unsafe.Add(b, uint32(a)+20))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+15)))
	m.StepsLeft = c - 1
	o = Fn22654(m, k, l, a+24, a+16, n, d, 1)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	e = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	goto c
d:
	e = d
	goto e
}
func Fn22539(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	Fn757(m, l1, 8928544, 3)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn757(m, l1, 8954146, 5)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn757(m, l1, 8925080, 7)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn757(m, l1, 8943868, 7)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn757(m, l1, 8856761, 7)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn757(m, l1, 8922343, 14)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn757(m, l1, 8943560, 14)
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
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn22555(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, e, k, f, l, n, c, o, p int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(d-j)))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[160]))
	f = 0
	m.StepsLeft = b - 1
	l = Fn545(m, k, f, 8459427, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn22618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var A, c, K, B, C, g, L, o, h, N, O, p, i, P, Q, j int32
	var q, D, E, r, F, d, e, s, R, G, k, t, S, T, l, u int32
	var U, V, f, v, w, H, W, X, x, y, I, Y, Z, z, J, aa int32
	var n int32
	A = -1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		n = A
		goto a
	}
	switch l2 {
	case 0:
		B = l1
		goto d
	default:
		q = l1
	case 2:
		goto i
	}
j:
	D = 0
	if q < D {
		n = A
		goto a
	}
	E = c + 32
	r = D
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = r
	F = 0
	if q <= r {
		n = F
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(e) < uint32(d) {
		goto l
	}
	s = e
m:
	R = *(*int32)(unsafe.Add(b, uint32(c)+8))
	G = R & 4
	if G != 0 {
		goto n
	}
	l = e
	u = e*24 + 8
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == s {
		goto c
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U+u))))
	if V != 0 {
		f = l
		goto e
	}
	l = l + 1
	u = u + 24
	goto o
a:
	m.StepsLeft = a
	return n
d:
	C = 0
	g = *(*int32)(unsafe.Add(b, uint32(c)+20))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if L&4 != 0 {
		goto p
	}
	p = 8
	i = C
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == g {
		j = g
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P+p))))
	if Q != 0 {
		goto r
	}
	p = p + 24
	i = i + 1
	goto q
i:
	K = *(*int32)(unsafe.Add(b, uint32(c)+24))
	B = K + l1
	goto d
s:
	q = B
	goto j
b:
	*(*int32)(unsafe.Add(b, uint32(c+32))) = j
	goto s
p:
	o = 8
	h = C
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == g {
		j = g
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+16))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N+o))))
	if O == 0 {
		o = o + 16
		h = h + 1
		goto t
	}
	j = h
	goto b
r:
	j = i
	goto b
f:
	if J != 0 {
		n = F
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l3)))
	r = aa + 1
	goto k
l:
	s = d
	goto m
c:
	J = -1
	goto f
e:
	if uint32(d) <= uint32(f) {
		goto c
	}
	if G != 0 {
		goto u
	}
	x = f
	y = f*24 + 32
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == d-1 {
		goto g
	}
	I = x + 1
	Y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y+y))))
	if Z == 0 {
		x = I
		y = y + 24
		goto v
	}
	z = I
h:
	*(*int32)(unsafe.Add(b, uint32(E))) = z
	J = 0
	goto f
n:
	k = e
	t = e<<4 | 8
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == s {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S+t))))
	if T != 0 {
		f = k
		goto e
	}
	k = k + 1
	t = t + 16
	goto w
g:
	z = d
	goto h
u:
	v = f
	w = f<<4 + 24
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == d-1 {
		goto g
	}
	H = v + 1
	W = *(*int32)(unsafe.Add(b, uint32(c)+16))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W+w))))
	if X == 0 {
		v = H
		w = w + 16
		goto x
	}
	z = H
	goto h
}
func Fn22641(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, g, h, p, i, q, r, c, s, t, u, j, v, k, w int32
	var l, n, f, x, y, e, z, A, B, C int32
	_ = B
	o = m.G0
	d = o - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = h
	i = 0
	m.StepsLeft = b - 1
	Fn4555(m, h, 2, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = r
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s&4 != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = k + (w|l1)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == -1 {
		goto b
	}
	f = n + k
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1 == x {
		goto i
	}
j:
	l = f + 12
	goto h
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	c = g
	goto f
a:
	m.StepsLeft = b
	return
k:
	if e != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	m.StepsLeft = b - 1
	B = Fn4601(m, A, l1, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
c:
	goto k
b:
	e = 0
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) <= uint32(l1) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = u + l1<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if v != 0 {
		e = j
		goto c
	}
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if y == 0 {
		e = f
		goto c
	}
	goto j
l:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto d
}
func Fn22652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, j, k, e, c, f, l int32
	m.StepsLeft = a - 1
	Fn22637(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	d = l2&-8 + 24
	if l3 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn5030(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 22
	c = j
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	f = c + 16
	if l2 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = c
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+f))) = uint8(l)
	goto c
d:
	m.StepsLeft = a - 1
	h = Fn4980(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 150
	c = h
	goto e
f:
	base.MemoryCopy(m, f, l0, l2)
	goto g
}
func Fn22689(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, d, k, l, e, n, o, p, f, g, q int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if j == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c-24))))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c-32)))
	f = p + 48
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn22679(m, g, l1)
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
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, _consts[30]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, _consts[161]))
	if k == l {
		goto a
	}
	goto c
	goto c
}
func Fn22697(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8459948, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[161]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn22698(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8459948, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[161]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn22707(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + int32(uint32(n)>>14)&1
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8459948, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[161]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn22711(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
f:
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
	d = *(*int32)(unsafe.Add(b, _consts[30]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[161]))
	if j == k {
		goto f
	}
	goto h
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn22712(m, l1, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22744(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, i, j, f, k, c, l, n, o, p, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 2 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	Fn22701(m, l0, l1, n, o+1, l, 32, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[30]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4521(m, f, 8459948, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[161]))
	if i == j {
		goto e
	}
	goto g
a:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g = q
	goto d
}
func Fn22788(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, h, i, v, w, j, x, k, y, l, n, c, d, e int32
	var f, z, A, o, p, g, q, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(u-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(h)+8))
	y = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if y == 10 {
		goto d
	}
	r = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
g:
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[30]))
	if i != 0 {
		goto h
	}
i:
	j = 0
	m.StepsLeft = a - 1
	Fn4521(m, j, 8459948, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	m.StepsLeft = a
	return
h:
	v = *(*int32)(unsafe.Add(b, uint32(i)+16))
	w = *(*int32)(unsafe.Add(b, _consts[161]))
	if v == w {
		goto f
	}
	goto i
d:
	l = k + 16
	n = 8457734
	if l == n {
		goto j
	}
	c = l
	d = n
	e = 10
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto l
	}
	f = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[16]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[16]))))
	if o == p {
		c = c + f
		d = d + f
		e = e - f
		goto k
	}
	g = o - p
a:
	if g != 0 {
		goto m
	}
	q = 3
n:
	r = q
	goto e
j:
	g = 0
	goto a
l:
	g = 0
	goto a
m:
	q = 2
	goto n
}
func Fn22809(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, g, l, n, d, o, p, h, q int32
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if c == e {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 2 {
		goto c
	}
	h = e
d:
	m.StepsLeft = b - 1
	Fn22701(m, l0, l1, n, 0, d, 16, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	m.StepsLeft = b - 1
	Fn4521(m, g, 8459948, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, _consts[161]))
	if j == k {
		goto e
	}
	goto g
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+320))
	h = p
	goto d
}
func Fn22827(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8459948, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[161]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+324))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn22828(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8459948, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[161]))
	if i == j {
		goto d
	}
	goto g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return
}
func Fn22901(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, d, k, l, e, n, f, o, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto c
	}
	g = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8459948, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[161]))
	if k == l {
		goto e
	}
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = o & 7927
	goto d
}
func Fn22906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, c, p int32
	_, _ = f, j
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e != 0 {
		goto c
	}
a:
	f = 46101812
	g = *(*int32)(unsafe.Add(b, _consts[162]))
	*(*int32)(unsafe.Add(b, _consts[162])) = l3
	h = *(*int32)(unsafe.Add(b, uint32(l4)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+24))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l1, l5, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[162])) = g
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	l = Fn4474(m, l0, 1, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	c = 0
	m.StepsLeft = a - 1
	Fn3256(m, l, l4, o, c, 1, l5, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn22979(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, e, k, d, l, f, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-32)))
	if c != 0 {
		goto b
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8756385, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+120))
	l = *(*int32)(unsafe.Add(a, uint32(c)+124))
	f = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j != 3 {
		goto e
	}
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	goto g
}
func Fn23007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, e int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if g != 0 {
		goto b
	}
	e = 0
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if h&64 != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i + 1
	d = 262
e:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	m.StepsLeft = a - 1
	Fn22999(m, 46130888, 1, c+16, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn23000(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4698(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = k
	goto c
d:
	d = 6
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn23032(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, f, j, g, k, l, n, o, p, h, q, d, r, c, s int32
	var t int32
	e = 0
	i = *(*int32)(unsafe.Add(a, _consts[164]))
	if i != 2 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[165]))
	if g == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[166]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 46130708, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if p == 0 {
		goto e
	}
c:
	d = -1
b:
	m.StepsLeft = b - 1
	Fn23033(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	*(*uint16)(unsafe.Add(a, _consts[167])) = uint16(c)
	*(*int32)(unsafe.Add(a, _consts[165])) = c
	*(*uint16)(unsafe.Add(a, _consts[168])) = uint16(c)
	*(*int64)(unsafe.Add(a, _consts[169])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[170])) = c
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(s)
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[173])) = c
	*(*int64)(unsafe.Add(a, _consts[174])) = 0
	t = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, _consts[176])) = t
	m.StepsLeft = b
	return d
d:
	f = 0
	m.StepsLeft = b - 1
	Fn23443(m, f, 2, 8586586, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
e:
	h = 0
	m.StepsLeft = b - 1
	Fn23443(m, h, 2, 8768887, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23034(m *base.Module) {
	a := m.M
	var b, c, d int32
	b = 0
	*(*uint16)(unsafe.Add(a, _consts[167])) = uint16(b)
	*(*int32)(unsafe.Add(a, _consts[165])) = b
	*(*uint16)(unsafe.Add(a, _consts[168])) = uint16(b)
	*(*int64)(unsafe.Add(a, _consts[169])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	c = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(c)
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[173])) = b
	*(*int64)(unsafe.Add(a, _consts[174])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, _consts[176])) = d
	return
}
func Fn23039(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var e, b, c, f, d, g, h, i int32
	e = *(*int32)(unsafe.Add(j, uint32(l0)+12))
	if uint32(e-257) < 4294967040 {
		goto a
	}
	b = e
	c = l0 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	if b == f {
		i = f
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(j, uint32(c))))
	g = 255
	if base.B2i32(base.B2i32(uint32((d&223-65)&g) < 26)|base.B2i32(uint32((d-48)&g) < 10) == 0)&base.B2i32(d&254 != 44) != 0 {
		goto a
	}
	h = 1
	b = b - h
	c = c + h
	goto c
b:
	m.StepsLeft = a
	return i
a:
	i = -1
	goto b
}
func Fn23079(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, d, l, e, n, o, p, q, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	j = Fn728(m, i, 8838992, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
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
	l = *(*int32)(unsafe.Add(b, _consts[164]))
	if l != d {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	p = Fn23061(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	f = 3
f:
	g = f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto c
d:
	e = 0
	m.StepsLeft = a - 1
	Fn23443(m, e, 2, 8586446, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = d
	goto g
e:
	f = 2
	goto f
}
func Fn23089(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, e, l, f, n, o, p, q, g, r int32
	var d int64
	_ = p
	h = m.G0
	c = h - 32
	m.G0 = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, _consts[177]))
	m.StepsLeft = a - 1
	e = Fn4552(m, k, 8673984, 19)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	m.StepsLeft = a - 1
	n = Fn3012(m, c+4)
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
	p = Fn23062(m, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn23443(m, g, 2, 8763902, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	f = l
	goto e
}
func Fn23113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	if l5 != 16 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, _consts[178])))
	if d&1 == 0 {
		goto b
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4521(m, c, 8602812, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	f = *(*int32)(unsafe.Add(b, _consts[164]))
	if f == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[179])))
	if h&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn23052(m, 8439998)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn23054(m, 2, 8657604)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a - 1
	j = Fn352(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
}
func Fn23117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	if l5 != 16 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, _consts[178])))
	if d&1 == 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn4521(m, c, 8602812, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	f = *(*int32)(unsafe.Add(b, _consts[164]))
	if f == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[179])))
	if h&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn23052(m, 8439998)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn23054(m, 2, 8657604)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a - 1
	j = Fn344(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(j)
	m.StepsLeft = a
	return 0
}
func Fn23129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, d, c, h, f, i, j, k, l int32
	m.StepsLeft = a - 1
	e = Fn5455(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[180]))
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5044(m, d, 1, 24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	f = c + 16
	if d != 0 {
		goto e
	}
f:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(i)
	goto d
e:
	base.MemoryCopy(m, f, e, d)
	goto f
}
func Fn23142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, j, c, d, k, f, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4598(m, g, l1, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if j == 1 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	c = Fn23713(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto d
	}
e:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(l)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(e))) = d
	goto c
d:
	base.MemoryCopy(m, f, l2, c)
	goto e
}
func Fn23227(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, e, k, l, n, o, p, q, r int32
	_ = h
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, q, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	h = Fn4496(m, c+12, 0, 8895755, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, j, e, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4982(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn23243(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, d, e, g, j, c, k, l, h, n, o int32
	f = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	if i != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = f
	e = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+248))
	if base.B2i32(254 < uint32(d))|base.B2i32(j <= d) != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(g+e)))
	if c == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if k&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	h = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
a:
	d = d + 1
	e = e + 4
	goto d
e:
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
f:
	m.StepsLeft = a
	return
}
func Fn23285(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, d, o, p, q int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	h = Fn728(m, f, 8849953, b)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return
	}
	if h != -1 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		l = *(*int32)(unsafe.Add(a, uint32(k-280)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+12))
		d = *(*int32)(unsafe.Add(a, uint32(n)+36))
		o = *(*int32)(unsafe.Add(a, uint32(d)+36))
		p = *(*int32)(unsafe.Add(a, uint32(d)+16))
		q = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = o + p - q
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn23286(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, o, d, e, p, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn728(m, h, 8849953, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n-10))))
	if o == 1 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	d = 2
	e = 0
	m.StepsLeft = b - 1
	Fn23443(m, e, d, 8642168, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn23294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, f, g, d, l, n, o, p, q, h, r, s, t int32
	var e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l3 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	if j != 46131552 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	d = k
d:
	if d != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn4487(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	f = Fn4554(m, 46131552, l1)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if l3 != 0 {
		goto g
	}
h:
	d = g
	goto d
f:
	d = 0
	goto d
g:
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l3))) = 46131552
	goto h
e:
	if l2 == 2 {
		e = 1
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn23343(m, l0-16, d, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto i
	}
	if l2 == 1 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	h = base.B2i32(q != 1)
k:
	m.StepsLeft = a - 1
	Fn4698(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		e = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	e = 0
	goto b
j:
	m.StepsLeft = a - 1
	o = Fn4737(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = o
	goto k
}
func Fn23474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, d, e, o, f, g, h, i int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == c) == c {
		goto c
	}
	d = l2 + l3
	if l1 != 0 {
		e = d
		goto a
	}
	g = d
	h = 0
d:
	*(*int32)(unsafe.Add(b, uint32(g))) = h
	i = 0
e:
	m.StepsLeft = a
	return i
a:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if o != 0 {
		goto f
	}
	f = 0
g:
	g = e
	h = f
	goto d
c:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[159]))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn1445(m, l1+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	if l != 0 {
		i = -1
		goto e
	}
b:
	e = l2 + l3
	goto a
h:
	m.StepsLeft = a
	return 0
f:
	f = l1 + 16
	goto g
}
func Fn23475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	d = 1073741824
c:
	m.StepsLeft = a - 1
	j = Fn5048(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[182])) = d
	*(*int32)(unsafe.Add(b, _consts[183])) = d
	e = 0
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn348(m, l1, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, _consts[54]))
	n = *(*int32)(unsafe.Add(b, uint32(l+140)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4515(m, 1, 8970100, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = -1
	goto e
}
func Fn23551(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, e, f, k, l, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn23539(m, l0, c+12, 62909712, 62909716, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[37])) = 44
		i = e
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[184]))
		m.StepsLeft = a - 1
		k = Fn23713(m, f)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		l = m.Wasi_snapshot_preview1.Path_unlink_file(m, d, f, k)
		b = m.M
		a = m.StepsLeft
		g = l & 65535
		if g != 0 {
			*(*int32)(unsafe.Add(b, _consts[37])) = g
			h = -1
		} else {
			h = 0
		}
		i = h
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return i
}
func Fn23552(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, e, f, k, l, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn23539(m, l0, c+12, 62909712, 62909716, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[37])) = 44
		i = e
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[184]))
		m.StepsLeft = a - 1
		k = Fn23713(m, f)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		l = m.Wasi_snapshot_preview1.Path_remove_directory(m, d, f, k)
		b = m.M
		a = m.StepsLeft
		g = l & 65535
		if g != 0 {
			*(*int32)(unsafe.Add(b, _consts[37])) = g
			h = -1
		} else {
			h = 0
		}
		i = h
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return i
}
func Fn23553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, e, f, k, l, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn23539(m, l0, c+12, 62909712, 62909716, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[37])) = 44
		i = e
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[184]))
		m.StepsLeft = a - 1
		k = Fn23713(m, f)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		l = m.Wasi_snapshot_preview1.Path_create_directory(m, d, f, k)
		b = m.M
		a = m.StepsLeft
		g = l & 65535
		if g != 0 {
			*(*int32)(unsafe.Add(b, _consts[37])) = g
			h = -1
		} else {
			h = 0
		}
		i = h
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return i
}
func Fn23558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, g, e, h, d int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if 4 <= uint32(l3) {
		*(*int32)(unsafe.Add(c, _consts[37])) = 58
		d = -1
	} else {
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
		m.StepsLeft = b - 1
		g = m.Wasi_snapshot_preview1.Sock_recv(m, l0, a+8, int32(1), l3, a+4, a+2)
		c = m.M
		b = m.StepsLeft
		e = g & 65535
		if e != 0 {
			*(*int32)(unsafe.Add(c, _consts[37])) = e
			d = -1
		} else {
			h = *(*int32)(unsafe.Add(c, uint32(a)+4))
			d = h
		}
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return d
}
func Fn23667(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, f, i, g, j int32
	var k, d int64
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l1
	if 3 <= uint32(l2) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, i, c+8, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if g < 0 {
		goto e
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	d = k
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	*(*int32)(unsafe.Add(a, _consts[37])) = 28
	d = -1
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[37])) = 58
	d = -1
	goto a
d:
	m.StepsLeft = b
	return 0
e:
	d = base.I64_extend_i32_s(g)
	goto a
}
func Fn23685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, d, e, g, h int32
	f = m.G0
	a = f - 128
	m.G0 = a
	if l1 != 0 {
		d = l0
	} else {
		d = a + 126
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+120)) = l1 - base.B2i32(l1 != e)
	base.MemoryFill(m, a, e, int32(112))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 15364
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 127
	m.StepsLeft = c - 1
	g = Fn36(m, a, l2, l3)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = a + 128
	m.StepsLeft = c
	return g
}
func Fn23702(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	g := m.M
	var h, k, i, c, a, d, l, n, o, p, q, f, b, r, j, s int32
	h = 0
	k = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if k == h {
		f = l1
		b = h
		goto a
	}
	i = l0 + 1
	c = l1
	a = k
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d = int32(*(*uint8)(unsafe.Add(g, uint32(c))))
	if d == 0 {
		goto d
	}
	if a == d {
		goto b
	}
	if uint32(a-65) < 26 {
		goto e
	}
	l = a
f:
	if uint32(d-65) < 26 {
		goto g
	}
	n = d
h:
	if l == n {
		goto b
	}
	f = c
	b = a
a:
	if uint32(b-65) < 26 {
		goto i
	}
	r = b
j:
	j = int32(*(*uint8)(unsafe.Add(g, uint32(f))))
	if uint32(j-65) < 26 {
		goto k
	}
	s = j
l:
	m.StepsLeft = e
	return r - s
m:
	f = p
	b = h
	goto a
d:
	f = c
	b = a
	goto a
b:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	if q != 0 {
		i = i + o
		c = p
		a = q
		goto c
	}
	goto m
e:
	l = a | 32
	goto f
g:
	n = d | 32
	goto h
i:
	r = b | 32
	goto j
k:
	s = j | 32
	goto l
}
func Fn23715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, b, e, f, j, k, g, l, n, o, p, q, r, s int32
	if l2 == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if h == 0 {
		goto b
	}
	i = 1
	d = l0 + i
	b = l1
	e = l2 - i
	f = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	k = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if base.B2i32(e == j)|(base.B2i32(f != k)|base.B2i32(k == j)) != 0 {
		o = b
		p = f
		goto d
	}
	g = 1
	l = b + g
	n = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if n != 0 {
		d = d + g
		b = l
		e = e - g
		f = n
		goto c
	}
	o = l
	p = 0
d:
	q = o
	r = p
e:
	s = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	m.StepsLeft = a
	return r - s
a:
	m.StepsLeft = a
	return 0
b:
	q = l1
	r = 0
	goto e
}
func Fn23744(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	j := m.M
	var a, c, d, b, e, f, g, h, i int64
	a = 32
	c = int64(uint64(l3) >> (uint(a) % 64))
	d = int64(uint64(l1) >> (uint(a) % 64))
	b = 4294967295
	e = l3 & b
	f = l1 & b
	g = e * f
	h = int64(uint64(g)>>(uint(a)%64)) + e*d
	i = f*c + h&b
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = l1*l4 + l2*l3 + c*d + int64(uint64(h)>>(uint(a)%64)) + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = g&b | i<<(uint(a)%64)
	return
}
func Fn23961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, d, k, l, e, n, o, p, q, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if o&32 != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8459948, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[161]))
	if k == l {
		goto e
	}
	goto h
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p-9))))
	if q&32 != 0 {
		goto i
	}
	f = l2
j:
	g = f
	goto d
i:
	f = l3
	goto j
}
func Fn23967(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, k, l, e, n, f, o, p, g, q, r, s, i, t, j int32
	var u, v, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = l
d:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = n
f:
	if f == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 1 < uint32(o-l1) {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn5339(m, p, 8911521)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g < 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto g
	}
	j = g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5370(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = j
a:
	m.StepsLeft = b
	return c
c:
	e = 0
	goto d
e:
	f = 0
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn5339(m, s, 9059145)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i < 0 {
		c = d
		goto a
	}
	j = g + i
	goto h
}
func Fn23970(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, e, f, d, p, g, h, i, j, k, l, n, q, r, s int32
	var t int32
	o = m.G0
	c = o - 16
	m.G0 = c
	e = 44713696
	if 4294967232 <= uint32(l0-65) {
		f = l0
		d = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			m.StepsLeft = a - 1
			p = Fn23713(m, d)
			b = m.M
			a = m.StepsLeft
			g = 1
			h = p + d + g
			i = f - g
			if i != 0 {
				f = i
				d = h
				continue
			}
			break
			break
		}
		j = h
	} else {
		j = e
	}
	k = *(*int32)(unsafe.Add(b, _consts[185]))
	if k != 0 {
		n = k
	} else {
		l = 62910020
		*(*int32)(unsafe.Add(b, _consts[185])) = l
		n = l
	}
	q = *(*int32)(unsafe.Add(b, uint32(n)+20))
	m.StepsLeft = a - 1
	r = Fn23608(m, j, q)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	s = *(*int32)(unsafe.Add(b, _consts[186]))
	m.StepsLeft = a - 1
	Fn23671(m, s, l1, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23996(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, i, j, k, e, l, f, n int32
	_ = j
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	m.StepsLeft = a - 1
	c = Fn4497(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	j = Fn545(m, i, 0, 8831035, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn23998(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, d, l int32
	var n, o int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(h)
	n = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[188]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = o
	m.StepsLeft = b - 1
	Fn337(m, c, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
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
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn24000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = l2
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[52]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e == d {
		i = *(*int32)(unsafe.Add(a, _consts[52]))
		j = *(*int32)(unsafe.Add(a, uint32(i)+124))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = j + k<<4
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		o = *(*int64)(unsafe.Add(a, uint32(f)+4))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
		g = l
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	return
}
func Fn24007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, i, j, k, c, l, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if base.B2i32(e != -1)&base.B2i32(e <= d) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if g&32 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	i = Fn5936(m, l0, l3, l1, l2, 3)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8578056, 8983527)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if l != 0 {
		goto a
	}
	h = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g & -33
	goto d
b:
	m.StepsLeft = b
	return
}
func Fn24018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, n, e, o, f, p, i, q, j, r, s, k, t, l int32
	var u, v, d int32
	c = 0
	if l3 == c {
		f = c
		goto c
	}
	g = 58
	m.StepsLeft = a - 1
	h = Fn23705(m, l3, g)
	b = m.M
	a = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n == g {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	f = e - l3
c:
	p = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	i = Fn8852(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn8856(m, i, l3, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	if l0 == 0 {
		goto g
	}
	l = l0
h:
	m.StepsLeft = a - 1
	u = Fn6389(m, l, l2, j, l4, l1, l7, l6)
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
d:
	e = h
	goto e
f:
	m.StepsLeft = a - 1
	o = Fn23713(m, l3)
	b = m.M
	a = m.StepsLeft
	f = o
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	s = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	k = Fn11564(m, s, l8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == 0 {
		d = c
		goto b
	}
	l = k
	goto h
}
