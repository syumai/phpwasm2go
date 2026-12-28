package p132

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p126"
	"unsafe"
)

func Fn71(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, h, i, c, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		e = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			if j+l1 <= f {
				break
			}
			g = f << 1
			*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
			m.StepsLeft = a - 1
			h = Fn23728(m, e, g)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0))) = h
			e = h
			continue
			break
		}
	} else {
		i = 128
		if l1 <= i {
			c = i
		} else {
			c = l1
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
		m.StepsLeft = a - 1
		k = Fn23725(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = k
	}
	m.StepsLeft = a
	return
}
func Fn97(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, g, s, h, t, i, j, e, u int32
	var v, f, w, k, x int32
	var y, z int64
	_ = o
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	o = 46005736
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if p&4 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	i = h + (t|d)<<2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == -1 {
		goto a
	}
	e = j + h
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == u {
		goto e
	}
f:
	i = e + 12
	goto d
g:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	if k != 0 {
		goto h
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	goto g
a:
	f = 0
	goto b
c:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q) <= uint32(d) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	g = r + d<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s != 0 {
		f = g
		goto b
	}
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v == 0 {
		f = e
		goto b
	}
	goto f
h:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto i
	}
	m.StepsLeft = b
	return
}
func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, d, i, j, k int32
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn115(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 9060176
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	m.StepsLeft = b
	return c
b:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8728215, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, e, j, k, l, f, c, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	e = Fn5031(m, i, d*12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = 12
	c = e + l*f
	g = 4
	*(*int32)(unsafe.Add(a, uint32(c-g))) = l4
	*(*int32)(unsafe.Add(a, uint32(c-8))) = l3
	*(*int32)(unsafe.Add(a, uint32(c-f))) = (l1+k)<<(uint(g)%32) + l2 + 48
	m.StepsLeft = b
	return
}
func Fn198(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, i, f, j, d, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&12582912 == 4194304 {
		goto c
	}
a:
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8677872, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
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
d:
	m.StepsLeft = a
	return
c:
	d = c - 48
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = k + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, b, c, f, d, i, j, k, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(e, uint32(l2)+16))
	if c&2 != 0 {
		d = 8826788
		goto a
	}
	if c&1 != 0 {
		d = 8830717
		goto a
	}
	if c&268435456 != 0 {
		d = 8828794
		goto a
	}
	f = 0
	if c&64 == f {
		g = f
		goto b
	}
	d = 8826993
a:
	i = *(*int32)(unsafe.Add(e, uint32(l2)+4))
	*(*int32)(unsafe.Add(e, uint32(b))) = i
	m.StepsLeft = a - 1
	j = Fn4498(m, 0, d, b)
	e = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	g = j
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a
	return 0
}
func Fn272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, h, e, d, j, k, l, f int32
	g = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if l1 != 1 {
		f = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if h&2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+16)) = h | 2048
	f = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if e&2 != 0 {
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	if e&268435456 != 0 {
		goto f
	}
	d = 8478330
a:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	k = Fn4498(m, 0, 8827778, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	f = k
	goto b
d:
	d = 8451007
	goto a
e:
	d = 8732173
	goto a
f:
	d = 8603224
	goto a
g:
	m.StepsLeft = a
	return 0
}
func Fn286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, e, f, k, l, c, n, g, o, h, p, q int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+19)))
	if i&1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[4]))
	e = *(*int32)(unsafe.Add(b, uint32(j+d)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	k = Fn730(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
c:
	m.StepsLeft = a - 1
	n = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4552(m, c, l1, n)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = a - 1
	p = Fn285(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a
	return p
a:
	c = l0 + 132
	goto c
d:
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if f != 0 {
		c = f
		goto c
	}
	goto e
b:
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	h = o
	goto g
}
func Fn306(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, c, e, h int32
	if 7 < l0 {
		goto a
	}
	f = l0 << 2
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[5])))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[5]))) = g
	e = d
b:
	*(*int64)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn4517(m, 1, 8395544, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a - 1
	c = Fn23725(m, int32(int64(int32(4)<<(uint(l0)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = int32(1) << (uint(l0) % 32)
	e = c
	goto b
d:
	m.StepsLeft = a
	return 0
}
func Fn364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, f, j, g, k, l, d int32
	var n, o int64
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i&33554431 == 0 {
		d = 2
		goto a
	}
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&33554431 == f {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(e+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	k = Fn365(m, g, c+8, g, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
}
func Fn503(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, n, e, f, g, o, h, i, j, k, p, q, r int32
	c = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != c {
		goto a
	}
	f = l0 + 48
	g = 9
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == g {
		goto b
	}
	h = 14
	i = g
	j = f
	k = 1
c:
	m.StepsLeft = a - 1
	Fn691(m, i, k, 0, h, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a
	return
a:
	d = 1
	m.StepsLeft = a - 1
	Fn690(m, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = 0
		h = e
		i = c
		j = 0
		k = e
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn522(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, h, i, j, f, k int32
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = d
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	e = g - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == d {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4420(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
d:
	m.StepsLeft = b
	return
}
func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, i, j, e, k, f, l int32
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	m.StepsLeft = a - 1
	c = Fn4497(m, 0, l2, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn525(m, l0, c, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k - 1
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
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, c, u, i, j, g, h, k, l, v, w, n, e int32
	var o, f, p, x, q, y, z, A int32
	r = m.G0
	d = r - 16
	m.G0 = d
	m.StepsLeft = a - 1
	s = Fn525(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[9]))
	if c != l0 {
		goto d
	}
	q = c
e:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(d))) = l2
	y = *(*int32)(unsafe.Add(b, _consts[10]))
	z = *(*int32)(unsafe.Add(b, uint32(y)+116))
	m.StepsLeft = a - 1
	Fn807(m, q, s, z, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if u&1 != 0 {
		goto f
	}
	n = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+8))
	o = base.B2i32(e == c)
	if e == c {
		f = o
		goto a
	}
	if e != 0 {
		n = e
		goto g
	}
	f = o
a:
	p = f
h:
	if p == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[9]))
	q = x
	goto e
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if i == 0 {
		goto i
	}
	j = i + 1
	g = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = j - 1
	k = 0
	l = base.B2i32(h != k)
	if h == k {
		f = l
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	w = *(*int32)(unsafe.Add(b, uint32(v+g)))
	if w != c {
		j = h
		g = g + 4
		goto j
	}
	f = l
	goto a
i:
	p = 0
	goto h
}
func Fn547(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k, l int32
	e = m.G0
	c = e - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	m.StepsLeft = a - 1
	f = Fn4497(m, 0, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = h + 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn522(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4723(m, c+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn4517(m, 1, 8826882, c)
	b = m.M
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
}
func Fn548(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, i, c, d, u, j, k, g, h, l, n, v, w, o, e, p int32
	var f, q, x, r, y, z, s, A, B int32
	if l0 == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if t != 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	if d != c {
		goto e
	}
	r = i
f:
	m.StepsLeft = a - 1
	Fn518(m, r)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	s = 0
	m.StepsLeft = a - 1
	Fn4521(m, s, 8701931, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4698(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4517(m, 16, 8571859, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if u&1 != 0 {
		goto g
	}
	o = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(o)+8))
	p = base.B2i32(e == d)
	if e == d {
		f = p
		goto b
	}
	if e != 0 {
		o = e
		goto h
	}
	f = p
b:
	q = f
i:
	if q == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = x
	goto f
g:
	j = *(*int32)(unsafe.Add(b, uint32(c)+272))
	if j == 0 {
		goto j
	}
	k = j + 1
	g = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = k - 1
	l = 0
	n = base.B2i32(h != l)
	if h == l {
		f = n
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+288))
	w = *(*int32)(unsafe.Add(b, uint32(v+g)))
	if w != d {
		k = h
		g = g + 4
		goto k
	}
	f = n
	goto b
j:
	q = 0
	goto i
a:
	m.StepsLeft = a
	return
}
func Fn566(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, h, f, i, g int32
	e = 0
	base.MemoryFill(m, l0, e, int32(40))
	if l1 != 0 {
		goto a
	}
	g = e
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	c = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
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
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(i)
	g = d
	goto b
c:
	m.StepsLeft = a
	return
d:
	base.MemoryCopy(m, f, l1, c)
	goto e
}
func Fn581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, e, h, f, i, j, b int32
	if uint32(l1) <= 12 {
		goto c
	}
	d = l1 - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) <= uint32(d) {
		goto d
	}
	f = d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+f*20)+11)))
	if j&2 != 0 {
		b = 1
		goto a
	}
b:
	b = 0
a:
	return b
c:
	c = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if int32(uint32(g)>>(uint(l1<<(uint(c)%32))%32))&64 == 0 {
		goto b
	}
	b = c
	goto a
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if h&64 == 0 {
		goto b
	}
	f = e
	goto e
}
func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, i, g, j, h, k, l int32
	e = l1 - l0
	if uint32(e) <= uint32(l1) {
		goto b
	}
	f = 0
c:
	c = l2 + l0<<4
	d = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	f = e
	goto c
e:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+9))))
	if i == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(g)))
	h = j - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = h
	if h != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4697(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
a:
	c = c + 16
	d = d - 1
	goto d
f:
	m.StepsLeft = a
	return
}
func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g int32
	d = l0
	m.StepsLeft = c - 1
	b = Fn595(m, 44)
	a = m.M
	c = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	m.StepsLeft = c
	return b
}
func Fn610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, g, n, h int32
	i = l0
	m.StepsLeft = b - 1
	c = Fn595(m, 28)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	if l1 != 0 {
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		if l&65534 == 64 {
			d = 20
		} else {
			d = 4
		}
		e = *(*int32)(unsafe.Add(a, uint32(l1+d)))
		f = *(*int32)(unsafe.Add(a, _consts[12]))
		if uint32(e) < uint32(f) {
			g = e
		} else {
			g = f
		}
		h = g
	} else {
		n = *(*int32)(unsafe.Add(a, _consts[12]))
		h = n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b
	return c
}
func Fn614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, h, g, i, f, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if base.B2i32(uint32(b) < 4)|base.B2i32(1 < uint32(base.I32_popcnt(b))) == 0 {
		goto a
	}
	f = b
	d = l0
b:
	*(*int32)(unsafe.Add(c, uint32(d)+8)) = f + 1
	*(*int32)(unsafe.Add(c, uint32(d+f<<2)+12)) = l1
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a - 1
	e = Fn595(m, b<<3+12)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	g = b<<2 + 12
	if g != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(c, uint32(e)+8))
	f = i
	d = e
	goto b
c:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, e, l0, g)
	goto e
}
func Fn685(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, b, h, i, j, k, f int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c == 10 {
		goto b
	}
	e = l0
	b = c
c:
	switch b {
	case 0:
		f = 8615200
		goto a
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[13])))
	return k
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	e = d + 8
	b = g
	goto c
a:
	return f
e:
	f = 8660671
	goto a
d:
	return 8674610
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	return j + 16
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, j, k, l, f, n, g, h int32
	i = *(*int32)(unsafe.Add(b, _consts[7]))
	c = *(*int32)(unsafe.Add(b, uint32(i)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if j < e {
		h = e
		goto c
	}
a:
	m.StepsLeft = a - 1
	k = Fn714(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto d
	}
	g = 0
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	h = 1
c:
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	f = Fn709(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 0
		g = f
		goto e
	}
	m.StepsLeft = a
	return 0
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, g, h, i, j, k, l, e, f, n, q, r, o, s int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	d = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g + 4
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	i = *(*int32)(unsafe.Add(b, _consts[14]))
	if h == i {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn385(m, l0, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
e:
	d = d - 1
	goto a
b:
	j = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if k == j {
		goto f
	}
	l = k + 1
	e = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l - 1
	n = 0
	if f == n {
		goto h
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	r = *(*int32)(unsafe.Add(b, uint32(q+e)))
	if r != i {
		l = f
		e = e + 4
		goto g
	}
h:
	o = base.B2i32(f != n)
i:
	if o != 0 {
		goto e
	}
	goto c
f:
	o = 0
	goto i
d:
	m.StepsLeft = a
	return
}
func Fn784(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn782(m, l0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn836(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, e int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	h = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	d = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = 1725
	m.StepsLeft = a - 1
	j = Fn4588(m, 46008340, d, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	e = n - 1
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
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, d, h, i, j, e int32
	var f int64
	g = m.G0
	b = g - 32
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(c, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(c, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = l1
	m.StepsLeft = a - 1
	d = Fn3180(m, l0, 8, 0, b+12)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3109(m, l0, 8560885, 2, 1, 56, 8560845, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = d
c:
	m.G0 = b + 32
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	e = i
	goto c
}
func Fn839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, d, e, i, j, k, f int32
	var g int64
	h = m.G0
	b = h - 32
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(c, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	d = 8
	m.StepsLeft = a - 1
	e = Fn3180(m, l0, d, 0, b+d)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3109(m, l0, 8560885, 2, 1, 56, 8560845, 0)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = e
c:
	m.G0 = b + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(c, uint32(b)+20))
	f = j
	goto c
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, c, k, z, A, U, B, C, D, V, W, l, E, n, X, F int32
	var G, H, d, Y, o, e, f, p, I, q, J, K, r, g, s, h int32
	var L, N, O, t, u, i, P, v, Q, R, w, j, x, S, y int32
	T = m.G0
	c = T - 1024
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn23564(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	E = Fn23713(m, l)
	b = m.M
	a = m.StepsLeft
	if uint32(l2) <= uint32(E) {
		goto f
	}
	F = E + 1
	if F != 0 {
		goto g
	}
h:
	G = 0
i:
	H = G
j:
	if H == 0 {
		y = l1
		goto a
	}
	d = 8532440
	if (l1^d)&3 != 0 {
		goto k
	}
	if base.B2i32(l2 != 0) == 0 {
		w = l1
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
	if Y == 0 {
		goto l
	}
	if uint32(l2) < 4 {
		g = l2
		s = d
		h = l1
		goto c
	}
	o = l2
	e = d
	f = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	I = -2139062144
	if (16843008-p|p)&I != I {
		L = o
		N = e
		O = f
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = p
	q = 4
	J = f + q
	K = e + q
	r = o - q
	if 3 < uint32(r) {
		o = r
		e = K
		f = J
		goto m
	}
	g = r
	s = K
	h = J
c:
	if g == 0 {
		w = h
		goto b
	}
	L = g
	N = s
	O = h
n:
	t = L
	u = N
	i = O
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(P)
	if P == 0 {
		goto p
	}
	v = 1
	Q = i + v
	R = t - v
	if R != 0 {
		t = R
		u = u + v
		i = Q
		goto o
	}
	w = Q
b:
	j = 0
	x = w
d:
	if j != 0 {
		goto q
	}
r:
	S = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+(l2-base.B2i32(l2 != S))))) = uint8(S)
	y = l1
a:
	m.G0 = c + 1024
	m.StepsLeft = a
	return y
e:
	m.StepsLeft = a - 1
	k = Fn23564(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn23713(m, k)
	b = m.M
	a = m.StepsLeft
	if 1024 <= uint32(z) {
		goto s
	}
	B = z + 1
	if B != 0 {
		goto t
	}
u:
	C = 0
v:
	if C != 0 {
		goto w
	}
	D = c
x:
	m.StepsLeft = a - 1
	V = Fn5039(m, D)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto y
	}
	y = V
	goto a
s:
	A = 1023
	base.MemoryCopy(m, c, k, A)
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(c+A))) = uint8(U)
	C = 68
	goto v
t:
	base.MemoryCopy(m, c, k, B)
	goto u
w:
	D = 8532440
	goto x
y:
	m.StepsLeft = a
	return 0
f:
	if l2 == 0 {
		G = 68
		goto i
	}
	n = l2 - 1
	if n != 0 {
		goto z
	}
A:
	X = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+n))) = uint8(X)
	H = 68
	goto j
z:
	base.MemoryCopy(m, l1, l, n)
	goto A
g:
	base.MemoryCopy(m, l1, l, F)
	goto h
k:
	g = l2
	s = d
	h = l1
	goto c
l:
	j = l2
	x = l1
	goto d
p:
	j = t
	x = i
	goto d
q:
	base.MemoryFill(m, x, int32(0), j)
	goto r
}
func Fn856(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if b != 0 {
		goto d
	}
	i = 8567524
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	m.StepsLeft = c - 1
	Fn4521(m, 0, 8574019, d)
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
func Fn897(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, h int64
	var i, j, c, k, l int32
	if l1 != 0 {
		g = l0
		i = 0
	} else {
		e = 63
		f = l0 >> (uint(e) % 64)
		g = l0 ^ f - f
		i = base.I32_wrap_i64(int64(uint64(l0) >> (uint(e) % 64)))
	}
	*(*uint8)(unsafe.Add(d, uint32(l2))) = uint8(i)
	b = g
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = j - 1
		k = c + l3
		h = base.I64_div_u_s(b, int64(10))
		l = base.I32_wrap_i64(h*246+b) + 48
		*(*uint8)(unsafe.Add(d, uint32(k))) = uint8(l)
		if 9 < uint64(b) {
			b = h
			j = c
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(d, uint32(l4))) = 0 - c
	m.StepsLeft = a
	return k
}
func Fn904(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, c, d, i, j, k, f, l, n, o, p int32
	_ = k
	e = *(*int32)(unsafe.Add(b, _consts[17]))
	g = *(*int32)(unsafe.Add(b, uint32(e)+20))
	h = *(*int32)(unsafe.Add(b, uint32(e)+16))
	c = h
	d = g * 24
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	Fn4614(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	Fn5027(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[17])) = 0
	m.StepsLeft = a
	return
c:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if i != 0 {
		goto d
	}
e:
	f = 24
	c = c + f
	d = d - f
	goto b
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	k = Fn23551(m, j+16)
	b = m.M
	a = m.StepsLeft
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, d, l, ac, J, n, w, o, ad, K, p, x, q, ae, y int32
	var r, z, s, af, L, N, e, f, k, O, ag, t, A, ah, P, Q int32
	var R, S, B, T, C, h, i, u, U, ai, V, W, j, v, D, E int32
	var F, G, X, Y, Z, H, aa, I, ab int32
	g = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	c = l0
	d = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(c&3 == l)|base.B2i32(d == l) == l {
		goto g
	}
	e = c
	f = d
	k = base.B2i32(d != l)
b:
	if k == 0 {
		goto c
	}
	O = g & 255
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(O == ag)|base.B2i32(uint32(f) < 4) == 0 {
		goto h
	}
	T = e
	C = f
i:
	if C == 0 {
		goto c
	}
	h = T
	i = C
a:
	u = h
	U = i
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if g&255 == ai {
		goto k
	}
	V = 1
	W = U - V
	if W != 0 {
		u = u + V
		U = W
		goto j
	}
c:
	j = 0
l:
	if j == 0 {
		goto d
	}
	v = l0 - j + l1
	if l3 < v {
		goto m
	}
	D = v
n:
	E = 0
	if D == E {
		I = E
		goto e
	}
	F = l2
	G = j
	X = D
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if Y == Z {
		goto p
	}
	I = Y - Z
e:
	if I|base.B2i32(l4 == 0)&base.B2i32(v < l3) == 0 {
		goto d
	}
	ab = 1
	c = j + ab
	d = v - ab
	goto f
q:
	m.StepsLeft = a
	return j
d:
	goto q
g:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ac == g&255 {
		goto r
	}
	J = 1
	n = d - J
	w = 0
	o = c + J
	if base.B2i32(o&3 == w)|base.B2i32(n == w) != 0 {
		e = o
		f = n
		k = base.B2i32(n != w)
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ad == g&255 {
		h = o
		i = n
		goto a
	}
	K = 2
	p = d - K
	x = 0
	q = c + K
	if base.B2i32(q&3 == x)|base.B2i32(p == x) != 0 {
		e = q
		f = p
		k = base.B2i32(p != x)
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ae == g&255 {
		h = q
		i = p
		goto a
	}
	y = 3
	r = d - y
	z = 0
	s = c + y
	if base.B2i32(s&y == z)|base.B2i32(r == z) != 0 {
		e = s
		f = r
		k = base.B2i32(r != z)
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if af == g&255 {
		h = s
		i = r
		goto a
	}
	L = 4
	N = d - L
	e = c + L
	f = N
	k = base.B2i32(N != 0)
	goto b
r:
	h = c
	i = d
	goto a
h:
	t = e
	A = f
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = *(*int32)(unsafe.Add(b, uint32(t)))
	P = ah ^ O*16843009
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		h = t
		i = A
		goto a
	}
	R = 4
	S = t + R
	B = A - R
	if 3 < uint32(B) {
		t = S
		A = B
		goto s
	}
	T = S
	C = B
	goto i
k:
	j = u
	goto l
m:
	D = l3
	goto n
p:
	H = 1
	aa = X - H
	if aa != 0 {
		F = F + H
		G = G + H
		X = aa
		goto o
	}
	I = E
	goto e
}
func Fn990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var b, g, d, e, h, f, c, i, j, k, l int64
	b = *(*int64)(unsafe.Add(a, uint32(l3)))
	if b < l0 {
		g = *(*int64)(unsafe.Add(a, uint32(l4)))
		d = -1
		e = base.I64_div_s(l0+(b^d), l2)
		*(*int64)(unsafe.Add(a, uint32(l4))) = g + (e ^ d)
		h = *(*int64)(unsafe.Add(a, uint32(l3)))
		f = h + (e+1)*l2
		*(*int64)(unsafe.Add(a, uint32(l3))) = f
		c = f
	} else {
		c = b
	}
	if l1 <= c {
		i = *(*int64)(unsafe.Add(a, uint32(l4)))
		j = base.I64_div_u_s(c, l2)
		*(*int64)(unsafe.Add(a, uint32(l4))) = i + j
		k = *(*int64)(unsafe.Add(a, uint32(l3)))
		l = base.I64_rem_s(k, l2)
		*(*int64)(unsafe.Add(a, uint32(l3))) = l
	} else {
	}
	return
}
func Fn992(m *base.Module, l0 int32) int64 {
	d := m.M
	var h, b, e, i, j, a, f, g, c, k, l int64
	h = *(*int64)(unsafe.Add(d, uint32(l0)+16))
	b = *(*int64)(unsafe.Add(d, uint32(l0)+8))
	if 2 < b {
		e = -3
	} else {
		e = 9
	}
	i = base.I64_div_s((e+b)*153+2, int64(5))
	j = *(*int64)(unsafe.Add(d, uint32(l0)))
	a = j - base.I64_extend_i32_u(base.B2i32(b < 3))
	if a < 0 {
		f = a - 399
	} else {
		f = a
	}
	g = base.I64_div_s(f, int64(400))
	c = g*-400 + a
	k = base.I64_div_s(c, int64(4))
	l = base.I64_div_s(c, int64(-100))
	return h + i + g*146097 + k + c*365 + l - 719469
}
func Fn1062(m *base.Module, l0 int32) {
	c := m.StepsLeft
	b := m.M
	var g, a, d, h, i, j, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = g
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if base.B2i32(d == 9)|base.B2i32(d == 32) != 0 {
		e = 1
		goto b
	}
	if d != 194 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if j != 160 {
		goto a
	}
	e = 2
b:
	f = e + a
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	a = f
	goto c
e:
	m.StepsLeft = c
	return
a:
	goto e
d:
	if d != 226 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if h != 128 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if i != 175 {
		goto a
	}
	e = 3
	goto b
}
func Fn1079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, c, e, i, j, k, f, d, l, g, n, o, p int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	if b < 0 {
		h = *(*int64)(unsafe.Add(a, uint32(l1)))
		c = -1
		e = 1000000
		i = base.I64_div_u_s(b^c, e)
		*(*int64)(unsafe.Add(a, uint32(l1))) = h + (i ^ c)
		j = *(*int64)(unsafe.Add(a, uint32(l0)))
		k = base.I64_rem_s(j^c, e)
		f = 999999 - k
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		d = f
	} else {
		d = b
	}
	if 1000000 <= uint64(d) {
		l = *(*int64)(unsafe.Add(a, uint32(l1)))
		g = 1000000
		n = base.I64_div_u_s(d, g)
		*(*int64)(unsafe.Add(a, uint32(l1))) = l + n
		o = *(*int64)(unsafe.Add(a, uint32(l0)))
		p = base.I64_rem_s(o, g)
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
	} else {
	}
	return
}
func Fn1095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o int32
	_, _ = j, n
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	f = Fn4436(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	d = Fn4584(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	i = *(*int32)(unsafe.Add(b, uint32(l0-20)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	j = Fn4595(m, d, 8681281, 13, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1221(m, l0-24, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4595(m, d, 8688948, 8, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1099(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, g, f, h, i, j, k int32
	d = l0 - 4
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	m.StepsLeft = a - 1
	Fn1000(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4411(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	f = g - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	goto d
e:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn1117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, e, c, i, f, j, k, l, g int32
	d = *(*int32)(unsafe.Add(b, _consts[18]))
	if d != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(b, _consts[18])) = e
	c = *(*int32)(unsafe.Add(b, _consts[19]))
	if c == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	f = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4681(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(b, _consts[19])) = g
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	Fn4982(m, d)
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
	m.StepsLeft = a - 1
	Fn4420(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1247(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, i, j, k, l, n, c, o, p, e, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+256))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, i, d, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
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
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	e = Fn142(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
}
func Fn1275(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, f, g, j, k, l, n, o, c, p, q, r, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e != 0 {
		goto c
	}
	f = d
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn998(m, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if p == 0 {
		goto f
	}
b:
	m.StepsLeft = b - 1
	Fn1269(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn996(m, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		f = i
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	Fn1154(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1274(m, q, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var f, g, h, i, b, d, l, c, j, n, e int32
	f = 0
	if 65535 < uint32(l1) {
		e = f
		goto a
	}
	g = l0
	h = l0 + l2<<2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h - 4
	b = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) < uint32(b) {
		e = f
		goto a
	}
	d = 2
	l = base.I32_div_s((i-b)>>(uint(d)%32), d)
	c = b + l<<(uint(d)%32)
	j = int32(*(*uint16)(unsafe.Add(k, uint32(c))))
	if l1 < j {
		g = b
		h = c
		goto b
	}
	if uint32(j) < uint32(l1) {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(k, uint32(c)+2)))
	e = n
a:
	m.StepsLeft = a
	return e
d:
	b = c + 4
	goto c
}
func Fn1312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, h, f, n, g, o, p, i, q, j, k, l, r int32
	_ = o
	d = l0 + 32
	c = l2 - l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto a
	}
	g = c
b:
	m.StepsLeft = b - 1
	o = Fn5063(m, d, g, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = g
	k = i
	l = q
d:
	if c != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	m.StepsLeft = b
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = h + c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(f) < uint32(n) {
		j = f
		k = e
		l = h
		goto d
	}
	g = f
	goto b
c:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, k+l+16, l1, c)
	goto f
}
func Fn1347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, w, x, c, n, o, y, d, e, p, q, z, r, A, f, g int32
	var h, s, t, u, i, v, j, k int32
	l = 0
	w = *(*int32)(unsafe.Add(b, _consts[22]))
	if w == l {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[23]))
	c = x
d:
	if c == 0 {
		k = l
		goto a
	}
	n = 0
	if n < c {
		goto e
	}
	o = n
f:
	y = *(*int32)(unsafe.Add(b, _consts[24]))
	d = o
	e = y
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = base.B2i32(d != p)
	if d == p {
		k = q
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	r = *(*int32)(unsafe.Add(b, uint32(z)))
	A = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if l1 == A {
		goto h
	}
i:
	d = d - 1
	e = e + 4
	goto g
a:
	m.StepsLeft = a
	return k
c:
	c = 0
	goto d
e:
	o = c
	goto f
h:
	f = 0
	if l1 == f {
		j = f
		goto b
	}
	g = r + 16
	h = l0
	s = l1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t == u {
		goto k
	}
	j = t - u
b:
	if j == 0 {
		k = q
		goto a
	}
	goto i
k:
	i = 1
	v = s - i
	if v != 0 {
		g = g + i
		h = h + i
		s = v
		goto j
	}
	j = f
	goto b
}
func Fn1398(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, b, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	b = c
a:
	if b == 0 {
		goto c
	}
	h = b
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	b = e
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto e
	}
	h = g
	goto d
}
func Fn1447(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, i, c, d, j, g, k, l, h int32
	f = 0
	m.StepsLeft = a - 1
	e = Fn1440(m, l0, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	h = f
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(k)
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = d
	goto c
d:
	base.MemoryCopy(m, g, e, c)
	goto e
}
func Fn1538(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var s, i, L, e, f, c, j, k, N, t, u, v, l, w, x, y int32
	var O, z, P, A, g, h, B, Q, C, D, R, d, n, o, p, E int32
	var F, q, S, G, T, U, r, H, I, J, K int32
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 624 <= uint32(s) {
		i = 0
		L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if L == i {
			e = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = l1 + e
				if e == 908 {
					break
				}
				y = f + 8
				O = *(*int32)(unsafe.Add(a, uint32(f+1596)))
				z = *(*int32)(unsafe.Add(a, uint32(f+12)))
				P = *(*int32)(unsafe.Add(a, uint32(y)))
				A = 1
				*(*int32)(unsafe.Add(a, uint32(y))) = O ^ int32(uint32(z&2147483646|P&-2147483648)>>(uint(A)%32)) ^ (0-z&A)&-1727483681
				e = e + 4
				continue
				break
			}
			c = f + 12
			j = -396
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				k = c - 4
				N = *(*int32)(unsafe.Add(a, uint32(k)))
				t = N & -2147483648
				u = *(*int32)(unsafe.Add(a, uint32(c-912)))
				if j != 0 {
					v = *(*int32)(unsafe.Add(a, uint32(c)))
					l = 1
					*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(t|v&2147483646)>>(uint(l)%32)) ^ (0-v&l)&-1727483681 ^ u
					c = c + 4
					j = j + l
					continue
				}
				break
				break
			}
			w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			x = 1
			*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(w&2147483646|t)>>(uint(x)%32)) ^ (0-w&x)&-1727483681 ^ u
		} else {
			g = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = l1 + g
				if g != 908 {
					B = h + 8
					Q = *(*int32)(unsafe.Add(a, uint32(h+1596)))
					C = *(*int32)(unsafe.Add(a, uint32(B)))
					D = 1
					R = *(*int32)(unsafe.Add(a, uint32(h+12)))
					*(*int32)(unsafe.Add(a, uint32(B))) = Q ^ (0-C&D)&-1727483681 ^ int32(uint32(R&2147483646|C&-2147483648)>>(uint(D)%32))
					g = g + 4
					continue
				}
				break
				break
			}
			d = h + 12
			n = -396
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				o = d - 4
				p = *(*int32)(unsafe.Add(a, uint32(o)))
				E = p & -2147483648
				F = *(*int32)(unsafe.Add(a, uint32(d-912)))
				if n != 0 {
					q = 1
					S = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&q)&-1727483681 ^ int32(uint32(S&2147483646|E)>>(uint(q)%32)) ^ F
					d = d + 4
					n = n + q
					continue
				}
				break
				break
			}
			G = 1
			T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&G)&-1727483681 ^ int32(uint32(T&2147483646|E)>>(uint(G)%32)) ^ F
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		r = U
	} else {
		r = s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	H = *(*int32)(unsafe.Add(a, uint32(l1+r<<2)+8))
	I = int32(uint32(H)>>11) ^ H
	J = I<<7&-1658038656 ^ I
	K = J<<15&-272236544 ^ J
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(int32(uint32(K)>>18) ^ K)
	m.StepsLeft = b
	return
}
func Fn1701(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, i, d, j, e, k int32
	var l int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 1 {
		l = *(*int64)(unsafe.Add(a, uint32(l1-8)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	c = Fn1714(m, 9683028)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9683028
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	d = Fn4552(m, i+44, 8668474, 8)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		e = j
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
	m.StepsLeft = b
	return
}
func Fn1717(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, c, l, e, f, g, h, i, j, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d)+252))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0-e)))
	*(*int32)(unsafe.Add(a, uint32(c-e))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn4415(m, c, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	h = c - 4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	goto c
d:
	base.MemoryCopy(m, i, g, j)
	goto e
}
func Fn1798(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, g, u, h, i, v, j, k, l, n, w, x, y, c, o int32
	var p, q, z, e, r, A, d, B, s int32
	var C int64
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto c
	}
	i = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((v-7)&255) < 2 {
		goto d
	}
	j = 1
	k = 9
	l = i
	n = 6
e:
	m.StepsLeft = b - 1
	Fn691(m, k, j, 0, n, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	x = Fn1792(m, i, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn1794(m, x, 1)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&65280 == 0 {
		d = c
		goto b
	}
	if o&255 == 10 {
		goto g
	}
	e = c
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	d = e
b:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	s = B
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	m.StepsLeft = b
	return
c:
	g = 1
	m.StepsLeft = b - 1
	Fn690(m, g, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		h = 0
		j = h
		k = f
		l = 0
		n = h
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	s = 2
	goto i
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if z == 0 {
		d = q
		goto b
	}
	e = q
	goto h
}
func Fn1851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l1))) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	return
}
func Fn1888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, d, c, e, p, q, f, r, g, h, i, j, s, k, l int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 0
	c = o
	e = n
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, _consts[25]))
	q = *(*int32)(unsafe.Add(b, uint32(p+d)))
	m.StepsLeft = a - 1
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	h = 24
	i = e + h
	j = c + h
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c+32))))
	if s != 0 {
		d = d + 4
		c = j
		e = i
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	l = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a
	return base.B2i32(uint32(l) < uint32(k)) - base.B2i32(uint32(k) < uint32(l))
b:
	m.StepsLeft = a
	return 0
c:
	if f <= 0 {
		goto d
	}
	g = 1
e:
	m.StepsLeft = a
	return g
d:
	g = -1
	goto e
}
func Fn1949(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, h, i, f, c, j, k, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if h&64 != 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		f = i - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = f
		if f != 0 {
		} else {
			m.StepsLeft = b - 1
			Fn23726(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if j&64 != 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			g = k - 1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.StepsLeft = b - 1
				Fn23726(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn23726(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn1950(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, h, i, f, j, c, k, l, g, n, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
}
func Fn2020(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, d, n, o, e, f, p, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = Fn4551(m, i+44, 8526127, 17)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = 0
	m.StepsLeft = a - 1
	Fn3256(m, j, l0+8, l, c, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if o == 4 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4698(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e < 0 {
		goto d
	}
	f = e
e:
	g = f
	goto c
d:
	f = -1
	goto e
}
func Fn2026(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, e, k, l int32
	_ = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+136))
	m.StepsLeft = a - 1
	g = Fn4613(m, f, base.I32_rotl(l0, int32(29)))
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+136))
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4614(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+136))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	if k&1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+136)) = 0
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn23726(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn2045(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, d, k int32
	_ = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, l0+16)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if d&65280 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	g = Fn524(m, f, 8546200, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	goto d
}
func Fn2053(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, k, f, g, l, c, n, o, h, d, p, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if f == 0 {
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	c = l
a:
	n = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(c) <= 4 {
		goto c
	}
	h = 8560776
d:
	m.StepsLeft = b - 1
	d = Fn286(m, n, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[28])))
	h = o
	goto d
}
func Fn2056(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, c, F, l, h, G, n, o, p, q, H, r, I, J, s int32
	var i, K, d, e, t, L, j, u, v, N, w, O, x, y, f, g int32
	var z, k, A, B int32
	var P, Q, C int64
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5030(m, (D-int32(uint32(E^-1)>>30)&1)<<4+104)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 56
	base.MemoryFill(m, c, int32(0), l)
	h = c + l
	m.StepsLeft = b - 1
	Fn4407(m, h, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == n {
		goto b
	}
	p = c + 88
	q = o << 4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if H&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(I+r)))
	s = J
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K != 1 {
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
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	k = 16
	A = z - k
	if A != 0 {
		f = f + k
		g = g + k
		z = A
		goto f
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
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
	L = *(*int32)(unsafe.Add(a, uint32(d+t)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if v&65280 != 0 {
		goto h
	}
i:
	w = 12
	O = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = O
	x = 16
	y = d + x
	if y != i+q {
		d = y
		e = e + x
		goto g
	}
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	goto i
}
func Fn2108(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, n, e, o, p, q, r, s, h, t, i, u, j, b, k, f int32
	var v, w, x, y, g, z, l int32
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 60 {
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if p != 36 {
		b = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if q != 50 {
		b = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if r != 121 {
		b = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if s != 36 {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if 9 < uint32((h-48)&255) {
		b = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	i = t - 48
	if 9 < uint32(i&255) {
		b = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if u != 36 {
		b = d
		goto a
	}
	j = i&255 + (h*10+32)&254
	*(*int32)(unsafe.Add(a, uint32(e+12))) = j
	b = base.B2i32(uint32(j-4) < 28)
a:
	if b != 0 {
		goto c
	}
	l = 1
d:
	m.G0 = e + 16
	m.StepsLeft = c
	return l
c:
	k = 12
	if l1 == 0 {
		g = k
		goto b
	}
	m.StepsLeft = c - 1
	f = Fn4552(m, l1, 8423551, 4)
	a = m.M
	c = m.StepsLeft
	if f == 0 {
		g = k
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if v == 4 {
		goto e
	}
	m.StepsLeft = c - 1
	x = Fn4711(m, f, 0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	g = x
b:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.B2i32(z != g)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w
	goto b
f:
	m.StepsLeft = c
	return 0
}
func Fn2307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, e, c, h, d, i, j, f int32
	if uint32(l2) <= uint32(l1) {
		f = l2
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if g != 58 {
		goto b
	}
	e = l1 + 1
	c = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(l2) {
		goto d
	}
	d = l2
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(i)+40)) = e
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(j)+44)) = d
	f = d
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return l1
f:
	c = c + 1
	goto c
d:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32((h-48)&255) <= 9 {
		goto f
	}
	d = c
	goto e
}
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, g, q, h, i, j, b, k, l, r, n, o, p, d int32
	e = 254
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		d = e
		goto a
	}
	if uint32(l3) < 65536 {
		goto b
	}
	if uint32(l2) < uint32(f+4) {
		d = e
		goto a
	}
	c = int32(uint32(l3-65536)>>10) | 55296
	if l0 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	i = int32(uint32(c) >> 8)
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(i)
	b = l3&1023 | 56320
	k = 4
e:
	if l0 != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b)
	o = int32(uint32(b) >> 8)
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	d = k
a:
	return base.I32_extend8_s(d)
b:
	b = l3
	k = 2
	goto e
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	q = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(q)
	i = c
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	r = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(r)
	o = b
	goto g
}
func Fn2669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, l, n, d, o, e, p, q, r, c int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch f - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
		c = 0
	}
b:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	d = Fn2700(m, 8809584, 1, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn2671(m, l0+4, l1)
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
	q = Fn2700(m, 8809502, 1, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto b
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	l = Fn2670(m, k, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	i = Fn2700(m, g, h, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn2672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, h, i, j, k, l, n, f, o, p, q, g int32
	c = l1 + 1
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if uint32(h) < uint32(c) {
		goto a
	}
	f = e
b:
	if l1 != 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(g)
	m.StepsLeft = b
	return g
a:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	j = Fn2622(m, d, i, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = n
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 2
c:
	base.MemoryCopy(m, f, l0, l1)
	goto d
}
func Fn2674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, z, A, g, o, p, q, h, r, e, B, c, s, C, t int32
	var u, D, v, E, F, i int32
	var j, w, x, k, y, l, d, G int64
	n = l2 + l4<<3
	j = 0
	if uint32(l1) <= uint32(l0) {
		goto f
	}
	f = l0 + 1
	if uint32(l1) <= uint32(f) {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z != 48 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A|32 != 120 {
		goto g
	}
	g = l0 + 2
	w = 16
	o = 10623488
h:
	p = 20
	if uint32(l1) <= uint32(g) {
		c = p
		d = j
		goto a
	}
	q = g
	h = p
	r = o
	x = w
i:
	e = q
	k = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(e) {
		c = h
		d = k
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	y = int64(*(*uint8)(unsafe.Add(b, uint32(r+B))))
	if y == 255 {
		goto k
	}
	l = x*k + y
	if uint64(l) < 4294967296 {
		e = e + 1
		k = l
		goto j
	}
	c = h
	d = l
a:
	*(*int64)(unsafe.Add(b, uint32(n))) = d
	switch c {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	m.StepsLeft = a - 1
	u = Fn2647(m, l0, 7)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if u != 0 {
		i = u
		goto d
	}
l:
	G = *(*int64)(unsafe.Add(b, uint32(n)))
	if uint64(G) < 256 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn2647(m, l0, 8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if v != 0 {
		i = v
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(l3)))
	if F == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l4
e:
	i = 0
d:
	m.StepsLeft = a
	return i
m:
	m.StepsLeft = a - 1
	s = Fn2647(m, l0, 6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if s != 0 {
		goto n
	}
	t = 12
o:
	m.StepsLeft = a
	return t
f:
	c = 1
	d = j
	goto a
c:
	q = l0
	h = 0
	r = 10623232
	x = 10
	goto i
g:
	g = f
	w = 8
	o = 10632304
	goto h
k:
	c = 1
	d = 0
	goto a
b:
	m.StepsLeft = a
	return 0
n:
	t = s
	goto o
}
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		base.MemoryCopy(m, e, g, c)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(f)
	m.StepsLeft = b
	return f
}
func Fn2700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, l, f, n, o, h, p, i, j, k, q int32
	_ = n
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) == c {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
a:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != 0 {
		goto c
	}
	f = l1
d:
	m.StepsLeft = b - 1
	n = Fn5063(m, l2, f, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = f
	j = h
	k = p
f:
	if l1 != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = g + l1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(e) < uint32(l) {
		i = e
		j = d
		k = g
		goto f
	}
	f = e
	goto d
e:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, j+k+16, l0, l1)
	goto h
}
func Fn2707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, h, f, i, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e != 0 {
		goto a
	}
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	m.StepsLeft = b
	return 0
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(i)
	g = 262
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, f, e, c)
	goto e
}
func Fn2708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, h, f, i, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e != 0 {
		goto a
	}
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	m.StepsLeft = b
	return 0
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(i)
	g = 262
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, f, e, c)
	goto e
}
func Fn2725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, k, l, n, d, e int32
	var o int64
	_ = i
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a
	return e
b:
	if l0 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if h != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4699(m, c+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = o
f:
	n = *(*int32)(unsafe.Add(b, _consts[6]))
	if n != 0 {
		goto g
	}
	d = 0
h:
	e = d
	goto c
d:
	m.StepsLeft = a - 1
	Fn4698(m, l1)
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
e:
	m.StepsLeft = a - 1
	i = Fn794(m, c, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto f
g:
	d = -1
	goto h
}
func Fn2825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, k, l, d int32
	c = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(c)
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e = Fn3186(m, l0, l1, 511, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		d = c
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 9 < uint32((g-48)&255) {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if 9 < uint32((h-48)&255) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	if 9 < uint32((i-48)&255) {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if j != 32 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn23697(m, l1, 0, 10)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
c:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn2878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, p, c, d, j, k, l, f, q, n, r, e, g, h, s, t int32
	var o int32
	i = 0
	p = m.G0
	c = p - 1024
	m.G0 = c
	d = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l2) {
		goto b
	}
	n = i
c:
	m.G0 = c + 1024
	m.StepsLeft = a
	return n
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = r
	g = c
	h = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	d = f + d
	goto a
b:
	j = 1024
	k = l2 - d
	if uint32(j) <= uint32(k) {
		goto g
	}
	l = k
h:
	m.StepsLeft = a - 1
	f = Fn3177(m, l1, c, l)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	if f != 0 {
		goto d
	}
	n = -1
	goto c
g:
	l = j
	goto h
i:
	m.StepsLeft = a
	return 0
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = *(*int32)(unsafe.Add(b, uint32((s^e)&255<<2)+uint32(_consts[29])))
	o = 1
	e = t ^ int32(uint32(e)>>8)
	g = g + o
	h = h - o
	goto e
}
func Fn2908(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
c:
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
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[31]))
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d&65280 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	m.StepsLeft = b
	return
}
func Fn2911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, g, d, i, j, k, e, f int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	g = -1
	m.StepsLeft = a - 1
	d = Fn23663(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == -1 {
		f = g
		goto b
	}
	if 0 < l1 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
f:
	f = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(d)
	m.StepsLeft = a - 1
	j = Fn1327(m, c+15, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(l3) <= uint32(e) {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = e + 1
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(d)
	goto f
}
func Fn2912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, k, l, d, e, f, g int32
	_ = j
	h = l1
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(h)
	if 0 < l0 {
		goto a
	}
b:
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(l3) <= uint32(d) {
		g = -1
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	f = e
e:
	g = f & 255
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a - 1
	j = Fn1327(m, c+15, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	f = l
	goto e
}
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, b, h, i, j, k, c, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	if h == 4 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4711(m, l0, 0)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j
c:
	e = 16711935
	if l2 != 0 {
		goto d
	}
	f = c
e:
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = f
	if l1 != 0 {
		goto f
	}
g:
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	i = *(*int32)(unsafe.Add(d, uint32(l0)))
	c = i
	goto c
b:
	m.StepsLeft = a
	return
d:
	f = int32(uint32(base.I32_rotr(c, int32(24))&e|base.I32_rotr(c&e, int32(8))) >> (uint(32-l1<<3) % 32))
	goto e
f:
	base.MemoryCopy(m, l3, b+12, l1)
	goto g
}
func Fn2986(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, d, f, g, l, n, o int32
	m.StepsLeft = a - 1
	Fn1414(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8703301
	*(*int32)(unsafe.Add(b, uint32(c))) = 8429847
	m.StepsLeft = a - 1
	Fn1417(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 16
	m.G0 = c + e
	k = m.G0
	d = k - e
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn342(m, 8632507, 13)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto b
	}
	g = 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(d))) = 8617348
	m.StepsLeft = a - 1
	Fn1417(m, 2, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn1416(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1470(m, l0)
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
	g = f + e
	goto c
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, p, q, r, s, d, g, t, e, h, u, f, c int32
	var i, v, w, x, y, z, j int32
	_, _ = u, z
	if l3&4096 != 0 {
		goto d
	}
	if l3&1024 == 0 {
		goto e
	}
f:
	s = m.G0
	d = s - 16
	m.G0 = d
	m.StepsLeft = a - 1
	g = Fn23539(m, l1, d+12, 62909712, 62909716, 1)
	b = m.M
	a = m.StepsLeft
	if g == -1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	e = Fn23534(m, g, t, 67117060)
	b = m.M
	a = m.StepsLeft
	if e == -1 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn23535(m, e)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		f = h
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn23524(m, e)
	b = m.M
	a = m.StepsLeft
	f = 0
a:
	c = f
h:
	m.G0 = d + 16
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn3169(m, 10671092, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if i != 0 {
		j = i
		goto i
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn23726(m, x)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn23726(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	z = Fn23524(m, w)
	b = m.M
	a = m.StepsLeft
b:
	j = 0
i:
	m.StepsLeft = a
	return j
d:
	k = 9705024
	l = *(*int32)(unsafe.Add(b, _consts[33]))
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, k, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return o
	}
c:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	q = Fn1445(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto b
	}
	goto f
g:
	*(*int32)(unsafe.Add(b, _consts[35])) = 44
	c = 0
	goto h
}
func Fn3099(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, f, i, j, k, l, n, o int32
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		m.StepsLeft = a
		return
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	f = h - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4982(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4982(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = g
	goto c
d:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn3115(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, e, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn817(m, h, i, 8479903, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if e&65280 != 0 {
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
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	goto d
}
func Fn3116(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[37]))
	if c == e {
		goto b
	}
c:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if f != 0 {
		goto d
	}
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if h != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[37])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4698(m, c+8)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4698(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn3213(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto i
}
func Fn3161(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, c, d, j, f, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn23482(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(k)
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
	base.MemoryCopy(m, f, e, c)
	goto d
}
func Fn3181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, j, k, l, n, o, e, p, f int32
	c = 0
	if l2 == c {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if j != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn3182(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
e:
	if e == 0 {
		f = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = p | -2147483648
	f = e
a:
	m.StepsLeft = a
	return f
c:
	d = 0
	m.StepsLeft = a - 1
	Fn3109(m, l0, d, 8, d, 13, 8702171, d)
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
	k = Fn3174(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
	goto e
}
func Fn3203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, f, c, q, d, e, g, r, h, i, j, k, s, t, l, u int32
	var v, n, o int32
	p = m.G0
	f = 16
	c = p - f
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = l0 + f
	e = q
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	r = Fn23589(m, g)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto d
	}
e:
	i = 1
	d = d + i
	e = e - i
	goto b
f:
	if j != -1 {
		goto g
	}
	o = -1
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return o
a:
	goto f
c:
	j = 0
	goto a
d:
	h = g - 43
	if base.B2i32(3 < uint32(h))|base.B2i32(h == 1) != 0 {
		j = -1
		goto a
	}
	goto e
g:
	k = *(*int32)(unsafe.Add(b, _consts[38]))
	if k == 0 {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	u = Fn4587(m, l, l0, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto k
	}
	if u != 0 {
		goto l
	}
	n = -1
m:
	o = n
	goto h
i:
	m.StepsLeft = a - 1
	Fn3204(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(b, _consts[38]))
		l = t
		goto j
	}
k:
	m.StepsLeft = a
	return 0
l:
	n = 0
	goto m
}
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, e, b, h, f, d, i, j, k int32
	var l int64
	g = m.G0
	e = 48
	b = g - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l0 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = h
	} else {
		f = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	m.StepsLeft = c - 1
	j = Fn3254(m, b, d)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	m.G0 = b + 48
	m.StepsLeft = c
	return j
}
func Fn3269(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, d, e, f, j int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1&256 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, _consts[6]))
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	d = l1 & 15
	if d == 6 {
		goto d
	}
	e = 8736204
e:
	if d == 5 {
		goto f
	}
	f = e
g:
	m.StepsLeft = a - 1
	Fn3268(m, l1, f, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return
c:
	if l1&512 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn547(m, 8634861, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a
	return
d:
	e = 8736150
	goto e
f:
	f = 8736226
	goto g
}
func Fn3325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, c, i, e, j, k, l int32
	_ = g
	f = m.G0
	d = f - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	g = Fn3324(m, l0, l1, l2, l3, d+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	e = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&-1008 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4681(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4697(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3343(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, j, k, l, i, d, c, n, e, o, f, g, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[39])))
	if j == 1 {
		goto c
	}
	i = h
d:
	d = l0
	c = i
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e&1 == 0 {
		c = e
		goto a
	}
	f = e & -2
	if f != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	k = Fn3344(m, l0, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		i = k & -2
		goto d
	}
b:
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, _consts[7]))
	p = int32(*(*uint8)(unsafe.Add(b, _consts[39])))
	if p != 1 {
		d = g
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3344(m, g, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = g
	c = q & -2
	goto a
}
func Fn3370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, f, g, k, l, h, n, o, p, q int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 0 {
		goto b
	}
	e = d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k == 0 {
		goto d
	}
	h = g
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4733(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return q + 28
b:
	m.StepsLeft = a - 1
	Fn3321(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 46101488
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3321(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 46101488
	goto e
}
func Fn3379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, j, k, f, l, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + k
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = j << (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3378(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, e, j, k, f, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + k
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = j << (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3378(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, e, k, l, f, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + l
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = k << (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3378(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, j, k, f, l, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + k
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = j >> (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3383(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, e, j, k, f, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + k
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = j >> (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3383(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, e, k, l, f, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(31 < uint32(e)) {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + l
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(f))) = k >> (uint(e) % 32)
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3383(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3397(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, h, i, j, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + k
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i | j
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3396(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + l
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = j | k
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3396(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, h, i, j, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + k
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i & j
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3400(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + l
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = j & k
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3400(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, h, i, j, k, e, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + k
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i ^ j
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	l = Fn3404(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn3406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + l
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = j ^ k
		m.StepsLeft = b
		return l1 + 28
	}
a:
	m.StepsLeft = b - 1
	n = Fn3404(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
	m.StepsLeft = b
	return 0
}
func Fn3415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, f, g, k, l, h, n, o, p, q int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 0 {
		goto b
	}
	e = d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k == 0 {
		goto d
	}
	h = g
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4730(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return q + 28
b:
	m.StepsLeft = a - 1
	Fn3321(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 46101488
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3321(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 46101488
	goto e
}
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, f, g, k, l, h, n, o, p, q int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 0 {
		goto b
	}
	e = d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k == 0 {
		goto d
	}
	h = g
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4736(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return q + 28
b:
	m.StepsLeft = a - 1
	Fn3321(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 46101488
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3321(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 46101488
	goto e
}
func Fn3509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, k, d, e, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = b
		return
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if i == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l2)))
		j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		k = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		d = l4 + k
		e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		if e&65280 == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
		}
	}
	m.StepsLeft = b
	return
}
func Fn3632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, h, i, f, j, c, k, l, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h == 0 {
		goto a
	}
	f = e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn3615(m, l0+g, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n + 56
a:
	m.StepsLeft = b - 1
	Fn3321(m, d, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		f = 46101488
		goto b
	}
e:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto d
}
func Fn3636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, f, k, c, g, h, i, l, n int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e == 12 {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		c = f
		g = k
	} else {
		c = d
		g = e
	}
	if g == 4 {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = h + 1
		if i < h {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
			*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = i
		}
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	l = Fn3637(m, l0, l1)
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
func Fn3642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, f, k, c, g, h, i, l, n int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e == 12 {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		c = f
		g = k
	} else {
		c = d
		g = e
	}
	if g == 4 {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = h - 1
		if h <= i {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
			*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = i
		}
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	l = Fn3643(m, l0, l1)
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
func Fn3712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, e, i, f, j, k, l, n, o int32
	var p int64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = p
a:
	m.StepsLeft = b - 1
	n = Fn3710(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.StepsLeft = b
	return n
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if h == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn3818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, c, k, d, l, e, n, o, p int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn684(m, f, l0+g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+i)+8)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return p + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, e, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn3277(m, h, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if j&6 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4697(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return q
b:
	m.StepsLeft = b
	return 0
}
func Fn4034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, e, f, k, l, n, g, o int32
	var p int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = d + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 1
	if int32(uint32(j)>>(uint(e<<(uint(f)%32)+6)%32))&f != 0 {
		m.StepsLeft = b - 1
		k = Fn4029(m, l0, l1, e, c)
		a = m.M
		b = m.StepsLeft
		l = m.ExcPending
		if l != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + n
	p = *(*int64)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b
	return l1 + 28
}
func Fn4114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, L, N, u, v, d, j, w, O, x, k, y, e, f, P int32
	var z, Q, R, A, l, B, n, o, C, c, D, S, T, p, q, U int32
	var E, r, F, g, h, V, G, W, X, H, s, I, t, J, Y, Z int32
	var aa, ab, ac int32
	_, _ = S, aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if K == 1 {
		goto h
	}
	u = 0
i:
	v = *(*int32)(unsafe.Add(a, _consts[40]))
	d = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(j+(w|O)<<2)))
	if x == -1 {
		goto a
	}
	k = x + j
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y == d {
		n = k
		goto b
	}
	e = k
	f = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(P != w) != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != Q {
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn23700(m, f+16, d+16, z)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		n = e
		goto b
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == -1 {
		goto a
	}
	l = A + j
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B != d {
		e = l
		f = B
		goto j
	}
	n = l
b:
	o = n
k:
	if o == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aa = Fn4812(m, o, i, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ac + 28
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	u = N
	goto i
a:
	o = 0
	goto k
l:
	C = *(*int32)(unsafe.Add(a, _consts[40]))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto n
	}
	p = D
o:
	q = *(*int32)(unsafe.Add(a, uint32(C)+16))
	U = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q+(U|p)<<2)))
	if E == -1 {
		goto e
	}
	r = E + q
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F == c {
		t = r
		goto f
	}
	g = r
	h = F
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(V != p) != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G != W {
		goto g
	}
	m.StepsLeft = b - 1
	X = Fn23700(m, h+16, c+16, G)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		t = g
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto e
	}
	s = H + q
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I != c {
		g = s
		h = I
		goto p
	}
	t = s
f:
	J = t
q:
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn706(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto m
n:
	m.StepsLeft = b - 1
	S = Fn4536(m, c)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = T
	goto o
e:
	J = 0
	goto q
d:
	m.StepsLeft = b
	return 0
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, g, c, f, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	if f&65280 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[7])) = i
	m.StepsLeft = b - 1
	Fn215(m, c, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return 1
}
func Fn4187(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, e, k, l, n, f int32
	var o int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 2 <= uint32(h) {
		goto a
	}
	f = l1 + 28
b:
	m.StepsLeft = b
	return f
a:
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if k != 1 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn3344(m, l0, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
}
func Fn4197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, f, g, k, l, h, n, o, p, q int32
	_ = o
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if i == 0 {
		goto b
	}
	e = d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if k == 0 {
		goto d
	}
	h = g
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4753(m, l0+n, e, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return q + 28
b:
	m.StepsLeft = a - 1
	Fn3321(m, c, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		e = 46101488
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn3321(m, f, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 46101488
	goto e
}
func Fn4257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if 2 <= uint32(g) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	switch i & 3 {
	case 0:
		c = 1
		goto a
	case 1:
		goto c
	default:
	}
	c = 3
a:
	*(*int32)(unsafe.Add(b, uint32(l0+h)+8)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[39])))
	if j == 1 {
		goto d
	}
	e = d
e:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return l1 + 28
c:
	c = 2
	goto a
d:
	m.StepsLeft = a - 1
	k = Fn3344(m, l0, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = k
		goto e
	}
	m.StepsLeft = a
	return 0
}
func Fn4258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, d, j, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f)+8)))
	if 2 <= uint32(g) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	switch i & 3 {
	case 0:
		c = 1
		goto a
	case 1:
		goto c
	default:
	}
	c = 3
a:
	*(*int32)(unsafe.Add(b, uint32(l0+h)+8)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[39])))
	if j == 1 {
		goto d
	}
	e = d
e:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return l1 + 28
c:
	c = 2
	goto a
d:
	m.StepsLeft = a - 1
	k = Fn3344(m, l0, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		e = k
		goto e
	}
	m.StepsLeft = a
	return 0
}
func Fn4273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, k, l, x, c, f, n, y, o, g, p, d, e, z int32
	var q, A, B, r, h, s, i, t, C, D, j, E int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(u+v)))
	k = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch k - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	l = *(*int32)(unsafe.Add(a, _consts[41]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f+(n|y)<<2)))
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
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(z != n) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != A {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn23700(m, e+16, c+16, q)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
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
	t = i
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t != 0 {
		goto i
	}
	j = 2
j:
	*(*int32)(unsafe.Add(a, uint32(C+D))) = j
	k = j
	goto d
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b
	return E
e:
	m.StepsLeft = b
	return l1 + 28
a:
	t = 0
	goto h
i:
	j = 1
	goto j
}
func Fn4304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, c, j, d, e, f int32
	var g int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	g = base.I64_extend_i32_s(c) * base.I64_extend_i32_s(d)
	e = base.I32_wrap_i64(g)
	if base.I32_wrap_i64(int64(uint64(g)>>32)) != e>>31 {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(base.F64_convert_i32_s(c), base.F64_convert_i32_s(d))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn4378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = d + 1
	if e < d {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
	}
	return l1 + 28
}
func Fn4380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = d - 1
	if d <= e {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
	}
	return l1 + 28
}
func Fn4418(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var e, f, g, c, h, d, k, i, j int32
	e = *(*int32)(unsafe.Add(b, _consts[42]))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[43]))
		if uint32(f) < 2 {
		} else {
			g = 4
			c = e + g
			h = f<<2 - g
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = *(*int32)(unsafe.Add(b, uint32(c)))
				if d&1 == 0 {
					k = *(*int32)(unsafe.Add(b, uint32(d)+4))
					*(*int32)(unsafe.Add(b, uint32(d)+4)) = k | 256
				} else {
				}
				i = 4
				j = h - i
				if j != 0 {
					c = c + i
					h = j
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn4506(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, d, c, g, h int32
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	if e == 0 {
		goto b
	}
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(d)
	c = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[48])) = c
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[7])) = c
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Fn23505(m, g, -1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn23568(m, -1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
}
func Fn4531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, p, q, f, j, r, s, k, l, t, u, e, v, w, x int32
	var n, y, z, A, c, B, g, C int32
	var d, o, D, E int64
	_, _, _ = v, z, C
	if l1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 4 {
		goto e
	}
	f = h
f:
	if f == 3 {
		goto g
	}
	k = f
h:
	if k == 2 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	u = Fn23689(m, l1+16)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(u != 0)
b:
	v = 46100956
	w = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(e)
	if base.B2i32(e == 0)|w&1 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn4980(m, 65536)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	z = 46100952
	*(*int32)(unsafe.Add(a, _consts[51])) = n
	*(*int64)(unsafe.Add(a, _consts[52])) = 70368744187665
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[51]))
	if B != 0 {
		goto l
	}
m:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	C = Fn23515(m, 44714392, c)
	a = m.M
	b = m.StepsLeft
	D = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[53])) = D + E*1000000000
	m.G0 = c + 16
c:
	m.StepsLeft = b
	return 0
d:
	e = 0
	goto b
a:
	e = 1
	goto b
e:
	i = 4
	m.StepsLeft = b - 1
	p = Fn4747(m, l1+16, i, 8660671, i)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = q
	goto f
g:
	j = 3
	m.StepsLeft = b - 1
	r = Fn4747(m, l1+16, j, 8496781, j)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = s
	goto h
i:
	l = 2
	m.StepsLeft = b - 1
	t = Fn4747(m, l1+16, l, 8591684, l)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b
	return 0
l:
	d = 0
	*(*int64)(unsafe.Add(a, _consts[54])) = d
	*(*int64)(unsafe.Add(a, _consts[55])) = d
	*(*int64)(unsafe.Add(a, _consts[56])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[57])) = d
	*(*int64)(unsafe.Add(a, _consts[58])) = d
	*(*int64)(unsafe.Add(a, _consts[59])) = d
	*(*int32)(unsafe.Add(a, _consts[60])) = 1
	g = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = g
	*(*int32)(unsafe.Add(a, _consts[62])) = g
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(g)
	goto m
}
func Fn4549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, d, e, g int32
	m.StepsLeft = a - 1
	b = Fn5033(m, 1, l1, l3&-8+24)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1 + l3
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(b))) = 94489280513
	d = b + 16
	if l1 != 0 {
		base.MemoryCopy(m, d, l0, l1)
	} else {
	}
	e = l1 + d
	if l3 != 0 {
		base.MemoryCopy(m, e, l2, l3)
	} else {
	}
	g = 0
	*(*uint8)(unsafe.Add(c, uint32(e+l3))) = uint8(g)
	m.StepsLeft = a
	return b
}
func Fn4551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, k, l, g, c, d, h, n, o, p, i, q, j, r int32
	f = m.G0
	e = l2 + 1
	if 32769 <= uint32(e) {
		goto b
	}
	g = f - (l2+16)&-16
	m.G0 = g
	c = g
c:
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l1 + d
	if uint32(h) < uint32(l1+l2) {
		goto e
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c+l2))) = uint8(p)
	m.StepsLeft = a - 1
	i = Fn4552(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		goto f
	}
	j = 0
g:
	if 32769 <= uint32(e) {
		goto h
	}
a:
	m.G0 = f
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	k = Fn5030(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
i:
	m.StepsLeft = a
	return 0
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(o)
	d = d + 1
	goto d
f:
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	j = q
	goto g
h:
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	goto a
	goto a
}
func Fn4565(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, k, l, d, n, o, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&128 != 0 {
		goto c
	}
	if c == 8 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn5030(m, c<<4|8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
b:
	n = 20
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(n)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = d - o<<2
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(e-8))) = -1
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	g = Fn4980(m, c<<4|8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = g
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	i = Fn5015(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto b
}
func Fn4571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var k, l, n, a, d, e, o, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, _consts[65]))
	l = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(c, _consts[66]))
	a = l
	d = n
	e = k * 12
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			o = *(*int32)(unsafe.Add(c, uint32(d)))
			if l0 == o {
				f = *(*int32)(unsafe.Add(c, uint32(d+4)))
				if uint32(f) < uint32(a) {
					g = f
				} else {
					g = a
				}
				if uint32(f) < uint32(l1) {
					h = a
				} else {
					h = g
				}
				i = h
			} else {
				i = a
			}
			j = 12
			a = i
			d = d + j
			e = e - j
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return a
}
func Fn4669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, e, i, d, j, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn5011(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn115(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10696896
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	if e&65280 != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	k = Fn4580(m, f-48, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	goto c
}
func Fn4672(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, h, d, e, f, j, k, l, g, n, o, p int32
	c = l0 - 48
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = i * 24
	e = h
	f = h + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4617(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4614(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4411(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if j != 0 {
		goto d
	}
e:
	g = 24
	d = d - g
	e = e + g
	f = f + g
	goto b
d:
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4647(m, k<<3, c|1, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn4677(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var v, d, w, e, p, q, x, y, i, c, j, z, r, f, k, A int32
	var B, g, l, C, D, h, E, s, t, F, n, G, o, H, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = w - 48
	p = 12
	q = d + 8
	x = *(*int32)(unsafe.Add(a, _consts[66]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(x+y*p+4)))
	if uint32(c) < uint32(i) {
		goto d
	}
	j = c
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = z & 4
	if r != 0 {
		goto f
	}
	g = c
	l = c*24 + 8
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == j {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
	if D != 0 {
		h = g
		goto c
	}
	g = g + 1
	l = l + 24
	goto g
b:
	if n != 3 {
		goto h
	}
	u = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	j = i
	goto e
a:
	n = 3
	goto b
c:
	if uint32(i) <= uint32(h) {
		goto a
	}
	if r != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = E + h*24
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
l:
	n = 2
	goto b
f:
	f = c
	k = c<<4 | 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == j {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	if B != 0 {
		h = f
		goto c
	}
	f = f + 1
	k = k + 16
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(d+p))) = t
	n = 1
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = G << 3
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	u = 776
	goto i
}
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, g, c, d, e, f, k, l, h, i int32
	if l0 == l2 {
		goto a
	}
	j = base.B2i32(uint32(l1) < uint32(l3))
	if uint32(l1) < uint32(l3) {
		goto b
	}
	g = l3
c:
	c = l0
	d = l2
	e = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	f = 1
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[64]))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[64]))))
	if h == i {
		c = c + f
		d = d + f
		e = e - f
		goto d
	}
	m.StepsLeft = a
	return h - i
a:
	m.StepsLeft = a
	return 0
b:
	g = l1
	goto c
e:
	m.StepsLeft = a
	return base.B2i32(uint32(l3) < uint32(l1)) - j
}
func Fn4769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, g, h, e, f, i, j, o, p, k, c, l, d int32
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if n&1 != 0 {
		goto b
	}
	k = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(k)+8))
	l = base.B2i32(c == l1)
	if c == l1 {
		d = l
		goto a
	}
	if c != 0 {
		k = c
		goto c
	}
	d = l
a:
	m.StepsLeft = a
	return d
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if g == 0 {
		goto d
	}
	h = g + 1
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h - 1
	i = 0
	j = base.B2i32(f != i)
	if f == i {
		d = j
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	p = *(*int32)(unsafe.Add(b, uint32(o+e)))
	if p != l1 {
		h = f
		e = e + 4
		goto e
	}
	d = j
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn4840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, i, j, k, b, d, g, h, l, n int32
	_ = l
	e = 0
	switch l1 - 13 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	if l1 != 52 {
		b = e
		goto a
	}
c:
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+8)))
	b = base.B2i32(k == 5)
a:
	d = b
d:
	if d == 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return d ^ 1
b:
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+8)))
	if f == 6 {
		b = e
		goto a
	}
	if uint32(f) < 4 {
		b = 1
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn4834(m, l2)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i ^ 1
		goto d
	}
g:
	m.StepsLeft = a
	return 0
e:
	if l1 == 14 {
		goto h
	}
	g = 0
i:
	if l1 == 13 {
		goto j
	}
	h = g
k:
	m.StepsLeft = a - 1
	l = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	goto f
h:
	g = 50
	goto i
j:
	h = 49
	goto k
}
func Fn4867(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, t, e, u, v, f, w, g, h, x, o, i, j, k, p, q int32
	var r, l, s, n, c int32
	d = 0
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if t != 256 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if u != 64 {
		c = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if v != 6 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	g = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if f == g {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != x {
		c = d
		goto a
	}
	o = 16
	i = 0
	if h == i {
		n = i
		goto b
	}
	j = f + o
	k = g + o
	p = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q == r {
		goto e
	}
	n = q - r
b:
	c = base.B2i32(n == 0)
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
e:
	l = 1
	s = p - l
	if s != 0 {
		j = j + l
		k = k + l
		p = s
		goto d
	}
	n = i
	goto b
}
func Fn4896(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, g, l, n, h, f, i, o, j, k, p int32
	b = l0
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint16)(unsafe.Add(c, uint32(b))))
	if 2 <= uint32(e-512) {
		goto d
	}
	p = *(*int32)(unsafe.Add(c, uint32(b)+8))
	b = p
	d = d | base.B2i32(e == 513)
	goto c
e:
	m.StepsLeft = a
	return k
d:
	if e != 257 {
		goto f
	}
	g = 1
	if d&g != 0 {
		k = g
		goto g
	}
h:
	m.StepsLeft = a - 1
	l = Fn4886(m, b)
	c = m.M
	a = m.StepsLeft
	if l != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	n = Fn4885(m, b)
	c = m.M
	a = m.StepsLeft
	h = n
j:
	if h == 0 {
		goto k
	}
	f = b
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint16)(unsafe.Add(c, uint32(f))))
	switch i - 512 {
	case 0, 1, 3:
		goto a
	case 2:
		goto b
	default:
	}
	switch i - 768 {
	case 0, 2:
		goto a
	case 1:
		goto b
	default:
	}
	j = 0
m:
	k = j ^ 1
g:
	goto e
f:
	if base.B2i32(e == 517)&d == 0 {
		goto h
	}
	m.StepsLeft = a
	return 1
i:
	h = 1
	goto j
k:
	m.StepsLeft = a
	return 0
n:
	j = 1
	goto m
b:
	goto n
a:
	o = *(*int32)(unsafe.Add(c, uint32(f)+8))
	f = o
	goto l
}
func Fn4897(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, g, d, h, u, e, i, v, w, n, j, c, k, x, f, o int32
	var y, z, p, q, r, s, t int32
	l = 0
	g = l0 + 12
	d = l
	h = l
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if uint32(h) < uint32(u) {
			e = *(*int32)(unsafe.Add(b, uint32(g)))
			if e != 0 {
				i = *(*int32)(unsafe.Add(b, uint32(e)+8))
				v = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
				if v != 129 {
					w = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
					s = w
				} else {
					n = 0
					j = i + 12
					c = n
					k = n
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						x = *(*int32)(unsafe.Add(b, uint32(i)+8))
						if uint32(k) < uint32(x) {
							f = *(*int32)(unsafe.Add(b, uint32(j)))
							if f != 0 {
								o = *(*int32)(unsafe.Add(b, uint32(f)+8))
								y = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
								if y != 129 {
									z = int32(*(*uint16)(unsafe.Add(b, uint32(f)+2)))
									q = z
								} else {
									m.StepsLeft = a - 1
									p = Fn4897(m, o)
									b = m.M
									a = m.StepsLeft
									*(*uint16)(unsafe.Add(b, uint32(f)+2)) = uint16(p)
									q = p
								}
								r = base.B2i32((q|c)&65535 != 0)
							} else {
								r = c
							}
							j = j + 4
							c = r
							k = k + 1
							continue
						}
						break
						break
					}
					*(*uint16)(unsafe.Add(b, uint32(e)+2)) = uint16(c)
					s = c
				}
				t = base.B2i32((s|d)&65535 != 0)
			} else {
				t = d
			}
			g = g + 4
			d = t
			h = h + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return d
}
func Fn4905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, d, e, f, g, j, b int32
	h = *(*int32)(unsafe.Add(c, _consts[67]))
	i = *(*int32)(unsafe.Add(c, uint32(h)+8))
	d = -1
	e = i
	f = h + 12
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(f)))
	if l0 == g {
		goto d
	}
	if g == 0 {
		goto e
	}
	j = int32(*(*uint16)(unsafe.Add(c, uint32(g))))
	if j != 538 {
		b = d
		goto a
	}
b:
	e = e - 1
	f = f + 4
	goto c
f:
	m.StepsLeft = a
	return b
a:
	goto f
d:
	b = 0
	goto a
e:
	if l1 == 0 {
		b = d
		goto a
	}
	goto b
	goto b
}
func Fn4964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, e, j, k, f, l, n, g, o, p, d int32
	_ = l
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if i != 1 {
		d = -1
		goto b
	}
	e = c + 8
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn4866(m, e, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l2 == 18 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	o = Fn4883(m, l0, 51, c+8, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = l2
	d = g
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	f = 0
	m.StepsLeft = a - 1
	l = Fn4883(m, l0, 52, e, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn4966(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, h, i, c, p, q, j, k, l, f, d, n, r, o, s, g int32
	e = 1
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h&e != 0 {
		g = e
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, _consts[48]))
	if i == c {
		g = e
		goto a
	}
	if h&4 != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	if p&8 == 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if j != 0 {
		goto e
	}
	k = l0
f:
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	f = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto h
	}
	if c != f {
		goto i
	}
	o = 1
j:
	if o != 0 {
		g = e
		goto a
	}
b:
	g = 0
a:
	m.StepsLeft = a
	return g
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if q&8 == 0 {
		goto b
	}
	goto d
e:
	k = j
	goto f
i:
	s = *(*int32)(unsafe.Add(b, uint32(f)+8))
	f = s
	goto g
h:
	d = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	if base.B2i32(d == n)|base.B2i32(l == d) != 0 {
		o = base.B2i32(d != n)
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	d = r
	goto k
}
func Fn5033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, d int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	e = base.I64_extend_i32_u(l2) + base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0)
	if 4294967296 <= uint64(e) {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn5030(m, base.I32_wrap_i64(e))
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	g = *(*int32)(unsafe.Add(b, _consts[68]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	Fn4977(m, h, 8968462, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, d int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	e = base.I64_extend_i32_u(l2) + base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0)
	if 4294967296 <= uint64(e) {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn4980(m, base.I32_wrap_i64(e))
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	g = *(*int32)(unsafe.Add(b, _consts[68]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	Fn4977(m, h, 8968462, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, d int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	e = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1)
	if 4294967296 <= uint64(e) {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn5031(m, l0, base.I32_wrap_i64(e))
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	g = *(*int32)(unsafe.Add(b, _consts[68]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	m.StepsLeft = a - 1
	Fn4977(m, h, 8968462, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, d int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	e = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1)
	if 4294967296 <= uint64(e) {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn5037(m, l0, base.I32_wrap_i64(e))
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	g = *(*int32)(unsafe.Add(b, _consts[68]))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g)+164)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	m.StepsLeft = a - 1
	Fn4977(m, h, 8968462, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, d, k, l, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = l1 + 1
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5030(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(l)
	f = d
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	h = *(*int32)(unsafe.Add(b, _consts[68]))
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
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l0, l1)
	goto d
}
func Fn5079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, d, j, f, g, e, h int32
	if base.B2i32(l0 == l1)|base.B2i32(l2 <= 0) != 0 {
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
	d = l2 - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	f = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	g = j - f
	if g != 0 {
		h = g
		goto e
	}
	if d == 0 {
		goto a
	}
	e = 1
	if f != 0 {
		b = b + e
		c = c + e
		d = d - e
		goto d
	}
a:
	h = 0
e:
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return 1
}
func Fn5118(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, d, i, j, e, f int32
	g = *(*int32)(unsafe.Add(c, _consts[69]))
	m.StepsLeft = a - 1
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 88)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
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
	base.MemoryFill(m, b, int32(0), int32(88))
	*(*int32)(unsafe.Add(c, uint32(b)+72)) = -1
	m.StepsLeft = a - 1
	d = Fn5104(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = d
	if d != 0 {
		e = 0
		*(*int32)(unsafe.Add(c, uint32(b)+24)) = e
		*(*int32)(unsafe.Add(c, uint32(b)+20)) = d
		*(*int32)(unsafe.Add(c, uint32(d))) = 1
		*(*int32)(unsafe.Add(c, uint32(b)+80)) = e
		f = b
		goto c
	}
	m.StepsLeft = a - 1
	Fn5108(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, h, i, j, d, l, k, n, e int32
	f = 0
	b = *(*int32)(unsafe.Add(c, uint32(l1)))
	if b <= f {
		goto b
	}
	if 1048575 < uint32(b) {
		e = f
		goto a
	}
	g = 1048576
	h = 1
	i = int32(uint32(b+h) >> (uint(h) % 32))
	if uint32(g-i) < uint32(b) {
		goto c
	}
	j = i + b
d:
	d = j
e:
	l = *(*int32)(unsafe.Add(c, _consts[70]))
	m.StepsLeft = a - 1
	k = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, d+1)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	if k == 0 {
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = d
	e = k
a:
	m.StepsLeft = a
	return e
b:
	d = 80
	goto e
c:
	j = g
	goto d
f:
	m.StepsLeft = a
	return 0
}
func Fn5225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, k, e, N, O, P, Q, R, S, T, o, U, p, V, W, q int32
	var X, Y, Z, aa, r, s, t, u, ab, ac, v, ad, ae, af, c, w int32
	var ag, aI, ah, aJ, aK, aL, aM, aN, ai, x, y, aj, aO, f, aP, ak int32
	var l, g, al, am, an, ao, ap, aq, ar, z, as, A, at, au, B, av int32
	var aw, ax, ay, C, D, E, F, az, aA, G, aB, aC, aD, d, H, aE int32
	var aQ, aF, aR, aS, aT, aU, aV, aG, I, J, aH, aW, h, i, aX, aY int32
	var aZ, a0, a1, a2, j, n, K int32
	if l0 == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if L == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if k == 0 {
		goto h
	}
	e = 0
	if base.B2i32(k == e)|base.B2i32(l1 == e) != 0 {
		f = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N == 0 {
		f = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	P = base.I32_rotl(O, int32(15))
	Q = O ^ 15104
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 0 {
		goto n
	}
	q = Q
	X = P
o:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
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
		f = e
		goto b
	}
	c = ae
	w = 0
	ag = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != ac|-2147483648 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(aI == 0)|base.B2i32(ah != l1) != 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aK == 0 {
		goto j
	}
i:
	m.StepsLeft = b - 1
	aL = Fn23706(m, ah, l1)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN == 0 {
		goto j
	}
f:
	ai = w + (ad + 1)
	if ai&v != 0 {
		goto q
	}
	x = Y
r:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		f = e
		goto b
	}
	aj = w + 1
	if uint32(aj) <= uint32((ai-y)&v) {
		c = x
		w = aj
		ag = y
		goto p
	}
	f = e
b:
	if f != 0 {
		K = f
		goto k
	}
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aP == 1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ak == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if l == 0 {
		goto d
	}
	g = 0
	if base.B2i32(l == g)|base.B2i32(l1 == g) != 0 {
		h = g
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if al == 0 {
		h = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+16))
	an = base.I32_rotl(am, int32(15))
	ao = am ^ 15104
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ap != 0 {
		goto s
	}
	B = ao
	av = an
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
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
		h = g
		goto c
	}
	d = aC
	H = 0
	aE = aD
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE != aA|-2147483648 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aQ == 0)|base.B2i32(aF != l1) != 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aS == 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	aT = Fn23706(m, aF, l1)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV == 0 {
		goto m
	}
g:
	aG = H + (aB + 1)
	if aG&G != 0 {
		goto v
	}
	I = aw
w:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		h = g
		goto c
	}
	aH = H + 1
	if uint32(aH) <= uint32((aG-J)&G) {
		d = I
		H = aH
		aE = J
		goto u
	}
	h = g
c:
	if h != 0 {
		K = h
		goto k
	}
d:
	i = 0
	if l1 == i {
		j = i
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aX - 97 {
	case 0:
		goto x
	default:
		j = i
	case 6:
		goto y
	case 11:
		goto z
	case 16:
		goto A
	}
a:
	n = j
e:
	K = n
k:
	m.StepsLeft = b
	return K
n:
	S = R
	T = Q
	o = l1 + 1
	U = P
B:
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
		goto B
	}
	q = p
	X = V
	goto o
C:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = aO
	goto b
j:
	goto C
q:
	x = c + 20
	goto r
s:
	aq = ap
	ar = ao
	z = l1 + 1
	as = an
D:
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
		goto D
	}
	B = A
	av = at
	goto t
E:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = aW
	goto c
m:
	goto E
v:
	I = d + 20
	goto w
A:
	m.StepsLeft = b - 1
	a2 = Fn5077(m, l1, 8434555)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		j = i
		goto a
	}
	j = 45599808
	goto a
x:
	m.StepsLeft = b - 1
	a0 = Fn5077(m, l1, 8557873)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	a1 = Fn5077(m, l1, 8485571)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		j = i
		goto a
	}
	n = 45599728
	goto e
y:
	m.StepsLeft = b - 1
	aZ = Fn5077(m, l1, 8452363)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		j = i
		goto a
	}
	n = 45599568
	goto e
z:
	m.StepsLeft = b - 1
	aY = Fn5077(m, l1, 8448115)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		j = i
		goto a
	}
	n = 45599488
	goto e
F:
	n = 45599648
	goto e
}
func Fn5240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, k, L, h, e, N, O, P, Q, R, S, T, l, U, n, V int32
	var W, o, X, Y, Z, aa, p, q, r, s, ab, ac, t, ad, ae, af int32
	var c, u, ag, aK, ah, aL, aM, aN, aO, aP, ai, v, w, aj, aQ, f int32
	var ak, al, am, i, g, an, ao, ap, aq, ar, as, at, x, au, y, av int32
	var aw, z, ax, ay, az, aA, A, B, C, D, aB, aC, E, aD, aE, aF int32
	var d, F, aG, aR, aH, aS, aT, aU, aV, aW, aI, G, H, aJ, aX, j int32
	var I, J int32
	if l0 == 0 {
		goto l
	}
	K = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == K {
		J = K
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if L == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+60))
	if h == 0 {
		goto f
	}
	e = 0
	if base.B2i32(h == e)|base.B2i32(l1 == e) != 0 {
		f = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N == 0 {
		f = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	P = base.I32_rotl(O, int32(15))
	Q = O ^ 15104
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 0 {
		goto m
	}
	o = Q
	X = P
n:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = o * 81
	aa = 7
	p = 5
	q = base.I32_rotl(Z+base.I32_rotl(X+o*9, aa)*p, aa) * p
	r = q ^ Z + base.I32_rotl(q, int32(14))
	s = r ^ q + base.I32_rotl(r, int32(26))
	ab = s ^ r + base.I32_rotl(s, p)
	ac = ab ^ s + base.I32_rotl(ab, int32(24))
	t = N - 1
	ad = ac & t
	ae = Y + ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		f = e
		goto a
	}
	c = ae
	u = 0
	ag = af
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != ac|-2147483648 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(aK == 0)|base.B2i32(ah != l1) != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM == 0 {
		goto h
	}
g:
	m.StepsLeft = b - 1
	aN = Fn23706(m, ah, l1)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP == 0 {
		goto h
	}
c:
	ai = u + (ad + 1)
	if ai&t != 0 {
		goto p
	}
	v = Y
q:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		f = e
		goto a
	}
	aj = u + 1
	if uint32(aj) <= uint32((ai-w)&t) {
		c = v
		u = aj
		ag = w
		goto o
	}
	f = e
a:
	if f != 0 {
		I = f
		goto i
	}
f:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if al == ak {
		J = ak
		goto e
	}
	am = 0
	i = *(*int32)(unsafe.Add(a, uint32(al)+60))
	if i == am {
		I = am
		goto i
	}
	g = 0
	if base.B2i32(i == g)|base.B2i32(l1 == g) != 0 {
		j = g
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if an == 0 {
		j = g
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ap = base.I32_rotl(ao, int32(15))
	aq = ao ^ 15104
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ar != 0 {
		goto r
	}
	z = aq
	ax = ap
s:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = z * 81
	aA = 7
	A = 5
	B = base.I32_rotl(az+base.I32_rotl(ax+z*9, aA)*A, aA) * A
	C = B ^ az + base.I32_rotl(B, int32(14))
	D = C ^ B + base.I32_rotl(C, int32(26))
	aB = D ^ C + base.I32_rotl(D, A)
	aC = aB ^ D + base.I32_rotl(aB, int32(24))
	E = an - 1
	aD = aC & E
	aE = ay + aD*20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 0 {
		j = g
		goto b
	}
	d = aE
	F = 0
	aG = aF
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != aC|-2147483648 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aR == 0)|base.B2i32(aH != l1) != 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS != 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aT == 0 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	aU = Fn23706(m, aH, l1)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aV != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aW == 0 {
		goto k
	}
d:
	aI = F + (aD + 1)
	if aI&E != 0 {
		goto u
	}
	G = ay
v:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		j = g
		goto b
	}
	aJ = F + 1
	if uint32(aJ) <= uint32((aI-H)&E) {
		d = G
		F = aJ
		aG = H
		goto t
	}
	j = g
b:
	I = j
i:
	J = I
e:
	m.StepsLeft = b
	return J
l:
	m.StepsLeft = b
	return 0
m:
	S = R
	T = Q
	l = l1 + 1
	U = P
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = (T + S&255) * 9
	V = base.I32_rotl(n+U, int32(7)) * 5
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W != 0 {
		S = W
		T = n
		l = l + 1
		U = V
		goto w
	}
	o = n
	X = V
	goto n
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = aQ
	goto a
h:
	goto x
p:
	v = c + 20
	goto q
r:
	as = ar
	at = aq
	x = l1 + 1
	au = ap
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = (at + as&255) * 9
	av = base.I32_rotl(y+au, int32(7)) * 5
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aw != 0 {
		as = aw
		at = y
		x = x + 1
		au = av
		goto y
	}
	z = y
	ax = av
	goto s
z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = aX
	goto b
k:
	goto z
u:
	G = d + 20
	goto v
}
func Fn5279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, d int32
	if l0 == 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 74000869
	c = l1 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(c)>>8) == 0)
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 2862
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
func Fn5311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, f, g, q, c, h, j, r, d, s, k, t, l, n, o int32
	var i int32
	if l2 <= 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
	f = l1
	g = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	h = Fn23527(m, p, c+8, 1, c+4)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = r
e:
	m.G0 = c + 16
	if d < 0 {
		goto f
	}
	if d == 0 {
		i = e
		goto a
	}
	n = e + d
	o = g - d
	if 0 < o {
		e = n
		f = f + d
		g = o
		goto c
	}
	i = n
a:
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a
	return 0
d:
	if h == 76 {
		goto g
	}
	j = h
h:
	*(*int32)(unsafe.Add(b, _consts[35])) = j
	d = -1
	goto e
g:
	j = 8
	goto h
f:
	if 0 < e {
		i = e
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[35]))
	k = s - 2
	if uint32(k) <= 73 {
		goto i
	}
	l = 1500
j:
	m.StepsLeft = a
	return 0 - l
i:
	t = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[71])))
	l = t
	goto j
}
func Fn5313(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, j, k, f, l, n, o int32
	_ = j
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn5174(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn5293(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto g
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = m.T0[e].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn5174(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto k
}
func Fn5382(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, d, l, n, e, o, p, q int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5482(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5380(m, g, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if e != 0 {
		goto i
	}
b:
	p = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	j = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	l = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn5123(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5383(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, d, l, n, e, o, p, q int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn5482(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn5380(m, g, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if e != 0 {
		goto i
	}
b:
	p = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	j = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	l = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn5123(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, d, e, i, p, k, f, q, j, r, s, l, t, u, v int32
	var w, g, n, x, y, h int32
	c = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	if base.B2i32(l1 == c)|(base.B2i32(l0 == c)|base.B2i32(l2 == c)) != 0 {
		h = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if e == 0 {
		h = c
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5433(m, l2, d+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if i == 0 {
		h = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = 0
	q = m.G0
	j = q - 16
	m.G0 = j
	if base.B2i32(e == f)|base.B2i32(i == f) != 0 {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if r == 0 {
		g = f
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = 0
	m.StepsLeft = a - 1
	t = Fn5154(m, s, i, k, l1, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn5155(m, e, i, k, l1, t, j+12)
	b = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if v == l {
		g = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(u)+16))
	g = w
b:
	m.G0 = j + 16
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if n == 0 {
		h = g
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	h = g
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
c:
	m.StepsLeft = a
	return 0
}
func Fn5432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, f, b, e, h, g, i int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if f == 58 {
		goto a
	}
	b = d
	e = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	if e != 58 {
		goto d
	}
	g = l0 + b + 1
	i = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = b
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	goto a
d:
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b+(l0+1)))))
	b = b + 1
	e = h
	goto c
}
func Fn5502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, k, l, i, n, o, p, q, r, d, j, e int32
	f = 0
	g = 1
	if l3 == f {
		e = g
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	m.StepsLeft = a - 1
	c = Fn5477(m, l0, l1, l2, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = l - 2
	if i != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn5489(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	if d != 0 {
		goto e
	}
	j = -1
f:
	e = j
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
g:
	p = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	q = Fn5074(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto c
d:
	if i == 14 {
		goto g
	}
	d = f
	goto c
e:
	j = 0
	goto f
}
func Fn5524(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, g, e, b, h, f int32
	if l0 == 0 {
		goto a
	}
	d = 1
	g = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if uint32(d) < uint32(g-3) {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	if e == 0 {
		f = d
		goto b
	}
	b = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch h {
	case 0:
		goto d
	default:
	case 9, 10, 13, 32:
		goto e
	}
a:
	f = 0
b:
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a
	return 1
e:
	b = b + 1
	goto c
}
func Fn5583(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, e, h, i, j int32
	var d int64
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	e = Fn5578(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return c
}
func Fn5608(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, d, f, g, h, i, j, b int32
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
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	switch i - 9 {
	case 0, 4:
		b = a
		goto a
	default:
	}
	j = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	b = j
a:
	return b
b:
	d = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if d == 0 {
		b = a
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if 14 < uint32(f) {
		b = a
		goto a
	}
	g = int32(1) << (uint(f) % 32)
	if g&20986|g&11776 == 0 {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+12))
	return h
}
func Fn5640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, f, i, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(d)+204))
	if uint32(l1) <= uint32(e) {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(d)+208)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = 8777014
	m.StepsLeft = a - 1
	Fn5569(m, l0, 25, 9031526, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	g = -1
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
e:
	*(*int32)(unsafe.Add(b, uint32(d)+208)) = l1 + f
	g = 0
	goto d
a:
	f = *(*int32)(unsafe.Add(b, uint32(d)+208))
	if uint32(f) <= uint32(e-l1) {
		goto e
	}
	goto b
c:
	m.StepsLeft = a
	return 0
}
func Fn5772(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, h, d, i, j, e int32
	var f int64
	g = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = c - 1
	a = m.T0[g].(func(*base.Module, int32) int32)(m, 116)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, a, int32(0), int32(116))
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+44)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0
	*(*int64)(unsafe.Add(b, uint32(a)+52)) = f
	if l0 != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	m.StepsLeft = c
	return a
a:
	m.StepsLeft = c
	return 0
b:
	d = 0
	m.StepsLeft = c - 1
	Fn5532(m, d, d, d, 19, d)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = c
	return a
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = j
	goto d
}
func Fn5806(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, d, n, o, e, f, g, h, p, i, j, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32, int32))(m, k, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
b:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = 1
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == e {
		goto e
	}
	g = 2
f:
	if f == 1 {
		goto g
	}
	h = 4
h:
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = p - 4
	if base.B2i32(i == 0)|base.B2i32(i == 19) != 0 {
		goto i
	}
	j = h
j:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32))(m, n, o, j, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	goto c
e:
	g = e
	goto f
g:
	h = 3
	goto h
i:
	j = g
	goto j
}
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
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
func Fn5835(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, c, d, g, h, i, j, f, k, l, n, a int32
	e = -1
	if l0 == 0 {
		a = e
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		if c == 0 {
			a = e
		} else {
			d = 0
			g = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if g != 1 {
				a = d
			} else {
				h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
				if h != 0 {
					a = d
				} else {
					i = *(*int32)(unsafe.Add(b, uint32(c)+12))
					if i != 0 {
						a = d
					} else {
						j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
						if j == 2 {
							a = d
						} else {
							f = 1
							k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
							if k != 0 {
								a = f
							} else {
								l = *(*int32)(unsafe.Add(b, uint32(l0)+164))
								if 0 < l {
									a = f
								} else {
									n = int32(*(*uint16)(unsafe.Add(b, uint32(c)+58)))
									a = n & 1
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn5852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l, n int32
	_ = f
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn5331(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5818(m, d, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j | 1
	m.StepsLeft = a - 1
	k = Fn5851(m, c, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 <= k {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5826(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	f = m.T0[l1].(func(*base.Module, int32) int32)(m, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn5313(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
}
func Fn5868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, d, j, k, e, c, l, n, o int32
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn5074(m, 9017682)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5088(m, f, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn5088(m, h, 9053335)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch k - 1 {
	case 0:
		goto d
	case 1:
		e = 1818
		goto c
	default:
	}
e:
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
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
c:
	c = 0
	m.StepsLeft = a - 1
	Fn5871(m, l0, 2, e, c, c, d, l1, c, c, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
d:
	e = 3069
	goto c
}
func Fn5875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, f, e, h, i, j, k, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if e&64 != 0 {
		goto b
	}
	if e&16777600 != 256 {
		c = d
		goto a
	}
	if e&33554432 != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	h = Fn6038(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	j = Fn6037(m, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = j
	goto a
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	switch f - 1 {
	case 0:
		c = d
		goto a
	case 1:
		goto c
	default:
	}
	if f != 46 {
		goto b
	}
	c = d
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn5905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, c, i, e, j, k, l, n, o, p, q, r int32
	m.StepsLeft = a - 1
	d = Fn5489(m, l1)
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
	k = *(*int32)(unsafe.Add(b, _consts[72]))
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
	m.StepsLeft = a
	return e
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
func Fn6070(m *base.Module, l0 int32) {
	a := m.M
	var b, h, r, s, g, c, d, f, t, k, u, v, e, l, n, o int32
	var p, i, q, j, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+16))
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = r - s
		if uint32(g) < 81 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(h)+16))
			d = g - 80
			f = 0
			if base.B2i32(c == f)|base.B2i32(d == f) != 0 {
				e = f
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)+20))
				if t&3 != 0 {
					e = f
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(c)+8))
					if uint32(k) < uint32(d) {
						e = f
					} else {
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = k - d
						u = *(*int32)(unsafe.Add(a, uint32(c)))
						*(*int32)(unsafe.Add(a, uint32(c))) = u + d
						v = *(*int32)(unsafe.Add(a, uint32(c)+12))
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = v - d
						e = d
					}
				}
			}
			if e != 0 {
				l = *(*int32)(unsafe.Add(a, uint32(b)+36))
				n = l + e
				if uint32(n) < uint32(l) {
					o = -1
				} else {
					o = n
				}
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
				p = g - e
			} else {
				p = g
			}
			i = *(*int32)(unsafe.Add(a, uint32(h)+16))
			q = 0
			if base.B2i32(i == q)|base.B2i32(b == q) != 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + j
				w = *(*int32)(unsafe.Add(a, uint32(i)+8))
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + w
			}
		}
	}
	return
}
func Fn6233(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, g, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = f + 1
		m.StepsLeft = b
		return
	}
	if l1 == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	c = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10765504
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	m.StepsLeft = b
	return
}
func Fn6269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, i, f, j, g, e int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 < b) != 0 {
		e = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if c <= l1 {
			e = b
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			d = h + l1<<2
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if c-1 != l1 {
				f = (c + (l1 ^ -1)) << 2
				if f != 0 {
					base.MemoryCopy(m, d, d+4, f)
				} else {
				}
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				g = j - 1
			} else {
				g = l1
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = g
			e = i
		}
	}
	return e
}
func Fn6276(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, k, i, l, n, d, j, o, p, q int32
	e = 0
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 0 < f {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11758(m, o, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
d:
	g = f
	c = e
	h = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(k+c)))
	if i != 0 {
		goto g
	}
	d = g
h:
	j = h + 1
	if j < d {
		g = d
		c = c + 4
		h = j
		goto f
	}
	goto e
g:
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l0)))
		d = n
		goto h
	}
a:
	m.StepsLeft = a
	return
}
func Fn6325(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, o, h, i, d, j, k, l, f, n, e int32
	g = 0
	m.StepsLeft = a - 1
	c = Fn11738(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c == 0 {
		e = g
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+580))
	i = *(*int32)(unsafe.Add(b, uint32(c)+576))
	if h == i {
		e = g
		goto a
	}
	d = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = c - -64 + d<<2
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k == 0 {
		goto d
	}
	n = 1
	*(*int32)(unsafe.Add(b, uint32(j))) = k - n
	e = n
a:
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
d:
	l = 0
	if d <= l {
		goto e
	}
	f = d - 1
f:
	if h != f {
		d = f
		goto c
	}
	e = l
	goto a
e:
	f = 15
	goto f
}
func Fn6360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, a, j, k, d, l, e, f, g, h int32
	i = m.G0
	a = i - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = l0
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = l1
	m.StepsLeft = b - 1
	j = Fn6356(m, a+28, 0, a+24, a+20, a+16, l2, l3)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return 0
	}
	d = *(*int32)(unsafe.Add(c, uint32(a)+20))
	l = *(*int32)(unsafe.Add(c, uint32(a)+16))
	m.G0 = a + 32
	e = -1
	if d < 0 {
		f = e
	} else {
		f = d
	}
	if l != 0 {
		g = e
	} else {
		g = f
	}
	if j != 0 {
		h = g
	} else {
		h = -1
	}
	m.StepsLeft = b
	return h
}
func Fn6402(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, g, c, h, i, j, k, l, n int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = e<<13 ^ e
	d = int32(uint32(f)>>17) ^ f
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d<<5 ^ d
	if d&1 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = n + 1
c:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn6250(m, g, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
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
func Fn6411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, k, e, t, l, c, f, g, u, v, w, h, x, y, z int32
	var A, B, C, D, d, i, E, j, F, n, o, G, p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = r - s
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	l = t
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l <= c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	g = 0
	if base.B2i32(f == g)|base.B2i32(c < g) != 0 {
		h = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u <= c {
		h = 0
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+c<<2)))
	h = w
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, x, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	m.StepsLeft = b
	return A
c:
	q = k
g:
	m.StepsLeft = b
	return q
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = C
	i = D
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	m.StepsLeft = b - 1
	j = Fn6294(m, E)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	m.StepsLeft = b - 1
	n = Fn6294(m, F)
	a = m.M
	b = m.StepsLeft
	if j != n {
		p = n
		goto i
	}
	o = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if G != 0 {
		d = d + o
		i = i + o
		goto h
	}
	p = j
i:
	q = j - p
	goto g
d:
	l = -1
	goto e
f:
	m.StepsLeft = b
	return 0
}
func Fn6478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, j, k, l, n, o, p, q, d, e int32
	if l0 == l2 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn6473(m, 0, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = a
	return e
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
	Fn11751(m, 9059171, 0, 8734432)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 3, 524550, c, c)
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
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if l != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = Fn6474(m, l0, l0, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
g:
	e = d
	goto d
e:
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a - 1
	n = Fn6477(m, l0, l0, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto g
}
func Fn6492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, g, c, d, C, h, D, E, F, G, H, i, r, s, t int32
	var j, I, u, v, J, k, K, l, n, w, L, N, O, x, af, ag int32
	var ah, P, ai int32
	var Q, o, R, aj, S, ak, p, T, al, U, am, V, y, W, f, X int64
	var an, Y, z, Z, ao, aa, ap, q, ab, aq, ac, ar, ad, ae, A int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 0
	if e <= 0 {
		goto d
	}
	if 4 <= uint32(e) {
		goto e
	}
	r = g
	s = g
	t = e
	W = Q
f:
	f = base.I64_extend_i32_u(l1)
	j = 0
	X = W
	I = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int64(*(*uint32)(unsafe.Add(a, uint32(s+j))))
	Y = an*f + X
	*(*uint32)(unsafe.Add(a, uint32(r+j))) = uint32(Y)
	u = j + 4
	z = int64(uint64(Y) >> 32)
	v = I - 1
	if v != 0 {
		j = u
		X = z
		I = v
		goto g
	}
	if uint32(t) < 4 {
		A = z
		goto b
	}
	J = 0
	k = J
	K = J
	Z = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k + (r + u)
	n = k + (s + u)
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	aa = ao*f + Z
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aa)
	w = 4
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(n+w))))
	q = 32
	ab = ap*f + int64(uint64(aa)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+w))) = uint32(ab)
	L = 8
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(n+L))))
	ac = aq*f + int64(uint64(ab)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+L))) = uint32(ac)
	N = 12
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(n+N))))
	ad = ar*f + int64(uint64(ac)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l+N))) = uint32(ad)
	ae = int64(uint64(ad) >> (uint(q) % 64))
	O = K + w
	if v != O {
		k = k + 16
		K = O
		Z = ae
		goto h
	}
	A = ae
b:
	x = base.I32_wrap_i64(A)
i:
	if x == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ag = Fn6515(m, l0, af+1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto j
	}
	if ag == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai+P<<2))) = x
a:
	m.StepsLeft = b
	return 1
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	m.StepsLeft = b
	return 1
d:
	x = 0
	goto i
e:
	o = base.I64_extend_i32_u(l1)
	c = g
	d = g
	C = e
	R = Q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	S = aj*o + R
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(S)
	h = 4
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(d+h))))
	p = 32
	T = ak*o + int64(uint64(S)>>(uint(p)%64))
	*(*uint32)(unsafe.Add(a, uint32(c+h))) = uint32(T)
	D = 8
	al = int64(*(*uint32)(unsafe.Add(a, uint32(d+D))))
	U = al*o + int64(uint64(T)>>(uint(p)%64))
	*(*uint32)(unsafe.Add(a, uint32(c+D))) = uint32(U)
	E = 12
	am = int64(*(*uint32)(unsafe.Add(a, uint32(d+E))))
	V = am*o + int64(uint64(U)>>(uint(p)%64))
	*(*uint32)(unsafe.Add(a, uint32(c+E))) = uint32(V)
	y = int64(uint64(V) >> (uint(p) % 64))
	F = 16
	G = c + F
	H = d + F
	i = C - h
	if uint32(h) <= uint32(i) {
		c = G
		d = H
		C = i
		R = y
		goto l
	}
	if i == 0 {
		A = y
		goto b
	}
	r = G
	s = H
	t = i
	W = y
	goto f
j:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return 0
}
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, z, A, B, d, C, D, E, F, G, H, I, e, q, J int32
	var r, h, K, f, i, g, j, s, k, t, L, N, l, n, u, o int32
	var O, P, p, Q, R, v, w, x int32
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if y+z <= A<<1 {
		goto f
	}
	x = c
g:
	m.StepsLeft = b
	return x
f:
	m.StepsLeft = b - 1
	Fn6445(m, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	if l1 == l2 {
		goto h
	}
	m.StepsLeft = b - 1
	F = Fn6466(m, d, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		e = c
		goto b
	}
i:
	m.StepsLeft = b - 1
	H = Fn6498(m, l0, d, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
b:
	if l4 != 0 {
		goto j
	}
c:
	x = e
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	D = Fn6458(m, d, l1, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	e = c
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if q != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = r
	h = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	f = *(*int32)(unsafe.Add(a, uint32(K+r<<2)))
	if uint32(h) <= uint32(f) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	g = h - f
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = i - g
	j = 1
	s = (i - j) & 15
	if g&j == 0 {
		l = g
		n = s
		goto e
	}
	k = 1
	t = g - k
	if i&15 != k {
		l = t
		n = s - k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = N
	l = t
	n = 15
e:
	if h == f+j {
		goto d
	}
	u = l
	o = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto m
	}
	p = o - 1
n:
	if p != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = R
	v = 15
p:
	w = u - 2
	if w != 0 {
		u = w
		o = v
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = f
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = q - 1
	goto c
m:
	O = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = P
	p = 15
	goto n
o:
	v = p - 1
	goto p
}
func Fn6505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, f, j, k, g, l, n, o, p, q, c int32
	d = 0
	if l0 != l1 {
		goto c
	}
d:
	c = l0
a:
	m.StepsLeft = a
	return c
c:
	e = 4
	m.StepsLeft = a - 1
	h = Fn6514(m, l0+e, l1+e)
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
	f = 24
	m.StepsLeft = a - 1
	j = Fn6514(m, l0+f, l1+f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		c = d
		goto a
	}
	g = 44
	m.StepsLeft = a - 1
	l = Fn6514(m, l0+g, l1+g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	p = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = p
	q = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = q
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn6511(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c&2 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c&8 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11758(m, d, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if h&1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn6439(m, d, e<<2, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
}
func Fn6536(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d int32
	if 15359 < l0 {
		a = 256
		goto a
	}
	if 7679 < l0 {
		a = 192
		goto a
	}
	if 3071 < l0 {
		a = 128
		goto a
	}
	if 2047 < l0 {
		a = 112
		goto a
	}
	if l0 < 1024 {
		goto b
	}
	a = 80
a:
	if l1 != -1 {
		goto c
	}
	d = a
d:
	return d
b:
	return 0
c:
	if l1 < 160 {
		goto e
	}
	b = int32(uint32(l1) >> 1)
	if uint32(b) < uint32(a) {
		goto f
	}
	c = a
g:
	d = c
	goto d
e:
	return 0
f:
	c = b
	goto g
}
func Fn6567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d, n int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	c = l1 + base.B2i32(e == 45)
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f != 48 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if g|32 != 120 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6565(m, l0, c+2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if l != 45 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
c:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a - 1
	j = Fn6566(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
}
func Fn6643(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, i, c, e, j, k, l, n, g, b int32
	var h int64
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == f {
		b = f
		goto a
	}
	e = -1
	j = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if j&-257 != 10 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(d, uint32(l0)))
	if 4 < k {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6635(m, c+8, l0, 10)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = e
		goto a
	}
	h = *(*int64)(unsafe.Add(d, uint32(c)+8))
	if uint64(h-2147483648) < 18446744069414584320 {
		goto c
	}
	g = base.I32_wrap_i64(h)
d:
	b = g
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
c:
	g = -1
	goto d
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, e, k, l, d, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch i - 1 {
	case 0, 4:
		d = l0
		goto a
	default:
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j == 0 {
		d = l0
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn6655(m, c+12, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = l
a:
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	if l2 != 0 {
		goto c
	}
	f = 0
d:
	if l1 == 1 {
		goto e
	}
	g = l2
f:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	f = 255
	goto d
e:
	g = f
	goto f
}
func Fn6667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, t, l, n, d, u, o, v, w, x, p, q, y, z int32
	var e, f, g, A, r, B, C, s, D, E, h, c int32
	i = 0
	j = -1
	if base.B2i32(l0 == i)|base.B2i32(l1 == i) != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != t {
		c = j
		goto a
	}
	switch k - 1 {
	case 0:
		goto d
	default:
	case 4:
		c = 0
		goto a
	case 5:
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	r = g - A
	if r != 0 {
		h = r
		goto b
	}
	if g != 0 {
		goto f
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = D - E
b:
	c = h
a:
	m.StepsLeft = b
	return c
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b
	return y - z
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = d - u
	if o != 0 {
		goto g
	}
	if d == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	x = Fn23700(m, v, w, d)
	a = m.M
	b = m.StepsLeft
	p = x
i:
	q = p
j:
	m.StepsLeft = b
	return q
g:
	p = o
	goto i
h:
	q = 0
	goto j
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	s = Fn23700(m, B, C, g)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		h = s
		goto b
	}
	goto c
	goto c
}
func Fn6705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, f, i, j, g, k, d int32
	c = 0
	h = m.G0
	e = h - 16
	m.G0 = e
	if base.B2i32(l1 == c)|base.B2i32(l2 == c) != 0 {
		d = c
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = i & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b - 1
	g = Fn11755(m, 20, 9059171, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	if g == 0 {
		d = c
		goto a
	}
	d = 1
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
}
func Fn6712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, j, k, l, f, g, d int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = 1
	if l2 == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6701(m, l0, l2, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = k + l2
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l + l2
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = 0
	if base.B2i32(f == g)|base.B2i32(l2 == g) != 0 {
		d = e
		goto a
	}
	base.MemoryCopy(m, f, l1, l2)
	d = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	d = 0
	goto a
}
func Fn6808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, h, F, i, G, r, s, H, t, d, j, I, k, J, u int32
	var v, K, w, x, e, l, L, n, N, y, z, O, A, f, o, P int32
	var p, Q, B, C, R, D, S, T, E, U, g int32
	q = 1
	c = l0
	h = 8591684
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	i = Fn6294(m, F)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	r = Fn6294(m, G)
	b = m.M
	a = m.StepsLeft
	if i != r {
		t = r
		goto d
	}
	s = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H != 0 {
		c = c + s
		h = h + s
		goto c
	}
	t = i
d:
	if i-t == 0 {
		g = q
		goto a
	}
	d = l0
	j = 8660671
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	k = Fn6294(m, I)
	b = m.M
	a = m.StepsLeft
	J = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	u = Fn6294(m, J)
	b = m.M
	a = m.StepsLeft
	if k != u {
		w = u
		goto f
	}
	v = 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if K != 0 {
		d = d + v
		j = j + v
		goto e
	}
	w = k
f:
	if k-w == 0 {
		g = q
		goto a
	}
	x = 0
	e = l0
	l = 8654343
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	n = Fn6294(m, L)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	y = Fn6294(m, N)
	b = m.M
	a = m.StepsLeft
	if n != y {
		A = y
		goto h
	}
	z = 1
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if O != 0 {
		e = e + z
		l = l + z
		goto g
	}
	A = n
h:
	if n-A == 0 {
		g = x
		goto a
	}
	f = l0
	o = 8674610
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	p = Fn6294(m, P)
	b = m.M
	a = m.StepsLeft
	Q = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	B = Fn6294(m, Q)
	b = m.M
	a = m.StepsLeft
	if p != B {
		D = B
		goto j
	}
	C = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if R != 0 {
		f = f + C
		o = o + C
		goto i
	}
	D = p
j:
	if p-D == 0 {
		g = x
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8613500)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 122, E, E)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
}
func Fn6810(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i, j, k int32
	_, _ = h, j
	f = m.G0
	c = f - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	j = Fn6354(m, l1, 9041092, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	h = Fn6354(m, l1, 9026811, c+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn6888(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var j, k, o, e, c, f, g, p, q, r, b, s, l, h, t, u int32
	var v, w, n, i int32
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == j {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	e = o
f:
	if 0 < e {
		goto g
	}
a:
	i = 0
b:
	m.StepsLeft = d
	return i
e:
	e = -1
	goto f
g:
	c = j
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = 0
	if base.B2i32(f == g)|base.B2i32(c < g) != 0 {
		b = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p <= c {
		b = 0
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q+c<<2)))
	b = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = 135
	if s&l != l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == h {
		i = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t != u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if v == w {
		i = b
		goto b
	}
d:
	n = c + 1
	if e != n {
		c = n
		goto h
	}
	goto a
	goto a
}
func Fn6929(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, b, f, g, h, d, i, j, k, a int32
	e = 0
	b = base.I32_div_s(l1, int32(32))
	if l1 < -31 {
		a = e
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		if f <= b {
			a = e
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l0)))
			h = *(*int32)(unsafe.Add(c, uint32(g+b<<2)))
			d = l1 - b<<5
			if d == 0 {
				a = h
			} else {
				i = int32(uint32(h) >> (uint(d) % 32))
				j = b + 1
				if f <= j {
					a = i
				} else {
					k = *(*int32)(unsafe.Add(c, uint32(g+j<<2)))
					a = int32(int64(k<<(uint(32-d)%32)) | int64(i))
				}
			}
		}
	}
	return a
}
func Fn7052(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, c, k, d, e, l, n, o, p, q, r, f int32
	m.StepsLeft = a - 1
	g = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	m.StepsLeft = a - 1
	i = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = i
	m.StepsLeft = a - 1
	c = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == d {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == 0 {
		goto b
	}
	if c != 0 {
		f = 1
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn6511(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6511(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6511(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
c:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn7072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, ag, ah, C, ai, aj, d, e, f, ak, D, al, g, c, E int32
	var F, G, h, H, I, i, j, J, K, k, l, L, n, o, N, p int32
	var q, O, P, Q, R, S, T, U, V, am, r, W, X, s, Y, t int32
	var u, Z, v, w, aa, x, y, ab, ac, z, ad, ae, an, ao, af, ap int32
	var aq int32
	A = 0
	if l1 != 0 {
		goto d
	}
	B = A
e:
	if B == 0 {
		goto f
	}
	if l2 == 0 {
		af = A
		goto b
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	f = e - 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if ak&4 != 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(l2)))
	r = *(*int32)(unsafe.Add(b, uint32(am+f<<2)))
	W = 0
	X = 16
	s = int32(uint32(r) >> (uint(X) % 32))
	if s != 0 {
		goto i
	}
	Y = W
j:
	if s != 0 {
		goto k
	}
	t = r
l:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto m
	}
	Z = 0
n:
	if u != 0 {
		goto o
	}
	v = t
p:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto q
	}
	aa = 0
r:
	if w != 0 {
		goto s
	}
	x = v
t:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto u
	}
	ab = 0
v:
	if y != 0 {
		goto w
	}
	ac = x
x:
	z = f<<5 | base.B2i32(r != W) | Y | Z | aa | ab + base.B2i32(1 < uint32(ac))
c:
	ad = base.I32_div_s(z+7, int32(8))
	if base.B2i32(aj != 0) == 0 {
		af = ad
		goto b
	}
	ae = 1
	m.StepsLeft = a - 1
	an = Fn7073(m, l0, l1, l2, ad+ae, ae)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a
	return an
d:
	B = l0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854074)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, C, C)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	ap = Fn7073(m, l0, l1, l2, af, 2)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a
	return ap
g:
	D = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if 0 < D {
		goto y
	}
	U = d
z:
	if e != 0 {
		goto A
	}
	V = 0
B:
	z = V
	goto c
y:
	al = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = al
	c = f
	E = d
	F = D
	G = d
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto D
	}
	h = -1
E:
	H = 0
	I = 16
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	j = int32(uint32(i) >> (uint(I) % 32))
	if j != 0 {
		goto F
	}
	J = H
G:
	K = 0
	if j != 0 {
		goto H
	}
	k = i
I:
	l = int32(uint32(k) >> 8)
	if l != 0 {
		goto J
	}
	L = K
K:
	if l != 0 {
		goto L
	}
	n = k
M:
	o = int32(uint32(n) >> 4)
	if o != 0 {
		goto N
	}
	N = 0
O:
	if o != 0 {
		goto P
	}
	p = n
Q:
	q = int32(uint32(p) >> 2)
	if q != 0 {
		goto R
	}
	O = 0
S:
	if q != 0 {
		goto T
	}
	P = p
U:
	if c != 0 {
		goto V
	}
	Q = J | base.B2i32(i != K) | L | N | O + base.B2i32(1 < uint32(P))
W:
	R = (h^-1)&32 + E + Q
	S = 1
	T = F - S
	if T != 0 {
		g = g + 4
		c = c - S
		E = R
		F = T
		G = h
		goto C
	}
	U = R
	goto z
D:
	h = G
	goto E
F:
	J = I
	goto G
H:
	k = j
	goto I
J:
	L = 8
	goto K
L:
	n = l
	goto M
N:
	N = 4
	goto O
P:
	p = o
	goto Q
R:
	O = 2
	goto S
T:
	P = q
	goto U
V:
	Q = H
	goto W
A:
	V = U
	goto B
h:
	z = 0
	goto c
i:
	Y = X
	goto j
k:
	t = s
	goto l
m:
	Z = 8
	goto n
o:
	v = u
	goto p
q:
	aa = 4
	goto r
s:
	x = w
	goto t
u:
	ab = 2
	goto v
w:
	ac = y
	goto x
}
func Fn7074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ab, ac, A, ad, ae, d, e, f, af, B, ag, g, c, C, D, E int32
	var h, F, G, i, j, H, I, k, l, J, n, o, K, p, q, L int32
	var N, O, P, Q, R, S, T, ah, r, U, V, s, W, t, u, X int32
	var v, w, Y, x, y, Z, aa, z, ai, aj, ak, al, am int32
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.B2i32(ae != 0) == 0 {
		goto b
	}
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = e - 1
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if af&4 != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(ah+f<<2)))
	U = 0
	V = 16
	s = int32(uint32(r) >> (uint(V) % 32))
	if s != 0 {
		goto g
	}
	W = U
h:
	if s != 0 {
		goto i
	}
	t = r
j:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto k
	}
	X = 0
l:
	if u != 0 {
		goto m
	}
	v = t
n:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto o
	}
	Y = 0
p:
	if w != 0 {
		goto q
	}
	x = v
r:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto s
	}
	Z = 0
t:
	if y != 0 {
		goto u
	}
	aa = x
v:
	z = f<<5 | base.B2i32(r != U) | W | X | Y | Z + base.B2i32(1 < uint32(aa))
c:
	ai = base.I32_div_s(z+7, int32(8))
	m.StepsLeft = a - 1
	aj = Fn7073(m, l0, 8417031, l1, ai, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return aj
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8778297)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, A, A)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	al = Fn7073(m, l0, 8417031, l1, l2, 2)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a
	return al
e:
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 0 < B {
		goto w
	}
	S = d
x:
	if e != 0 {
		goto y
	}
	T = 0
z:
	z = T
	goto c
w:
	ag = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = ag
	c = f
	C = d
	D = B
	E = d
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto B
	}
	h = -1
C:
	F = 0
	G = 16
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	j = int32(uint32(i) >> (uint(G) % 32))
	if j != 0 {
		goto D
	}
	H = F
E:
	I = 0
	if j != 0 {
		goto F
	}
	k = i
G:
	l = int32(uint32(k) >> 8)
	if l != 0 {
		goto H
	}
	J = I
I:
	if l != 0 {
		goto J
	}
	n = k
K:
	o = int32(uint32(n) >> 4)
	if o != 0 {
		goto L
	}
	K = 0
M:
	if o != 0 {
		goto N
	}
	p = n
O:
	q = int32(uint32(p) >> 2)
	if q != 0 {
		goto P
	}
	L = 0
Q:
	if q != 0 {
		goto R
	}
	N = p
S:
	if c != 0 {
		goto T
	}
	O = H | base.B2i32(i != I) | J | K | L + base.B2i32(1 < uint32(N))
U:
	P = (h^-1)&32 + C + O
	Q = 1
	R = D - Q
	if R != 0 {
		g = g + 4
		c = c - Q
		C = P
		D = R
		E = h
		goto A
	}
	S = P
	goto x
B:
	h = E
	goto C
D:
	H = G
	goto E
F:
	k = j
	goto G
H:
	J = 8
	goto I
J:
	n = l
	goto K
L:
	K = 4
	goto M
N:
	p = o
	goto O
P:
	L = 2
	goto Q
R:
	N = q
	goto S
T:
	O = F
	goto U
y:
	T = S
	goto z
f:
	z = 0
	goto c
g:
	W = V
	goto h
i:
	t = s
	goto j
k:
	X = 8
	goto l
m:
	v = u
	goto n
o:
	Y = 4
	goto p
q:
	x = w
	goto r
s:
	Z = 2
	goto t
u:
	aa = y
	goto v
}
func Fn7122(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, e, h, i, j, k, l int32
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = 0
	if base.B2i32(g == d)|base.B2i32(c == d) != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+29)))
	if h&2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn6658(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11758(m, j, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn7126(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, f, i, j, k, l int32
	_ = j
	m.StepsLeft = a - 1
	c = Fn11754(m, 8, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = f + e
	if f <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	m.StepsLeft = a - 1
	Fn11758(m, d, 9059171, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	j = Fn6327(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7138(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if c&1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn11758(m, d, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 3 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11758(m, g, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11758(m, i, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11758(m, k, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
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
func Fn7140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, f, d, k, g, e, l, h, n, i int32
	m.StepsLeft = a - 1
	c = Fn7141(m, l1, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		g = f
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d != 0 {
		g = d
		goto b
	}
	h = -1
d:
	m.StepsLeft = a - 1
	Fn7138(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = h
e:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
b:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	m.StepsLeft = a - 1
	e = Fn6273(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < e {
		i = e
		goto e
	}
	h = e - 1
	goto d
}
func Fn7142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, f, d, k, g, e, l, h, n, i int32
	m.StepsLeft = a - 1
	c = Fn7141(m, l1, 2, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		g = f
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d != 0 {
		g = d
		goto b
	}
	h = -1
d:
	m.StepsLeft = a - 1
	Fn7138(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = h
e:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
b:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l6
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	m.StepsLeft = a - 1
	e = Fn6273(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < e {
		i = e
		goto e
	}
	h = e - 1
	goto d
}
func Fn7144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, h, a, i, g, j, k, e int32
	var f int64
	d = 0
	h = m.G0
	a = h - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+36)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 5
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if g == d {
		e = d
		goto a
	}
	m.StepsLeft = c - 1
	j = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l2, a+12)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if 0 < j {
		e = d
		goto a
	}
	e = -1
a:
	m.G0 = a + 48
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
}
func Fn7198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h int32
	if l1 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 == c {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6511(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
b:
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l2 == d {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6511(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l2
c:
	if l3 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l3 == e {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6511(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l3
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, j, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto a
	}
b:
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) == d {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
	g = f
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
e:
	h = 1
f:
	m.StepsLeft = a
	return h
a:
	if l1 == c {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
g:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	e = Fn6310(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	if e != 0 {
		g = l2
		goto d
	}
	h = 0
	goto f
}
func Fn7206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, j, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto a
	}
b:
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) == d {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
	g = f
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l3
	h = 1
f:
	m.StepsLeft = a
	return h
a:
	if l1 == c {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
g:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	e = Fn6310(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	if e != 0 {
		g = l2
		goto d
	}
	h = 0
	goto f
}
func Fn7325(m *base.Module, l0 int32, l1 int32) {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var aC, c, G, d, S, T, U, V, W, X, Y, Z, aa, H, I, e int32
	var f, j, ab, aD, ac, aE, k, aF, J, aG, ad, C, K, aH, l, ae int32
	var aI, L, aJ, aK, n, aL, aM, af, aN, o, ag, aO, ah, aP, aQ, p int32
	var aR, aS, aT, q, aU, aV, ai, aW, r, aX, aY, aZ, s, a0, aj, a1 int32
	var a2, D, a3, a4, a5, a6, b, ak, al, am, an, ao, ap, aq, ar, as int32
	var N, O, g, h, t, at, a7, au, a8, u, a9, P, ba, av, E, Q int32
	var bb, v, aw, bc, R, bd, be, w, bf, bg, ax, bh, x, ay, bi, az int32
	var bj, bk, y, bl, bm, bn, z, bo, bp, aA, bq, A, br, bs, bt, B int32
	var bu, aB, bv, bw, F, bx, by, bz, bA, bB, bC, bD int32
	aC = m.G0
	c = aC - 176
	m.G0 = c
	G = c + 96
	m.StepsLeft = i - 1
	Fn7331(m, G, l1+80)
	a = m.M
	i = m.StepsLeft
	d = c + 48
	m.StepsLeft = i - 1
	Fn7329(m, d, l1, G)
	a = m.M
	i = m.StepsLeft
	m.StepsLeft = i - 1
	Fn7329(m, c, l1+40, G)
	a = m.M
	i = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	I = 19
	e = 25
	f = 26
	j = ((S+(T+(U+(V+(W+(X+(Y+(Z+(aa+(H*I+16777216)>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32)+H)>>(uint(e)%32)*I + aa
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	ab = 16
	aD = int32(uint32(j) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(aD)
	ac = 8
	aE = int32(uint32(j) >> (uint(ac) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aE)
	k = Z + j>>(uint(f)%32)
	aF = int32(uint32(k) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(aF)
	J = 6
	aG = int32(uint32(k) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aG)
	ad = 24
	C = 3
	K = 2
	aH = int32(uint32(j)>>(uint(ad)%32))&C | k<<(uint(K)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(aH)
	l = Y + k>>(uint(e)%32)
	ae = 13
	aI = int32(uint32(l) >> (uint(ae) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aI)
	L = 5
	aJ = int32(uint32(l) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(aJ)
	aK = l<<(uint(C)%32) | int32(uint32(k&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(aK)
	n = X + l>>(uint(f)%32)
	aL = int32(uint32(n) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(aL)
	aM = int32(uint32(n) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aM)
	af = 21
	aN = n<<(uint(L)%32) | int32(uint32(l&65011712)>>(uint(af)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(aN)
	o = W + n>>(uint(e)%32)
	ag = 18
	aO = int32(uint32(o) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aO)
	ah = 10
	aP = int32(uint32(o) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(aP)
	aQ = int32(uint32(o) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aQ)
	p = V + o>>(uint(f)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(p)
	aR = o<<(uint(J)%32) | int32(uint32(n&33030144)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aR)
	aS = int32(uint32(p) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aS)
	aT = int32(uint32(p) >> (uint(ac) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aT)
	q = U + p>>(uint(e)%32)
	aU = int32(uint32(q) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aU)
	aV = int32(uint32(q) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aV)
	ai = 1
	aW = int32(uint32(p)>>(uint(ad)%32))&ai | q<<(uint(ai)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aW)
	r = T + q>>(uint(f)%32)
	aX = int32(uint32(r) >> (uint(ae) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aX)
	aY = int32(uint32(r) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(aY)
	aZ = r<<(uint(C)%32) | int32(uint32(q&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aZ)
	s = S + r>>(uint(e)%32)
	a0 = int32(uint32(s) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(a0)
	aj = 4
	a1 = int32(uint32(s) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(a1)
	a2 = s<<(uint(aj)%32) | int32(uint32(r&31457280)>>(uint(af)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(a2)
	D = H + s>>(uint(f)%32)
	a3 = int32(uint32(D) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(a3)
	a4 = int32(uint32(D) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(a4)
	a5 = int32(uint32(D&33292288) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(a5)
	a6 = D<<(uint(J)%32) | int32(uint32(s&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(a6)
	b = c + 144
	ak = *(*int32)(unsafe.Add(a, uint32(d)+32))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = 19
	g = 25
	h = 26
	t = ((ak+(al+(am+(an+(ao+(ap+(aq+(ar+(as+(N*O+16777216)>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+N)>>(uint(g)%32)*O + as
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	at = 16
	a7 = int32(uint32(t) >> (uint(at) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a7)
	au = 8
	a8 = int32(uint32(t) >> (uint(au) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a8)
	u = ar + t>>(uint(h)%32)
	a9 = int32(uint32(u) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(a9)
	P = 6
	ba = int32(uint32(u) >> (uint(P) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ba)
	av = 24
	E = 3
	Q = 2
	bb = int32(uint32(t)>>(uint(av)%32))&E | u<<(uint(Q)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bb)
	v = aq + u>>(uint(g)%32)
	aw = 13
	bc = int32(uint32(v) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bc)
	R = 5
	bd = int32(uint32(v) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bd)
	be = v<<(uint(E)%32) | int32(uint32(u&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(be)
	w = ap + v>>(uint(h)%32)
	bf = int32(uint32(w) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bf)
	bg = int32(uint32(w) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bg)
	ax = 21
	bh = w<<(uint(R)%32) | int32(uint32(v&65011712)>>(uint(ax)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bh)
	x = ao + w>>(uint(g)%32)
	ay = 18
	bi = int32(uint32(x) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bi)
	az = 10
	bj = int32(uint32(x) >> (uint(az) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bj)
	bk = int32(uint32(x) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bk)
	y = an + x>>(uint(h)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	bl = x<<(uint(P)%32) | int32(uint32(w&33030144)>>(uint(O)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bl)
	bm = int32(uint32(y) >> (uint(at) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bm)
	bn = int32(uint32(y) >> (uint(au) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bn)
	z = am + y>>(uint(g)%32)
	bo = int32(uint32(z) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bo)
	bp = int32(uint32(z) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bp)
	aA = 1
	bq = int32(uint32(y)>>(uint(av)%32))&aA | z<<(uint(aA)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bq)
	A = al + z>>(uint(h)%32)
	br = int32(uint32(A) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(br)
	bs = int32(uint32(A) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bs)
	bt = A<<(uint(E)%32) | int32(uint32(z&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bt)
	B = ak + A>>(uint(g)%32)
	bu = int32(uint32(B) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bu)
	aB = 4
	bv = int32(uint32(B) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(bv)
	bw = B<<(uint(aB)%32) | int32(uint32(A&31457280)>>(uint(ax)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bw)
	F = N + B>>(uint(h)%32)
	bx = int32(uint32(F) >> (uint(az) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bx)
	by = int32(uint32(F) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(by)
	bz = int32(uint32(F&33292288) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bz)
	bA = F<<(uint(P)%32) | int32(uint32(B&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	bD = bB ^ bC<<7
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(bD)
	m.G0 = c + 176
	m.StepsLeft = i
	return
}
func Fn7399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, f, j, k, c, l, n, o, g, p, h, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d <= 0 {
		goto c
	}
	if l0 != 0 {
		h = d
		goto b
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
	Fn11751(m, 9059171, 0, 8549863)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 60, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a
	return base.B2i32(q == h)
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+40))
	f = i
f:
	m.StepsLeft = a - 1
	j = Fn8852(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8851(m, j, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	if c <= 0 {
		goto d
	}
	h = c
	goto b
e:
	f = 0
	goto f
a:
	m.StepsLeft = a
	return 0
}
func Fn7454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, h, n, d, g, e, i, o, j, p, f, q, r, s, t int32
	var u, k int32
	_ = r
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if n != 0 {
		goto b
	}
	k = l2
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
b:
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(g < e) != 0 {
		f = e
		goto a
	}
	i = int32(uint32(g) >> 3)
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o <= i {
		f = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if j == 0 {
		f = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j+i))))
	f = int32(uint32(p)>>(uint((g^-1)&7)%32)) & 1
a:
	if f != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(b, uint32(d+16)))
	if t != 0 {
		d = d + 12
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = u
	goto c
e:
	q = *(*int32)(unsafe.Add(b, uint32(d+4)))
	m.StepsLeft = a - 1
	r = Fn8492(m, q, 0, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
}
func Fn7478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, f, g, n, o, h, p, c, q, r, s, d int32
	if l0 == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = l
e:
	g = 0
	if base.B2i32(l1 < f)&base.B2i32(g <= l1) == g {
		goto f
	}
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 < c) != 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q <= l1 {
		d = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+l1<<2)))
	d = s
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8524425)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 786690, e, e)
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
	f = -1
	goto e
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8524425)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 524550, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, g, d, e, n, o, p, f, q, r, s, h, t, i int32
	var u, j int32
	_ = r
	k = m.G0
	c = k - 96
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = l2
	if l1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = l
d:
	if 0 < g {
		goto e
	}
	j = l2
f:
	m.G0 = c + 96
	m.StepsLeft = a
	return j
c:
	g = -1
	goto d
e:
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(d < e) != 0 {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n <= d {
		f = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(b, uint32(o+d<<2)))
	f = p
a:
	m.StepsLeft = a - 1
	Fn6557(m, c, 80, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8492(m, 0, c, c+92)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = d + 1
	if l1 == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = t
i:
	if h < i {
		d = h
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+92))
	j = u
	goto f
b:
	m.StepsLeft = a
	return 0
h:
	i = -1
	goto i
}
func Fn7692(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, l, n, o, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn7594(m, 8593786)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = Fn7591(m, l, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, e, 8447452)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8593786
	m.StepsLeft = a - 1
	Fn11752(m, 11, 121, 8512693, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = e
	goto c
}
func Fn7782(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, e, k, g, h, l, n, o, p, q, r, s, f int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn7781(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		f = 0
		goto b
	}
	if l0 != 0 {
		goto c
	}
	e = 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if h != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 0, c+12, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	e = l0 + 8
	goto d
e:
	m.StepsLeft = a - 1
	l = m.T0[h].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn6673(m, 0, c+12, g, l)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn7809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, l, n, h, d, f, o, p, q, g, r, s, i, t, j int32
	var u, v, k, w int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = Fn6872(m, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	k = 0
e:
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	Fn6871(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	if c == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	h = n
g:
	if 0 < h {
		goto h
	}
i:
	m.StepsLeft = a - 1
	u = Fn6870(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 0 {
		goto b
	}
	k = e
	goto e
f:
	h = -1
	goto g
h:
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(d < f) != 0 {
		g = f
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o <= d {
		g = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	q = *(*int32)(unsafe.Add(b, uint32(p+d<<2)))
	g = q
c:
	m.StepsLeft = a - 1
	r = Fn6846(m, e, g, base.B2i32(d == 0))
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	i = d + 1
	if c == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	j = t
l:
	if i < j {
		d = i
		goto j
	}
	goto i
k:
	j = -1
	goto l
}
func Fn7829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, e, j, d, k, l, n, o, f, p, q, r int32
	m.StepsLeft = a - 1
	c = Fn8445(m, l5, 0, l7, l8)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	k = Fn7607(m, c, d, l6, d, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	f = d
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn8422(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return f
	}
a:
	m.StepsLeft = a
	return 0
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
	Fn11751(m, 9059171, 0, 8412151)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 524294, e, e)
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
	n = Fn7830(m, l0, l1, l2, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto d
}
func Fn7851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, h, f, i, j, c, k, l, n, g, o int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn6265(m, 9)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	i = Fn6519(m, l1, l2, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o | 4
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
d:
	if c == 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l5)+20)))
	if k&1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6511(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn6509(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, c, j, k, f, l, n, o, p, q, d int32
	_, _ = j, p
	e = 0
	m.StepsLeft = a - 1
	g = Fn6514(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = i | 4
	c = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	j = Fn7253(m, l4, 0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn7257(m, l1, l3, l2, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < f {
		goto b
	}
	if f < 0 {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn6490(m, l1, 2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = c + 1
		goto e
	}
	d = e
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	p = Fn7253(m, l4, 2, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 1
	goto c
	goto b
}
func Fn7958(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, i, f, j, k, d, g, h int32
	e = 0
	m.StepsLeft = a - 1
	c = Fn11755(m, 4416, 9059171, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	h = e
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	f = Fn8547(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	if f != 0 {
		d = 1
		*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
		g = c + 320
		*(*int32)(unsafe.Add(b, uint32(c)+28)) = g
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 1
		h = d
		goto c
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, l, e, i, n, o, c, p, j, q, r, s, t, k int32
	var u, v, w, f int32
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 <= d) != 0 {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = 0
	if l0 == h {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = l
d:
	i = 0
	if base.B2i32(g == h)|base.B2i32(e == i) == i {
		goto e
	}
	c = d
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = 0
	if base.B2i32(p == j)|base.B2i32(c <= j) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn8454(m, g, l1, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s & -16
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return f
c:
	e = 0
	goto d
e:
	m.StepsLeft = b - 1
	n = Fn6338(m, e, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		goto f
	}
g:
	m.StepsLeft = b
	return 0
b:
	if e == 0 {
		f = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t & -16
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v | w&15
	f = c
	goto a
}
func Fn8030(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var t, u, v, w, x int32
	_ = w
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn6573(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6413(m, c, 1, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn6574(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6413(m, j, 1, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == d {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn6573(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn6413(m, p, 32769, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	u = Fn6574(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn6413(m, u, 32769, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
}
func Fn8074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, f, c, i, d int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11758(m, g, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = 0
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		d = 1
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	c = Fn11754(m, l2, 9059171, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = c
	if c == 0 {
		d = f
		goto b
	}
	if l2 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = l2
	d = l2
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, c, l1, l2)
	goto d
}
func Fn8080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, i, j, k, l, f, n, o, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j != c {
		goto c
	}
	m.StepsLeft = a - 1
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8392262)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786689, e, e)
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
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8392262)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 101, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j, d, k int32
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if f != 407 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if h == 0 {
		goto d
	}
a:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8494144)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786689, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto f
}
func Fn8115(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var l, n, f, g, o, h, i, a, p, d, j, q, k, e int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = c - 1
	Fn8129(m, l)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if l1 == f {
		e = 1
		goto b
	}
	g = -2
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(b, uint32(o)+16))
	i = 0
	switch h - 713 {
	case 0:
		goto e
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		d = i
		goto d
	case 2:
		goto f
	case 3:
		goto g
	case 8:
		goto h
	case 10:
		a = 45638960
		goto a
	case 13:
		goto i
	case 14:
		goto j
	case 16:
		goto k
	case 17:
		goto l
	case 18:
		goto m
	case 19:
		goto n
	case 20:
		goto o
	case 21:
		goto p
	default:
	}
	switch h - 409 {
	case 0:
		goto q
	default:
		d = i
	case 6:
		goto r
	}
d:
	if d == 0 {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	j = Fn8100(m, d)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = j
	if j == 0 {
		e = g
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = k + 1
	if base.B2i32(0 < k) == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 8871114
	e = 1
b:
	m.StepsLeft = c
	return e
c:
	m.StepsLeft = c
	return 0
a:
	p = *(*int32)(unsafe.Add(b, uint32(a)))
	d = p
	goto d
g:
	a = 45639072
	goto a
f:
	a = 45639064
	goto a
r:
	a = 45639056
	goto a
e:
	a = 45639048
	goto a
q:
	a = 45639040
	goto a
o:
	a = 45639032
	goto a
m:
	a = 45639024
	goto a
k:
	a = 45639016
	goto a
i:
	a = 45639008
	goto a
h:
	a = 45639000
	goto a
p:
	a = 45638992
	goto a
n:
	a = 45638984
	goto a
l:
	a = 45638976
	goto a
j:
	a = 45638968
	goto a
s:
	m.StepsLeft = c
	return 0
}
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, l, c, f, n, g, o, h, p, i, q, d int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	k = Fn8070(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = base.I32_div_s(k+7, int32(8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if uint32(l2) < uint32(c) {
		d = e
		goto b
	}
	if c < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn6522(m, f, l1, c, 0, 1)
	b = m.M
	a = m.StepsLeft
	g = n
e:
	if g != -1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, h, 8457833)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 100, i, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = h
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return c
d:
	g = -1
	goto e
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, k, f, l, n, g, o int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6265(m, 9)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	if c != 0 {
		e = c
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8416972)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 524291, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	i = Fn6519(m, l1, l2, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = k + f
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
}
func Fn8160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, i, q, r, c, s, t, f, j, k, l, n, d, g, u int32
	var v, w, x, y, z, o, e, A, B, C, D, E, F int32
	switch l0 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 5:
		goto g
	}
h:
	m.StepsLeft = b
	return 1
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s & -61441
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t | 0
	f = 0
	if c == f {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == j {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = f
	g = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	m.StepsLeft = b - 1
	v = Fn6528(m, k, u)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	m.StepsLeft = b - 1
	x = Fn6528(m, l, w)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	m.StepsLeft = b - 1
	z = Fn6528(m, n, y)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto b
	}
	e = g*28 + 45642720
c:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	C = Fn5190(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	m.StepsLeft = b - 1
	D = Fn6588(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = E + 1
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = F + 1
	goto h
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn7289(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return 2
e:
	m.StepsLeft = b - 1
	h = Fn7288(m, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h != 0 {
		goto m
	}
	i = 0
n:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b
	return 0
m:
	i = 2
	goto n
j:
	e = d + 45642720
	goto c
o:
	e = 0
	goto c
b:
	o = d + 28
	if o != 392 {
		d = o
		g = g + 1
		goto i
	}
	goto o
k:
	m.StepsLeft = b - 1
	B = Fn5125(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto l
}
func Fn8300(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, d, e, i, j, f, g int32
	m.StepsLeft = c - 1
	b = Fn11755(m, 56, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		d = 2
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(b))) = 2048
		e = 1
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = -2
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 12
		i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		if j == 912 {
			f = 6
		} else {
			f = e
		}
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		g = 1
	} else {
		g = 0
	}
	m.StepsLeft = c
	return g
}
func Fn8355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, f, k, c, l, n, o, p, g, q, r, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn8127(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	o = Fn8143(m, c, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn8129(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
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
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8601533)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 139, f, f)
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
	g = Fn8245(m, l1, 408, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto b
	}
	goto c
	goto c
}
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, g, d, h, e, i, j, k, l, n, o, f, c, p, q int32
	m.StepsLeft = a - 1
	b = Fn8446(m)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn8464(m, l0, 8921557, l4)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	i = Fn8453(m, b, d, e)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn8454(m, b, l3, 57)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn8457(m, b, l1, l2)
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
	c = f
b:
	m.StepsLeft = a - 1
	Fn8447(m, b)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8442(m, d)
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	c = 0
	goto b
e:
	f = -1
	goto f
}
func Fn8373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, e, f, g, k, l, n, o, p, q, r, s, d, h, t int32
	var u, v, w, x, i int32
	_ = w
	j = m.G0
	c = j - 16
	m.G0 = c
	e = c + 12
	f = c + 4
	if e != 0 {
		goto b
	}
c:
	if f != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = 0
	m.StepsLeft = b - 1
	h = Fn8371(m, o, p, q, s, d, d, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		i = 0
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	w = Fn8245(m, l0, v, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 1
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn8375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, q, r, s, t, u, v, J, w, c, d, x, e, y, f, K int32
	var g, L, z, N, O, A, P, Q, B, R, S, h, i, j, C, k int32
	var l, D, E, T, U, F, n, G, H, I, o int32
	p = -2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q == 0 {
		o = p
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r == 0 {
		o = p
		goto b
	}
	s = 9
	t = r + s
	u = q + s
	v = 32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(J)))
	switch w - 1034 {
	case 0:
		c = v
		goto a
	case 1:
		goto c
	default:
	}
	if w == 1087 {
		c = v
		goto a
	}
	c = 57
a:
	d = 0
	if c == d {
		goto d
	}
	x = c & 3
	if 4 <= uint32(c) {
		goto e
	}
	j = d
	C = d
f:
	k = u + j
	l = t + j
	D = C
	E = x
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = T ^ U | D
	n = 1
	G = E - n
	if G != 0 {
		k = k + n
		l = l + n
		D = F
		E = G
		goto g
	}
	H = F
h:
	I = H & 255
i:
	o = base.B2i32(I == 0)
b:
	m.StepsLeft = b
	return o
c:
	c = 56
	goto a
d:
	I = 0
	goto i
e:
	e = d
	y = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = u + e
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = t + e
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+z))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
	A = 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+A))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g+A))))
	B = 3
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f+B))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g+B))))
	h = y | (K ^ L) | (N ^ O) | (P ^ Q) | (R ^ S)
	i = e + 4
	if c&-4 != i {
		e = i
		y = h
		goto j
	}
	if x == 0 {
		H = h
		goto h
	}
	j = i
	C = h
	goto f
}
func Fn8416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, e, l, c, n, o, p, q, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(b, uint32(g)+72))
	m.StepsLeft = a - 1
	d = Fn8247(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if l2 == 64 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a
	return f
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
	Fn11751(m, 9059171, 0, 8913968)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 116, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	c = 0
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	p = Fn7335(m, l3, l4, l1, d+9, c, c, c, c, c, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
	goto d
}
func Fn8501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = Fn8498(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8911766
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 8911815
	m.StepsLeft = b - 1
	Fn11748(m, 4, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn8600(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, d, e, h, i int32
	var f int64
	_ = h
	g = m.G0
	a = g - 48
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	e = d | 1
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = e
	if (d^e)&8192 != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(a))) = 8473473
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = f
	m.StepsLeft = c - 1
	h = Fn8552(m, l0, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = c
	return
}
func Fn8625(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1230299281376055969
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4583966954114332360
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 8638871050018654530
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1111592415079452072
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 7466358040605728719
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2160240930085379202
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8350123849800275158
	*(*int64)(unsafe.Add(a, uint32(l0))) = -8341449602262348382
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 120259084288
	return 1
}
func Fn8626(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1060366662362279074
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 3098927326965381290
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -4729309413028513390
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -7626776825740460061
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -7622211418569250115
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2563595384472711505
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6965556091613846334
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2463787394917988140
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 137438953472
	return 1
}
func Fn8627(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3766243637369397544
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 206158430208
	return 1
}
func Fn8628(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l0))) = 7640891576956012808
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 274877906944
	return 1
}
func Fn8661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, e, b, f, g, h, c, i int32
	if l1 < l3 {
		goto b
	}
	if l3 < l1 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8689262)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 110, b, b)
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
	m.StepsLeft = a - 1
	Fn11750(m)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8689262)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 122, c, c)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, l0, l2, l3)
	goto e
}
func Fn8697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, g, h, i, j, k, l, f, n, d int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1|e == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l2|g == 0 {
		d = c
		goto a
	}
	if l1 != 0 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
b:
	f = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = n + f
	d = f
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	Fn6509(m, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
		i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i | 4
		goto d
	}
f:
	m.StepsLeft = b
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn6509(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l | 4
	goto b
	goto b
}
func Fn8727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, f, j, k, g, l, n, o, h, c int32
	d = 1
	switch l0 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 5:
		goto e
	}
b:
	m.StepsLeft = a
	return c
e:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if l != 1 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn7879(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 1 {
		goto f
	}
	h = 0
g:
	c = h
	goto b
d:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn8691(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return 2
c:
	m.StepsLeft = a - 1
	e = Fn8690(m, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	if e != 0 {
		goto h
	}
	f = 0
i:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
h:
	f = 2
	goto i
f:
	h = 2
	goto g
}
func Fn8775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, i, c, j, f, g, k, l, n, o, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn7288(m, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	if d != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a
	return 0
a:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = 8
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	k = Fn7207(m, c+f, g+f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	if j != 45675616 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, uint32(c)+112))
	h = 1
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = o + h
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(g)+64))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = n
	goto e
}
func Fn8904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l2 - d
	if uint32(c) < uint32(e) {
		b = c
	} else {
		b = e
	}
	if b != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l3)))
		base.MemoryCopy(m, l0+d, f, b)
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = g - b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + b
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + b
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	return j & (0 - l2)
}
func Fn8905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l4)))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 1
b:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) < uint32(d+c) {
		goto d
	}
	if c != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = *(*int32)(unsafe.Add(b, uint32(l4)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = j + k
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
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
	Fn11751(m, 9059171, 0, 8800323)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 786691, e, e)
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
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	base.MemoryCopy(m, l0+d, i, c)
	goto f
}
func Fn8928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) {
	a := m.M
	var d, e, b, f, g, h, c int32
	if base.B2i32(l5&512 == 0) == 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
		e = d | 64
		*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(e)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
	b = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = int32(uint32(l3) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = int32(uint32(l1) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = int32(uint32(l2) >> (uint(b) % 32))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	g = f | int32(uint32(base.I32_wrap_i64(l5))>>(uint(b)%32))&32 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(g)
	if l7 != 0 {
		if l7 == 0 {
			c = 0
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l7)+4))
			c = h
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = c
	} else {
	}
	return
}
func Fn8932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var f, g, b, a, d, e int32
	f = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)))
	if g != 0 {
		a = l5
		goto a
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if b == 0 {
		a = l5
		goto a
	}
	if uint32(l5) < uint32(b) {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l4 + l5 - b
	a = l5 - b
a:
	if uint32(l3) < uint32(a) {
		e = f
		goto b
	}
	d = 0
	if base.B2i32(a == d)|(base.B2i32(l1 == d)|base.B2i32(l1 == l4)) == d {
		goto c
	}
d:
	*(*int32)(unsafe.Add(c, uint32(l2))) = a
	e = 1
b:
	return e
c:
	base.MemoryCopy(m, l1, l4, a)
	goto d
}
func Fn8953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, f, j, c, k, l, n, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(d) <= uint32(l3) {
		goto a
	}
b:
	m.StepsLeft = a
	return 1
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if e != 0 {
		goto c
	}
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l2+c, l1+c, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	g = c + d
	if uint32(g) <= uint32(l3-d) {
		c = g
		goto d
	}
	goto b
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	f = 1
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, h, int32(uint32(i)>>(uint(f)%32))&f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 1
	}
e:
	m.StepsLeft = a
	return 0
}
func Fn9066(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p int32
	c = l0 + 16
	if c != 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn8546(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn8546(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn8548(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	f = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	Fn7028(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	Fn6769(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 0
	m.StepsLeft = a - 1
	Fn6420(m, c, 16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, l0+32, 16)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+44)) = 8589934591
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, l, n, o, p, q, d int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	f = e | 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(f)
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	p = Fn9072(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
d:
	m.StepsLeft = a
	return d
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != l2 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto d
	}
	goto c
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
	Fn11751(m, 9059171, 0, 8448819)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, c, c)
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
}
func Fn9073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, l, n, o, p, q, d int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	f = e & 254
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(f)
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	p = Fn9072(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
d:
	m.StepsLeft = a
	return d
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != l2 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto d
	}
	goto c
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
	Fn11751(m, 9059171, 0, 8448819)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, c, c)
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
}
func Fn9148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, c, f, g, h, i, e int32
	b = l3
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 14 - d&7
	if uint32(c) <= uint32(l2) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b)
		f = int32(uint32(b) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(f)
		g = int32(uint32(b) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(g)
		h = int32(uint32(b) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(h)
		i = d & 191
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
		if c != 0 {
			base.MemoryCopy(m, l0+1, l1, c)
		} else {
		}
		e = 0
	} else {
		e = -1
	}
	return e
}
func Fn9169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, i, b, e, g, h, j, k, f int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(d, uint32(b)+15)) = uint8(c)
	*(*uint8)(unsafe.Add(d, uint32(b)+14)) = uint8(c)
	e = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if e&2 == c {
		f = c
		goto a
	}
	g = 0
	h = 9
	if base.B2i32(e&4 == g)|base.B2i32(e&h == h) == g {
		goto b
	}
c:
	*(*int32)(unsafe.Add(d, uint32(l2))) = 0
	f = 1
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	j = Fn9168(m, l0, b+14, l2, b+15, 0)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j == 0 {
		f = c
		goto a
	}
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn9374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = d
		e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
		f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = h
		i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = i
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	return 1
}
func Fn9588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, f, q, D, r, s, g, E, c, F, t, h, u, G, i int32
	var v, H, I, w, j, x, J, y, z, k, K, d, L, A, l, B int32
	var N, n, C, O, P, o int32
	e = 0
	if base.B2i32(l1 == e)|0 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto a
	}
	f = l1
	q = p
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	D = Fn23706(m, 8656227, q)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		goto h
	}
	r = f + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		f = r
		q = s
		goto g
	}
a:
	g = 0
i:
	if g != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto b
	}
	j = l1
	x = w
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn23706(m, 8655667, x)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto m
	}
	y = j + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		j = y
		x = z
		goto l
	}
b:
	k = 0
n:
	if k != 0 {
		goto o
	}
p:
	o = 1
c:
	m.StepsLeft = a
	return o
h:
	g = f
	goto i
j:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(E)))
	if c == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	t = F
r:
	if t != 0 {
		goto s
	}
	v = 0
t:
	m.StepsLeft = a - 1
	H = Fn6725(m, g, v)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if H == 0 {
		o = e
		goto c
	}
	goto k
q:
	t = 0
	goto r
s:
	h = 0
	if c == h {
		i = h
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if u == 0 {
		i = h
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(u)+4))
	i = G
e:
	v = i
	goto t
d:
	m.StepsLeft = a
	return 0
m:
	k = j
	goto n
o:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(K)))
	if d == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	A = L
v:
	if A != 0 {
		goto w
	}
	C = 0
x:
	m.StepsLeft = a - 1
	O = Fn6725(m, k, C)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if O == 0 {
		o = e
		goto c
	}
	goto p
u:
	A = 0
	goto v
w:
	l = 0
	if d == l {
		n = l
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	if B == 0 {
		n = l
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(B)+4))
	n = N
f:
	C = n
	goto x
}
func Fn9593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, k, l, n, f, o, e, p, q, c, r, s, g int32
	m.StepsLeft = a - 1
	h = Fn9594(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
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
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 != 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	r = Fn8562(m, d, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto c
d:
	m.StepsLeft = a - 1
	j = Fn8588(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != l2 {
		goto e
	}
	e = 0
	m.StepsLeft = a - 1
	p = Fn8562(m, d, e, e, l1, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(p != 0)
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402025)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, v, i, j, d, w, x, k, y, l, n, z, A, o int32
	var e, p, B, q, r, f, s, C, D, t, E, F, u int32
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
	v = Fn23706(m, 8656227, h)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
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
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	m.StepsLeft = a - 1
	k = Fn8593(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	if l < k {
		goto h
	}
	n = l
i:
	m.StepsLeft = a - 1
	z = Fn6725(m, d, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		m.StepsLeft = a
		return 0
	}
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto c
	}
	e = l1
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn23706(m, 8655667, p)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto k
	}
	q = e + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		e = q
		p = r
		goto j
	}
c:
	f = 0
l:
	if f != 0 {
		goto m
	}
n:
	u = 1
o:
	m.StepsLeft = a
	return u
e:
	d = c
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	n = k
	goto i
k:
	f = e
	goto l
m:
	s = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if s != 0 {
		goto p
	}
	t = 0
q:
	m.StepsLeft = a - 1
	E = Fn6719(m, f, t)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		u = 0
		goto o
	}
	goto n
p:
	m.StepsLeft = a - 1
	C = Fn8592(m, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = C
	goto q
}
func Fn9618(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, l, n, o, e int32
	m.StepsLeft = a - 1
	c = Fn11755(m, 1224, 9059171, 0)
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
	d = Fn8446(m)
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
	Fn8447(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8894(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn6420(m, c+36, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn6420(m, c+708, l)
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
	m.StepsLeft = a
	return 0
}
func Fn9647(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, p, j, k, e, d, q, r, s, l, t, c, n, u int32
	var v, w, x, y, z, g, A, B int32
	var o int64
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto b
	}
	f = l1
	i = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	p = Fn23706(m, 8405940, i)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto d
	}
	j = f + 20
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		f = j
		i = k
		goto c
	}
b:
	e = 0
e:
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 1
d:
	e = f
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8402037)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 105, l, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	c = l0 + 16
	n = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y & 268435455
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = 268435452
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z & g
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A & g
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B & g
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967296
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == 32 {
		goto j
	}
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn9683(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn8894(m, l0+32)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11760(m, g, h, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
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
func Fn9692(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn8894(m, l0+4)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11760(m, g, h, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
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
func Fn9693(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j int32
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11758(m, f, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11760(m, h, i, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, q, g, h, d, i, r, j, s, k, t, l, u, n int32
	var o, p, v, w int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto b
	}
	c = l1
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn23706(m, 8656227, f)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto d
	}
	g = c + 20
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		c = g
		f = h
		goto c
	}
b:
	d = 0
e:
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if i == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	l = Fn8593(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 0
	if n < l {
		goto h
	}
	o = n
i:
	p = o
j:
	m.StepsLeft = a - 1
	v = Fn6725(m, d, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		m.StepsLeft = a
		return 0
	}
f:
	m.StepsLeft = a
	return 1
d:
	d = c
	goto e
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, j, 8655593)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 129, k, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		p = j
		goto j
	}
a:
	m.StepsLeft = a
	return 0
h:
	o = l
	goto i
}
func Fn9771(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, k, l, n, f, o, g, p, h, q, i, r, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	l = m.T0[e].(func(*base.Module, int32) int32)(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	g = 182
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, h, 8647553)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, g, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = h
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	f = Fn11766(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f != 0 {
		c = d
		goto b
	}
	g = 180
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn9774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, r, j, k, d, s, t, u, e, l, f, n, v, o int32
	var p, g, w, x, y, q, z int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto a
	}
	c = l1
	i = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn23706(m, 8427475, i)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto e
	}
	j = c + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		c = j
		i = k
		goto d
	}
a:
	d = 0
f:
	if d != 0 {
		goto g
	}
	e = 0
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto b
	}
	f = l1
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn23706(m, 8538913, n)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto j
	}
	o = f + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		f = o
		n = p
		goto i
	}
b:
	g = 0
k:
	if g != 0 {
		goto l
	}
	q = e
m:
	z = *(*int32)(unsafe.Add(b, uint32(l1+q*20)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = base.B2i32(z == 0)
	m.StepsLeft = a
	return 1
n:
	m.StepsLeft = a
	return 0
e:
	d = c
	goto f
g:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	t = Fn6725(m, d, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t == 0 {
		goto n
	}
	e = 1
	goto h
c:
	m.StepsLeft = a
	return 0
j:
	g = f
	goto k
l:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	m.StepsLeft = a - 1
	x = Fn6725(m, g, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		q = e + 1
		goto m
	}
	m.StepsLeft = a
	return 0
}
func Fn9798(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7028(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8894(m, l0+4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	m.StepsLeft = a - 1
	Fn11760(m, g, h, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	m.StepsLeft = a - 1
	Fn11760(m, j, k, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, l0, 172)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+148)) = c
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9827(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, e, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f != 1 {
		m.StepsLeft = a
		return 0
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	m.StepsLeft = a - 1
	Fn6420(m, c+28, 32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, c+60, 16)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, c+76, 16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, c+96, 48)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
	}
c:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
	goto c
}
func Fn9838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, i, j, g, k, h, l, n, c, o, p, q, e int32
	f = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn8447(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	if g == 0 {
		e = f
		goto b
	}
	h = d + 20
	m.StepsLeft = a - 1
	l = Fn9850(m, l0, h, 255, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = f
		goto b
	}
	c = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	m.StepsLeft = a - 1
	p = Fn9850(m, l0, d+131, c, h, o, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn9840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, h, i, j, g, c, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	d = f + 131
	e = f + 20
	h = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	m.StepsLeft = a - 1
	i = Fn9850(m, l0, d, 1, e, h, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if g != 0 {
		goto c
	}
d:
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	m.StepsLeft = a - 1
	l = Fn9850(m, l0, d, c, e, k, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, e, d, g)
	goto d
}
func Fn9858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, v, k, l, d, w, x, y, n, e, o, z, p, q int32
	var f, A, B, r, g, s, C, t, u, h, D, E int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == 0 {
		goto b
	}
	c = l1
	j = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn23706(m, 8668360, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto h
	}
	k = c + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		c = k
		j = l
		goto g
	}
b:
	d = 0
i:
	if d == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	x = Fn6719(m, d, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		m.StepsLeft = a
		return 0
	}
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto c
	}
	e = l1
	o = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn23706(m, 8630198, o)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto l
	}
	p = e + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		e = p
		o = q
		goto k
	}
c:
	f = 0
m:
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn6719(m, f, 1024)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
h:
	d = c
	goto i
a:
	m.StepsLeft = a
	return 0
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto e
	}
	g = l1
	s = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn23706(m, 8427475, s)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto o
	}
	t = g + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		g = t
		s = u
		goto n
	}
e:
	h = 0
p:
	if h == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	D = Fn6725(m, h, 128)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
l:
	f = e
	goto m
f:
	m.StepsLeft = a
	return 1
o:
	h = g
	goto p
}
func Fn9934(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, a, f, g, j, b, h, i, k, c int32
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	if l1&3 == 0 {
		goto b
	}
	a = 0
	f = base.B2i32(l1&2 == a)
	g = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	if f|base.B2i32(g == a) == a {
		goto c
	}
	b = f & base.B2i32(g != a)
d:
	h = 0
	i = base.B2i32(l1&1 == h)
	if i|base.B2i32(b == h) != 0 {
		c = i & b
		goto a
	}
	k = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	c = base.B2i32(k != 0)
a:
	return c
b:
	return 1
c:
	j = *(*int32)(unsafe.Add(d, uint32(l0)+24))
	b = base.B2i32(j != 0)
	goto d
}
func Fn9988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, k, e, f, l, g, n, o, d int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if h == c {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn7370(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if k != 0 {
		goto c
	}
	e = 8914059
d:
	m.StepsLeft = b - 1
	f = Fn8100(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 8871114
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = g + 1
	if base.B2i32(0 < g) == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8192
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	n = Fn9985(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	e = 8917049
	goto d
e:
	m.StepsLeft = b
	return -2
}
func Fn10046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, c, e int32
	f = m.G0
	b = f - 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = base.B2i32(uint32(l0) < 9)
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		return 0
	}
	d = 4 - l0
	c = d & (l0 - 8380422) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = e&d | c&(8380421-l0)
	return 1
}
func Fn10078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, e, d, j, k, l, n, o, p, f, q, r int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn10063(m, g, h, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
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
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	l = Fn10060(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8601637)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 121, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	m.StepsLeft = a - 1
	Fn10057(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	d = 0
	m.StepsLeft = a - 1
	j = Fn10054(m, c, d, d, l0+8, e, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	goto e
f:
	m.StepsLeft = a
	return c
}
func Fn10174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, k, l, n, o, p, q, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g != h {
		d = 0
		goto a
	}
	if l2&3 == 0 {
		goto c
	}
	c = 0
	if base.B2i32(f == c)|base.B2i32(e == c) != 0 {
		d = base.B2i32(base.B2i32(f != c)^base.B2i32(e != c) == c)
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	k = Fn8244(m, i, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	p = Fn8244(m, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = base.B2i32(p != 0)
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn10210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, f, d, i, j, k, l, n, o, p, q, r, s, e int32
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
	n = Fn8454(m, d, l3, 32)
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
	p = Fn8454(m, d, l2, f)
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
	r = Fn8457(m, d, l4, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.B2i32(r == 1)
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn10212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, f, d, i, j, k, l, n, o, p, q, r, s, e int32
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
	p = Fn8454(m, d, l3, l4)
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
	r = Fn8457(m, d, l5, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.B2i32(r == 1)
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn10226(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, e, j, k, l, n, o int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn11758(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if c != d {
		goto d
	}
	e = d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+160)) = 0
	m.StepsLeft = a - 1
	Fn8442(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	m.StepsLeft = a - 1
	Fn6769(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+156)) = 0
	m.StepsLeft = a - 1
	Fn6420(m, l0, 64)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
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
	m.StepsLeft = a - 1
	Fn8442(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	e = i
	goto e
}
func Fn10322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, e, j, f, k, l, n, o, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = f + 1
	if base.B2i32(0 < f) == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7316(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l4
	m.StepsLeft = a - 1
	n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(n != 0)
b:
	m.StepsLeft = a
	return d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8448667)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 114, e, e)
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
}
func Fn10349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, i, b, f, g, j, k, l, h, n, o, e int32
	c = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(l0)+340))
	if f == 0 {
		e = c
		goto a
	}
	g = b + 16
	if l1 != 0 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = a - 1
	n = Fn10324(m, l0, l1, l2, l3, g, h)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
a:
	m.G0 = b + 80
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	j = Fn8456(m, f, g, b+12)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(b)+12))
	h = l
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn10405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, h, i, g, j, k, l, n, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if e&1 != 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		d = c
		goto a
	}
	if e&8 == 0 {
		goto c
	}
	k = e & 222
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(k)
	m.StepsLeft = a - 1
	l = Fn8454(m, f, l1, l2)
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
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8669834)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 240, g, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn10527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, e, j, f, k, l, n, o, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = f + 1
	if base.B2i32(0 < f) == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8129(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l4
	m.StepsLeft = a - 1
	n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(n != 0)
b:
	m.StepsLeft = a
	return d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8448665)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 114, e, e)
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
}
func Fn10554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, i, b, f, g, j, k, l, h, n, o, e int32
	c = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(l0)+336))
	if f == 0 {
		e = c
		goto a
	}
	g = b + 16
	if l1 != 0 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = a - 1
	n = Fn10529(m, l0, l1, l2, l3, g, h)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
a:
	m.G0 = b + 80
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	j = Fn8456(m, f, g, b+12)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(b)+12))
	h = l
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn10596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, f, l, e, g, h, n, o, p, q, i, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	f = Fn7021(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	i = f
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	e = 0
	if uint32(l3) < uint32(f) {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	if g != l5 {
		goto e
	}
	h = 0
f:
	if h != 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = Fn10591(m, l4, l5, l1, c+12, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o <= 0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = q
	goto d
e:
	h = g
	goto f
}
func Fn10888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, c, j, k, l, f, n, o, p, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6639(m, d, 0)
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
	o = Fn6612(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6433(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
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
	Fn11751(m, 9059171, 0, 8549683)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 221, e, e)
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
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8549683)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 160, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn10907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, c, j, k, l, f, n, o, p, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6639(m, d, 0)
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
	o = Fn6612(m, c, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6433(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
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
	Fn11751(m, 9059171, 0, 8549788)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 220, e, e)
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
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8549788)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 160, f, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, d, n, e, o, p, q, r, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn10722(m, h, l1, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	e = n
d:
	m.StepsLeft = a - 1
	o = Fn11243(m, k, l, l3, l4, e, l0+4)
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
	f = o
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	f = 1
	goto e
c:
	e = 0
	goto d
}
func Fn11266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, e, k, l, n int32
	_ = l
	m.StepsLeft = a - 1
	d = Fn8890(m, l0, l1)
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
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn11755(m, 48, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11264(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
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
	Fn11751(m, 9059171, 0, 8610839)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524345, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn6327(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a
	return c
}
func Fn11296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, o, h, f, i, p, j, k, g, q, r, s, l, t, n int32
	var u, c int32
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 2676586395008836901
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = 5931894172722287186
	if base.B2i32(l0 == e)|0 != 0 {
		c = e
		goto a
	}
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		c = d
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto c
	}
	f = l1
	i = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn23706(m, 8681604, i)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto e
	}
	j = f + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		f = j
		i = k
		goto d
	}
c:
	g = 0
f:
	if g == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6722(m, g, l0+28)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, l, 8490954)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 103, n, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = l
a:
	m.StepsLeft = a
	return c
e:
	g = f
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn11358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, r, c, bm, bn, bo, h, ah, bp, bq, ai, br, aj, bs, ak, bt int32
	var al, bu, am, bv, an, bw, ao, bx, ap, by, aq, bz, ar, bA, as, bB int32
	var at, bC, au, bD, av, z, A, B, C, D, E, s, F, e, k, l int32
	var n, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, f, d, bE, aH int32
	var bF, bG, aI, bH, aJ, bI, aK, bJ, aL, bK, aM, bL, aN, bM, aO, bN int32
	var aP, bO, aQ, bP, aR, bQ, aS, bR, aT, bS, aU, bT, aV, G, H, I int32
	var J, K, L, t, N, g, o, p, q, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, i, j, O, a7, P, a8, u, Q, R, S, T, U int32
	var a9, V, ba, W, bb, bU, v, bc, X, w, bV, bd, bW, Y, be, x int32
	var Z, aa, ab, ac, ad, bf, ae, bg, af, bh, bX, y, bi, ag, bY, bZ int32
	var bj, b0 int32
	var b1, bk, b2 int64
	bl = m.G0
	r = bl - 224
	m.G0 = r
	c = l0 + 128
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bm&2 == 0 {
		goto c
	}
d:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = 8
	ah = bo << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah | bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ai = bq << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aj = ai | br
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = bs << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	al = ak | bt
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	am = bu << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	an = am | bv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ao = bw << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ap = ao | bx
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aq = by << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	ar = aq | bz
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	as = bA << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	at = as | bB
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	au = bC << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = au
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	av = au | bD
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	z = av
	A = aj
	B = al
	C = an
	D = ap
	E = ar
	s = -160
	F = at
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + s
	k = 9
	l = 7
	n = 65535
	aw = (F<<(uint(k)%32) | int32(uint32(z)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+212))) = aw
	ax = (E<<(uint(k)%32) | int32(uint32(F)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+208))) = ax
	ay = (D<<(uint(k)%32) | int32(uint32(E)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+204))) = ay
	az = (C<<(uint(k)%32) | int32(uint32(D)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+200))) = az
	aA = (B<<(uint(k)%32) | int32(uint32(C)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+196))) = aA
	*(*int32)(unsafe.Add(a, uint32(e+192))) = (A<<(uint(k)%32) | int32(uint32(B)>>(uint(l)%32))) & n
	if s != 0 {
		goto f
	}
g:
	m.G0 = r + 224
	m.StepsLeft = b
	return 1
h:
	f = 8
	d = r + f
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aH = bE << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH | bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aI = bG << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aJ = aI | bH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aK = bI << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aL = aK | bJ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aM = bK << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	aN = aM | bL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aO = bM << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aO
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aP = aO | bN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aQ = bO << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aQ
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aR = aQ | bP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aS = bQ << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aT = aS | bR
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aT
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aU = bS << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aU
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	aV = aU | bT
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aV
	G = aV
	H = aJ
	I = aL
	J = aN
	K = aP
	L = aR
	t = -160
	N = aT
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = d + t
	o = 9
	p = 7
	q = 65535
	aW = (N<<(uint(o)%32) | int32(uint32(G)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+212))) = aW
	aX = (L<<(uint(o)%32) | int32(uint32(N)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+208))) = aX
	aY = (K<<(uint(o)%32) | int32(uint32(L)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+204))) = aY
	aZ = (J<<(uint(o)%32) | int32(uint32(K)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+200))) = aZ
	a0 = (I<<(uint(o)%32) | int32(uint32(J)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+196))) = a0
	*(*int32)(unsafe.Add(a, uint32(g+192))) = (H<<(uint(o)%32) | int32(uint32(I)>>(uint(p)%32))) & q
	if t != 0 {
		goto j
	}
	i = r + 200
	j = c
	O = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == a7 {
		X = a7
		goto a
	}
	a8 = base.I32_rem_s(int32(65537), P)
	if a8 == 0 {
		X = 1
		goto a
	}
	Q = P
	S = 1
	U = a8
	V = 0
	W = 65537
	u = Q
	R = S
	T = U
	a9 = V
	ba = W
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = base.I32_rem_s(u, T)
	bU = base.I32_div_s(ba, u)
	v = a9 - R*bU
	if bb != 0 {
		Q = T
		S = v
		U = bb
		V = R
		W = u
		u = Q
		R = S
		T = U
		a9 = V
		ba = W
		goto l
	}
	if v < 0 {
		goto m
	}
	bc = v
n:
	X = bc
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	w = 0
	bV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bd = 65535
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = (w - bV) & bd
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = (w - bW) & bd
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Y == w {
		ag = w
		goto b
	}
	be = base.I32_rem_s(int32(65537), Y)
	if be == 0 {
		ag = 1
		goto b
	}
	Z = Y
	ab = 1
	ad = be
	ae = 0
	af = 65537
	x = Z
	aa = ab
	ac = ad
	bf = ae
	bg = af
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = base.I32_rem_s(x, ac)
	bX = base.I32_div_s(bg, x)
	y = bf - aa*bX
	if bh != 0 {
		Z = ac
		ab = y
		ad = bh
		ae = aa
		af = x
		x = Z
		aa = ab
		ac = ad
		bf = ae
		bg = af
		goto o
	}
	if y < 0 {
		goto p
	}
	bi = y
q:
	ag = bi
b:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	if O != 8 {
		goto r
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	bk = 32
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(b1, bk)
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = base.I64_rotl(b2, bk)
	m.StepsLeft = b - 1
	Fn6420(m, d, 216)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto s
	}
	goto g
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 1 < uint32(bn-3) {
		goto h
	}
	goto d
f:
	aB = *(*int32)(unsafe.Add(a, uint32(e+160)))
	aC = 9
	aD = 7
	aE = 65535
	aF = (aB<<(uint(aC)%32) | int32(uint32(A)>>(uint(aD)%32))) & aE
	*(*int32)(unsafe.Add(a, uint32(e+220))) = aF
	aG = (z<<(uint(aC)%32) | int32(uint32(aB)>>(uint(aD)%32))) & aE
	*(*int32)(unsafe.Add(a, uint32(e+216))) = aG
	z = aF
	A = aA
	B = az
	C = ay
	D = ax
	E = aw
	s = s + 32
	F = aG
	goto e
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(g+160)))
	a2 = 9
	a3 = 7
	a4 = 65535
	a5 = (a1<<(uint(a2)%32) | int32(uint32(H)>>(uint(a3)%32))) & a4
	*(*int32)(unsafe.Add(a, uint32(g+220))) = a5
	a6 = (G<<(uint(a2)%32) | int32(uint32(a1)>>(uint(a3)%32))) & a4
	*(*int32)(unsafe.Add(a, uint32(g+216))) = a6
	G = a5
	H = a0
	I = aZ
	J = aY
	K = aX
	L = aW
	t = t + 32
	N = a6
	goto i
m:
	bc = v + 65537
	goto n
p:
	bi = y + 65537
	goto q
r:
	bY = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(i-4)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bZ
	bj = 24
	i = i - bj
	j = j + bj
	O = O + 1
	goto k
s:
	m.StepsLeft = b
	return 0
}
func Fn11556(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, o, g, p, h, c, q, i, j, e, f, r, s, k int32
	d = 0
	if l0 != 0 {
		f = l0
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn11769(m, 46106764, 7405)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[77]))
	if o == 0 {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[78]))
	if uint32(g) <= 255 {
		goto d
	}
	h = 0
e:
	c = h
b:
	q = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	i = q & 1
	if i != 0 {
		goto f
	}
	j = c
g:
	if c != 0 {
		goto h
	}
	e = j
i:
	if c != 0 {
		f = e
		goto a
	}
	if i == 0 {
		k = d
		goto j
	}
	f = e
a:
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	k = base.B2i32(s == 1)
j:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(b, uint32(g<<3)+uint32(_consts[79])))
	h = p
	goto e
f:
	j = 46106596
	goto g
h:
	e = c
	goto i
}
func Fn11567(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, l, n, o, g, p, h, b, q, i, j, e, f, r, k int32
	d = 0
	if l0 != 0 {
		f = l0
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn11769(m, 46106764, 7405)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		b = d
		goto b
	}
	o = *(*int32)(unsafe.Add(c, _consts[77]))
	if o == 0 {
		b = d
		goto b
	}
	g = *(*int32)(unsafe.Add(c, _consts[78]))
	if uint32(g) <= 255 {
		goto d
	}
	h = 0
e:
	b = h
b:
	q = int32(*(*uint8)(unsafe.Add(c, _consts[80])))
	i = q & 1
	if i != 0 {
		goto f
	}
	j = b
g:
	if b != 0 {
		goto h
	}
	e = j
i:
	if b != 0 {
		f = e
		goto a
	}
	if i == 0 {
		k = d
		goto j
	}
	f = e
a:
	r = *(*int32)(unsafe.Add(c, uint32(f)+160))
	k = r
j:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(c, uint32(g<<3)+uint32(_consts[79])))
	h = p
	goto e
f:
	j = 46106596
	goto g
h:
	e = b
	goto i
}
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bq, s, br, A, bs, ak, bt, B, bu, al, d, bv, h, am, bw, bx int32
	var an, by, ao, bz, ap, bA, aq, bB, ar, bC, as, bD, at, bE, au, bF int32
	var av, bG, aw, bH, ax, bI, ay, bJ, az, bK, aA, C, D, E, F, G int32
	var H, t, I, e, k, l, n, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, f, c, bL, aM, bM, bN, aN, bO, aO, bP, aP, bQ, aQ, bR int32
	var aR, bS, aS, bT, aT, bU, aU, bV, aV, bW, aW, bX, aX, bY, aY, bZ int32
	var aZ, b0, a0, J, K, L, N, O, P, u, Q, g, o, p, q, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, r, i, j, R, bc, S int32
	var bd, v, T, U, V, W, X, be, Y, bf, Z, bg, b1, w, bh, aa int32
	var x, b2, bi, b3, ab, bj, y, ac, ad, ae, af, ag, bk, ah, bl, ai int32
	var bm, b4, z, bn, aj, b5, b6, bo, b7 int32
	var b8, bp, b9 int64
	bq = m.G0
	s = bq - 224
	m.G0 = s
	if l3 != 0 {
		goto a
	}
	if l0 == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = br
e:
	if A == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ak = bs & 983047
g:
	if ak == 4 {
		goto a
	}
	if l0 == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = bt
i:
	if B == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)+16))
	al = bu & 983047
k:
	if al != 3 {
		goto l
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = 8
	am = bv << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am | bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	an = bx << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ao = an | by
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ap = bz << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aq = ap | bA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ar = bB << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	as = ar | bC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	at = bD << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = at
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	au = at | bE
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	av = bF << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aw = av | bG
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ax = bH << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	ay = ax | bI
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	az = bJ << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	aA = az | bK
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aA
	C = aA
	D = ao
	E = aq
	F = as
	G = au
	H = aw
	t = -160
	I = ay
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = d + t
	k = 9
	l = 7
	n = 65535
	aB = (I<<(uint(k)%32) | int32(uint32(C)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+212))) = aB
	aC = (H<<(uint(k)%32) | int32(uint32(I)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+208))) = aC
	aD = (G<<(uint(k)%32) | int32(uint32(H)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+204))) = aD
	aE = (F<<(uint(k)%32) | int32(uint32(G)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+200))) = aE
	aF = (E<<(uint(k)%32) | int32(uint32(F)>>(uint(l)%32))) & n
	*(*int32)(unsafe.Add(a, uint32(e+196))) = aF
	*(*int32)(unsafe.Add(a, uint32(e+192))) = (D<<(uint(k)%32) | int32(uint32(E)>>(uint(l)%32))) & n
	if t != 0 {
		goto n
	}
o:
	m.G0 = s + 224
	m.StepsLeft = b
	return 1
l:
	f = 8
	c = s + f
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aM = bL << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM | bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aN = bN << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aO = aN | bO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aP = bP << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aQ = aP | bQ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aR = bR << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	aS = aR | bS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aT = bT << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aU = aT | bU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aV = bV << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aW = aV | bW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aX = bX << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aY = aX | bY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aZ = bZ << (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	a0 = aZ | b0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a0
	J = a0
	K = aO
	L = aQ
	N = aS
	O = aU
	P = aW
	u = -160
	Q = aY
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + u
	o = 9
	p = 7
	q = 65535
	a1 = (Q<<(uint(o)%32) | int32(uint32(J)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+212))) = a1
	a2 = (P<<(uint(o)%32) | int32(uint32(Q)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+208))) = a2
	a3 = (O<<(uint(o)%32) | int32(uint32(P)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+204))) = a3
	a4 = (N<<(uint(o)%32) | int32(uint32(O)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+200))) = a4
	a5 = (L<<(uint(o)%32) | int32(uint32(N)>>(uint(p)%32))) & q
	*(*int32)(unsafe.Add(a, uint32(g+196))) = a5
	*(*int32)(unsafe.Add(a, uint32(g+192))) = (K<<(uint(o)%32) | int32(uint32(L)>>(uint(p)%32))) & q
	if u != 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	i = s + 200
	j = r
	R = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 0
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == bc {
		aa = bc
		goto b
	}
	bd = base.I32_rem_s(int32(65537), S)
	if bd == 0 {
		aa = 1
		goto b
	}
	T = S
	V = 1
	X = bd
	Y = 0
	Z = 65537
	v = T
	U = V
	W = X
	be = Y
	bf = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = base.I32_rem_s(v, W)
	b1 = base.I32_div_s(bf, v)
	w = be - U*b1
	if bg != 0 {
		T = W
		V = w
		X = bg
		Y = U
		Z = v
		v = T
		U = V
		W = X
		be = Y
		bf = Z
		goto s
	}
	if w < 0 {
		goto t
	}
	bh = w
u:
	aa = bh
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	x = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = 65535
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = (x - b2) & bi
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = (x - b3) & bi
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ab == x {
		aj = x
		goto c
	}
	bj = base.I32_rem_s(int32(65537), ab)
	if bj == 0 {
		aj = 1
		goto c
	}
	ac = ab
	ae = 1
	ag = bj
	ah = 0
	ai = 65537
	y = ac
	ad = ae
	af = ag
	bk = ah
	bl = ai
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = base.I32_rem_s(y, af)
	b4 = base.I32_div_s(bl, y)
	z = bk - ad*b4
	if bm != 0 {
		ac = af
		ae = z
		ag = bm
		ah = ad
		ai = y
		y = ac
		ad = ae
		af = ag
		bk = ah
		bl = ai
		goto v
	}
	if z < 0 {
		goto w
	}
	bn = z
x:
	aj = bn
c:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	if R != 8 {
		goto y
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(r)+4))
	bp = 32
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = base.I64_rotl(b8, bp)
	b9 = *(*int64)(unsafe.Add(a, uint32(r)+196))
	*(*int64)(unsafe.Add(a, uint32(r)+196)) = base.I64_rotl(b9, bp)
	m.StepsLeft = b - 1
	Fn6420(m, c, 216)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto z
	}
	goto o
d:
	A = 0
	goto e
f:
	ak = 0
	goto g
h:
	B = 0
	goto i
j:
	al = 0
	goto k
n:
	aG = *(*int32)(unsafe.Add(a, uint32(e+160)))
	aH = 9
	aI = 7
	aJ = 65535
	aK = (aG<<(uint(aH)%32) | int32(uint32(D)>>(uint(aI)%32))) & aJ
	*(*int32)(unsafe.Add(a, uint32(e+220))) = aK
	aL = (C<<(uint(aH)%32) | int32(uint32(aG)>>(uint(aI)%32))) & aJ
	*(*int32)(unsafe.Add(a, uint32(e+216))) = aL
	C = aK
	D = aF
	E = aE
	F = aD
	G = aC
	H = aB
	t = t + 32
	I = aL
	goto m
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+160)))
	a7 = 9
	a8 = 7
	a9 = 65535
	ba = (a6<<(uint(a7)%32) | int32(uint32(K)>>(uint(a8)%32))) & a9
	*(*int32)(unsafe.Add(a, uint32(g+220))) = ba
	bb = (J<<(uint(a7)%32) | int32(uint32(a6)>>(uint(a8)%32))) & a9
	*(*int32)(unsafe.Add(a, uint32(g+216))) = bb
	J = ba
	K = a5
	L = a4
	N = a3
	O = a2
	P = a1
	u = u + 32
	Q = bb
	goto p
t:
	bh = w + 65537
	goto u
w:
	bn = z + 65537
	goto x
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i-4)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = b6
	bo = 24
	i = i - bo
	j = j + bo
	R = R + 1
	goto r
z:
	m.StepsLeft = b
	return 0
}
func Fn11613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(b, uint32(c)+132))
	if d != 0 {
		goto b
	}
	e = l0 + 32
	f = *(*int32)(unsafe.Add(b, uint32(c)+128))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8944(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, l1, l3, c, l0+32, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn8943(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, j, c, d, h, k, l, e, n, o, i int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+4))
	c = j
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if uint32(c) <= uint32(l3) {
		goto b
	}
c:
	m.StepsLeft = a
	return 1
b:
	h = *(*int32)(unsafe.Add(b, uint32(d)+132))
	if h != 0 {
		goto d
	}
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+128))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, e+l2, e+l1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	i = e + c
	if uint32(i) <= uint32(l3-c) {
		e = i
		goto e
	}
	goto c
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, d, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 1
	}
f:
	m.StepsLeft = a
	return 0
}
func Fn11637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(b, uint32(c)+252))
	if d != 0 {
		goto b
	}
	e = l0 + 32
	f = *(*int32)(unsafe.Add(b, uint32(c)+248))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8944(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, l1, l3, c, l0+32, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn8943(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(b, uint32(c)+284))
	if d != 0 {
		goto b
	}
	e = l0 + 32
	f = *(*int32)(unsafe.Add(b, uint32(c)+280))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8944(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, l1, l3, c, l0+32, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn8943(m, l2, l1, l3, c, e, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn11816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, e, h, i, j, k, l, n, f int32
	d = 0
	g = m.G0
	c = g - 48
	m.G0 = c
	e = c + 16
	m.StepsLeft = a - 1
	Fn7784(m, e, d, d, d, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7785(m, e, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn7787(m, l3, e, l2, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	f = d
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn23443(m, 0, 2, 8517639, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = -1
	goto c
}
func Fn11822(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, j, f, g, k, l, n, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = 0
	if base.B2i32(f == g)|base.B2i32(f == 45670664) == g {
		goto i
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn11991(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn8243(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6819(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn6819(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto h
i:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11988(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11852(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, e, i, j, f, g int32
	d = 0
	m.StepsLeft = a - 1
	c = Fn11755(m, 64, 9059171, d)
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
	m.StepsLeft = a - 1
	e = Fn11754(m, 20, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e != 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+24)) = 17179869184
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = 20
		*(*int32)(unsafe.Add(b, uint32(c))) = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
		f = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = f
		g = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, e, k, l, n, f, o, p, q int32
	m.StepsLeft = a - 1
	c = Fn7940(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn6428(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6430(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = e
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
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
	Fn11751(m, 9059171, 0, 8742869)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 160, d, d)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8742869)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 524301, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn12039(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, f, g, k, c, h, l, d, n, o, i, p int32
	m.StepsLeft = a - 1
	e = Fn11741(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, _consts[81]))
	if f == 0 {
		goto d
	}
	c = f
e:
	h = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+64))
	d = base.I32_rem_s(l+1, int32(16))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = d
	n = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if n == d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(c+d<<2))) = h
	m.StepsLeft = a - 1
	i = Fn11741(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		h = i
		goto f
	}
	goto c
d:
	m.StepsLeft = a - 1
	g = Fn5060(m, 1, 72)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[81])) = g
	c = g
	goto e
g:
	o = base.I32_rem_s(base.I32_extend8_s(d+1), int32(16))
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = o
	goto h
}
func Fn12041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, g, l, e, n, h, o, p, q, r, f, i, s int32
	var t, u, v int32
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	if l1 == 1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn23441(m, 0, 2, l2, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[82]))
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l != 1 {
		goto e
	}
	i = g
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn699(m, k, i, l0, l2, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n == 1 {
		f = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if o&252 != 204 {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[83]))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	f = r
b:
	i = f
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn12093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, e, j, k, l, n, f, o, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	h = Fn8246(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l2 == 0 {
		c = d
		goto b
	}
	if h != 6 {
		goto d
	}
	if l2 == 1 {
		c = d
		goto b
	}
	if l2 == 6 {
		goto e
	}
	f = 0
	m.StepsLeft = a - 1
	Fn23443(m, f, 2, 8684492, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = -1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	e = 0
	m.StepsLeft = a - 1
	Fn23443(m, e, 2, 8464636, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	k = Fn8712(m, l0, 6)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < k {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, d, j, i, k, l int32
	_ = l
	c = l5
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		if e != -1 {
			f = e
			g = c
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = f + 1
				d = g + 4
				j = *(*int32)(unsafe.Add(b, uint32(d)))
				if h == j {
					f = h
					g = d
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(l4)+148)) = e
			i = *(*int32)(unsafe.Add(b, uint32(d-4)))
			*(*int32)(unsafe.Add(b, uint32(l4)+152)) = i
			k = *(*int32)(unsafe.Add(b, uint32(c)))
			m.StepsLeft = a - 1
			l = Fn12156(m, l0, l1, l2, l3, l4, k, i)
			b = m.M
			a = m.StepsLeft
			c = d
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn12250(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, h, i, j, f, k, l, n, o, p, q, d int32
	var r int64
	_ = o
	e = -2
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if h != 31153 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if i != 0 {
		goto d
	}
e:
	f = 0
	m.StepsLeft = a - 1
	Fn12237(m, c, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(b, uint32(c)+96))
	if base.B2i32(r == 0) == 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	o = Fn12241(m, c, 2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)+104))
	d = q
a:
	m.StepsLeft = a
	return d
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if j == 0 {
		d = e
		goto a
	}
	goto e
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	l = Fn12240(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto g
	}
	goto c
	goto c
}
func Fn12324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, f, d, g, h, i, j, k int32
	b = l0
	c = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = c + 4
		if uint32(l2) < uint32(f) {
			break
		}
		k = *(*int32)(unsafe.Add(e, uint32(c)))
		*(*int32)(unsafe.Add(e, uint32(b))) = k ^ 808464432
		b = b + 4
		c = f
		continue
		break
	}
	d = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		g = b + d
		h = c + d
		if uint32(h) < uint32(l2) {
			i = int32(*(*uint8)(unsafe.Add(e, uint32(h))))
			j = i ^ 48
			*(*uint8)(unsafe.Add(e, uint32(g))) = uint8(j)
			d = d + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return g
}
func Fn12340(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, l, n, a, e, f, h, i, j, o, k, g int32
	d = 0
	l = *(*int32)(unsafe.Add(c, uint32(l0)))
	n = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	a = d
	e = l
	f = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if o != 0 {
		goto d
	}
	k = a
e:
	g = k
a:
	m.StepsLeft = b
	return g
c:
	if 214748364 < a {
		g = d
		goto a
	}
	h = a * 10
	i = int32(*(*int8)(unsafe.Add(c, uint32(f))))
	if i^2147483647 < h {
		g = d
		goto a
	}
	j = 1
	a = h + i
	e = e - j
	f = f + j
	goto b
d:
	k = 0 - a
	goto e
}
func Fn12429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, h, c, p, y, z, i, j, A, q, k, r, e, f, B int32
	var s, C, D, t, l, u, n, g, o, E, v, F, G, H, I, J int32
	var K, w int32
	_, _ = y, H
	x = m.G0
	d = x - 16
	m.G0 = d
	h = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto e
	}
	i = p
f:
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(j+(A|i)<<2)))
	if q == -1 {
		goto a
	}
	k = q + j
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if r == c {
		n = k
		goto b
	}
	e = k
	f = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(B != i) != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != C {
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn23700(m, f+16, c+16, s)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		n = e
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == -1 {
		goto a
	}
	l = t + j
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u != c {
		e = l
		f = u
		goto g
	}
	n = l
b:
	g = n
h:
	if g == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	w = K
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return w
e:
	m.StepsLeft = b - 1
	y = Fn4536(m, c)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = z
	goto f
a:
	g = 0
	goto h
i:
	m.StepsLeft = b - 1
	o = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	v = 0
	m.StepsLeft = b - 1
	Fn4555(m, o, v, 7934, v)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	H = Fn4590(m, h, G, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		w = o
		goto j
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn12443(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, j, b, k, l, g, d, h, e, f, n int32
	m.StepsLeft = a - 1
	Fn12444(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	b = j
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b != 0 {
		goto c
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn12444(m, l0, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if l == 1 {
		goto d
	}
e:
	d = b
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+24))
	if h != 0 {
		b = h
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+20))
	if l1 == e {
		goto g
	}
	if e != 0 {
		d = e
		goto f
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8965688, f)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = f
	goto a
d:
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if g != 0 {
		b = g
		goto a
	}
	goto e
g:
	b = 0
	goto a
}
func Fn12451(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, c, e, j, k, l, f, n, o, p, q, r int32
	m.StepsLeft = a - 1
	Fn4614(m, l0+16)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4982(m, l0)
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
c:
	h = *(*int32)(unsafe.Add(b, uint32(d)+20))
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = i
	e = h * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn4614(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn5027(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if j != 0 {
		goto g
	}
b:
	f = 24
	c = c + f
	e = e - f
	goto e
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn5443(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o, p int32
	var d int64
	m.StepsLeft = b - 1
	c = Fn4980(m, 24)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	h = Fn5074(m, g)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	l = Fn5074(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn6199(m, o, c)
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
}
func Fn12485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn12486(m, l1, c+15)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if j == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn12487(m, l0-72, l3, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = l3
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4521(m, d, 8427322, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		e = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	Fn4522(m, l, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn12492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, f, k, e, l, n, o, p int32
	_ = o
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn23713(m, c+16)
	b = m.M
	a = m.StepsLeft
	if g != h {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		e = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	f = j + 1
	if f == 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = k
a:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	o = Fn13557(m, n, 0, 8478330, e+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4525(m, 8498281, 0)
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
}
func Fn12591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, o, e, p, q int32
	_ = p
	f = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	c = Fn2410(m, f, 68)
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
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 7
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 0
	d = 60
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+88))
	m.StepsLeft = a - 1
	k = Fn2626(m, c+d, l1+d, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = 2
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn12586(m, c, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
f:
	if e == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	p = Fn12592(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = a
	return c
}
func Fn12606(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_, _, _, _, _, _, _, _ = e, h, k, o, r, u, x, z
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if l0 != c {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	h = Fn2408(m, g, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	k = Fn2408(m, j, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	o = Fn12566(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	r = Fn12566(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	u = Fn12566(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	x = Fn12566(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn2376(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(c)+84))
	m.StepsLeft = a - 1
	e = Fn2412(m, d, l0)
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
}
func Fn12705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, f, d, g, j, h, l, n, o, k, c, p, q, r, s int32
	var t, u int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	e = l2 - l1
	f = l1
	d = i
	g = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if j == 0 {
		k = d
		goto a
	}
	h = 1
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[84]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[84]))))
	if n == o {
		f = f + h
		d = d + h
		g = g - h
		goto b
	}
	c = 0
d:
	if c == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if r == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	t = Fn12653(m, l0, l1, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	if t == 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return l2
a:
	c = k
	goto d
c:
	k = i + e
	goto a
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn12640(m, p, l1, 18)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 8177
		m.StepsLeft = a
		return l1
	}
g:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 8198
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a
	return l1 + (c - s)
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c
	goto i
}
func Fn12753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var c, d, b, f, g int32
	if l1&2097120 == 128 {
		goto b
	}
	if l1&2095104 == 55296 {
		goto c
	}
	c = 36
	if uint32(l1-64976) < 32 {
		b = c
		goto a
	}
	d = 65534
	if base.B2i32(l1&d != d)|base.B2i32(1114111 < uint32(l1)) != 0 {
		goto d
	}
	b = c
a:
	f = *(*int32)(unsafe.Add(e, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn12640(m, f, l2, b)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto e
	}
d:
	m.StepsLeft = a
	return
b:
	b = 6
	goto a
c:
	b = 40
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn12760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var e, f, i, a, d, j, g, h int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(c, uint32(e)+8))
	i = *(*int32)(unsafe.Add(c, uint32(e)))
	a = 0
	d = i
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a != f {
		goto c
	}
	g = 0
	if l2 == g {
		goto a
	}
	h = g
d:
	*(*int32)(unsafe.Add(c, uint32(l2))) = h
a:
	m.StepsLeft = b
	return base.B2i32(uint32(a) < uint32(f))
c:
	j = *(*int32)(unsafe.Add(c, uint32(d)))
	if l1 != j {
		a = a + 1
		d = d + 4
		goto b
	}
	if l2 != 0 {
		h = a
		goto d
	}
	goto a
	goto a
}
func Fn12761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, k, d, c, g, l, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	d = f<<2 + k - 4
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	g = c - 1
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 != l {
		d = d - 4
		c = g
		goto c
	}
	if l2 != 0 {
		i = g
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return j
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	j = base.B2i32(c != 0)
	goto b
d:
	h = 0
	if l2 == h {
		j = h
		goto b
	}
	i = 0
	goto a
}
func Fn12766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, k, d, c, g, l, h, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	d = f<<2 + k - 4
	c = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	g = c - 1
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 != l {
		d = d - 4
		c = g
		goto c
	}
	if l2 != 0 {
		i = g
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return j
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	j = base.B2i32(c != 0)
	goto b
d:
	h = 0
	if l2 == h {
		j = h
		goto b
	}
	i = 0
	goto a
}
func Fn12798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, l, d, e, f, n, o, p, g, q, h int32
	m.StepsLeft = a - 1
	c = Fn12767(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = c
	if c == 0 {
		goto c
	}
	h = c
d:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+41)))
	if j != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k
	e = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	f = 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[85]))))
	if o == 2 {
		d = d - f
		e = e + f
		goto e
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+41)) = uint8(p)
b:
	m.StepsLeft = a - 1
	g = Fn12824(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = g
	h = g
	goto d
}
func Fn12811(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	d = Fn2387(m, c, 1)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	g = Fn2387(m, f, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = Fn2387(m, i, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = j
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	n = Fn2387(m, l, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = n
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	q = Fn2387(m, p, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = q
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	t = Fn12751(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	m.StepsLeft = a - 1
	v = Fn2376(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
}
func Fn12854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, e, g, h, i, j, d, k, l, b int32
	f = l5
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) <= uint32(e) {
		goto a
	}
	d = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = k + l*d
c:
	if b != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return base.B2i32(b != 0)
a:
	m.StepsLeft = c - 1
	h = Fn2414(m, l0)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto f
	}
	if h == 0 {
		b = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = j
	goto b
f:
	m.StepsLeft = c
	return 0
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	goto e
}
func Fn12859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, l, f, n, o, h, p, i, j, k, q int32
	_ = n
	m.StepsLeft = a - 1
	c = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto a
	}
	f = c
b:
	m.StepsLeft = a - 1
	n = Fn5063(m, l0, f, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(h)+12))
	i = f
	j = h
	k = p
d:
	if c != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = i
	m.StepsLeft = a
	return 0
a:
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = g + c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(e) < uint32(l) {
		i = e
		j = d
		k = g
		goto d
	}
	f = e
	goto b
c:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, j+k+16, l1, c)
	goto f
}
func Fn12893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, b, i, e, f, g, j, k, l int32
	d = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+24))
	if h == 0 {
		goto b
	}
	b = d
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(c, uint32(b)+8))
	switch i - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	j = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	*(*int32)(unsafe.Add(c, uint32(j))) = b
	*(*int32)(unsafe.Add(c, uint32(l0))) = 8275
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a - 1
	k = Fn12894(m, l0, d)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = a
	return k
e:
	f = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if f != 0 {
		goto g
	}
	g = b
h:
	d = g
	goto a
d:
	e = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if e != 0 {
		b = e
		goto c
	}
	d = b
	goto a
g:
	g = f
	goto h
f:
	m.StepsLeft = a
	return 0
}
func Fn12943(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, i, f, g, h, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e = b & -261633
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		c = e | (b&261632 + 512)
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 262144 <= uint32(b) {
		goto b
	}
	g = 512
	if f != 1 {
		goto c
	}
	h = b&511 | g
d:
	c = h
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
e:
	return
b:
	if f != 1 {
		goto e
	}
	c = e | 512
	goto a
c:
	h = g
	goto d
}
func Fn13015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, n, e, o, f, p, c, g, q, r, h, i, s, t int32
	var j int32
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	if uint32(l2+3) <= uint32(l3) {
		goto b
	}
c:
	m.StepsLeft = a - 1
	e = Fn12977(m, d+12, l3)
	b = m.M
	a = m.StepsLeft
	if e != 2097151 {
		goto d
	}
	f = 1
e:
	if f != 0 {
		goto a
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	g = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	if 0 <= g {
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn12977(m, c+12, l3)
	b = m.M
	a = m.StepsLeft
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = q
	i = r
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	m.G0 = c + 16
	j = i
h:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a - 1
	s = Fn12998(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	j = s
	goto h
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if 4294959296 <= uint32(l|n<<8-49088) {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	o = Fn12987(m, e)
	b = m.M
	a = m.StepsLeft
	f = o
	goto e
f:
	h = g
	i = l2 + 1
	goto g
i:
	m.StepsLeft = a
	return 0
}
func Fn13064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, x, g, p, q, r, y, z, h, s, i, j, t, A, u, e int32
	var B, k, c, C, D, l, d, v, E, w, n, F, f int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o != 0 {
		goto g
	}
	g = 0
h:
	if g != 0 {
		goto i
	}
	p = l2
j:
	if l3 != 0 {
		goto k
	}
	q = p
l:
	m.StepsLeft = a - 1
	r = Fn5520(m, l1, l4, q)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto m
	}
	if r != 0 {
		goto n
	}
	h = 0
	if g != 0 {
		f = h
		goto a
	}
	s = 8959686
	if l2 == s {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	i = l2
	j = s
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if t != A {
		goto r
	}
	u = 1
	if t != 0 {
		i = i + u
		j = j + u
		goto q
	}
	e = 1
b:
	if e == 0 {
		f = h
		goto a
	}
	if l1 == 0 {
		goto c
	}
	if l4 != 0 {
		goto s
	}
d:
	k = l1 + 48
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(k)))
	if c == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C != 0 {
		k = c
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if D == 0 {
		k = c
		goto e
	}
	w = c
t:
	n = w
u:
	if n == 0 {
		f = h
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(n)+8))
	f = F
a:
	m.StepsLeft = a
	return f
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(o)+24)))
	g = base.B2i32(x == 2)
	goto h
i:
	p = 0
	goto j
k:
	q = l2
	goto l
m:
	m.StepsLeft = a
	return 0
n:
	z = 1
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(z)
	m.StepsLeft = a
	return r
o:
	e = 1
	goto b
p:
	e = 0
	goto b
r:
	e = 0
	goto b
c:
	n = 0
	goto u
v:
	l = l1 + 48
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l)))
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if v == 0 {
		l = d
		goto f
	}
	m.StepsLeft = a - 1
	E = Fn5077(m, l4, v)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		l = d
		goto f
	}
	w = d
	goto t
s:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	if B != 0 {
		goto v
	}
	goto d
	goto d
}
func Fn13112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, l, n, o, e, p int32
	_ = h
	m.StepsLeft = b - 1
	c = Fn13038(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	h = Fn737(m, c, g)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 0
	m.StepsLeft = b - 1
	Fn12511(m, l0, j-16, d, d, d, 11101720)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 2 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4681(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn13116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, d, j, f, k, g, h, l int32
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(e)
	c = i
	d = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return base.B2i32(c == 0)
a:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = l
	d = h
	goto b
e:
	g = 1
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(g)
	h = g
	goto a
c:
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch j - 1 {
	case 0:
		goto f
	default:
		h = d
		goto a
	case 2, 3:
		f = 8442297
	}
g:
	m.StepsLeft = a - 1
	Fn12457(m, 3, f, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	goto d
f:
	if d == 0 {
		goto e
	}
	f = 8442137
	goto g
h:
	m.StepsLeft = a
	return 0
}
func Fn13134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, e, a, g, h, d, i int32
	f = m.G0
	e = f - 16
	m.G0 = e
	if l0 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(c, uint32(e)+12)) = l5
	a = 0
	m.StepsLeft = b - 1
	g = Fn5535(m, a, a, a, l0, l1, 21, l2, 2, a, a, l3, a, a, a, a, l4, l5)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g < 0 {
		goto d
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(c, uint32(l0)+40)) = l2
	goto c
a:
	m.StepsLeft = b
	return
d:
	if l0 != 0 {
		goto f
	}
g:
	d = 0
	m.StepsLeft = b - 1
	Fn5532(m, d, d, d, 21, d)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(c, uint32(l0)+40)) = 2
	goto g
}
func Fn13221(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, e, i, j, k, l, n int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	n = Fn5498(m, l, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn13245(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, e, k, l, n, f, o, p, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	f = 2
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if p == f {
		goto d
	}
	g = f
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	goto a
d:
	g = 3
	goto e
}
func Fn13294(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, i, f, d, j int32
	m.StepsLeft = a - 1
	Fn13332(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 1 {
		goto b
	}
	e = l0 + 44
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn13332(m, c, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = c + 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)))
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn13332(m, d, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = d + 24
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	e = c + 24
	goto c
}
func Fn13361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, h, i, e, f, j, g, k, l, n int32
	_ = k
	if l1 == 0 {
		goto b
	}
	d = l2
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if uint32((i-7)&255) <= 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4698(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	d = d - 1
	c = c + 16
	goto c
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4982(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e == 0 {
		goto g
	}
	g = e
h:
	m.StepsLeft = a - 1
	k = Fn4603(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	f = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	g = f
	goto h
}
func Fn13416(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, h, c, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 8 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if uint32(g) < uint32(b+3) {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				c = h + b
				i = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
				*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(i)
				j = int32(*(*uint16)(unsafe.Add(a, _consts[88])))
				*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
				k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 3
			}
		}
	} else {
	}
	return
}
func Fn13460(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, f, g, q, r, s, d, h, t, i, e, u, j int32
	var k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f-16)))
	if g == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto a
	}
	h = 1
	t = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(h) < uint32(t-3) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if i == 0 {
		j = h
		goto e
	}
	e = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch u {
	case 0:
		goto g
	default:
	case 9, 10, 13, 32:
		goto h
	}
a:
	j = 0
e:
	k = j
i:
	if k != 0 {
		goto j
	}
	l = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
l:
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, uint32(f)+16))
	r = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8829032, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto l
	}
	goto b
g:
	k = 1
	goto i
h:
	e = e + 1
	goto f
j:
	l = 3
	goto k
}
func Fn13518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, k, l, e int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	m.StepsLeft = a - 1
	i = Fn4590(m, l0, d, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	e = l - 1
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
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn13533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, T, U, V, u, W, c, v, X, Y, k, l, Z, w, n int32
	var x, g, h, aa, y, ab, ac, z, o, A, p, q, ad, B, C, ae int32
	var D, E, F, G, af, H, ag, ah, I, r, ai, d, e, J, aj, s int32
	var K, L, ak, N, al, O, P, i, j, Q, t, R int32
	var am, an int64
	_, _ = W, X
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	f = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if T == 1 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if u != 0 {
		f = u
		goto f
	}
i:
	W = 46116260
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto j
	}
	k = v
k:
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	Z = *(*int32)(unsafe.Add(a, _consts[91]))
	w = *(*int32)(unsafe.Add(a, uint32(l+(Z|k)<<2)))
	if w == -1 {
		goto a
	}
	n = w + l
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == c {
		p = n
		goto b
	}
	g = n
	h = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(aa != k) != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != ab {
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn23700(m, h+16, c+16, y)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		p = g
		goto b
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto a
	}
	o = z + l
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if A != c {
		g = o
		h = A
		goto l
	}
	p = o
b:
	q = p
m:
	if q != 0 {
		goto n
	}
	B = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	C = l1 + 16
	m.StepsLeft = b - 1
	Fn4407(m, C, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto p
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == D {
		goto d
	}
	F = l1 + 48
	G = E << 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if af&2 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if H == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+H)))
	I = ah
q:
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai != 1 {
		goto r
	}
	i = r
	j = F
	Q = G
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = an
	t = 16
	R = Q - t
	if R != 0 {
		i = i + t
		j = j + t
		Q = R
		goto s
	}
d:
	m.StepsLeft = b
	return
g:
	U = *(*int32)(unsafe.Add(a, uint32(f)+324))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if V == S {
		goto i
	}
	goto h
j:
	m.StepsLeft = b - 1
	X = Fn4536(m, c)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Y
	goto k
a:
	q = 0
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	B = ad
	goto o
p:
	m.StepsLeft = b
	return
e:
	I = l0 + 32
	goto q
r:
	d = r
	e = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	aj = *(*int32)(unsafe.Add(a, uint32(d+J)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	K = 8
	L = *(*int32)(unsafe.Add(a, uint32(d+K)))
	*(*int32)(unsafe.Add(a, uint32(e+K))) = L
	*(*int32)(unsafe.Add(a, uint32(e+J))) = aj
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if L&65280 != 0 {
		goto u
	}
v:
	N = 12
	al = *(*int32)(unsafe.Add(a, uint32(d+N)))
	*(*int32)(unsafe.Add(a, uint32(e+N))) = al
	O = 16
	P = d + O
	if P != r+G {
		d = P
		e = e + O
		goto t
	}
	goto d
u:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	goto v
}
func Fn13534(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, h, i, j, k, l, f, g, n, o int32
	b = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)+24))
	e = *(*int32)(unsafe.Add(c, uint32(b)))
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(e)+8))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5482(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	b = d
	goto a
b:
	j = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if j == 5 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	Fn13534(m, k)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if int32(1)<<(uint(f)%32)&214028 != 0 {
		goto d
	}
	g = 0
e:
	if g != 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+44))
	m.StepsLeft = a - 1
	Fn13534(m, n)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		b = d
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	g = base.B2i32(uint32(f) <= 17)
	goto e
}
func Fn13539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, f, h, i, v, w, j, g, k, l, x, y, n, z, A int32
	var B, C, D, E, L, F, G, N, o, p, q, H, O, I, d, r int32
	var s, J, P, K, e, t int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if u == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if f == 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	i = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	if i == h {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if v == 0 {
		goto f
	}
	w = 1
	j = l0 + w
	g = f
	k = i - w
	l = v
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 0
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(k == x)|(base.B2i32(l != y)|base.B2i32(y == x)) != 0 {
		B = g
		C = l
		goto h
	}
	n = 1
	z = g + n
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A != 0 {
		j = j + n
		g = z
		k = k - n
		l = A
		goto g
	}
	B = z
	C = 0
h:
	D = B
	E = C
i:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	F = E - L
j:
	if F != 0 {
		t = h
		goto c
	}
	G = l0 + i
	N = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if N != 58 {
		t = h
		goto c
	}
	o = G + 1
	if o == c {
		goto k
	}
	if o == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	p = o
	q = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if H != O {
		goto o
	}
	I = 1
	if H != 0 {
		p = p + I
		q = q + I
		goto n
	}
	d = 1
a:
	m.StepsLeft = a
	return base.B2i32(d != 0)
c:
	m.StepsLeft = a
	return t
d:
	if c == l0 {
		goto p
	}
	if c == 0 {
		goto q
	}
	if l0 == 0 {
		goto r
	}
	r = c
	s = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if J != P {
		goto t
	}
	K = 1
	if J != 0 {
		r = r + K
		s = s + K
		goto s
	}
	e = 1
b:
	t = base.B2i32(e != 0)
	goto c
e:
	F = 0
	goto j
f:
	D = f
	E = 0
	goto i
k:
	d = 1
	goto a
l:
	d = 0
	goto a
m:
	d = 0
	goto a
o:
	d = 0
	goto a
p:
	e = 1
	goto b
q:
	e = 0
	goto b
r:
	e = 0
	goto b
t:
	e = 0
	goto b
}
func Fn13544(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, f, d, g, h, i, j, k, l, n int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	b = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		m.StepsLeft = a
		return
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+4))
	switch f - 1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
c:
	n = *(*int32)(unsafe.Add(c, uint32(b)+24))
	b = n
	goto b
e:
	m.StepsLeft = a - 1
	Fn13544(m, b)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
f:
	d = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if d == 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn13542(m, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn5482(m, b)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13543(m, b)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		b = i
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn13613(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, e, f, g int32
	var h, i int64
	c = -264
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = c + 12
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	if e != l1 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	i = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
}
func Fn13620(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, d, h, i, j, k, l int32
	if l0 == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(e) <= uint32(l1) {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = *(*int32)(unsafe.Add(b, uint32(g)+84))
	if c != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	j = Fn13621(m, l0, l1, 2307)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(i - -64)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 1, 2051, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.B2i32(d == 0)|base.B2i32(d&255 != 7) != 0 {
		goto b
	}
	goto g
a:
	m.StepsLeft = a
	return
}
func Fn13678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var k, a, d, f, g, h, i, j, e, l, n int32
	k = m.G0
	a = k - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	if l2 != 0 {
		d = l2
	} else {
		d = l3
	}
	if d != 0 {
		f = d
	} else {
		f = 72
	}
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = f
	if l3 != 0 {
		g = l3
	} else {
		g = l2
	}
	if l2 != 0 {
		h = g
	} else {
		h = l3
	}
	if d != 0 {
		i = h
	} else {
		i = 72
	}
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = i
	j = 64
	if l1 <= j {
		e = j
	} else {
		e = l1
	}
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = e
	m.StepsLeft = b - 1
	l = Fn13677(m, l0, a+12)
	c = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 32
	m.StepsLeft = b
	return l
}
func Fn13703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, j, k, h, c, l, e, n, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(d) < uint32(f) {
		goto b
	}
	i = 0
c:
	m.StepsLeft = a
	return i
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto d
	}
	h = f - d
	if uint32(h) < uint32(l2) {
		goto e
	}
	c = l2
f:
	if base.B2i32(l2 == 0)|base.B2i32(c == 0) != 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, l1, l+d, c)
	e = c
a:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = n + e
	i = e
	goto c
d:
	m.StepsLeft = a - 1
	j = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	c = h
	goto f
}
func Fn13824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, l, f, g, h, i, n, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+448))
	a = *(*int32)(unsafe.Add(b, uint32(l0)+452))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+456))
	if 0 <= l1 {
		e = l1 + l2 + (d - a)
		l = base.I32_rem_s(e, c)
		f = e - l + a
		if f < 0 {
			g = a
		} else {
			g = f
		}
		return g
	}
	h = 0
	i = d + l2 - (l1 + a)
	n = base.I32_rem_s(i, c)
	j = n - (i + a)
	if h < j {
		k = h - a
	} else {
		k = j
	}
	return k
}
func Fn13825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, e, j, f, g, b, k, h, i int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+452))
	d = *(*int32)(unsafe.Add(c, uint32(l0)+456))
	if 0 <= l1 {
		e = 0
		j = *(*int32)(unsafe.Add(c, uint32(l0)+448))
		f = (l1+l2+d-a)&(e-j) + a
		if f < e {
			g = a
		} else {
			g = f
		}
		return g
	}
	b = 0
	k = *(*int32)(unsafe.Add(c, uint32(l0)+448))
	h = b - (a + (l2+d-(l1+a))&(b-k))
	if b < h {
		i = b - a
	} else {
		i = h
	}
	return i
}
func Fn13895(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, f, g, r, d, h, i, e, j, s, t, u, k, c, l int32
	var n, o, v, w, x, y, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+552))
	r = *(*int32)(unsafe.Add(a, uint32(f)+96))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto g
	}
	i = d + 20
	e = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	u = Fn23706(m, t, 8539426)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto i
	}
	k = e + 4
	if uint32(k) < uint32(i+h<<2) {
		e = k
		goto h
	}
	c = 0
a:
	l = 0
	if base.B2i32(c == l)|base.B2i32(g == l) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if o == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto e
f:
	c = 0
	goto a
g:
	c = 0
	goto a
i:
	c = j
	goto a
c:
	m.StepsLeft = b
	return
}
func Fn13940(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, i, d, g, j, k, l, h, n, o, p, e int32
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	i = *(*int32)(unsafe.Add(a, uint32(c)+1188))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1<<1))))
	if d == 65535 {
		e = f
		goto a
	}
	if 391 <= uint32(d) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+3080))
	if h == 0 {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	e = o
a:
	m.StepsLeft = b
	return e
b:
	g = d - 391
	j = *(*int32)(unsafe.Add(a, uint32(c)+1356))
	if uint32(j) <= uint32(g) {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	l = *(*int32)(unsafe.Add(a, uint32(k+g<<2)))
	m.StepsLeft = b
	return l
c:
	m.StepsLeft = b
	return 0
}
func Fn13956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, n, o, p, q, r, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if d != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	m.StepsLeft = b - 1
	q = Fn13958(m, p+1204, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, c+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l2))) = n
		o = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = o
		e = k
		goto c
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn13957(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o, p int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	n = *(*int32)(unsafe.Add(a, uint32(e)+1236))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+1204))
	m.StepsLeft = b - 1
	Fn13706(m, o, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, i, c+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
}
func Fn13985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, j, f, k, l, n, o, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+600))
	if c == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
	if h&1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	if d == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	if i == 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(d)+3116)))
	if e == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	f = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 0 {
		g = f
		goto d
	}
a:
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = n
d:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a
	return 11
b:
	m.StepsLeft = a
	return 0
}
func Fn13989(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, o, p, d, g, h, e, i, q, r, s, j, c, k, t int32
	var l, u, v, w int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if n&8 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+580))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	d = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if g == 0 {
		goto e
	}
	h = d + 20
	e = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	m.StepsLeft = a - 1
	s = Fn23706(m, r, 8438334)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto g
	}
	j = e + 4
	if uint32(j) < uint32(h+g<<2) {
		e = j
		goto f
	}
	c = 0
b:
	m.StepsLeft = a - 1
	k = Fn13687(m, c, 8694541, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = a
	return u
a:
	if f == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(b, uint32(f)+1348))
	m.StepsLeft = a
	return w
d:
	c = 0
	goto b
e:
	c = 0
	goto b
g:
	c = i
	goto b
c:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
}
func Fn14008(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var t, h, i, c, d, u, j, v, w, x, k, y, l, g, f, n int32
	var o, p, q, r, z, A, b, B, C, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(t) < uint32(h+20) {
		m.StepsLeft = e
		return 161
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d != 255 {
		if d != 30 {
			g = c + 1
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			switch d - 28 {
			case 0:
				if base.B2i32(uint32(f) < uint32(g))|base.B2i32(uint32(c+3) <= uint32(f)) == 0 {
					b = 0
				} else {
					n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
					o = 8
					b = base.I32_extend16_s(n<<(uint(o)%32) | int32(uint32(n)>>(uint(o)%32)))
				}
			case 1:
				if base.B2i32(uint32(f) < uint32(g))|base.B2i32(uint32(c+5) <= uint32(f)) == 0 {
					b = 0
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(c)+1))
					q = 16711935
					b = base.I32_rotr(p&q, int32(8)) | base.I32_rotr(p, int32(24))&q
				}
			default:
				if uint32(d) <= 246 {
					b = d - 139
				} else {
					r = base.B2i32(uint32(f) < uint32(g)) | base.B2i32(uint32(c+2) <= uint32(f))
					if uint32(d) <= 250 {
						if r == 0 {
							b = 0
						} else {
							z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
							b = z | d<<8 - 63124
						}
					} else {
						if r == 0 {
							b = 0
						} else {
							A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
							b = 64148 - (A | d<<8)
						}
					}
				}
			}
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			j = 0
			m.StepsLeft = e - 1
			v = Fn14004(m, c, u, j, j)
			a = m.M
			e = m.StepsLeft
			b = v >> 16
		}
	} else {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		k = 8
		y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		l = 16
		b = ((w|(x<<(uint(k)%32)|y<<(uint(l)%32)))<<(uint(k)%32) + 32768) >> (uint(l) % 32)
	}
	if uint32(b-17) < 4294967281 {
		m.StepsLeft = e
		return 3
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+172)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(b)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(uint32(B-C)>>2) - 4
	*(*uint16)(unsafe.Add(a, uint32(i)+174)) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(l0)+38)) = uint16(s)
	m.StepsLeft = e
	return 0
}
func Fn14020(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, f, g, r, d, h, i, e, j, s, t, u, k, c, l int32
	var n, o, v, w, x, y, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+320))
	r = *(*int32)(unsafe.Add(a, uint32(f)+96))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto g
	}
	i = d + 20
	e = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	u = Fn23706(m, t, 8539426)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto i
	}
	k = e + 4
	if uint32(k) < uint32(i+h<<2) {
		e = k
		goto h
	}
	c = 0
a:
	l = 0
	if base.B2i32(c == l)|base.B2i32(g == l) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if o == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto e
f:
	c = 0
	goto a
g:
	c = 0
	goto a
i:
	c = j
	goto a
c:
	m.StepsLeft = b
	return
}
func Fn14068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, t, u, c, o, e, v, f, p, q, g, h, i, d, r int32
	var j, k, w, x, y, z, s int32
	l = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+420))
	if l < n {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
c:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+424))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	c = l
	o = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(c+t)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if u != v {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(f == 0)|base.B2i32(f != p) != 0 {
		j = f
		k = p
		goto b
	}
	q = 1
	g = l1 + q
	h = e + q
f:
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
	r = 1
	if d == i {
		g = g + r
		h = h + r
		goto f
	}
	j = d
	k = i
b:
	if j-k != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+428))
	x = *(*int32)(unsafe.Add(b, uint32(w+c)))
	m.StepsLeft = a - 1
	y = Fn23697(m, x, 0, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	m.StepsLeft = a
	return y
a:
	s = o - 1
	if s != 0 {
		c = c + 4
		o = s
		goto e
	}
	goto d
g:
	m.StepsLeft = a
	return 0
}
func Fn14076(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if c != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn13624(m, d, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	goto c
d:
	e = *(*int32)(unsafe.Add(b, uint32(c)+160))
	if e != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(c)+168))
	m.StepsLeft = a - 1
	Fn13624(m, d, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+168)) = 0
	m.StepsLeft = a - 1
	Fn13624(m, d, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+132)) = 0
	goto e
f:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	Fn13706(m, f, c+160)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
}
func Fn14111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, k, g, h, l, i, n, j, o, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	f = int32(uint32(l1)>>8) - e
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if uint32(k-e+1) <= uint32(f) {
		c = d
	} else {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
		h = l1&255 - g
		l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
		i = l - g + 1
		if uint32(i) <= uint32(h) {
			c = d
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(b)+12))
			j = 1
			o = int32(*(*uint16)(unsafe.Add(a, uint32(n+i*f<<(uint(j)%32)+h<<(uint(j)%32)))))
			c = o
		}
	}
	return c
}
func Fn14198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, g, d, c, p, h, q, e, f, i, j, k, l, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = o + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(g) {
		goto b
	}
	c = d
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = p + d
	if uint32(c) < uint32(h) {
		goto d
	}
a:
	k = 0
	l = k
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	m.StepsLeft = b
	return n
b:
	c = g
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = q + c<<1
	f = c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if i != 0 {
		l = f
		n = i
		goto e
	}
	j = f + 1
	if h != j {
		e = e + 2
		f = j
		goto f
	}
	goto a
	goto a
}
func Fn14337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, j, h, i, k, l, n, d int32
	e = 142
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+152)))
	if f == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	c = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 == j {
		goto c
	}
d:
	i = c + 16
	if uint32(i) < uint32(g+f<<4) {
		c = i
		goto b
	}
	d = e
a:
	m.StepsLeft = a
	return d
e:
	if l3 != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(b, uint32(c+8)))
	m.StepsLeft = a - 1
	l = Fn13697(m, l2, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	d = l
	goto a
c:
	h = *(*int32)(unsafe.Add(b, uint32(c+12)))
	if h != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	goto g
h:
	m.StepsLeft = a
	return 0
}
func Fn14405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, i, f, j, g, k, l, n, o, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn14406(m, l0, 8810253, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if e != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn14406(m, l0, 8869099, b+8)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 6
	k = *(*int32)(unsafe.Add(c, uint32(b)))
	if k != 1 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)+8))
	if l != 1 {
		d = g
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+12))
	*(*int32)(unsafe.Add(c, uint32(l1))) = n
	o = *(*int32)(unsafe.Add(c, uint32(b)+4))
	*(*int32)(unsafe.Add(c, uint32(l2))) = o
	d = 0
a:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn14452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, G, i, j, k, c, H, l, n, Q, o, I, p, q, r, d int32
	var J, s, t, R, u, K, v, w, x, e, L, y, z, S, A, N int32
	var B, C, D, f, O, E, F, T, g, P int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if base.B2i32(h == 0)|base.B2i32(h != G) != 0 {
		l = h
		n = G
		goto b
	}
	i = l1 + 1
	j = 8785631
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
	H = 1
	if c == k {
		i = i + H
		j = j + H
		goto f
	}
	l = c
	n = k
b:
	if l-n == 0 {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if base.B2i32(o == 0)|base.B2i32(o != I) != 0 {
		s = o
		t = I
		goto c
	}
	p = l1 + 1
	q = 8593713
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if d == 0 {
		s = d
		t = r
		goto c
	}
	J = 1
	if d == r {
		p = p + J
		q = q + J
		goto h
	}
	s = d
	t = r
c:
	if s-t == 0 {
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if base.B2i32(u == 0)|base.B2i32(u != K) != 0 {
		y = u
		z = K
		goto d
	}
	v = l1 + 1
	w = 8409403
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if e == 0 {
		y = e
		z = x
		goto d
	}
	L = 1
	if e == x {
		v = v + L
		w = w + L
		goto j
	}
	y = e
	z = x
d:
	if y-z == 0 {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if base.B2i32(A == 0)|base.B2i32(A != N) != 0 {
		E = A
		F = N
		goto e
	}
	B = l1 + 1
	C = 8485412
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if f == 0 {
		E = f
		F = D
		goto e
	}
	O = 1
	if f == D {
		B = B + O
		C = C + O
		goto l
	}
	E = f
	F = D
e:
	if E-F != 0 {
		P = 12
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+70)))
	g = T
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	P = 0
m:
	m.StepsLeft = b
	return P
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = Q
	goto a
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	g = R
	goto a
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	g = S
	goto a
}
func Fn14465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var f, l, g, h, i, e, n, j, k, c, o, p, q, r, s, b int32
	var t, u int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if base.B2i32(f == 0)|base.B2i32(f != l) != 0 {
		j = f
		k = l
		goto b
	}
	g = l1 + 1
	h = 8493396
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto b
	}
	n = 1
	if e == i {
		g = g + n
		h = h + n
		goto c
	}
	j = e
	k = i
b:
	if j-k != 0 {
		b = 12
		goto a
	}
	c = 6
	if l3 == 1 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if r == 0 {
		b = c
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = u
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(s)
	b = 0
a:
	m.StepsLeft = d
	return b
}
func Fn14487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b int32
	if l1 == -1 {
		goto b
	}
	if l1 < -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	if c != 0 {
		goto c
	}
	if 255 < uint32(l1) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	if b != -1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+uint32(_consts[104]))) = 127
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = l1
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+b<<2)+uint32(_consts[104]))) = 0
	goto e
}
func Fn14491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, d, k, l, n, o, p, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if l2 < e {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	if f < l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	if l1 < g {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[108])))
	if h < l1 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	if i != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n+l2<<2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+l1))))
	b = p
a:
	return b
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	d = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+l2<<(uint(d)%32))))
	l = *(*int32)(unsafe.Add(a, uint32(k+l1<<(uint(d)%32))))
	return l
}
func Fn14493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, p, f, q, r, s, t, u, b, c, v int32
	var w, x, g, e, h, y, z, A, i int32
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if l2 < j {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	if k < l2 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	if l1 < l {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[108])))
	if n < l1 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	if o != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s+l2<<2)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+l1))))
	b = u
a:
	c = b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	if v != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	if c != w {
		goto e
	}
	g = 2130706432
f:
	e = l0 + c<<2
	h = 16
	y = *(*int32)(unsafe.Add(a, uint32(e+h)))
	z = *(*int32)(unsafe.Add(a, uint32(e+1040)))
	A = *(*int32)(unsafe.Add(a, uint32(e+2064)))
	i = g + y<<(uint(h)%32) + z<<8 + A
g:
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	f = 2
	q = *(*int32)(unsafe.Add(a, uint32(p+l2<<(uint(f)%32))))
	r = *(*int32)(unsafe.Add(a, uint32(q+l1<<(uint(f)%32))))
	c = r
	goto c
d:
	i = c
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0+c<<2)+uint32(_consts[104])))
	g = x << 24
	goto f
}
func Fn14497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, n, b, d, i, y, o, p, j, q, r, k, z, s, t, l int32
	var u, v, e, f, w, x, g int32
	h = *(*int32)(unsafe.Add(c, uint32(l0)+uint32(_consts[110])))
	if 2 <= h {
		n = int32(uint32(h) >> 1)
		b = l1 - n
		d = l1 + h + (n ^ -1)
		if base.B2i32(b != d)|base.B2i32(l2 != l3) == 0 {
			m.StepsLeft = a - 1
			Fn14489(m, l0, b, l2, l4)
			c = m.M
			a = m.StepsLeft
		} else {
			if l3 < l2 {
				i = l2
			} else {
				i = l3
			}
			y = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			o = y - 1
			if i < o {
				p = i
			} else {
				p = o
			}
			if l2 < l3 {
				j = l2
			} else {
				j = l3
			}
			q = 0
			if q < j {
				r = j
			} else {
				r = q
			}
			if d < b {
				k = b
			} else {
				k = d
			}
			z = *(*int32)(unsafe.Add(c, uint32(l0)+4))
			s = z - 1
			if k < s {
				t = k
			} else {
				t = s
			}
			if b < d {
				l = b
			} else {
				l = d
			}
			u = 0
			if u < l {
				v = l
			} else {
				v = u
			}
			e = r
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if p < e {
					break
				}
				f = v
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if f <= t {
						m.StepsLeft = a - 1
						Fn14489(m, l0, f, e, l4)
						c = m.M
						a = m.StepsLeft
						f = f + 1
						continue
					}
					break
					break
				}
				e = e + 1
				continue
				break
			}
		}
	} else {
		if l3 < l2 {
			w = l3
		} else {
			w = l2
		}
		if l2 < l3 {
			x = l3
		} else {
			x = l2
		}
		g = w
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if x < g {
				break
			}
			m.StepsLeft = a - 1
			Fn14489(m, l0, l1, g, l4)
			c = m.M
			a = m.StepsLeft
			g = g + 1
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn14559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, j, k, f, l, n, g, o, p, h, q, c int32
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	e = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == -1 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == -1 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == -1 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	h = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == -1 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f<<16 | e<<24 | g<<8 | h
	c = 1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn14560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, k, l, f, n, o, g, p, q, h, r, i, c int32
	d = 0
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == -1 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == -1 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if g == -1 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	h = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h == -1 {
		c = d
		goto a
	}
	i = 1
	if l0 == 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f<<8 | g<<16 | h<<24 | e
	c = i
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn14573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var g, h, i, e, f, j, c, k, a, n, l int32
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(uint32(l1) <= uint32(l2)) == g {
		goto b
	}
	l = l2
c:
	m.StepsLeft = b
	return l
b:
	if l3 == 0 {
		a = l2
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l3))))
	if h == 0 {
		a = l2
		goto a
	}
	i = l1 - 1
	if uint32(i) <= uint32(l2) {
		a = l2
		goto a
	}
	e = l3 + 1
	f = l2
	j = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(d, uint32(l0+f))) = uint8(j)
	c = f + 1
	k = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if k == 0 {
		a = c
		goto a
	}
	if uint32(c) < uint32(i) {
		e = e + 1
		f = c
		j = k
		goto d
	}
	a = c
a:
	n = 0
	*(*uint8)(unsafe.Add(d, uint32(l0+a))) = uint8(n)
	l = a
	goto c
}
func Fn14702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, c, j, e, f, g, k int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn5047(m, h, 1, l1, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5042(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn4982(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(b, uint32(l0))) = c
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	m.StepsLeft = a
	return 1
c:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = e
	m.StepsLeft = a
	return e
d:
	base.MemoryCopy(m, c, f, g)
	goto e
}
func Fn14703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, n, t, o, d, p, g, q, r, h, i, j, e, s, k, l int32
	var c, u, v int32
	f = 0
	if l2 != 0 {
		goto c
	}
d:
	n = 0
	if base.B2i32(l0 == n)|base.B2i32(l1 == n) != 0 {
		c = f
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 0 {
		c = f
		goto a
	}
	o = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(g == 0)|base.B2i32(g != q) != 0 {
		k = g
		l = q
		goto b
	}
	r = 1
	h = p + r
	i = l1 + r
f:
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
	s = 1
	if e == j {
		h = h + s
		i = i + s
		goto f
	}
	k = e
	l = j
b:
	if k-l != 0 {
		goto g
	}
	c = d
a:
	if c == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto d
g:
	o = d + 12
	goto e
h:
	m.StepsLeft = b
	return 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto j
}
func Fn14726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, i, j, c, k, d, l, e, n, f, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if l2 < g {
		b = l3
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
		if h < l2 {
			b = l3
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
			if l1 < i {
				b = l3
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[108])))
				if j < l1 {
					b = l3
				} else {
					if l3 == -1 {
						c = 2130706432
					} else {
						c = l3
					}
					k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
					d = 2
					l = *(*int32)(unsafe.Add(a, uint32(k+l2<<(uint(d)%32))))
					e = *(*int32)(unsafe.Add(a, uint32(l+l1<<(uint(d)%32))))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
					if e == n {
						f = c
					} else {
						f = e
					}
					b = f
				}
			}
		}
	}
	return b
}
func Fn14737(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_lt(a, float64(0.5)) != 0 {
		return base.F64_sub(float64(0.75), base.F64_mul(a, a))
	}
	if base.F64_lt(a, float64(1.5)) != 0 {
		b = base.F64_add(a, float64(-1.5))
		c = base.F64_mul(base.F64_mul(b, b), float64(0.5))
	} else {
		c = float64(0)
	}
	return c
}
func Fn14750(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_le(a, float64(0.5)) != 0 {
		return base.F64_sub(float64(1), base.F64_mul(a, base.F64_add(a, a)))
	}
	b = float64(1.5)
	if base.F64_le(a, b) != 0 {
		c = base.F64_add(base.F64_add(base.F64_mul(a, a), base.F64_mul(a, float64(-2.5))), b)
	} else {
		c = float64(0)
	}
	return c
}
func Fn14757(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_le(a, float64(0.5)) != 0 {
		return base.F64_sub(float64(0.75), base.F64_mul(a, a))
	}
	if base.F64_le(a, float64(1.5)) != 0 {
		b = base.F64_add(base.F64_add(base.F64_mul(a, base.F64_mul(a, float64(0.5))), base.F64_mul(a, float64(-1.5))), float64(1.125))
	} else {
		b = float64(0)
	}
	return b
}
func Fn14764(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var g, c, d, e, b, f, i, j, h int32
	g = 0
	c = -7
	d = g
	e = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 == e {
		goto b
	}
	h = c + 7
	c = h
	d = d + 1
	e = int32(127)<<(uint(h)%32)&l0 + e
	goto a
c:
	m.StepsLeft = a
	return
b:
	b = c
	f = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 2 <= f {
		goto e
	}
	m.StepsLeft = a - 1
	Fn14766(m, l0&127, l1)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	goto c
e:
	m.StepsLeft = a - 1
	Fn14766(m, int32(127)<<(uint(b)%32)&l0>>(uint(b)%32)|128, l1)
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		b = b - 7
		f = f - 1
		goto d
	}
f:
	m.StepsLeft = a
	return
}
func Fn14770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, d, i, j, f, k, l, n, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = l1
	d = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+13)))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+14)))
	*(*uint8)(unsafe.Add(b, uint32(d+256))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	*(*uint8)(unsafe.Add(b, uint32(d+512))) = uint8(n)
	g = 1
	e = e - g
	d = d + g
	goto a
b:
	m.StepsLeft = a - 1
	i = Fn14562(m, c+13, 3, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if i == 3 {
		goto d
	}
	f = 1
	goto c
e:
	m.StepsLeft = a
	return 0
}
func Fn14798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, e, i, o, f, b, j, k, l, n, g, p, q, h int32
	c = 0
	if l1 == c {
		h = c
		goto a
	}
	d = l1
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d&1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn14802(m, l1)
	a = m.StepsLeft
	f = int32(uint32(l1) >> (uint(o) % 32))
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f&1 != 0 {
		goto e
	}
	if b <= 0 {
		h = c
		goto a
	}
	k = int32(uint32(l0&l1) >> (uint(e) % 32))
	if 32 <= uint32(b) {
		goto f
	}
	l = k * 255
	n = -1
	g = int32(int64(n<<(uint(b)%32)) ^ int64(n))
	if 8 <= uint32(b) {
		goto g
	}
	q = base.I32_div_u_s(int32(uint32(g)>>1)+l, g)
	h = q
a:
	m.StepsLeft = a
	return h
c:
	i = 1
	d = int32(uint32(d) >> (uint(i) % 32))
	e = e + i
	goto b
e:
	j = 1
	f = int32(uint32(f) >> (uint(j) % 32))
	b = b + j
	goto d
f:
	m.StepsLeft = a
	return int32(uint32(k) >> 24)
g:
	p = base.I32_div_u_s(l, g)
	m.StepsLeft = a
	return p
}
func Fn14823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, g, h, i, j, k, c, l, f, n, o, p, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn14475(m, e, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = j
d:
	if c != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	h = Fn14476(m, e, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		c = h
		goto d
	}
c:
	m.StepsLeft = b
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = 0
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn14511(m, c, l0, f, f, n, o, p, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = l
	goto a
	goto a
}
func Fn14918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, i int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
		return c
	}
	switch l1 - 1 {
	case 0:
		d = *(*int32)(unsafe.Add(a, _consts[112]))
		return d
	case 1:
		e = *(*int32)(unsafe.Add(a, _consts[113]))
		return e
	case 2:
		f = *(*int32)(unsafe.Add(a, _consts[114]))
		return f
	case 3:
		g = *(*int32)(unsafe.Add(a, _consts[115]))
		return g
	case 4:
		h = *(*int32)(unsafe.Add(a, _consts[116]))
		return h
	default:
		if l1 <= 0 {
			b = 45883828
		} else {
			b = 45994548
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		return i
	}
}
func Fn15005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	b := m.M
	var p, q, r, s, g, h, t, i, u, v, w, x, c, y, z, j int32
	var A, B, C, D, E, F, G, d, k, H, I, J, K, e, l, L int32
	var N, O, P, Q, R, S, f, T, U, n, o, V, W, X, Y, Z int32
	var aa, ab, ac int32
	p = l2 << 2
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	r = int32(uint32(q) >> 16)
	s = q & 65535
	g = l0
	h = l1
	t = l2
	i = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		u = *(*int32)(unsafe.Add(b, uint32(h)))
		v = 65535
		w = u & v
		x = w * s
		c = 16
		y = int32(uint32(u) >> (uint(c) % 32))
		z = y * s
		j = z + w*r + int32(uint32(x)>>(uint(c)%32))
		A = x&v + i + j<<(uint(c)%32)
		*(*int32)(unsafe.Add(b, uint32(g))) = A
		B = y * r
		if uint32(j) < uint32(z) {
			C = B + 65536
		} else {
			C = B
		}
		D = int32(uint32(j)>>(uint(c)%32)) + C + base.B2i32(uint32(A) < uint32(i))
		E = 4
		F = t - 1
		if F != 0 {
			g = g + E
			h = h + E
			t = F
			i = D
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l0+p))) = D
	if 2 <= l4 {
		G = 4
		d = l0 + G
		k = l3 + G
		H = l4 + 1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			I = *(*int32)(unsafe.Add(b, uint32(k)))
			J = int32(uint32(I) >> 16)
			K = I & 65535
			e = d
			l = l1
			L = l2
			N = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				O = *(*int32)(unsafe.Add(b, uint32(e)))
				P = *(*int32)(unsafe.Add(b, uint32(l)))
				Q = 65535
				R = P & Q
				S = R * K
				f = 16
				T = int32(uint32(P) >> (uint(f) % 32))
				U = T * K
				n = U + R*J + int32(uint32(S)>>(uint(f)%32))
				o = O + S&Q + n<<(uint(f)%32)
				V = N + o
				*(*int32)(unsafe.Add(b, uint32(e))) = V
				W = J * T
				if uint32(n) < uint32(U) {
					X = W + 65536
				} else {
					X = W
				}
				Y = int32(uint32(n)>>(uint(f)%32)) + X + base.B2i32(uint32(o) < uint32(O)) + base.B2i32(uint32(V) < uint32(o))
				Z = 4
				aa = L - 1
				if aa != 0 {
					e = e + Z
					l = l + Z
					L = aa
					N = Y
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(d+p))) = Y
			ab = 4
			ac = H - 1
			if 2 < uint32(ac) {
				d = d + ab
				k = k + ab
				H = ac
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn15020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, g, r, h, s, t, u, v, i, w, j, x, y, z, A, k int32
	var e, B, C, D, E, l, n, F, T, G, H, I, J, K, L, N int32
	var c, d, O, U, f, o, V, P, W, Q, X, R, S, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto c
	}
	j = l0
	x = l1
	y = l2
	z = q
d:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = A - z
	k = 1
	e = y - k
	if e == A {
		p = k
		goto a
	}
	B = 4
	C = j + B
	D = x + B
	E = e & 3
	if E != 0 {
		goto e
	}
	K = C
	L = D
	N = e
f:
	if 3 <= uint32(e-1) {
		goto g
	}
b:
	p = k
a:
	m.StepsLeft = b
	return p
c:
	g = l0
	r = l1
	h = l2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if h == 1 {
		p = s
		goto a
	}
	t = h - 1
	u = 4
	v = g + u
	i = r + u
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		g = v
		r = i
		h = t
		goto h
	}
	j = v
	x = i
	y = t
	z = w
	goto d
e:
	l = C
	n = D
	F = E
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T ^ -1
	G = 4
	H = l + G
	I = n + G
	J = F - 1
	if J != 0 {
		l = H
		n = I
		F = J
		goto i
	}
	K = H
	L = I
	N = e & -4
	goto f
g:
	c = K
	d = L
	O = N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	f = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U ^ f
	o = 4
	V = *(*int32)(unsafe.Add(a, uint32(d+o)))
	*(*int32)(unsafe.Add(a, uint32(c+o))) = V ^ f
	P = 8
	W = *(*int32)(unsafe.Add(a, uint32(d+P)))
	*(*int32)(unsafe.Add(a, uint32(c+P))) = W ^ f
	Q = 12
	X = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	*(*int32)(unsafe.Add(a, uint32(c+Q))) = X ^ f
	R = 16
	S = O - o
	if S != 0 {
		c = c + R
		d = d + R
		O = S
		goto j
	}
	goto b
	goto b
}
func Fn15028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, k, f, b, c, g, h, l, i, j int32
	e = l1 << 6
	k = *(*int32)(unsafe.Add(d, uint32(e)+uint32(_consts[117])))
	f = k
	b = e + 11419380
	c = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 < f {
		j = 4
		goto b
	}
	g = *(*int32)(unsafe.Add(d, uint32(b)))
	h = b + 4
	if g != 0 {
		f = g
		b = h
		c = c + 1
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(h-8)))
	if l0 < l<<2 {
		goto c
	}
	i = 6
d:
	j = i
b:
	m.StepsLeft = a
	return j + c
c:
	i = 5
	goto d
}
func Fn15038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, c, d, e, o, g, p, q, r, h, s, t, u, v, i, j int32
	var w, x, y, z, A, B, C, k, D, E, F, l, G, H, I, f int32
	var J, K, L int32
	n = 0
	if l3 != 1 {
		goto a
	}
	A = l0
	B = l1
	C = l2
	k = n
b:
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	F = D - E
	*(*int32)(unsafe.Add(a, uint32(A))) = F - k
	l = base.B2i32(uint32(D) < uint32(E)) | base.B2i32(uint32(F) < uint32(k))
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G - l4
	if uint32(G) < uint32(l4) {
		goto d
	}
e:
	m.StepsLeft = b
	return l
a:
	c = l0
	d = l1
	e = l2
	o = l3 & -2
	g = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = p - q
	*(*int32)(unsafe.Add(a, uint32(c))) = r - g
	h = 4
	s = *(*int32)(unsafe.Add(a, uint32(d+h)))
	t = *(*int32)(unsafe.Add(a, uint32(e+h)))
	u = s - t
	v = base.B2i32(uint32(p) < uint32(q)) | base.B2i32(uint32(r) < uint32(g))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = u - v
	i = base.B2i32(uint32(s) < uint32(t)) | base.B2i32(uint32(u) < uint32(v))
	j = 8
	w = c + j
	x = e + j
	y = d + j
	z = o - 2
	if z != 0 {
		c = w
		d = y
		e = x
		o = z
		g = i
		goto f
	}
	if l3&1 == 0 {
		l = i
		goto c
	}
	A = w
	B = y
	C = x
	k = i
	goto b
d:
	H = 1
	if l3 <= H {
		goto g
	}
	I = l3
h:
	f = l0 + 4
	J = I
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L - 1
	if L == 0 {
		f = f + 4
		J = K
		goto i
	}
	goto e
g:
	I = H
	goto h
j:
	m.StepsLeft = b
	return l + 1
}
func Fn15279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, y, n, j, c, d, o, S, z, T, U, V, W, A, p, B int32
	var X, C, D, g, q, E, F, Y, r, k, G, h, s, H, I, t int32
	var u, J, K, Z, v, l, L, i, w, N, O, e, f, x, aa, P int32
	var ab, ac, ad, ae, Q int32
	R = m.G0
	y = 16
	n = R - y
	m.G0 = n
	j = n + 8
	c = j
	d = l1 + y
	o = 2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o != 0 {
			S = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(S)
			z = 1
			T = *(*int32)(unsafe.Add(a, uint32(d)))
			U = int32(uint32(T) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(U)
			V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(V)
			W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(W)
			A = 4
			c = c + A
			d = d + A
			o = o - z
			continue
		}
		break
		break
	}
	p = 11458160
	B = 56
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = int32(uint32(X)>>3) & 63
	if uint32(C) < uint32(B) {
		D = B
	} else {
		D = 120
	}
	g = D - C
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = 3
	F = q + g<<(uint(E)%32)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = F
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Y + base.B2i32(uint32(F) < uint32(q)) + int32(uint32(g)>>29)
	r = int32(uint32(q)>>(uint(E)%32)) & 63
	k = 64 - r
	if uint32(g) < uint32(k) {
		s = 0
		H = r
	} else {
		G = l1 + 24
		if k != 0 {
			base.MemoryCopy(m, r+G, p, k)
		} else {
		}
		m.StepsLeft = b - 1
		Fn15278(m, l1, G)
		a = m.M
		b = m.StepsLeft
		h = k
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(g) <= uint32(h+63) {
				break
			}
			m.StepsLeft = b - 1
			Fn15278(m, l1, p+h)
			a = m.M
			b = m.StepsLeft
			h = h - -64
			continue
			break
		}
		s = h
		H = 0
	}
	I = g - s
	if I != 0 {
		base.MemoryCopy(m, l1+H+24, p+s, I)
	} else {
	}
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = 64
	K = u + J
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = K
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Z + base.B2i32(uint32(K) < uint32(u)) + 0
	v = int32(uint32(u)>>3) & 63
	l = J - v
	if uint32(t) < uint32(l) {
		w = 0
		N = v
	} else {
		L = l1 + 24
		if l != 0 {
			base.MemoryCopy(m, v+L, j, l)
		} else {
		}
		m.StepsLeft = b - 1
		Fn15278(m, l1, L)
		a = m.M
		b = m.StepsLeft
		i = l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if uint32(t) <= uint32(i+63) {
				break
			}
			m.StepsLeft = b - 1
			Fn15278(m, l1, j+i)
			a = m.M
			b = m.StepsLeft
			i = i - -64
			continue
			break
		}
		w = i
		N = 0
	}
	O = t - w
	if O != 0 {
		base.MemoryCopy(m, l1+N+24, j+w, O)
	} else {
	}
	e = l0
	f = l1
	x = 4
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if x != 0 {
			aa = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aa)
			P = 1
			ab = *(*int32)(unsafe.Add(a, uint32(f)))
			ac = int32(uint32(ab) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(e+P))) = uint8(ac)
			ad = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
			*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(ad)
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
			*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(ae)
			Q = 4
			e = e + Q
			f = f + Q
			x = x - P
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(88))
	m.G0 = n + 16
	m.StepsLeft = b
	return
}
func Fn15321(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, v, N, l, w, x, y, f, n, z, A, O, o, i, B int32
	var g, p, C, D, j, q, r, E, F, P, s, k, G, h, t, H int32
	var I, c, d, u, Q, R, J, S, T, U, K int32
	L = m.G0
	e = L - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	N = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	l = 11461280
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = A
	O = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = O + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(f) < uint32(i) {
		p = 0
		C = o
	} else {
		B = l1 + 24
		if i != 0 {
			base.MemoryCopy(m, o+B, l, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn15320(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn15320(m, l1, l+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		p = g
		C = 0
	}
	D = f - p
	if D != 0 {
		base.MemoryCopy(m, l1+C+24, l+p, D)
	} else {
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = F
	P = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = P + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(j) < uint32(k) {
		t = 0
		H = s
	} else {
		G = l1 + 24
		if k != 0 {
			base.MemoryCopy(m, s+G, q, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn15320(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn15320(m, l1, q+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		t = h
		H = 0
	}
	I = j - t
	if I != 0 {
		base.MemoryCopy(m, l1+H+24, q+t, I)
	} else {
	}
	c = l0
	d = l1
	u = 4
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u != 0 {
			Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(Q)
			R = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(R)
			J = 1
			S = *(*int32)(unsafe.Add(b, uint32(d)))
			T = int32(uint32(S) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+J))) = uint8(T)
			U = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(U)
			K = 4
			c = c + K
			d = d + K
			u = u - J
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(88))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn15325(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, v, N, l, w, x, y, f, n, z, A, O, o, i, B int32
	var g, p, C, D, j, q, r, E, F, P, s, k, G, h, t, H int32
	var I, c, d, u, Q, R, J, S, T, U, K int32
	L = m.G0
	e = L - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	N = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	l = 11461280
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = A
	O = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = O + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(f) < uint32(i) {
		p = 0
		C = o
	} else {
		B = l1 + 28
		if i != 0 {
			base.MemoryCopy(m, o+B, l, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn15324(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn15324(m, l1, l+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		p = g
		C = 0
	}
	D = f - p
	if D != 0 {
		base.MemoryCopy(m, l1+C+28, l+p, D)
	} else {
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = F
	P = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = P + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(j) < uint32(k) {
		t = 0
		H = s
	} else {
		G = l1 + 28
		if k != 0 {
			base.MemoryCopy(m, s+G, q, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn15324(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn15324(m, l1, q+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		t = h
		H = 0
	}
	I = j - t
	if I != 0 {
		base.MemoryCopy(m, l1+H+28, q+t, I)
	} else {
	}
	c = l0
	d = l1
	u = 5
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u != 0 {
			Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(Q)
			R = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(R)
			J = 1
			S = *(*int32)(unsafe.Add(b, uint32(d)))
			T = int32(uint32(S) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+J))) = uint8(T)
			U = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(U)
			K = 4
			c = c + K
			d = d + K
			u = u - J
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn15329(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, v, N, l, w, x, y, f, n, z, A, O, o, i, B int32
	var g, p, C, D, j, q, r, E, F, P, s, k, G, h, t, H int32
	var I, c, d, u, Q, R, J, S, T, U, K int32
	L = m.G0
	e = L - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	N = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	l = 11461280
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = A
	O = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = O + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(f) < uint32(i) {
		p = 0
		C = o
	} else {
		B = l1 + 40
		if i != 0 {
			base.MemoryCopy(m, o+B, l, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn15328(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn15328(m, l1, l+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		p = g
		C = 0
	}
	D = f - p
	if D != 0 {
		base.MemoryCopy(m, l1+C+40, l+p, D)
	} else {
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = F
	P = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = P + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(j) < uint32(k) {
		t = 0
		H = s
	} else {
		G = l1 + 40
		if k != 0 {
			base.MemoryCopy(m, s+G, q, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn15328(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn15328(m, l1, q+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		t = h
		H = 0
	}
	I = j - t
	if I != 0 {
		base.MemoryCopy(m, l1+H+40, q+t, I)
	} else {
	}
	c = l0
	d = l1
	u = 8
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u != 0 {
			Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(Q)
			R = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(R)
			J = 1
			S = *(*int32)(unsafe.Add(b, uint32(d)))
			T = int32(uint32(S) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+J))) = uint8(T)
			U = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(U)
			K = 4
			c = c + K
			d = d + K
			u = u - J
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
func Fn15333(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, v, N, l, w, x, y, f, n, z, A, O, o, i, B int32
	var g, p, C, D, j, q, r, E, F, P, s, k, G, h, t, H int32
	var I, c, d, u, Q, R, J, S, T, U, K int32
	L = m.G0
	e = L - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = v
	N = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	l = 11461280
	w = 56
	x = int32(uint32(v)>>3) & 63
	if uint32(x) < uint32(w) {
		y = w
	} else {
		y = 120
	}
	f = y - x
	n = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	z = 3
	A = n + f<<(uint(z)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+40)) = A
	O = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = O + base.B2i32(uint32(A) < uint32(n)) + int32(uint32(f)>>29)
	o = int32(uint32(n)>>(uint(z)%32)) & 63
	i = 64 - o
	if uint32(f) < uint32(i) {
		p = 0
		C = o
	} else {
		B = l1 + 48
		if i != 0 {
			base.MemoryCopy(m, o+B, l, i)
		} else {
		}
		m.StepsLeft = a - 1
		Fn15332(m, l1, B)
		b = m.M
		a = m.StepsLeft
		g = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn15332(m, l1, l+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		p = g
		C = 0
	}
	D = f - p
	if D != 0 {
		base.MemoryCopy(m, l1+C+48, l+p, D)
	} else {
	}
	j = 8
	q = e + j
	r = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	E = 64
	F = r + E
	*(*int32)(unsafe.Add(b, uint32(l1)+40)) = F
	P = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = P + base.B2i32(uint32(F) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	k = E - s
	if uint32(j) < uint32(k) {
		t = 0
		H = s
	} else {
		G = l1 + 48
		if k != 0 {
			base.MemoryCopy(m, s+G, q, k)
		} else {
		}
		m.StepsLeft = a - 1
		Fn15332(m, l1, G)
		b = m.M
		a = m.StepsLeft
		h = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(j) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn15332(m, l1, q+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		t = h
		H = 0
	}
	I = j - t
	if I != 0 {
		base.MemoryCopy(m, l1+H+48, q+t, I)
	} else {
	}
	c = l0
	d = l1
	u = 10
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u != 0 {
			Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(Q)
			R = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(R)
			J = 1
			S = *(*int32)(unsafe.Add(b, uint32(d)))
			T = int32(uint32(S) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+J))) = uint8(T)
			U = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(U)
			K = 4
			c = c + K
			d = d + K
			u = u - J
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn15467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, o, p, c, d, e, q, r, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if uint32(h) < uint32(l4) {
		goto e
	}
	if l4 == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l3, l4)
a:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	c = l0
	d = l0
	e = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto g
	}
	m.StepsLeft = a
	return
c:
	base.MemoryFill(m, l0, int32(0), g)
	goto d
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = q ^ 54
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(r)
	f = 1
	c = c + f
	d = d + f
	e = e - f
	goto f
}
func Fn15540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, o, h, i, c, d, j, k, l, p, e, n, f int32
	if l2 <= 0 {
		goto b
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	h = g - o
	if h|base.B2i32(g == 0) != 0 {
		f = h
		goto a
	}
	i = 2
	c = l0 + i
	d = l1 + i
	j = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = j - 1
	if k == 0 {
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	e = l - p
	if l == 0 {
		f = e
		goto a
	}
	n = 2
	if e == 0 {
		c = c + n
		d = d + n
		j = k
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
	m.StepsLeft = a
	return 0
}
func Fn15565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d, c, o, B, p, e, C, k, D, E, F, G, H, l, f int32
	var I, q, r, s, t, u, g, h, v, i, J, w, j, K, x, n int32
	var y, L, z, N, O int32
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < A {
		goto a
	}
	d = l1
	c = l2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c < 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	p = c - 1
	e = B
h:
	if uint32(e) <= 127 {
		goto i
	}
j:
	k = 0
b:
	if k == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	E = Fn15557(m, l0, l2+D+1, 0, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	if E == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = G + H
	if l2 <= 0 {
		goto c
	}
	if l2&1 != 0 {
		goto m
	}
	s = l1
	t = l
	u = l2
n:
	if l2 == 1 {
		goto c
	}
	g = s
	h = t
	v = u + 2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(i) <= 127 {
		goto p
	}
q:
	w = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(w)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if uint32(j) <= 127 {
		goto s
	}
d:
	x = 0
t:
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(x)
	n = 2
	y = v - n
	if n < y {
		g = g + 4
		h = h + n
		v = y
		goto o
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	z = L + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = z
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(N+z))) = uint8(O)
a:
	m.StepsLeft = b
	return
f:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		p = c
		e = o
		goto h
	}
	k = 1
	goto b
g:
	k = 1
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[118])))
	if int32(uint32(C)>>(uint(e)%32))&1 != 0 {
		d = d + 2
		c = p
		goto e
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 26
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b
	return
m:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(f) <= 127 {
		goto u
	}
v:
	q = 0
w:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(q)
	r = 1
	s = l1 + 2
	t = l + r
	u = l2 - r
	goto n
u:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[118])))
	if int32(uint32(I)>>(uint(f)%32))&1 != 0 {
		q = f
		goto w
	}
	goto v
p:
	J = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[118])))
	if int32(uint32(J)>>(uint(i)%32))&1 != 0 {
		w = i
		goto r
	}
	goto q
s:
	K = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[118])))
	if int32(uint32(K)>>(uint(j)%32))&1 != 0 {
		x = j
		goto t
	}
	goto d
	goto d
}
func Fn15594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, d int32
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	if uint32(l1) <= 65535 {
		goto a
	}
	if 1114111 < uint32(l1) {
		goto b
	}
	f = int32(uint32(l1)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(f)
	b = l1&1023 | -9216
	c = 8
	d = 66
c:
	*(*uint16)(unsafe.Add(a, uint32(l0+c))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
b:
	return l0
a:
	b = l1
	c = 6
	d = 34
	goto c
}
func Fn15618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, g, b, h, i, e, j, k, f int32
	c = l1
	g = m.G0
	b = g - 16
	m.G0 = b
	if uint32(c) <= 65535 {
		goto a
	}
	if 1114111 < uint32(c) {
		f = l0
		goto b
	}
	h = c&1023 | 56320
	*(*uint16)(unsafe.Add(d, uint32(b)+14)) = uint16(h)
	i = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(d, uint32(b)+12)) = uint16(i)
	e = 2
c:
	m.StepsLeft = a - 1
	j = Fn15588(m, l0, b+12, 0, e)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	f = j
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return f
a:
	*(*uint16)(unsafe.Add(d, uint32(b)+12)) = uint16(c)
	e = 1
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn15625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, d, e, i, j, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if b < 0 {
		goto a
	}
	c = b >> 5
b:
	if uint32(l1) < uint32(c) {
		goto c
	}
	f = 0
d:
	return f
a:
	c = g
	goto b
c:
	if l1 <= 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b&2 != 0 {
		goto f
	}
	d = h
g:
	e = l1<<1 + d
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if i&-1024 != 56320 {
		goto h
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e-2))))
	f = l1 - base.B2i32(j&64512 == 55296)
	goto d
e:
	return l1
f:
	d = l0 + 6
	goto g
h:
	return l1
}
func Fn15641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, e, n, f, o, p, c, g, h, i, j, q, r, k int32
	l = l2
	d = 0
	e = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = -1
	m.StepsLeft = a - 1
	o = Fn15596(m, l0, f, f, 1, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		m.StepsLeft = a
		return
	}
	if o == 0 {
	} else {
		if e < 0 {
			c = n
		} else {
			c = e >> 5
		}
		if c <= 0 {
		} else {
			g = c - 1
			if uint32(l1) < uint32(g) {
				h = l1
			} else {
				h = g
			}
			i = 0
			if i <= l1 {
				j = h
			} else {
				j = i
			}
			q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			r = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
			if r&2 != 0 {
				k = l0 + 6
			} else {
				k = q
			}
			*(*uint16)(unsafe.Add(b, uint32(j<<1+k))) = uint16(l)
		}
	}
	m.StepsLeft = a
	return
}
func Fn15642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var c, f, b, g, h, e, i, j int32
	_ = i
	c = l3
	f = m.G0
	b = f - 16
	m.G0 = b
	if uint32(c) <= 65535 {
		*(*uint16)(unsafe.Add(d, uint32(b)+12)) = uint16(c)
		e = 1
	} else {
		if 1114111 < uint32(c) {
			e = 0
		} else {
			g = c&1023 | 56320
			*(*uint16)(unsafe.Add(d, uint32(b)+14)) = uint16(g)
			h = int32(uint32(c)>>10) - 10304
			*(*uint16)(unsafe.Add(d, uint32(b)+12)) = uint16(h)
			e = 2
		}
	}
	m.StepsLeft = a - 1
	i = Fn15604(m, l0, l1, l2, b+12, 0, e)
	d = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn15665(m *base.Module, l0 int32) int32 {
	var b, c, a int32
	b = 0
	if l0 < 32 {
		goto b
	}
	if uint32(l0) < 127 {
		a = b
		goto a
	}
	if uint32(l0) < 160 {
		goto c
	}
	if uint32(l0) < 55296 {
		a = b
		goto a
	}
	c = 65534
	if l0&c == c {
		goto d
	}
	if uint32(l0) < 57344 {
		goto e
	}
	if uint32(l0-64976) < 32 {
		a = 1
		goto a
	}
	a = base.B2i32(1114111 < uint32(l0))
a:
	return a
b:
	return 1
c:
	return 1
d:
	return 1
e:
	return 1
}
func Fn15667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var j, g, s, e, k, h, t, l, i, n, b, o, f, u, p, q int32
	var c, r int32
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	g = base.I32_extend16_s(j)
	if j&17 != 0 {
		e = 0
		goto b
	}
	if g&2 != 0 {
		e = l0 + 6
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = s
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = e + k<<1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < 0 {
		goto c
	}
	l = g >> 5
d:
	i = l - k
	if i <= 0 {
		c = h
		goto a
	}
	n = 1
	b = h
	o = i + n
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 256 <= uint32(f) {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))))
	if u&4 == 0 {
		c = b
		goto a
	}
g:
	p = 1
	q = o - p
	if p < q {
		b = b + 2
		o = q
		goto e
	}
	c = h + i<<(uint(n)%32)
a:
	r = (c - e) >> 1
	if l2 != 0 {
		goto h
	}
i:
	m.StepsLeft = d
	return r
c:
	l = t
	goto d
f:
	if uint32((f-8234)&65535) < 65508 {
		c = b
		goto a
	}
	if 24 <= uint32((f-8208)&65535) {
		goto g
	}
	c = b
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto i
}
func Fn15671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, d, g, h, e, i, o, j, p, q, k, r, f, l int32
	c = 0
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if d < c {
		goto a
	}
	g = d >> 5
b:
	if 0 < g {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	g = n
	goto b
c:
	h = d
	e = c
	i = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if h&2 != 0 {
		goto f
	}
	j = o
g:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(j+e))))
	m.StepsLeft = a - 1
	Fn15670(m, l0, p, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	k = i + 1
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if f < 0 {
		goto i
	}
	l = f >> 5
j:
	if k < l {
		h = f
		e = e + 2
		i = k
		goto e
	}
	goto d
f:
	j = l1 + 6
	goto g
h:
	m.StepsLeft = a
	return
i:
	l = r
	goto j
}
func Fn15697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, e, h, f, i, j, k, l, c int32
	d = 0
	g = m.G0
	e = g - 16
	m.G0 = e
	if l0 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < h {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 16
	c = d
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
b:
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	k = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+12, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	c = k
	goto a
c:
	m.StepsLeft = a - 1
	i = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = i
		goto a
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn15733(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, d, e, j, f, g, k int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= h {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i - 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto f
	}
	g = 0
g:
	if g != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 2147483648
	goto e
b:
	m.StepsLeft = b
	return
f:
	g = f
	goto g
h:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, e, h int32
	var f int64
	d = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11521756
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= d {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	if uint32(l1-536870912) < 3758096385 {
		goto c
	}
	c = l1
d:
	m.StepsLeft = b - 1
	e = Fn15493(m, c<<2)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return l0
}
func Fn15755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, f, g, j, k, d, h, l int32
	if l2 < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i <= l2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = l2 << 2
	f = *(*int32)(unsafe.Add(b, uint32(c+e)))
	if f == 0 {
		d = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = k
b:
	*(*int32)(unsafe.Add(b, uint32(e+d))) = l1
	m.StepsLeft = a
	return
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h != 0 {
		goto e
	}
d:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn15921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, c, l, g, n, o, p, d, q, r, h, s, i, j, t int32
	var u, e int32
	f = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	g = Fn15696(m, l, c+12, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < o {
		e = f
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = l0 + 4
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if q&1 != 0 {
		goto c
	}
d:
	h = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = int32(*(*int16)(unsafe.Add(b, uint32(l0)+8)))
	if i < h {
		goto e
	}
	j = i >> 5
f:
	m.StepsLeft = a - 1
	t = Fn15604(m, d, h, j, g, 0, p)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	r = 2
	*(*uint16)(unsafe.Add(b, uint32(d)+4)) = uint16(r)
	goto d
e:
	j = s
	goto f
}
func Fn15950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, n, o, f, g, c, h, p, q, r, d int32
	_ = n
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < i {
		d = -1
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if j == 1 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn15723(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a - 1
	n = Fn15561(m, l, 0, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(b, uint32(f)+52))
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = c + 2
	p = int32(*(*uint16)(unsafe.Add(b, uint32(l1+c))))
	if p != 0 {
		c = h
		goto d
	}
	m.StepsLeft = a - 1
	Fn15565(m, f, l1, (h-2)>>1, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15728(m, l0, l1, g, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = g
b:
	m.StepsLeft = a
	return d
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 30
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return 0
}
func Fn16010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e int64
	var c, d, f, g int32
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43446392
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = e
	if l1 <= 0 {
		c = 8
	} else {
		c = l1
	}
	if 536870912 <= uint32(c) {
		d = 0
	} else {
		d = c
	}
	m.StepsLeft = a - 1
	f = Fn15493(m, d<<2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 7
		m.StepsLeft = a
		return l0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	m.StepsLeft = a
	return l0
}
func Fn16021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, h, i, e, f, g, j, k, c int32
	b = 0
	if l1 < b {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 < d {
		goto b
	}
	if l1&2147483640 != 4096 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 1
	f = i + d<<(uint(e)%32) + l1<<(uint(e)%32) + -8192
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+g<<1))))
	c = k << 16
a:
	return c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = h + l1<<1
	goto c
}
func Fn16022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, i, j, e, f, g, k, h, l, c int32
	b = 0
	if l1 < b {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 < d {
		goto b
	}
	if l1&2147483640 != 4096 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 1
	f = j + d<<(uint(e)%32) + l1<<(uint(e)%32) + -8192
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = 1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k+g<<(uint(h)%32))+2)))
	c = l<<16 - h
a:
	return c
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = i + l1<<1
	goto c
}
func Fn16033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c <= 0 {
		goto a
	}
b:
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = d & -13
	switch l1 + 1 {
	case 0:
		goto c
	default:
	case 21:
		goto d
	case 22:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l2&12
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | 4
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	return
}
func Fn16050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, j, k, c, l, n int32
	if 1114112 <= uint32(l1) {
		d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		return d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e <= l1 {
		f = *(*int32)(unsafe.Add(a, uint32(l0+44)))
		return f
	}
	b = int32(uint32(l1) >> 4)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b)+52)))
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = *(*int32)(unsafe.Add(a, uint32(h+b<<2)))
		return i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 2
	l = *(*int32)(unsafe.Add(a, uint32(k+b<<(uint(c)%32))))
	n = *(*int32)(unsafe.Add(a, uint32(j+l<<(uint(c)%32)+l1&15<<(uint(c)%32))))
	return n
}
func Fn16182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, g, h, i, j, k, l, e, n, o int32
	f = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < d {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= c {
		goto b
	}
	e = c
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(f)
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d - 1
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = l
	goto c
e:
	m.StepsLeft = b
	return
}
func Fn16202(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, C, p, c, D, q, i, E, r, d, j, s, F, k, t int32
	var u, v, l, e, w, G, x, y, f, n, z, A, B, g, H, I int32
	_ = H
	h = 0
	o = 47
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if p < h {
		goto b
	}
	c = p >> 5
c:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if q&2 != 0 {
		goto d
	}
	i = D
e:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = base.I32_extend16_s(q)
	if r < 0 {
		goto f
	}
	d = r >> 5
g:
	if h < d {
		goto h
	}
	j = d
i:
	s = 0
	F = m.G0
	k = F - 16
	m.G0 = k
	*(*uint16)(unsafe.Add(b, uint32(k)+14)) = uint16(o)
	t = d - j
	if c < t {
		goto j
	}
	u = t
k:
	v = 0
	if v <= c {
		goto l
	}
	l = v
m:
	if l <= 0 {
		f = s
		goto a
	}
	e = i + j<<1
	w = l << 1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if o == G {
		goto o
	}
	x = 2
	y = w - x
	if y != 0 {
		e = e + x
		w = y
		goto n
	}
	f = s
a:
	m.G0 = k + 16
	if f != 0 {
		goto p
	}
	n = -1
q:
	if 0 <= n {
		goto r
	}
s:
	m.StepsLeft = a
	return
b:
	c = C
	goto c
d:
	i = l0 + 6
	goto e
f:
	d = E
	goto g
h:
	j = h
	goto i
j:
	u = c
	goto k
l:
	l = u
	goto m
o:
	f = e
	goto a
p:
	n = (f - i) >> 1
	goto q
r:
	z = n + 1
	if z == 2147483647 {
		goto t
	}
	g = 0
	m.StepsLeft = a - 1
	H = Fn15604(m, l0, g, z, g, g, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto u
	}
	goto s
t:
	A = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if A&1 != 0 {
		goto v
	}
	B = A & 30
w:
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(B)
	m.StepsLeft = a
	return
v:
	B = 2
	goto w
u:
	m.StepsLeft = a
	return
}
func Fn16236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var e int32
	_, _ = n, s
	f = m.G0
	c = f + -64
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+32))
	m.StepsLeft = a - 1
	d = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(j)
	*(*int32)(unsafe.Add(b, uint32(c))) = 11519572
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	q = Fn15723(m, p, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn15607(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = base.B2i32(q != 0)
c:
	m.G0 = c - -64
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
b:
	e = 0
	goto c
}
func Fn16374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j int32
	var c int64
	_, _ = d, h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43452480
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43452676
	m.StepsLeft = b - 1
	d = Fn15601(m, l0+8, l1)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43492360
	m.StepsLeft = b - 1
	f = Fn15936(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn15943(m, l0+92, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+300)) = uint16(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 11519572
		m.StepsLeft = b
		return l0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn16386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, l, d, n, o, p, q, e int32
	_ = p
	f = 0
	m.StepsLeft = a - 1
	g = Fn16385(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = m.G0
	c = i + -64
	m.G0 = c
	if l1 == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < j {
		e = f
		goto b
	}
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(c))) = 11519572
	m.StepsLeft = a - 1
	Fn16228(m, l1, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn15493(m, 264)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	p = Fn15607(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16362(m, d, l1, c, g, -1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, l, d, n, o, p, q, e int32
	_ = p
	f = 0
	m.StepsLeft = a - 1
	g = Fn16385(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = m.G0
	c = i + -64
	m.G0 = c
	if l1 == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < j {
		e = f
		goto b
	}
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(c))) = 11519572
	m.StepsLeft = a - 1
	Fn16228(m, l1, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn15493(m, 264)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	p = Fn15607(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16362(m, d, l1, c, g, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	g := m.StepsLeft
	b := m.M
	var x, j, n, a, f, y, k, h, d, o, p, z, l, e, q, r int32
	var A, s, t, B, i, c, u, v, w int32
	if l1 <= 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+380))
	j = x
	n = l1 + 1
e:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if j <= 0 {
		goto c
	}
	a = j - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+380)) = a
	f = *(*int32)(unsafe.Add(b, uint32(l0)+376))
	y = int32(*(*int8)(unsafe.Add(b, uint32(f+a))))
	if y <= -65 {
		goto f
	}
	u = a
g:
	v = 1
	w = n - v
	if v < w {
		j = u
		n = w
		goto e
	}
c:
	m.StepsLeft = g
	return
f:
	if a <= 0 {
		c = a
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(b, uint32(f+a))))
	if -65 < k {
		c = a
		goto a
	}
	h = a - 1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(f+h))))
	if uint32((d+62)&255) <= 50 {
		goto h
	}
	if base.B2i32(h <= 0)|base.B2i32(-65 < base.I32_extend8_s(d)) != 0 {
		c = a
		goto a
	}
	l = a - 2
	e = int32(*(*uint8)(unsafe.Add(b, uint32(f+l))))
	if uint32((e+32)&255) <= 20 {
		goto i
	}
	if base.B2i32(l <= 0)|base.B2i32(-65 < base.I32_extend8_s(e)) != 0 {
		c = a
		goto a
	}
	q = a - 3
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f+q))))
	if 4 < uint32((r+16)&255) {
		c = a
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(e)>>4))+uint32(_consts[120]))))
	if int32(uint32(A)>>(uint(r&7)%32))&1 != 0 {
		i = q
		goto b
	}
	c = a
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+380)) = c
	u = c
	goto g
b:
	c = i
	goto a
h:
	if uint32(d) < 224 {
		i = h
		goto b
	}
	if uint32(d) <= 239 {
		goto j
	}
	o = int32(uint32(k&240)>>4) + 11519472
	p = d & 7
k:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if int32(uint32(z)>>(uint(p)%32))&1 != 0 {
		i = h
		goto b
	}
	c = a
	goto a
j:
	o = d&15 + 8957455
	p = int32(uint32(k&224) >> 5)
	goto k
d:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if int32(uint32(B)>>(uint(t)%32))&1 == 0 {
		c = a
		goto a
	}
	i = l
	goto b
l:
	s = int32(uint32(d)>>4) + 11519472
	t = e & 7
	goto d
i:
	if 239 < uint32(e) {
		goto l
	}
	s = e&15 + 8957455
	t = int32(uint32(d) >> 5)
	goto d
}
func Fn16530(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, f, d, j, k, l, e, n, o, g, p, q, r, s, h int32
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 0 <= i {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto a
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = k + base.B2i32(l != d)
	if base.B2i32(e < d)|base.B2i32(f <= e) != 0 {
		h = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b
	return h
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		h = r
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn16541(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, d, h, i, j, k, e, l, f, n int32
	var o, p int64
	_ = h
	m.StepsLeft = c - 1
	b = Fn15493(m, 232)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 43492748
	*(*int32)(unsafe.Add(a, uint32(b))) = 43494420
	o = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = p
	d = 20
	m.StepsLeft = c - 1
	h = Fn15943(m, b+d, l0+d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	*(*uint8)(unsafe.Add(a, uint32(b)+228)) = uint8(k)
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l + 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n + 1
	goto b
	goto b
}
func Fn16560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, i, c, f, g, a, h, j, d int32
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	if e < i {
		d = e
		goto a
	}
	c = 0
	if l1|base.B2i32(l2 == c) != 0 {
		goto b
	}
	f = c
c:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	a = *(*int32)(unsafe.Add(b, uint32(g)+44))
	if a == 0 {
		goto e
	}
	if l2 < a {
		goto f
	}
	h = a << 2
	if h == 0 {
		d = a
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+40))
	base.MemoryCopy(m, l1, j, h)
	d = a
a:
	return d
b:
	f = base.B2i32(c <= l2)
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	return 0
e:
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 15
	return a
}
func Fn16568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, g, h, i, e, j, o, f, k, p, c, d, q, r, l int32
	n = *(*int32)(unsafe.Add(b, uint32(l5)))
	if n <= 0 {
		goto b
	}
	l = 0
c:
	m.StepsLeft = a
	return l
b:
	if l2 != 0 {
		goto d
	}
	g = 1
e:
	h = 0
	if l3|base.B2i32(l4 == h) != 0 {
		goto f
	}
	i = h
g:
	if i == 0 {
		goto h
	}
	if 0 <= l2 {
		goto i
	}
	if l4 < 0 {
		c = l2
		d = l4
		goto a
	}
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = f + 2
	p = int32(*(*uint16)(unsafe.Add(b, uint32(l1+f))))
	if p != 0 {
		f = k
		goto j
	}
	c = (k - 2) >> 1
	d = l4
a:
	m.StepsLeft = a - 1
	q = Fn16563(m, l0, l1, c, l3, d, l5)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto k
	}
	l = q
	goto c
d:
	g = l1
	goto e
f:
	i = g
	goto g
h:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	m.StepsLeft = a
	return 0
i:
	if 0 <= l4 {
		c = l2
		d = l4
		goto a
	}
	e = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = e + 2
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l3+e))))
	if o != 0 {
		e = j
		goto l
	}
	c = l2
	d = (j - 2) >> 1
	goto a
k:
	m.StepsLeft = a
	return 0
}
func Fn16571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, f, g, j, k, c, d, l, n, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l5)))
	if i <= 0 {
		goto b
	}
	h = 0
c:
	m.StepsLeft = a
	return h
b:
	if l2 != 0 {
		goto d
	}
	e = 1
e:
	f = 0
	if l3|base.B2i32(l4 == f) != 0 {
		goto f
	}
	g = f
g:
	if g == 0 {
		goto h
	}
	if 0 <= l2 {
		goto i
	}
	if l4 < 0 {
		c = l2
		d = l4
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	c = k
	d = l4
a:
	m.StepsLeft = a - 1
	l = Fn16570(m, l0, l1, c, l3, d, l5)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto j
	}
	h = l
	goto c
d:
	e = l1
	goto e
f:
	g = e
	goto g
h:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	m.StepsLeft = a
	return 0
i:
	if 0 <= l4 {
		c = l2
		d = l4
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn23713(m, l3)
	b = m.M
	a = m.StepsLeft
	c = l2
	d = j
	goto a
j:
	m.StepsLeft = a
	return 0
}
func Fn16799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, d, g, h, i, j, k, b int32
	e = 0
	f = m.G0
	d = f - 16
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = e
	m.StepsLeft = a - 1
	g = Fn16753(m, d+12)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = a
		return 0
	}
	if g == 0 {
		b = e
	} else {
		switch l1 - 4118 {
		case 0:
			i = *(*int32)(unsafe.Add(c, _consts[121]))
			b = i
		case 1:
			j = *(*int32)(unsafe.Add(c, _consts[122]))
			b = j
		case 2:
			k = *(*int32)(unsafe.Add(c, _consts[123]))
			b = k
		default:
			b = e
		}
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return b
}
func Fn16830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, f, g, h, b, e, i, j int32
	c = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if l1|base.B2i32(d&1 == c) == c {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if f&1 != 0 {
			g = 2
			*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
		} else {
		}
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = base.I32_extend16_s(d)
	if b < 0 {
		e = h
	} else {
		e = b >> 5
	}
	if uint32(l1) < uint32(e) {
		if l1 <= 1023 {
			i = b&31 | l1<<5
			*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
			j = b | 65504
			*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
		}
	} else {
	}
	return
}
func Fn16840(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, l, e, f, n, o, g, h, p, q, i, j, r, s, t int32
	var d int64
	_, _, _ = n, p, r
	m.StepsLeft = c - 1
	b = Fn15493(m, 152)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(b))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	e = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[124])))
	if e != 0 {
		goto d
	}
	f = 46122844
e:
	m.StepsLeft = c - 1
	n = Fn16103(m, b, f)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[124])))
	if g != 0 {
		goto f
	}
	h = 46122844
g:
	m.StepsLeft = c - 1
	p = Fn16103(m, b, h)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	if i != 0 {
		goto h
	}
	j = 46122844
i:
	m.StepsLeft = c - 1
	r = Fn16103(m, b, j)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn16129(m, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
d:
	f = e
	goto e
f:
	h = g
	goto g
h:
	j = i
	goto i
}
func Fn16841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, k, d, f, g, l, h, n int32
	var o int64
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(j)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11519572
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if k != 0 {
		d = l1 + 2
		f = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = f + 1
			l = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
			if l != 0 {
				d = d + 2
				f = g
				continue
			}
			break
			break
		}
		h = g
	} else {
		h = e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	o = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(c))) = o
	m.StepsLeft = a - 1
	Fn15646(m, l0, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return l0
}
func Fn16876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, d, g, h, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 161
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f <= 0 {
		goto b
	}
c:
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	d = b + 8
	switch l1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = h
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	c = g
	goto a
}
func Fn16990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	var l float64
	var n int64
	_ = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	switch f - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 4:
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 27
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	d = Fn16920(m, l1, c)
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
e:
	n = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn16933(m, l1, n)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn16952(m, l1, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	l = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn16954(m, l1, l)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16959(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn17020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn15493(m, 20)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16964(m, l0, l1, 0, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43714360
	m.G0 = c + 16
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
b:
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	h = Fn17011(m, d, c+12, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16964(m, l0, l1, h, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	goto c
}
func Fn17026(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, i, j, k, h int32
	c = *(*int32)(unsafe.Add(b, _consts[126]))
	if c != 0 {
		goto b
	}
c:
	h = 0
	*(*int32)(unsafe.Add(b, _consts[127])) = h
	*(*int32)(unsafe.Add(b, _consts[128])) = h
	m.StepsLeft = a
	return 1
b:
	e = c - 4
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn15508(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[126])) = 0
	goto c
d:
	g = 204
	d = f*g + c - g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn15938(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != i {
		d = d - 204
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn17060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, i, j, k, f, c, d, l, g, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if e <= 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if k != 0 {
		goto c
	}
	f = l0 + 84
d:
	c = i + f
	d = e - 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = base.B2i32(l1&255 == l)
	if g == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
c:
	f = j
	goto d
f:
	h = 1
	if d != 0 {
		c = c + h
		d = d - h
		goto e
	}
	goto a
	goto a
}
func Fn17064(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, d, j, k, l, e, n, o, p, f, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43714604
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto i
	}
b:
	m.StepsLeft = b
	return l0
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17065(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, d, j, k, l, e, n, o, p, f, q, r, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43714604
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto i
	}
b:
	m.StepsLeft = b - 1
	Fn15508(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17107(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, b, h, j, q, i, k, r, c, s, f, t, l, n, u, v int32
	var w, x, d, g, o, y int32
	p = m.G0
	b = p - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if j&17 != 0 {
		i = 0
		goto a
	}
	if j&2 != 0 {
		i = h + 6
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = q
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + k<<1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = r - k
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	f = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if f == 0 {
		goto e
	}
	l = -1
	n = base.B2i32(c == l)
	if n&1|base.B2i32(c < l) != 0 {
		goto b
	}
	if n|1 != 0 {
		goto f
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1))))
	if u != 0 {
		goto b
	}
	d = c
	g = 8
c:
	if d <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	o = g | -32
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	m.G0 = b + 16
	m.StepsLeft = e
	return
e:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(t)
	goto d
f:
	if c != -1 {
		d = c
		g = 8
		goto c
	}
	m.StepsLeft = e - 1
	w = Fn15534(m, f)
	a = m.M
	e = m.StepsLeft
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	d = w
	g = x
	goto c
b:
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
g:
	o = g&31 | d<<5
	goto h
}
func Fn17146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < d {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11519572
	m.StepsLeft = a - 1
	Fn15590(m, l0)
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
	g = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11519572
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	m.StepsLeft = a - 1
	Fn15590(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn17147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < d {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11519572
	m.StepsLeft = a - 1
	Fn15590(m, l0)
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
	g = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11519572
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	m.StepsLeft = a - 1
	Fn15590(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn17234(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _, _, _, _, _, _, _ = c, e, g, i, k, n, p, r
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43717296
	m.StepsLeft = a - 1
	c = Fn17064(m, l0+144)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17064(m, l0+124)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn17064(m, l0+104)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17064(m, l0+84)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn17064(m, l0 - -64)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn17064(m, l0+44)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn17064(m, l0+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn17064(m, l0+4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn17244(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	if l0 != l1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	d = Fn15493(m, 88)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto f
a:
	m.StepsLeft = b
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn16904(m, d, i, c+12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var b int32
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
	b = base.B2i32(r == s)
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
func Fn17273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
			n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
			o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
			if n != o {
				b = c
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
				if p != q {
					b = c
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
					s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
					b = base.B2i32(r == s)
				}
			}
		}
	}
	return b
}
func Fn17315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, g, o, d, h, p, i, j, k, q, f, r, e, s, l int32
	var t, u, v, w int32
	var x int64
	_ = v
	n = m.G0
	c = n - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g != 0 {
		goto c
	}
	d = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h != 0 {
		goto d
	}
	i = -1
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if j < 0 {
		f = i
		goto b
	}
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if k < 0 {
		f = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[129])))
	f = q + k
b:
	r = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[130])))
	e = r
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
g:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	l = c + 16
	m.StepsLeft = b - 1
	Fn17308(m, l, c, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17309(m, l0, l, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn15880(m, c+28)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn17001(m, l0, g, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(h+52)))
	e = p
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto g
}
func Fn17361(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, b, e, c, f, l, g, h, i, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if k != 1 {
		d = 65535
		g = 65534
		h = d
		i = d
		j = 0
	} else {
		b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+56)))
		e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+728)))
		if 0 < e {
			c = e
		} else {
			c = b
		}
		if 0 < b {
			f = b
		} else {
			f = c
		}
		l = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		g = l
		h = f
		i = c
		j = 5
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(h)
	return
}
func Fn17515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var b, aj, t, L, ak, al, am, an, N, O, z, ao, ap, aq, h, ar int32
	var as, P, Q, A, R, i, j, S, T, u, v, k, l, U, w, V int32
	var W, X, B, C, Y, q, g, Z, e, aa, f, at, ab, ac, au, D int32
	var av, E, F, aw, x, y, ad, c, n, ax, r, ae, af, s, o, G int32
	var ag, p, H, I, J, ah, ai, K int32
	_ = aw
	b = 0
	aj = m.G0
	t = aj - 16
	m.G0 = t
	if l0 == b {
		p = b
		goto a
	}
	L = l1 >> 10
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ak <= L {
		p = b
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = l0 + an
	O = 3
	z = 1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(N+L<<(uint(z)%32)))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(N+int32(uint32(l1)>>(uint(O)%32))&126+ao<<(uint(z)%32)))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+am+ap<<(uint(O)%32)+l1&15<<(uint(z)%32)))))
	h = *(*int32)(unsafe.Add(a, uint32(l0+al+aq<<2)))
	if h == 0 {
		p = b
		goto a
	}
	if uint32(h) <= 2031615 {
		goto g
	}
	if h&536870912 != 0 {
		p = b
		goto a
	}
	af = 0
	if base.B2i32(l3 != af)|base.B2i32(1073741823 < uint32(h))|base.B2i32(uint32(l1-57344) < 6400)|base.B2i32(uint32(l1-983040) < 131072) == af {
		p = b
		goto a
	}
	G = h
	ag = 2
h:
	if G == -2147483647 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t+12))) = G
	p = ag
a:
	H = p
d:
	if H < 2 {
		K = b
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = int32(uint32(I)>>24) & 31
	if 3 < uint32(J) {
		K = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I & 16777215
	ah = 0
	if I < ah {
		goto j
	}
	ai = ah - J
k:
	K = ai
e:
	m.G0 = t + 16
	m.StepsLeft = d
	return K
b:
	if o != 0 {
		G = s
		ag = o
		goto h
	}
	H = 0
	goto d
l:
	s = k
	o = l
	goto b
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = l1 - 57344
	Q = l1 - 983040
	A = h
	R = 0
	i = b
	j = b
	S = b
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	T = l0 + ar + A<<2
	u = *(*int32)(unsafe.Add(a, uint32(T)))
	v = 0
	if base.B2i32(u == v)|u&536870912|base.B2i32(base.B2i32(l3 != v)|base.B2i32(1073741823 < uint32(u))|base.B2i32(uint32(P) < 6400)|base.B2i32(uint32(Q) < 131072) == v) == v {
		goto n
	}
	k = R
	l = S
o:
	U = l0 + as + A<<1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if i < b {
		goto p
	}
	if b <= j {
		goto l
	}
	W = 1
	X = b + j<<(uint(W)%32)
	B = i
	C = j + W
q:
	Y = 2
	q = U + Y
	g = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	Z = 0
	if uint32(w) < uint32(Y) {
		c = Z
		n = w
		goto c
	}
	e = Z
	aa = w
	f = w
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aa) <= 4 {
		goto s
	}
	E = base.I32_div_s(e+f, int32(2))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q+E<<1))))
	aw = base.B2i32(uint32(g) < uint32(F))
	if uint32(g) < uint32(F) {
		goto t
	}
	x = f
u:
	if uint32(g) < uint32(F) {
		goto v
	}
	y = E
w:
	ad = x - y
	if 1 < ad {
		e = y
		aa = ad
		f = x
		goto r
	}
	c = y
	n = x
c:
	if base.B2i32(c < 0)|base.B2i32(n <= c) != 0 {
		s = k
		o = l
		goto b
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(q+c<<1))))
	if g != ax {
		s = k
		o = l
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(T+4+c<<2)))
	if uint32(r) < 16777216 {
		A = r
		R = k
		i = B
		j = C
		S = l
		goto m
	}
	ae = 0
	if base.B2i32(base.B2i32(l3 != ae)|base.B2i32(1073741823 < uint32(r))|base.B2i32(uint32(P) < 6400)|base.B2i32(uint32(Q) < 131072) == ae)|r&536870912 != 0 {
		s = k
		o = l
		goto b
	}
	s = r
	o = B + C + 2
	goto b
n:
	k = u
	l = i + j + 2
	goto o
p:
	V = 1
	X = b + i<<(uint(V)%32)
	B = i + V
	C = j
	goto q
s:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1))))
	if uint32(g) <= uint32(at) {
		c = e
		n = f
		goto c
	}
	ab = 1
	ac = e + ab
	au = int32(*(*uint16)(unsafe.Add(a, uint32(q+ac<<(uint(ab)%32)))))
	if uint32(g) <= uint32(au) {
		goto x
	}
	D = e + 2
	if f <= D {
		goto f
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(q+D<<1))))
	if uint32(av) < uint32(g) {
		goto f
	}
	c = D
	n = f
	goto c
x:
	c = ac
	n = f
	goto c
f:
	c = e + 3
	n = f
	goto c
t:
	x = E
	goto u
v:
	y = e
	goto w
i:
	H = 1
	goto d
j:
	ai = J
	goto k
}
func Fn17606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, f, g, d, c, j, k, h, l int32
	e = 0
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if i <= e {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 344
		m.StepsLeft = a
		return 0
	}
	f = l1 + 260
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	base.MemoryCopy(m, f, g, int32(84))
	d = e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = *(*int32)(unsafe.Add(b, uint32(g+d)))
		if c != 0 {
			if c == 0 {
			} else {
				j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
				if j == 0 {
				} else {
					m.StepsLeft = a - 1
					Fn15511(m, 46124264)
					b = m.M
					a = m.StepsLeft
					k = *(*int32)(unsafe.Add(b, uint32(c)+4))
					*(*int32)(unsafe.Add(b, uint32(c)+4)) = k + 1
				}
			}
		} else {
		}
		h = d + 4
		if h != 80 {
			d = h
			continue
		}
		break
		break
	}
	l = 1
	*(*uint8)(unsafe.Add(b, uint32(l1)+34)) = uint8(l)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return l1
}
func Fn17623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, e, f, h, i, j, d, k, l, n, o, p int32
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if h != 0 {
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(i)
		j = 32126
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(j)
		d = b + 14
	} else {
		d = b + 12
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		m.StepsLeft = c - 1
		Fn17499(m, o, b+12, d-b-11, l0+16, p, l0+24, l1, l2)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn17666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, a int32
	c = 0
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
	if uint32(d) < 20 {
		a = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+4)))
		if e != 0 {
			a = c
		} else {
			f = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+5)))
			if f != 0 {
				a = c
			} else {
				g = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+6)))
				if g != 2 {
					a = c
				} else {
					h = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
					if h != 99 {
						a = c
					} else {
						i = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+9)))
						if i != 110 {
							a = c
						} else {
							j = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+10)))
							if j != 118 {
								a = c
							} else {
								k = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+11)))
								if k != 116 {
									a = c
								} else {
									l = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+12)))
									a = base.B2i32(l == 6)
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn17668(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, d, e, q, r, f, s, g int32
	var t, u int32
	_ = o
	if l0 == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if h == 0 {
		goto a
	}
	c = 46124264
	i = *(*int32)(unsafe.Add(a, _consts[131]))
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[131]))
	if j != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if k == 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, _consts[131]))
	if n != 0 {
		goto b
	}
	o = 46120644
	p = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = c
	*(*int32)(unsafe.Add(a, _consts[134])) = p
	*(*int32)(unsafe.Add(a, _consts[131])) = c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto g
	}
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto k
	}
c:
	m.StepsLeft = b - 1
	Fn15495(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(l)
	goto f
g:
	e = d - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if e != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto j
	}
d:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn15776(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn17722(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, b int32
	switch l0 {
	case 0, 3:
		goto d
	case 1, 4:
		goto e
	case 2:
		b = 0
		goto c
	case 5, 6:
		goto f
	case 7, 8:
		goto g
	default:
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return b
b:
	c = *(*int32)(unsafe.Add(d, uint32(a+l1<<2)))
	b = c
	goto c
g:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 43741796
	goto b
f:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 43741780
	goto b
e:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 43741764
	goto b
d:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 43741748
	goto b
}
func Fn17839(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, d, f, g, k, l, h, i, n int32
	e = l1
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	f = 0
	g = base.B2i32(e == f)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+448)))
	if k == f {
		goto b
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+337)) = uint8(e)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(h)+452)) = g
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+448)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	Fn17829(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+452))
	if l == g {
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return
}
func Fn17862(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i, j, k, l, n int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, l1)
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
	e = *(*int32)(unsafe.Add(b, uint32(d)+744))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(d)+744)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn17829(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
d:
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
}
func Fn17865(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g, h, i, j, k, l, n int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if d != 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, l1)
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
	e = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn17829(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
d:
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
}
func Fn17877(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, k, e, l, f, g, n int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if d == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+728)))
	if i == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	k = Fn15567(m, l1, 2000000000)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn15566(m, 0, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if e < l {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(f)+732)) = l1
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+728)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	m.StepsLeft = b - 1
	Fn17829(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+732))
	if l1 == j {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = e
	goto e
f:
	m.StepsLeft = b
	return
}
func Fn17899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q int32
	_ = p
	d = m.G0
	c = d + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < e {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+156))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17720(m, c, l1, i, 0, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+284))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn15607(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn17902(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, c, i, f, g, e, j int32
	h = m.G0
	d = h - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if l1 == i {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+92))
	g = 999
	if g <= l1 {
		goto b
	}
	e = l1
c:
	if base.B2i32(f < 0)|base.B2i32(f <= e) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	Fn17829(m, l0, d+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto f
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	e = g
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = e
	goto e
f:
	m.StepsLeft = a
	return
}
func Fn17947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, v, j, L, g, N, k, l, O, d, w, n, x, P, o, h int32
	var p, y, z, A, c, Q, B, q, R, e, S, r, s, C, D, t int32
	var E, u, F, G, H, I, J, f, K int32
	i = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	v = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if v&1 != 0 {
		goto b
	}
	j = 0
	L = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i < j {
		goto c
	}
	g = i >> 5
d:
	N = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	k = base.I32_extend16_s(v)
	if k&2 != 0 {
		goto e
	}
	l = N
f:
	O = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if k < 0 {
		goto g
	}
	d = k >> 5
h:
	w = 0
	if w < d {
		goto i
	}
	n = w
j:
	x = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if x&1 != 0 {
		f = 255
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = base.I32_extend16_s(x)
	if o < 0 {
		goto k
	}
	h = o >> 5
l:
	if j < h {
		goto m
	}
	p = h
n:
	y = h - p
	if g < y {
		goto o
	}
	z = y
p:
	A = 0
	if A <= g {
		goto q
	}
	c = A
r:
	if l == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = d >> 31 & d << 1
	q = l + B
	if n < 0 {
		goto t
	}
	e = n
u:
	S = base.B2i32(c < e)
	r = base.B2i32(e < c) - S
	if c < e {
		goto v
	}
	s = e
w:
	if s <= 0 {
		f = r
		goto a
	}
	if o&2 != 0 {
		goto x
	}
	C = Q
y:
	D = p<<1 + C
	if D == q {
		f = r
		goto a
	}
	t = D
	E = s + 1
	u = q
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	G = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	if F == G {
		goto A
	}
	f = int32(uint32(F-G)>>15) | 1
a:
	K = base.I32_extend8_s(f)
B:
	m.StepsLeft = a
	return K
b:
	m.StepsLeft = a
	return (i ^ -1) & 1
c:
	g = L
	goto d
e:
	l = l1 + 6
	goto f
g:
	d = O
	goto h
i:
	n = d
	goto j
k:
	h = P
	goto l
m:
	p = j
	goto n
o:
	z = g
	goto p
q:
	c = z
	goto r
s:
	K = base.I32_extend8_s(base.B2i32(c != 0))
	goto B
t:
	m.StepsLeft = a - 1
	R = Fn15534(m, q+B)
	b = m.M
	a = m.StepsLeft
	e = R
	goto u
v:
	s = c
	goto w
x:
	C = l0 + 6
	goto y
A:
	H = 2
	I = 1
	J = E - I
	if I < J {
		t = t + H
		E = J
		u = u + H
		goto z
	}
	f = r
	goto a
}
func Fn17963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, w, c int32
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k != o {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != q {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(r == g) == base.B2i32(s != g) {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	c = v
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return base.B2i32(h == 0)
c:
	m.StepsLeft = b
	return 0
}
func Fn18035(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l, n, o, p int32
	_, _ = k, n
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43747364
	c = *(*int32)(unsafe.Add(b, uint32(l0)+624))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+640)) = 43747420
	d = *(*int32)(unsafe.Add(b, uint32(l0)+644))
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	k = Fn18019(m, l0+524)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn15938(m, l0+320)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, l0)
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
func Fn18073(m *base.Module, l0 float64) int64 {
	var b, a, c float64
	var d int32
	var e, f, g int64
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l0)&9223372036854775807) {
		g = 0
	} else {
		b = float64(-1.8014398509481984e+16)
		if base.F64_lt(l0, b) != 0 {
			a = b
		} else {
			if base.F64_gt(l0, float64(1.8014398509481984e+16)) == 0 {
				a = l0
			} else {
				a = float64(1.8014398509481984e+16)
			}
		}
		d = base.F64_lt(a, float64(0))
		if d != 0 {
			c = base.F64_neg(a)
		} else {
			c = a
		}
		e = base.I64_trunc_sat_f64_s(base.F64_floor(c))
		if d != 0 {
			f = 0 - e
		} else {
			f = e
		}
		g = f
	}
	return g
}
func Fn18089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, f, h, i, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 < b {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c < l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	d = l1
	f = c
d:
	if f <= d {
		e = 65535
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h+d<<1))))
	e = i
a:
	return e & 65535
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b
	f = g
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	e = 65535
	goto a
}
func Fn18208(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	_, _, _, _, _ = g, i, k, n, p
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43750312
	c = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn16079(m, l0+612)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn16079(m, l0+460)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn16079(m, l0+308)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn16079(m, l0+156)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43750276
	m.StepsLeft = a - 1
	p = Fn16079(m, l0+4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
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
func Fn18209(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _, _, _ = g, i, k, n, p
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43750312
	c = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	g = Fn16079(m, l0+612)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn16079(m, l0+460)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn16079(m, l0+308)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn16079(m, l0+156)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43750276
	m.StepsLeft = a - 1
	p = Fn16079(m, l0+4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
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
func Fn18287(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, e, j, k, l, f, n, g, c, o, p, q int32
	_ = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if d != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[135]))
	if h == 2 {
		goto a
	}
	i = 46124388
	e = 0
	j = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if j == e {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[135]))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, _consts[135]))
	if n != 1 {
		g = e
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return d + 36
a:
	q = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b
	return q
g:
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[136])) = c
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[137])) = 11576
	*(*int32)(unsafe.Add(a, _consts[135])) = 2
	goto a
d:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(k)
	goto e
b:
	goto g
f:
	f = 1
	*(*int32)(unsafe.Add(a, _consts[135])) = f
	g = f
	goto b
h:
	m.StepsLeft = b
	return 0
i:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	goto j
}
func Fn18292(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, c, j, e, k, l, f, g int32
	d = 0
	m.StepsLeft = b - 1
	Fn18293(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 0 {
		goto b
	}
	g = d
c:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	c = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		f = e + (k-l)<<1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b
	return 0
}
func Fn18315(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, h, i, j, g, k, d, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43753196
	c = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e - f
	if e <= f {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if g != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if d != 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return l0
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
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn18121(m, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn18316(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, h, i, j, g, k, d, l, n, o, p int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43753196
	c = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e - f
	if e <= f {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if g != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if d != 0 {
		goto g
	}
b:
	m.StepsLeft = b - 1
	Fn15508(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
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
	return
e:
	m.StepsLeft = b - 1
	Fn18121(m, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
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
	goto b
	goto b
}
func Fn18332(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, f, d, k, g, l, h, n, e, o, i, p, q, r, s int32
	_, _, _ = k, l, n
	m.StepsLeft = b - 1
	c = Fn15493(m, 488)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 43753612
	f = 4
	d = 157
	m.StepsLeft = b - 1
	k = Fn23716(m, c+f, l0+f, d)
	a = m.M
	b = m.StepsLeft
	g = 161
	m.StepsLeft = b - 1
	l = Fn23716(m, c+g, l0+g, d)
	a = m.M
	b = m.StepsLeft
	h = 318
	m.StepsLeft = b - 1
	n = Fn23716(m, c+h, l0+h, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = 43753196
	e = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = r
	goto c
}
func Fn18414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, e, d, f, j, k, l, n, o, p, q, g int32
	_ = p
	h = m.G0
	c = h + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if e < 0 {
		goto b
	}
	d = e >> 5
c:
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn15587(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn18413(m, l0, c, d, l3, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn15607(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = n
e:
	m.G0 = c - -64
	m.StepsLeft = a
	return g
b:
	d = i
	goto c
d:
	f = 0
	m.StepsLeft = a - 1
	j = Fn18413(m, l0, l2, f, l3, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		g = j
		goto e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18450(m *base.Module, l0 int32, l1 int64) int64 {
	d := m.M
	var e, b int32
	var a, f, c int64
	if 3221225472 <= uint32(base.I32_wrap_i64(l1)-1174405120) {
		e = *(*int32)(unsafe.Add(d, uint32(l0)+4))
		a = l1 - 4629700417037541376
		b = 3
		f = *(*int64)(unsafe.Add(d, uint32(e+base.I32_wrap_i64(int64(uint64(a)>>43))&1040384<<(uint(b)%32)+base.I32_wrap_i64(int64(uint64(a)>>42))&8128<<(uint(b)%32)+int32(uint32(base.I32_wrap_i64(a))>>21)&504)))
		c = f | l1&49152
	} else {
		c = 4311744768
	}
	return c
}
func Fn18466(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, o, p, q, c, e, h, i, j, f, r, k, l, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+600))
	if d != 0 {
		n = *(*int32)(unsafe.Add(b, uint32(d)))
		o = *(*int32)(unsafe.Add(b, uint32(n)+12))
		m.StepsLeft = a - 1
		p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
		b = m.M
		a = m.StepsLeft
		q = m.ExcPending
		if q != 0 {
			m.StepsLeft = a
			return 0
		}
		m.StepsLeft = a
		return p
	}
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if e == c {
		g = c
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(e)))
		if h == 0 {
			g = c
		} else {
			i = h
			j = c
			f = e + 4
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				r = int32(*(*uint8)(unsafe.Add(b, uint32(i)+121)))
				k = j + base.B2i32(r != 0)
				l = *(*int32)(unsafe.Add(b, uint32(f)))
				if l != 0 {
					i = l
					j = k
					f = f + 4
					continue
				}
				break
				break
			}
			g = k
		}
	}
	m.StepsLeft = a
	return g
}
func Fn18559(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, d, C, e, D, j, E, F, k, l, n, g, G, o, p, H int32
	var I, q, J, K, r, s, t, h, L, u, v, N, T, O, P, w int32
	var Q, R, x, y, z, i, S, A, B, U, V, f int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(j == c)|base.B2i32(j != E) != 0 {
		o = j
		p = E
		goto b
	}
	F = 1
	k = C + F
	l = D + F
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g == 0 {
		o = g
		p = n
		goto b
	}
	G = 1
	if g == n {
		k = k + G
		l = l + G
		goto f
	}
	o = g
	p = n
b:
	if o-p != 0 {
		f = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if base.B2i32(q == 0)|base.B2i32(q != J) != 0 {
		u = q
		v = J
		goto c
	}
	K = 1
	r = H + K
	s = I + K
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if h == 0 {
		u = h
		v = t
		goto c
	}
	L = 1
	if h == t {
		r = r + L
		s = s + L
		goto g
	}
	u = h
	v = t
c:
	if u-v != 0 {
		f = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if N != T {
		f = c
		goto a
	}
	if N <= 0 {
		goto h
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = base.B2i32(U == V)
a:
	m.StepsLeft = b
	return f
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(w == 0)|base.B2i32(w != Q) != 0 {
		A = w
		B = Q
		goto e
	}
	R = 1
	x = O + R
	y = P + R
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if i == 0 {
		A = i
		B = z
		goto e
	}
	S = 1
	if i == z {
		x = x + S
		y = y + S
		goto i
	}
	A = i
	B = z
e:
	if A-B != 0 {
		f = c
		goto a
	}
	goto d
	goto d
}
func Fn18560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, c, f, e, g, h, r, i, j, s, k, t, d int32
	var l, u int32
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < n {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+200)))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if q != 0 {
		goto c
	}
b:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	f = 9059171
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8738240
	e = int32(*(*int8)(unsafe.Add(a, _consts[138])))
	if uint32((e-48)&255) <= 9 {
		goto d
	}
	j = e - 65
	if 25 < uint32(j) {
		d = c
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(a, _consts[139])))
	k = s - 65
	if 25 < uint32(k) {
		d = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if t != 0 {
		d = c
		goto a
	}
	d = j*26 + k + 1001
a:
	l = d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn15898(m, l0, l1, l2, 0, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	g = int32(*(*int8)(unsafe.Add(a, _consts[139])))
	if uint32((g-58)&255) < 246 {
		d = c
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(a, _consts[140])))
	if uint32((h-58)&255) < 246 {
		d = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if r != 0 {
		d = c
		goto a
	}
	i = 10
	l = (e*i+g)*i + h - 5327
	goto e
f:
	m.StepsLeft = b
	return
}
func Fn18563(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, c, d, j, f, k int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn20273(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(k)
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
	base.MemoryCopy(m, f, e, c)
	goto d
}
func Fn18592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var e, h, f, c, a, i, j, k, l, n, g int32
	e = 0
	if l0 == e {
		g = e
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if h == 0 {
		g = e
		goto a
	}
	f = l0 + 1
	c = l1
	a = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a != 45 {
		goto c
	}
	j = 95
d:
	*(*uint8)(unsafe.Add(d, uint32(c))) = uint8(j)
	k = 1
	l = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	f = f + k
	c = c + k
	a = l
	goto b
a:
	m.StepsLeft = b
	return g
e:
	n = 0
	*(*uint8)(unsafe.Add(d, uint32(c))) = uint8(n)
	g = 1
	goto a
c:
	if a == 0 {
		goto e
	}
	if uint32(a-65) < 26 {
		goto f
	}
	i = a
g:
	j = i
	goto d
f:
	i = a | 32
	goto g
}
func Fn18650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h int32
	_ = f
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43762992
	m.StepsLeft = a - 1
	f = Fn15601(m, l0+4, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = l3
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = l2
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = d
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = l6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43763152
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	Fn18651(m, l0, l4, l5, c+12)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, e, c, j, k, l, n, o, f int32
	if 12 <= uint32(l3) {
		goto b
	}
	if l2&3 != 0 {
		c = 0
		goto a
	}
	h = base.I32_rem_s(l2, int32(100))
	if h != 0 {
		c = 12
		goto a
	}
	i = base.I32_rem_s(l2, int32(400))
	if i != 0 {
		goto c
	}
	e = 12
d:
	c = e
a:
	j = int32(*(*int8)(unsafe.Add(b, uint32(c+(l3+43762960)))))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, j, l7)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	f = n
f:
	m.StepsLeft = a
	return f
b:
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l7)))
	if d < g {
		f = d
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l7))) = 1
	m.StepsLeft = a
	return 0
c:
	e = 0
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn18734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, g, c, o, h, p, q, r, i, e, s, t, j, u, k int32
	var l, v, w, f int32
	_ = v
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < n {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g == 0 {
		f = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if o <= c {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = c + 1
	h = 0
	if c < h {
		i = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if p <= c {
		i = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+c<<2)))
	i = r
b:
	e = l0 + 4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&1 != 0 {
		goto c
	}
d:
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if k < j {
		goto e
	}
	l = k >> 5
f:
	m.StepsLeft = b - 1
	v = Fn15604(m, e, j, l, i, 0, -1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	f = e
a:
	m.StepsLeft = b
	return f
c:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(t)
	goto d
e:
	l = u
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn18747(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h, i, j, k, l int32
	_, _ = i, k
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43764144
	c = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	i = Fn18726(m, l0+224)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn15938(m, l0+4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a - 1
	Fn15818(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+208)) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn15718(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn15718(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+212)) = 0
	goto g
}
func Fn18768(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, j, d, f, k, l, g, n, o, h, p, q int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43764312
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn15508(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn15495(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 0 < j {
		goto f
	}
	h = c
g:
	m.StepsLeft = a - 1
	Fn15495(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
f:
	d = c
	f = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn15495(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = f + 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g < n {
		d = d + 4
		f = g
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = o
	goto g
}
func Fn18842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, c, i, j, k, l, n, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l7)))
	if f <= 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a
	return e
b:
	if 12 <= uint32(l3) {
		goto d
	}
	if l2&3 != 0 {
		c = 0
		goto a
	}
	g = base.I32_rem_s(l2, int32(100))
	if g != 0 {
		c = 12
		goto a
	}
	h = base.I32_rem_s(l2, int32(400))
	if h != 0 {
		goto e
	}
	d = 12
f:
	c = d
a:
	i = int32(*(*int8)(unsafe.Add(b, uint32(c+(l3+43762960)))))
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+20))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, i, l7)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	e = l
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l7))) = 1
	m.StepsLeft = a
	return 0
e:
	d = 0
	goto f
g:
	m.StepsLeft = a
	return 0
}
func Fn18906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, e, j, k, l, n, f, o, p, q, r, s int32
	var t int32
	_, _ = q, s
	g = m.G0
	c = g - 128
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn18810(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
d:
	m.G0 = c + 128
	m.StepsLeft = a
	return l3
a:
	m.StepsLeft = a
	return 0
c:
	d = c - -64
	e = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(c))) = 11519572
	if d == e {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 32
f:
	m.StepsLeft = a - 1
	l = Fn18811(m, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	s = Fn15607(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(j)
	goto f
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+528))
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+32))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, c, l0+524, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18938(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, d, g, k, e, l, n, o, p, q, r, s, t, h int32
	var i int32
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	d = c + 12
	m.StepsLeft = a - 1
	g = Fn15856(m, f, 8933339, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn15843(m, g, 8503542, 0, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn18937(m, e, l0, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn15833(m, e, n, 0, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn15818(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15818(m, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	h = 0
	if r <= h {
		goto b
	}
	i = h
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	i = p
	goto c
}
func Fn18939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, c, j, k, l, n, o, p, q, r, s, t, e, f int32
	var g int32
	_ = n
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h <= 0 {
		goto b
	}
	g = 0
c:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	d = Fn15856(m, 0, 8933339, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn15843(m, d, 8503542, 0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn18937(m, c, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn15843(m, d, 8488713, c, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn15833(m, c, k, 0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn15818(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15818(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	if r <= e {
		goto d
	}
	f = e
e:
	g = f
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	f = p
	goto e
}
func Fn18954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= 0 {
		goto a
	}
b:
	return
a:
	if 0 <= l1 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(g+l1<<2)))
	c = 255
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b & c
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = int32(uint32(b)>>8) & c
	if b == -2147483391 {
		goto f
	}
	d = b >> 16
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < f {
		goto e
	}
	goto d
f:
	d = -1
	goto g
}
func Fn19044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, c, n, o, p, q, r, d int32
	var e, f, g, h int64
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+224))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int64)(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < l {
		goto b
	}
	if 0 < l2 {
		goto c
	}
	h = e
d:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
c:
	f = e
	c = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+160))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < r {
		goto f
	}
	g = f + base.I64_extend_i32_s(p)
	d = c + 1
	if l2 != d {
		f = g
		c = d
		goto e
	}
	h = g
	goto d
f:
	m.StepsLeft = a
	return 0
}
func Fn19195(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c float64
	var f, g, h, i, j, k, l, n, o, p, q int32
	d = float64(0)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if g == 0 {
		goto c
	}
d:
	e = *(*float64)(unsafe.Add(a, uint32(l0)+232))
	c = e
a:
	m.StepsLeft = b
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+124))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < k {
		c = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if l == 0 {
		goto f
	}
b:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(o)
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(p)
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(q)
	goto d
e:
	m.StepsLeft = b
	return float64(0)
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if n != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn19245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, e, i, f, j, k, l, n, b int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < c {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if d < e {
		goto b
	}
	i = d
c:
	f = 0
	if base.B2i32(base.B2i32(h == d)|base.B2i32(h <= i) == f)|base.B2i32(e <= f) == f {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if l <= 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = n
a:
	return b
b:
	i = e
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j <= 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	return k
}
func Fn19251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, c, i, d, j, k, l, n, o, e, p, q, r, s, t int32
	var g int32
	_, _, _ = n, q, s
	f = 0
	h = m.G0
	c = h - 208
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	if i <= f {
		goto c
	}
	g = f
d:
	m.G0 = c + 208
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	d = Fn15940(m, c+4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+44))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn15493(m, 648)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
b:
	m.StepsLeft = a - 1
	s = Fn15938(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = e
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	q = Fn19257(m, e, d, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, o, p, q, g, d, r, s, t, u, v int32
	var h, w, x, i, y int64
	var e, j, k, f float64
	_ = r
	m.StepsLeft = b - 1
	l = Fn18926(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn19182(m, l0, l, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+644)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 1582
	h = -4420782155791597568
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 2299161
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 43781856
	q = m.G0
	g = 16
	d = q - g
	m.G0 = d
	m.StepsLeft = b - 1
	r = Fn23514(m, d)
	a = m.M
	b = m.StepsLeft
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	x = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + g
	i = 1000
	y = base.I64_div_s(x, i)
	e = base.F64_convert_i64_s(w*i + y)
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= 0 {
		goto e
	}
d:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto d
e:
	j = float64(1.838821689216e+17)
	if base.F64_gt(e, j) != 0 {
		goto f
	}
	k = float64(-1.84303902528e+17)
	if base.F64_lt(e, k) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn15569(m, e)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		f = e
		goto b
	}
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto d
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if t != 0 {
		f = j
		goto b
	}
	goto a
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if u != 0 {
		f = k
		goto b
	}
	goto a
	goto a
}
func Fn19348(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, j, k, l, h, e, n, o, p, i int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43785864
	c = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + c
	g = f + 4
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d != 0 {
		goto b
	}
c:
	h = f + 8
	e = *(*int32)(unsafe.Add(b, uint32(h)))
	if e != 0 {
		goto d
	}
e:
	i = c + 8
	if i != 208 {
		c = i
		goto a
	}
	m.StepsLeft = a
	return l0
b:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(b, uint32(g))) = 0
		goto c
	}
f:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	goto e
}
func Fn19349(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, j, k, l, h, e, n, o, p, i, q int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43785864
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + c
	g = f + 4
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d != 0 {
		goto c
	}
d:
	h = f + 8
	e = *(*int32)(unsafe.Add(b, uint32(h)))
	if e != 0 {
		goto e
	}
f:
	i = c + 8
	if i != 208 {
		c = i
		goto b
	}
	m.StepsLeft = a - 1
	Fn15508(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(b, uint32(g))) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	goto f
}
func Fn19409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d <= 0 {
		goto e
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(0 < e)|base.B2i32(2 < uint32(l1-258)) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	c = Fn18348(m, l0+528, l2)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = 0
a:
	m.StepsLeft = b
	return
e:
	if l1&-256 != 256 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = l1
	goto b
c:
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn19434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, g, i, j, k, l, n, e, o, p, q, r, s, f, t int32
	var u, v, w, x, y, z, c int32
	d = 0
	if l0 == l1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	i = *(*int32)(unsafe.Add(a, uint32(h-g)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k-g)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if base.B2i32(j == n) == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if e == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, e, o)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if f == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, f, t)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	c = base.B2i32(y == z)
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
}
func Fn19530(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, d, j, c, e, k, l, f, n, o int32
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
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn16610(m, d-16)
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
	f = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if f != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+68))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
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
	Fn4521(m, e, 8529012, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, c, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn19532(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, d, e, k, c, f, l, n, g, o, p int32
	m.StepsLeft = a - 1
	Fn16610(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = d - 16
	m.StepsLeft = a - 1
	Fn16610(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d-8)))
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+64))
	g = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16617(m, e, 16, 8751878)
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
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8529012, f)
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
	m.T0[g].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn19637(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, k, l, d, n, o, e, p, f, q, g, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, _consts[142]))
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
	Fn4521(m, g, 8553885, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
b:
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	e = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		*(*int32)(unsafe.Add(b, uint32(c-8))) = e
		m.StepsLeft = a
		return c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8553856, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
}
func Fn19696(m *base.Module, l0 int32) int32 {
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
	c = Fn5030(m, (B-int32(uint32(C^-1)>>30)&1)<<4+80)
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
	Fn16675(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = c + 32
	m.StepsLeft = b - 1
	Fn4407(m, i, l0)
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
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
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
func Fn19900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, l, d, n, o, p int32
	_ = o
	e = m.G0
	c = e + -64
	m.G0 = c
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32, int32))(m, l1, g, h, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n + (d - l)
	m.StepsLeft = b - 1
	o = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.G0 = c - -64
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn19916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, e, g, c, h int32
	var i, j, k, l int64
	m.StepsLeft = b - 1
	d = Fn15493(m, 80)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	e = Fn19934(m, d, l0, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 43801672
	m.StepsLeft = b - 1
	c = Fn15493(m, 30)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = c
	goto c
d:
	i = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = i
	j = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	k = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	l = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	goto e
}
func Fn19923(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, h, k, i, e, c, l, f, n, g int32
	m.StepsLeft = a - 1
	d = Fn15493(m, 80)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
	h = Fn19936(m, d, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = 43801672
	i = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	e = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e + 2
	l = int32(*(*uint16)(unsafe.Add(b, uint32(e+i))))
	if l != 65535 {
		e = c
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn15493(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	if base.B2i32(f == g)|base.B2i32(c == g) == g {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(h)+76)) = f
	goto c
e:
	base.MemoryCopy(m, f, i, c)
	goto f
}
func Fn19978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&e != 0 {
		b = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if f&g != 0 {
			b = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if h&i != 0 {
				b = c
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				if j&k != 0 {
					b = c
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					if l&n != 0 {
						b = c
					} else {
						o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
						p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
						if o&p != 0 {
							b = c
						} else {
							q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
							r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
							b = base.B2i32(q&r != 0)
						}
					}
				}
			}
		}
	}
	return b
}
func Fn20000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, i, j, e, h, k, c int32
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == d {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l3 <= j {
		c = 1
		goto a
	}
	e = 0
	if l2 == e {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn15494(m, f, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l3
	c = 1
a:
	m.StepsLeft = a
	return c
c:
	if l2 == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn15493(m, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	if g != 0 {
		goto d
	}
	c = d
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn20051(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, k int32
	var f, g, l, d, n int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	f = Fn18111(m, h)
	a = m.M
	b = m.StepsLeft
	g = base.I64_extend32_s(f)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	l = *(*int64)(unsafe.Add(a, uint32(c)+32))
	d = g - l
	if d < 0 {
		goto a
	}
	n = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	if n <= d {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e = base.I32_wrap_i64(d)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i+e<<1))))
	if 56319 < uint32(j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = -1
	m.StepsLeft = b
	return base.I32_wrap_i64(f)
a:
	m.StepsLeft = b - 1
	Fn18113(m, c, g)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn20214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, d, o, i, b, h, p, f, q, j, k, r, s, t, u, e int32
	var g, l, v, w, x, y int32
	_ = x
	n = m.G0
	d = n - 80
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < o {
		goto a
	}
	i = 0
	if l1|base.B2i32(l2 == i) == i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	b = d + 16
	h = int32(uint32(l2) >> 31)
	p = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = 11519572
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if f == 0 {
		goto g
	}
	j = -1
	k = base.B2i32(l2 == j)
	if k&base.B2i32(h == 0)|base.B2i32(l2 < j) != 0 {
		goto b
	}
	if k|base.B2i32(h == 0) != 0 {
		goto h
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f+l2<<1))))
	if r != 0 {
		goto b
	}
	e = l2
	g = 8
c:
	if e <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	l = g | -32
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + base.B2i32(h != 0)
d:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	m.StepsLeft = c - 1
	Fn16532(m, l0, b, l3)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	x = Fn15607(m, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
a:
	m.G0 = d + 80
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
g:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	goto d
h:
	if l2 != -1 {
		e = l2
		g = 8
		goto c
	}
	m.StepsLeft = c - 1
	t = Fn15534(m, f)
	a = m.M
	c = m.StepsLeft
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = t
	g = u
	goto c
b:
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto d
i:
	l = g&31 | e<<5
	goto j
e:
	m.StepsLeft = c
	return
}
func Fn20219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, f, g, h, i, c, j int32
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < e {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 <= l1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	c = d
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967295
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	Fn20215(m, g, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = i
	goto d
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l1 <= f {
		goto e
	}
	goto c
f:
	m.StepsLeft = b
	return
}
func Fn20225(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, a, f, g, b int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if d <= l1 {
		b = -1
	} else {
		e = *(*int32)(unsafe.Add(c, uint32(l0)))
		a = int32(*(*uint16)(unsafe.Add(c, uint32(e+l1<<1))))
		if a&64512 != 55296 {
			b = a
		} else {
			f = l1 + 1
			if f == d {
				b = a
			} else {
				g = int32(*(*uint16)(unsafe.Add(c, uint32(e+f<<1))))
				if g&64512 != 56320 {
					b = a
				} else {
					b = a<<10 + g - 56613888
				}
			}
		}
	}
	return b
}
func Fn20331(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, l, c, d, e, n, o, p, g, q, h, i, j, r, s int32
	var t int32
	_ = s
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = f
	l = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	c = k
	d = l
	e = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return e
d:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = m.T0[p].(func(*base.Module, int32, int32) int32)(m, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g != 0 {
		goto f
	}
	h = e
g:
	i = 1
	c = c - i
	d = d + i
	e = h
	goto c
b:
	m.StepsLeft = a
	return 0
f:
	h = g
	goto g
e:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	s = m.T0[j].(func(*base.Module, int32) int32)(m, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, e, l, n, f, g, h, o, p int32
	if base.B2i32(1 < l3-l0)&base.B2i32(2 <= uint32(l2)) == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	c = j | k<<8
	if c == 65534 {
		goto c
	}
	f = 2
	if uint32(l1) <= uint32(f) {
		goto d
	}
	g = l1
e:
	if c == 65279 {
		goto f
	}
	h = l1
g:
	m.StepsLeft = a - 1
	o = Fn20364(m, l0, h, l2, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
b:
	i = *(*int32)(unsafe.Add(b, _consts[147]))
	m.StepsLeft = a
	return i
c:
	d = 2
	if uint32(l1) <= uint32(d) {
		goto h
	}
	e = l1
i:
	m.StepsLeft = a - 1
	l = Fn20363(m, l0, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
h:
	e = d
	goto i
a:
	m.StepsLeft = a
	return 0
d:
	g = f
	goto e
f:
	h = g
	goto g
}
func Fn20460(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, d, k, l, n, o, e, p, q, r int32
	_ = h
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c&15 != 0 {
		goto b
	}
	d = c
c:
	if d&16 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 15, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if !(0 <= n) {
		m.StepsLeft = a
		return -1
	}
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	q = m.T0[e].(func(*base.Module, int32) int32)(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, -1, f)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
		d = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
}
func Fn20555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, j, l, n, f, o, k, p, q, r, g int32
	h = 0
	c = 28
	d = h
	e = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 <= c {
		goto d
	}
	if d&1 != 0 {
		g = e
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 48, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = q
a:
	m.StepsLeft = a
	return g
d:
	i = int32(uint32(l0)>>(uint(c)%32)) & 15
	j = base.B2i32(i != 0) | d
	if j&1 != 0 {
		goto e
	}
	k = e
f:
	c = c - 4
	d = j
	e = k
	goto c
e:
	l = int32(*(*int8)(unsafe.Add(b, uint32(i)+uint32(_consts[148]))))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f < 0 {
		g = f
		goto a
	}
	k = f
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn20579(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, g, p, c, q, r, s, h, t, i, u, d, v, j int32
	var w, k, x, l, y, e, z, A, B int32
	_ = A
	n = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if n == 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if s == 0 {
		goto h
	}
i:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if w == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, _consts[150]))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, _consts[151]))
	if g != 0 {
		goto n
	}
o:
	c = 8918767
a:
	m.StepsLeft = b - 1
	q = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn20593(m, c, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto g
l:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		c = f
		goto a
	}
	goto m
n:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		c = g
		goto a
	}
	goto o
b:
	m.StepsLeft = b
	return
h:
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	if h != 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, _consts[151]))
	if i != 0 {
		goto r
	}
s:
	d = 8918767
c:
	m.StepsLeft = b - 1
	v = Fn23713(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn20603(m, d, v)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = j
	*(*int32)(unsafe.Add(a, _consts[156])) = j
t:
	goto i
p:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		d = h
		goto c
	}
	goto q
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u != 0 {
		d = i
		goto c
	}
	goto s
j:
	k = *(*int32)(unsafe.Add(a, _consts[157]))
	if k != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(a, _consts[151]))
	if l != 0 {
		goto w
	}
d:
	e = 8918767
e:
	m.StepsLeft = b - 1
	z = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn20595(m, e, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto k
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != 0 {
		e = k
		goto e
	}
	goto v
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		e = l
		goto e
	}
	goto d
	goto d
}
func Fn20646(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var g, d, a, e, h, i, j, f int32
	g = 0
	d = l0
	a = g
	e = g
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		h = *(*int32)(unsafe.Add(c, uint32(l1)))
		if uint32(e) < uint32(h) {
			i = *(*int32)(unsafe.Add(c, uint32(d)))
			j = *(*int32)(unsafe.Add(c, uint32(i)))
			if j <= 8 {
				f = a + 1
			} else {
				if a == 0 {
					f = 0
				} else {
					*(*int32)(unsafe.Add(c, uint32(d-a<<2))) = i
					f = a
				}
			}
			d = d + 4
			a = f
			e = e + 1
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = h - a
	m.StepsLeft = b
	return
}
func Fn20758(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, c, x, y, z, o, p, A, B, q, C, e, d, i, D int32
	var r, f, j, E, F, g, k, G, H, h, I, s, J, K, t, u int32
	var v, w int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = l - 56
	m.StepsLeft = a - 1
	c = Fn20708(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y != 0 {
		goto e
	}
	o = l - 36
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p == -1 {
		goto f
	}
	q = p
g:
	C = *(*int32)(unsafe.Add(b, _consts[66]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(C+q*12+4)))
	if uint32(d) < uint32(e) {
		goto h
	}
	i = d
i:
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = D & 4
	if r == 0 {
		goto j
	}
	g = d
	k = d<<4 | 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == i {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G+k))))
	if H != 0 {
		h = g
		goto c
	}
	g = g + 1
	k = k + 16
	goto k
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn20722(m, c, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(o)))
	q = B
	goto g
d:
	if v == 3 {
		goto l
	}
	w = 3
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = w
	m.StepsLeft = a
	return
h:
	i = e
	goto i
b:
	v = 3
	goto d
c:
	I = base.B2i32(uint32(e) <= uint32(h))
	if uint32(e) <= uint32(h) {
		goto n
	}
	s = 2
o:
	if I|r != 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+16))
	K = *(*int32)(unsafe.Add(b, uint32(J+h*24)+20))
	if K != 0 {
		goto q
	}
	t = 2
r:
	u = t
s:
	v = u
	goto d
j:
	f = d
	j = d*24 + 8
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == i {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E+j))))
	if F != 0 {
		h = f
		goto c
	}
	f = f + 1
	j = j + 24
	goto t
n:
	s = 3
	goto o
p:
	u = s
	goto s
q:
	t = 1
	goto r
l:
	w = 2
	goto m
}
func Fn20769(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if f&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn4487(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if i&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn20762(m, l0, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn4469(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	d = 6
	goto d
}
func Fn20770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn4487(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	k = Fn20712(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	n = Fn4487(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = n
		goto e
	}
b:
	m.StepsLeft = a
	return 0
c:
	d = 6
	goto d
}
func Fn20772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn4487(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn20718(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = l2
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	l = Fn4459(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = l
		goto e
	}
b:
	m.StepsLeft = a
	return 0
c:
	d = 6
	goto d
}
func Fn20773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0-32))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn4487(m, l0, l1, 2, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	k = Fn20763(m, l0, c, l2, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	n = Fn4450(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = n
		goto e
	}
b:
	m.StepsLeft = a
	return 0
c:
	d = 6
	goto d
}
func Fn20785(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, j, k, l, n, e, o int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c < 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(d+c*40)))
	m.StepsLeft = a - 1
	Fn116(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn4698(m, j+k*40+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = n - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	c = e
	goto d
e:
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn20800(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = -1
	m.StepsLeft = a - 1
	h = Fn728(m, g, 8611964, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d <= -2 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f-72))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8954283, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20839(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, d, h, e, i, c, j, k int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if h == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d-28)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto c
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
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
b:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8767551, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	m.StepsLeft = a
	return
}
func Fn20852(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, d, k, e, l, n, o, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c-36)))
	if e != -1 {
		goto c
	}
d:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c-80))))
	if o != 0 {
		goto e
	}
	f = 2
f:
	g = f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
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
h:
	m.StepsLeft = a
	return
b:
	d = 0
	m.StepsLeft = a - 1
	Fn4521(m, d, 8767551, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(c-56)))
	n = *(*int32)(unsafe.Add(b, uint32(c-40)))
	if e <= l-n {
		g = 2
		goto g
	}
	goto d
e:
	f = 3
	goto f
}
func Fn20890(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, e, j, f, d, k, l, n, o, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if i == -1 {
		goto d
	}
	f = c - 120
	d = *(*int32)(unsafe.Add(b, uint32(c-96)))
	if d == 0 {
		goto b
	}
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
		goto b
	}
	m.StepsLeft = a - 1
	Fn20826(m, f, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn20887(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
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
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8767551, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn20902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, f, j, c, k, l, d, n int32
	if l2 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h-88)))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5011(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn115(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = n + 1
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 44617888
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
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
c:
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8746168, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn20923(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, e, h, f, i, j, k int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if f != 0 {
		goto f
	}
b:
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+64)) = uint8(k)
g:
	m.StepsLeft = a
	return
d:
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
		goto h
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto e
h:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	i = Fn3210(m, f, l0 - -64)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if i != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn20937(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn20938(m, f-4168)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	j = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if h&64 == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn20978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn689(m)
		a = m.M
		b = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(f-4124)))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if g&64 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
			m.StepsLeft = b
			return
		}
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	i = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	m.StepsLeft = b
	return
}
func Fn20982(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, k, d, l, e, n, f, g, o int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(j-4128)))
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k != 9704944 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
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
e:
	m.StepsLeft = a
	return
a:
	g = 0
	m.StepsLeft = a - 1
	Fn4521(m, g, 8746194, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	m.StepsLeft = a
	return
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	if l != 0 {
		goto f
	}
	e = 0
g:
	n = *(*int32)(unsafe.Add(b, uint32(d+e)))
	f = n
	goto d
f:
	e = 76
	goto g
}
func Fn20990(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, k, l, d, e, f, n, o, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c-4144))))
	if j&2 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn3179(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n != 0 {
		goto e
	}
	g = 3
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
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
b:
	k = *(*int32)(unsafe.Add(b, uint32(c-4096)))
	if k != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c-4104))))
	if l != 0 {
		goto h
	}
	d = 2
i:
	e = d
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.StepsLeft = a
	return
g:
	e = 3
	goto j
h:
	d = 3
	goto i
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	g = 2
	goto f
}
func Fn21001(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn728(m, g, 8621711, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f-4092))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8958705, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, d, i int32
	var j, k int64
	if l2 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn21029(m, g-4168)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 44624416
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = k
	m.StepsLeft = b
	return c
a:
	e = 0
	m.StepsLeft = b - 1
	Fn4521(m, e, 8728215, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn21032(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, c, e, i, f, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(b, uint32(d)+48))
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = g + 1
	m.StepsLeft = a - 1
	Fn20923(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	f = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 0
	goto d
e:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn21037(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, f, g, k, l, d, n, h, o, p, q, r, e, i, s int32
	var t int32
	_ = k
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	f = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if f != 0 {
		goto c
	}
d:
	d = c - -64
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn20923(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if j&4096 == 0 {
		goto f
	}
	h = 0
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if o != 46 {
		e = h
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if p == 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if q != 46 {
		e = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	e = base.B2i32(r == 0)
b:
	i = e
h:
	if i != 0 {
		goto e
	}
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if s != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return
c:
	g = 0
	m.StepsLeft = a - 1
	k = Fn3190(m, f, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
g:
	i = 1
	goto h
i:
	m.StepsLeft = a - 1
	Fn4698(m, l0+72)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	goto j
}
func Fn21046(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, f, n, g, h, i, j, o, p, q, r int32
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != c {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto c
	}
	g = 1
	h = 9
	i = f
	j = 18
d:
	m.StepsLeft = a - 1
	Fn691(m, h, g, 0, j, i)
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
	m.StepsLeft = a - 1
	q = Fn21245(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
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
func Fn21118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, j, k, f, g, c, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	if e != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	if l3&2 != 0 {
		goto c
	}
	f = l2
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = l2 + 4
	g = k - 1
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l + 1
	goto f
}
func Fn21162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, j, g, k, l int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, _consts[158]))
	if d == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+248))
	f = *(*int32)(unsafe.Add(b, uint32(i)+8))
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j == e {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	g = c
d:
	m.StepsLeft = a - 1
	Fn3257(m, f, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn21156(m, l0-16, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto e
c:
	g = l1
	goto d
b:
	m.StepsLeft = a
	return
}
func Fn21191(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, j, e, k, f, l, n, o, p, q int32
	_ = n
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c - 16
	m.StepsLeft = a - 1
	i = Fn21179(m, d, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
e:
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
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if k != 0 {
		goto f
	}
b:
	l = *(*int32)(unsafe.Add(b, _consts[159]))
	m.StepsLeft = a - 1
	n = Fn524(m, l, 8559950, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	p = *(*int32)(unsafe.Add(b, uint32(c-12)))
	m.StepsLeft = a - 1
	Fn21189(m, l1, f, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn21244(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, f, n, g, h, i, j, o, p, q, r int32
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != c {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto c
	}
	g = 18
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
	m.StepsLeft = a - 1
	q = Fn21245(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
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
func Fn21246(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, f, n, g, h, i, j, o, p, q int32
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != c {
		goto a
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 8 {
		goto b
	}
	g = 18
	h = 9
	i = f
	j = 1
c:
	m.StepsLeft = a - 1
	Fn691(m, h, j, 0, g, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a
	return
a:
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
		goto c
	}
d:
	m.StepsLeft = a
	return
}
func Fn21257(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, h, c, i, j, g, k, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	m.StepsLeft = a
	return
c:
	d = f
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e < h {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn4982(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto d
f:
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if i&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	g = j - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto a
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
	d = d + 12
	e = e + 1
	goto e
b:
	m.StepsLeft = a
	return
}
func Fn21330(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, e, j, k, l, n, o, p, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(d-8)))
	j = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn21327(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	f = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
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
d:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8745845, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	f = 3
	goto f
}
func Fn21385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, c, d, e, g, k, l, h, i, j int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	c = l0
	d = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if e == g {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[160]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[160]))))
	h = k - l
	if h != 0 {
		j = h
		goto a
	}
f:
	i = 1
	c = c + i
	d = d + i
	goto d
a:
	m.StepsLeft = a
	return j
b:
	if l1 != 0 {
		goto g
	}
	f = 0
h:
	j = f
	goto a
g:
	f = -1
	goto h
c:
	m.StepsLeft = a
	return 1
e:
	if e != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
}
func Fn21394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k, l int32
	var n int64
	e = m.G0
	c = e - 144
	m.G0 = c
	if l2 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l1, 6)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = base.B2i32(k == 0)
c:
	m.G0 = c + 144
	m.StepsLeft = a
	return 0
b:
	f = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l1, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	n = *(*int64)(unsafe.Add(b, uint32(c)+48))
	d = base.B2i32(i&61440 != 32768) | base.B2i32(0 < n)
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	d = 0
	goto e
}
func Fn21422(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, d, e, f, k, l, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+296))
	if c == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if h&144 != 0 {
		goto b
	}
	j = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+16)) = uint16(j)
a:
	if base.B2i32(l1 == 3082)|base.B2i32(l1&251 != 10) == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn21419(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+68))
	if e != 0 {
		goto f
	}
	g = 0
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = g
	goto d
f:
	f = 0
	m.StepsLeft = a - 1
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, f, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = k
	goto g
}
func Fn21450(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, k, d, l, n, o, p, q, r, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if f&4 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+28))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(g) < uint32(h) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn21440(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
b:
	d = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if d != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+156))
	n = *(*int32)(unsafe.Add(b, uint32(c)+168))
	if uint32(n) < uint32(l) {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn21442(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
f:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	e = d
	goto f
e:
	m.StepsLeft = a - 1
	o = Fn21441(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
}
func Fn21529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, i, j, c, e int32
	f = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn21518(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if i <= d {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = d + 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	c = j + d*20
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(e)
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
}
func Fn21530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, f, g, h, i, c, j, k int32
	e = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f <= d {
		m.StepsLeft = b - 1
		g = Fn21517(m, l0, e, l2, l3, l4, l5)
		a = m.M
		b = m.StepsLeft
		h = m.ExcPending
		if h != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = i + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	k = 253
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(k)
	m.StepsLeft = b
	return d
}
func Fn21635(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p int32
	_, _ = j, l
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	c = d
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, _consts[163]))
	if f != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	if e != 0 {
		c = e
		goto c
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = 46129364
		k = *(*int32)(unsafe.Add(b, _consts[166]))
		*(*int32)(unsafe.Add(b, _consts[166])) = k - h
		l = 46129400
		n = *(*int32)(unsafe.Add(b, _consts[167]))
		*(*int32)(unsafe.Add(b, _consts[167])) = n - 1
		goto e
	}
f:
	m.StepsLeft = a
	return 0
}
func Fn21661(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	_, _ = h, j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto a
	}
b:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	m.StepsLeft = b
	return
a:
	d = *(*int32)(unsafe.Add(a, _consts[163]))
	if d != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	goto b
c:
	e = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	f = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = 46129364
		i = *(*int32)(unsafe.Add(a, _consts[166]))
		*(*int32)(unsafe.Add(a, _consts[166])) = i - f
		j = 46129400
		k = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, _consts[167])) = k - 1
		goto d
	}
e:
	m.StepsLeft = b
	return
}
func Fn21670(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	_, _, _ = e, k, n
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[163]))
	if g != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 46129364
	l = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = l - i
	n = 46129400
	o = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = o - 1
	goto e
}
func Fn21752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, l, n, c, q, r, s, d, e, f, o, p, g, t int32
	var u, v, k, w int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		m.StepsLeft = b
		return 0
	}
	if 2 <= l1 {
		i = l1 - 1
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		if j == 0 {
			d = 0
		} else {
			if 2 <= i {
				l = i - 1
				m.StepsLeft = b - 1
				n = Fn21752(m, l0, l)
				a = m.M
				b = m.StepsLeft
				c = *(*int32)(unsafe.Add(a, uint32(l0)))
				if c == 0 {
					d = n
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
					q = *(*int32)(unsafe.Add(a, uint32(c)+8))
					*(*int32)(unsafe.Add(a, uint32(l0))) = q
					m.StepsLeft = b - 1
					r = Fn21752(m, l0, l)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
					d = c
				}
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(j)+8))
				*(*int32)(unsafe.Add(a, uint32(l0))) = s
				*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
				d = j
			}
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e == 0 {
			m.StepsLeft = b
			return d
		}
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		f = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		if f == 0 {
			k = 0
		} else {
			if 2 <= i {
				o = i - 1
				m.StepsLeft = b - 1
				p = Fn21752(m, l0, o)
				a = m.M
				b = m.StepsLeft
				g = *(*int32)(unsafe.Add(a, uint32(l0)))
				if g == 0 {
					k = p
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
					t = *(*int32)(unsafe.Add(a, uint32(g)+8))
					*(*int32)(unsafe.Add(a, uint32(l0))) = t
					m.StepsLeft = b - 1
					u = Fn21752(m, l0, o)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
					k = g
				}
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(f)+8))
				*(*int32)(unsafe.Add(a, uint32(l0))) = v
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
				k = f
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
		m.StepsLeft = b
		return e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b
	return h
}
func Fn21792(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, g, c, h, d, e, i, f, j, k, l, n, o, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 1
	c = q + g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+c<<2))) = l1
	h = int32(uint32(c) >> (uint(g) % 32))
	if h == 0 {
		goto a
	}
	e = h
	f = c
	d = e
	i = f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 2
	k = l0 + d<<(uint(j)%32)
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = l0 + i<<(uint(j)%32)
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(l) <= uint32(o) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	p = int32(uint32(d) >> 1)
	if p != 0 {
		e = p
		f = d
		d = e
		i = f
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn21794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, h, i, j, c, e int32
	f = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g <= d {
		m.StepsLeft = b - 1
		h = Fn21529(m, l0, f, l2, l3, 0)
		a = m.M
		b = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = j + d*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	m.StepsLeft = b
	return d
}
func Fn21795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, h, i, j, c, e int32
	f = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g <= d {
		m.StepsLeft = b - 1
		h = Fn21529(m, l0, f, l2, l3, l4)
		a = m.M
		b = m.StepsLeft
		i = m.ExcPending
		if i != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = j + d*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	m.StepsLeft = b
	return d
}
func Fn21842(m *base.Module, l0 int32) int32 {
	d := m.M
	var f, a, b, c, e, g, h, i int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+3)))
	a = 1
	b = 7
	c = 9
	e = 15
	g = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+2)))
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+1)))
	i = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	return (int32(uint32(base.I32_extend8_s(f<<(uint(a)%32)))>>(uint(b)%32))&c+f)&e | ((int32(uint32(base.I32_extend8_s(g<<(uint(a)%32)))>>(uint(b)%32))&c+g)<<4&240 | ((int32(uint32(base.I32_extend8_s(h<<(uint(a)%32)))>>(uint(b)%32))&c+h)&e<<8 | (int32(uint32(base.I32_extend8_s(i<<(uint(a)%32)))>>(uint(b)%32))&c+i)&e<<12))
}
func Fn21881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j, k, d int32
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if h <= c {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + 1
	d = l1 + c<<4
	*(*int32)(unsafe.Add(b, uint32(d+20))) = 0
	*(*int64)(unsafe.Add(b, uint32(d+12))) = 0
	*(*int32)(unsafe.Add(b, uint32(d+8))) = l2
	m.StepsLeft = a
	return l1
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn21889(m, e, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return f
	}
c:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn21958(m, i, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	m.StepsLeft = a
	return j
}
func Fn21928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, j, k, c, l, f, g, n, d int32
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+242)))
	if h != 0 {
		d = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(e)+376))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+280))
	k = *(*int32)(unsafe.Add(b, uint32(e)+372))
	m.StepsLeft = a - 1
	c = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, l3, l4, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 1 {
		goto c
	}
	if c&-3 == 0 {
		d = c
		goto a
	}
	f = 1
	g = 8575942
d:
	m.StepsLeft = a - 1
	Fn21414(m, l0, g, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = f
	d = 1
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	f = 23
	g = 8745689
	goto d
}
func Fn21933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, h, g, i, j, k, c, e int32
	f = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h <= d {
		g = 0
		m.StepsLeft = b - 1
		i = Fn21529(m, l0, f, l2, g, g)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = k + d*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	m.StepsLeft = b
	return d
}
func Fn21941(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, j, k, c, f, g int32
	_ = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = k + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 69
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(g)
	m.StepsLeft = b
	return
a:
	e = 0
	m.StepsLeft = b - 1
	i = Fn21529(m, l0, 69, l1, e, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn21948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, j, f, g, k, l, h, n, o, p, q, c int32
	d = 0
	i = m.G0
	e = i - 16
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if j != 172 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(g)+372))
	if k == 0 {
		c = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+201)))
	if l != 0 {
		c = d
		goto a
	}
	h = 0
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	o = Fn21928(m, f, 31, h, n, h)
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
	*(*int32)(unsafe.Add(b, uint32(e))) = l1
	m.StepsLeft = a - 1
	Fn21414(m, f, 8824230, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = 2
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn21991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, e, k, l, n int32
	_ = l
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+241)))
	if g != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn21429(m, h, l2, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(d)+108))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+252))
	m.StepsLeft = a - 1
	l = Fn21925(m, d, 192, e, k, 0, i, -7)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+252)) = e
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
}
func Fn22029(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, e, k int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if g&2 != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	d = (i + 120) & 255
	if uint32(d) <= 2 {
		goto b
	}
	e = 8852696
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn21414(m, l0, 8488759, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn21414(m, l0, 8489564, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto e
	}
d:
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[168])))
	e = j
	goto c
}
func Fn22059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, h, i, j, d, f int32
	_ = h
	if 0 < l1 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+112))
	e = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if !(g <= e) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = e + 1
		j = *(*int32)(unsafe.Add(a, uint32(c)+104))
		d = j + e*20
		f = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(d))) = 163
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn21529(m, c, 163, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn22204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, k, l, f, n, g, h, o, p, e, i, q, j, r, c int32
	d = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 168 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l != n {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	if h != 0 {
		goto c
	}
b:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(r)
	c = 2
a:
	m.StepsLeft = b
	return c
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	e = o
	i = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if p == q {
		c = d
		goto a
	}
	j = i - 1
	if j != 0 {
		e = e + 2
		i = j
		goto d
	}
	goto b
	goto b
}
func Fn22230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, p, q, f, g, r, s, h int32
	var t, u, v, w, x int32
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	j = Fn21966(m, l0, i, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != 0 {
		goto c
	}
	e = 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	p = Fn21966(m, l0, o, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f != 0 {
		goto e
	}
	h = 0
f:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	u = Fn22230(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn21896(m, l0, j, e, p, h, u)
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
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	m.StepsLeft = a - 1
	l = Fn21947(m, l0, c, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto d
e:
	g = 0
	m.StepsLeft = a - 1
	r = Fn21947(m, l0, f, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto f
}
func Fn22273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, g, j, d, k, l, n int32
	var h, e, f int64
	i = m.G0
	c = i - 16
	m.G0 = c
	g = 8
	m.StepsLeft = a - 1
	Fn21384(m, g, c+g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	h = 0
	e = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if e < h {
		goto c
	}
	f = e
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	if k&144 != 0 {
		goto e
	}
	n = 4
	*(*uint16)(unsafe.Add(b, uint32(d)+16)) = uint16(n)
	*(*int64)(unsafe.Add(b, uint32(d))) = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	f = h - e&9223372036854775807
	goto d
e:
	m.StepsLeft = a - 1
	Fn21417(m, d, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22329(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, h, i, j, c, d, k, l, n int32
	var f int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = j
c:
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	h = Fn21498(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		c = h
		goto c
	}
f:
	m.StepsLeft = b
	return
d:
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if k&144 != 0 {
		goto g
	}
	n = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(d))) = f
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto e
g:
	m.StepsLeft = b - 1
	Fn21417(m, d, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn22345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, x, y, z, A, f, j, B, C, k, D, E, d, g, h int32
	var l, F, G, H, n, o, I, p, q, J, r, K, L, N, O, P int32
	var s, t, Q, i, R, S, T int32
	var e, u, v, U int64
	var V float64
	w = m.G0
	b = w - 48
	m.G0 = b
	m.StepsLeft = c - 1
	x = Fn22346(m, l0, l1, l2, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		goto e
	}
f:
	m.G0 = b + 48
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if A == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(k-10000) < 4294952583 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = D
	g = k
	h = E
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if l&1 == 0 {
		goto i
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(F)
j:
	U = *(*int64)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if R&144 != 0 {
		goto k
	}
d:
	T = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(T)
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_div(base.F64_convert_i64_s(U), float64(8.64e+07))
	goto f
a:
	goto j
i:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(G)
	H = base.B2i32(d < 3)
	if d < 3 {
		goto l
	}
	n = d
m:
	o = 306001
	I = base.I32_div_s(n*o+o, int32(10000))
	p = g - H
	q = 100
	J = base.I32_div_u_s(p*36525+172251900, q)
	r = (p + 4800) & 65535
	K = base.I32_div_u_s(r, q)
	L = base.I32_div_u_s(r, int32(400))
	u = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(h+I+J-K+L+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*float64)(unsafe.Add(a, uint32(b)+32))
	v = base.I64_extend_i32_s(O*60000+P*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(V, float64(1000)), float64(0.5))) + u)
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		goto a
	}
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Q = l&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(b))) = v - base.I64_extend_i32_s(s*60000)
	goto a
g:
	f = 1
	j = 2000
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if B == 0 {
		d = f
		g = j
		h = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C != 24 {
		d = f
		g = j
		h = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = f
	g = j
	h = 2
	goto b
l:
	n = d + 12
	goto m
k:
	m.StepsLeft = c - 1
	Fn21419(m, i)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn22377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, e, j, d, k, l, n int32
	f = m.G0
	b = f - 128
	m.G0 = b
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	Fn22366(m, b, h)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = c - 1
	Fn21852(m, b, e, e)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = 74
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(k)
		l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
		n = l | 2048
		*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(n)
		m.G0 = b + 128
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn22399(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, c, f, g, d, h, i, k, l, n int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = e - f + 2147418112
	if uint32(l1) < uint32(g) {
		goto c
	}
	d = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	h = f + (d - e)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = 10
	k = base.I32_div_u_s(d*9, i)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h - l + i
	m.StepsLeft = b - 1
	Fn22400(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	goto b
c:
	d = l1
	goto d
e:
	m.StepsLeft = b
	return
}
func Fn22456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, d, i, j, k, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f) <= uint32(e+l2) {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		h = g | 8
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(h)
		d = f - e
	} else {
		d = l2
	}
	if d == 0 {
		m.StepsLeft = b
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	k = Fn21537(m, i, l1, d, j, 14130)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = b
		return 0
	}
	if k != 0 {
		m.StepsLeft = b
		return -1
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n + d
	m.StepsLeft = b
	return d
}
func Fn22465(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, f, k, l, n, o, g, c, p, q, r, s, d int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if h&1 != 0 {
		goto c
	}
	e = l0 + 180
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		d = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	l = Fn1445(m, k+16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		d = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 0
	m.StepsLeft = b - 1
	c = Fn3211(m, o+16, 8797458, 18, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if q&1 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[169]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(r+s*12))) = c
	d = c
a:
	m.StepsLeft = b
	return d
c:
	i = *(*int32)(unsafe.Add(a, _consts[169]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	e = i + j*12
	goto d
b:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = c
	m.StepsLeft = b
	return c
}
func Fn22500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var b, c, i, d, e, j, f, g int32
	b = l1
	c = l2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c != 0 {
			i = b&7 | 48
			*(*uint8)(unsafe.Add(h, uint32(c+(l0-1)))) = uint8(i)
			b = int32(uint32(b) >> 3)
			c = c - 1
			continue
		}
		break
		break
	}
	if b == 0 {
		g = 0
	} else {
		d = l0
		e = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if e == 0 {
				g = -1
				break
			}
			j = 55
			*(*uint8)(unsafe.Add(h, uint32(d))) = uint8(j)
			f = 1
			d = d + f
			e = e - f
			continue
			break
		}
	}
	m.StepsLeft = a
	return g
}
func Fn22643(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e, i, j, k, l, n, o, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+107)))
	if f&1 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+76))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = d - 1
	if d <= 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn22644(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+106)))
	if i&32 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn22639(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn4982(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn22638(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(g)+76)) = 0
	goto d
a:
	m.StepsLeft = a
	return
}
func Fn22695(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n&12582912 == 4194304 {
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
	d = *(*int32)(unsafe.Add(b, _consts[6]))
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
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[170]))
	if j == k {
		goto e
	}
	goto h
c:
	f = 3
	goto d
}
func Fn22717(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, d, i, j, k, l, c, n, o int32
	_ = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-32)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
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
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	j = Fn524(m, i, 8530527, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn22721(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, i, j, k, l, d, n int32
	_ = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-32)))
	c = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if l == 8 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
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
d:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	j = Fn524(m, i, 8530527, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
}
func Fn22741(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, d, n, o, e, p, f, q, g, h, i int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(l-16)))
	if c == 0 {
		goto b
	}
	f = 2
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if g&f != 0 {
		goto c
	}
	h = f
d:
	if g&33554431 != 0 {
		goto e
	}
	i = 3
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
g:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
h:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	m.StepsLeft = a
	return
i:
	n = *(*int32)(unsafe.Add(b, uint32(d)+16))
	o = *(*int32)(unsafe.Add(b, _consts[170]))
	if n == o {
		goto g
	}
	goto j
c:
	h = 3
	goto d
e:
	i = h
	goto f
}
func Fn22789(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l & 119
d:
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
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[170]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn22805(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l & 39
d:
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
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[170]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn22830(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, e, j, k, l, n, f, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(g-16)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+304))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l == 2 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = a - 1
	Fn22701(m, l0, l1, k, 0, c, 1, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	i = *(*int32)(unsafe.Add(b, _consts[170]))
	if h == i {
		goto e
	}
	goto g
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+320))
	f = n
	goto d
}
func Fn22831(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, f, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+188))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
e:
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
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
g:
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
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[170]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn22720(m, c, f, 0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22854(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-16)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = l & 65632
d:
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
e:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
a:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = *(*int32)(unsafe.Add(b, _consts[170]))
	if i == j {
		goto d
	}
	goto a
	goto a
}
func Fn22873(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, f, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
e:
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
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
g:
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
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[170]))
	if j == k {
		goto e
	}
	goto g
d:
	m.StepsLeft = a - 1
	Fn22679(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn22877(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+324))
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn22712(m, l1, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto f
	}
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[170]))
	if j == k {
		goto a
	}
	goto c
	goto c
}
func Fn22879(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, d, e, p, q, f, r, g, s, c, h, i, t, j int32
	var k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	s = *(*int32)(unsafe.Add(b, uint32(g)+12))
	c = s
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	h = c - 1
	i = h + (g + 16)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t != 92 {
		c = h
		goto c
	}
	j = i
e:
	if j != 0 {
		goto f
	}
	k = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
i:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, _consts[6]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8459948, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	m.StepsLeft = a
	return
j:
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[170]))
	if p == q {
		goto h
	}
	goto k
d:
	j = 0
	goto e
f:
	k = 3
	goto g
}
func Fn22888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, f, p, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(k-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto c
	}
	g = 1
d:
	if g&l2 != 0 {
		goto e
	}
	h = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
g:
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
h:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	m.StepsLeft = a
	return
i:
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, _consts[170]))
	if l == n {
		goto g
	}
	goto j
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g = p
	goto d
e:
	h = 3
	goto f
}
func Fn22913(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, d, e, k, l, f, n, g, h, o, p int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g != 0 {
		goto d
	}
	h = c - 12
e:
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn22679(m, o, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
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
	e = *(*int32)(unsafe.Add(b, _consts[6]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8459948, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	k = *(*int32)(unsafe.Add(b, uint32(e)+16))
	l = *(*int32)(unsafe.Add(b, _consts[170]))
	if k == l {
		goto f
	}
	goto h
d:
	h = g + 20
	goto e
}
func Fn22918(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, f, p, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(k-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto c
	}
	h = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, _consts[170]))
	if l == n {
		goto e
	}
	goto h
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if p&33554431 != 0 {
		goto i
	}
	g = 2
j:
	h = g
	goto d
i:
	g = 3
	goto j
}
func Fn22921(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, e, o, f, p, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(k-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto c
	}
	h = 2
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
e:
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
f:
	m.StepsLeft = a
	return
b:
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	m.StepsLeft = a
	return
g:
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, _consts[170]))
	if l == n {
		goto e
	}
	goto h
c:
	p = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if p != 0 {
		goto i
	}
	g = 2
j:
	h = g
	goto d
i:
	g = 3
	goto j
}
func Fn22957(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, d, e, p, q, f, r, s, g, t, c, h, i, u int32
	var j, k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+4))
	g = *(*int32)(unsafe.Add(b, uint32(s)))
	t = *(*int32)(unsafe.Add(b, uint32(g)+12))
	c = t
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	h = c - 1
	i = h + (g + 16)
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if u != 92 {
		c = h
		goto c
	}
	j = i
e:
	if j != 0 {
		goto f
	}
	k = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
i:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, _consts[6]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8459948, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	m.StepsLeft = a
	return
j:
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[170]))
	if p == q {
		goto h
	}
	goto k
d:
	j = 0
	goto e
f:
	k = 3
	goto g
}
func Fn22961(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, e, j, u, v, k, w, l, f, x, y, c, d, z int32
	var g, A, B, h, i, n, C, o, D, p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = y
	d = x << 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == f {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if A != B {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if h == i {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != C {
		goto a
	}
	o = 16
	m.StepsLeft = b - 1
	D = Fn23700(m, h+o, i+o, n)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto b
	}
a:
	p = 16
	c = c + p
	d = d - p
	goto f
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
g:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn4521(m, k, 8459948, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = *(*int32)(unsafe.Add(a, _consts[170]))
	if u == v {
		goto c
	}
	goto i
j:
	if d != 0 {
		goto k
	}
	q = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto c
b:
	goto j
k:
	q = 3
	goto l
}
func Fn22964(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, e, j, k, l, n, o, p int32
	_ = o
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn22813(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[6]))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if d == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+19)))
	if k&16 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	n = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	o = Fn545(m, n, -1, 8603202, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8459948, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22982(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, d, e, p, q, f, r, g, s, c, h, i, t, j int32
	var k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+16))
	s = *(*int32)(unsafe.Add(b, uint32(g)+12))
	c = s
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	h = c - 1
	i = h + (g + 16)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t != 92 {
		c = h
		goto c
	}
	j = i
e:
	if j != 0 {
		goto f
	}
	k = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
i:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, _consts[6]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	m.StepsLeft = a - 1
	Fn4521(m, f, 8459948, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	m.StepsLeft = a
	return
j:
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[170]))
	if p == q {
		goto h
	}
	goto k
d:
	j = 0
	goto e
f:
	k = 3
	goto g
}
func Fn23005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, e, g, h, i, d, j, k int32
	f = m.G0
	a = f - 32
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = 4
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = l1
	e = 1
	m.StepsLeft = b - 1
	Fn22999(m, 46130856, e, a+16, a)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(a)+8)))
	switch h - 3 {
	case 0:
		d = e
		goto a
	case 1:
		goto c
	default:
	}
	d = -1
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = d
	m.StepsLeft = b - 1
	Fn4698(m, a)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(c, uint32(l2)))
		m.G0 = a + 32
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(c, uint32(a)))
	d = i
	goto a
}
func Fn23052(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, e, d, g, h, i int32
	f = m.G0
	b = f - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(c, _consts[171]))
	if e != 0 {
		goto a
	}
	d = 0
b:
	g = *(*int32)(unsafe.Add(c, _consts[172]))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	m.StepsLeft = a - 1
	Fn23443(m, 0, 2, 8524179, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = a
	return
a:
	d = e + 16
	goto b
c:
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l0
	m.StepsLeft = a - 1
	Fn23443(m, 0, 2, 8976945, b+16)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto e
	}
d:
	m.StepsLeft = a
	return
}
func Fn23055(m *base.Module, l0 int32) {
	a := m.M
	var e, f, j, g, h, i, b, k, l, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e == 10 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
		g = f + 8
		h = j
	} else {
		g = l0
		h = e
	}
	if h != 6 {
		c = 0
		d = 1
	} else {
		i = 0
		b = *(*int32)(unsafe.Add(a, uint32(g)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		if k&64 != 0 {
			c = b
			d = i
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
			c = b
			d = i
		}
	}
	*(*uint8)(unsafe.Add(a, _consts[173])) = uint8(d)
	*(*int32)(unsafe.Add(a, _consts[174])) = c
	return
}
func Fn23056(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, q, r, H, s, t, u, c, v, I, J, i, j, K, w int32
	var k, x, g, h, L, y, N, O, z, l, A, n, d, B, C, P int32
	var D, E, F, e, Q, R, o, p int32
	_ = I
	G = *(*int32)(unsafe.Add(a, _consts[174]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4552(m, 46101656, l0, l1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if q == 10 {
		goto f
	}
	s = f
	t = q
g:
	if t&255 != 7 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	c = *(*int32)(unsafe.Add(a, _consts[175]))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto h
	}
	i = v
i:
	j = *(*int32)(unsafe.Add(a, uint32(u)+16))
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(K|i)<<2)))
	if w == -1 {
		goto b
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == c {
		n = k
		goto c
	}
	g = k
	h = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(L != i) != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != N {
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn23700(m, h+16, c+16, y)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = g
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto b
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != c {
		g = l
		h = A
		goto j
	}
	n = l
c:
	d = n
k:
	if d == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 10 {
		goto l
	}
	D = d
	E = B
m:
	if E != 6 {
		goto n
	}
	F = 0
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		o = e
		p = F
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
	o = e
	p = F
e:
	*(*uint8)(unsafe.Add(a, _consts[173])) = uint8(p)
	*(*int32)(unsafe.Add(a, _consts[174])) = o
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	t = H
	goto g
h:
	m.StepsLeft = b - 1
	I = Fn4536(m, c)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = J
	goto i
b:
	d = 0
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = C + 8
	E = P
	goto m
n:
	o = 0
	p = 1
	goto e
}
func Fn23124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, f, j, k, l, A, n, o, p, q, r, g, s, t, u int32
	var v, B, w, h, c, x, C, y, D, z, E, i int32
	e = l1 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = e + 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	j = f & 255
	if base.B2i32(j == 32)|base.B2i32(4294967290 < uint32(f-14)) != 0 {
		e = d
		goto c
	}
	k = 1
	switch j - 43 {
	case 0:
		l = k
		goto a
	default:
	case 2:
		goto d
	}
	n = d - 1
	o = f
	p = k
e:
	q = 0
	r = o - 48
	if uint32(r) <= 9 {
		goto f
	}
	h = q
g:
	if p != 0 {
		goto h
	}
	c = h
i:
	if c < 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if y == 0 {
		i = c
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1+y)+15)))
	if D != 37 {
		i = c
		goto b
	}
	if 101 <= uint32(c) {
		goto k
	}
	i = 0 - c
b:
	*(*int32)(unsafe.Add(b, _consts[176])) = i
	m.StepsLeft = a
	return 0
a:
	A = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	n = d
	o = A
	p = l
	goto e
d:
	l = 0
	goto a
f:
	g = n + 1
	s = r
	t = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 10
	v = t*u - s
	B = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	w = B - 48
	if uint32(w) < uint32(u) {
		g = g + 1
		s = w
		t = v
		goto l
	}
	h = v
	goto g
h:
	c = 0 - h
	goto i
j:
	x = 0
	m.StepsLeft = a - 1
	Fn23443(m, x, 2, 8958616, x)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return -1
	}
m:
	m.StepsLeft = a
	return 0
k:
	z = 0
	m.StepsLeft = a - 1
	Fn23443(m, z, 2, 8997778, z)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto m
	}
	m.StepsLeft = a
	return -1
}
func Fn23241(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i int32
	d = m.G0
	b = d - 48
	m.G0 = b
	m.StepsLeft = a - 1
	Fn1414(m)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+36)) = 8658512
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = 8430228
	m.StepsLeft = a - 1
	Fn1417(m, 2, b+32)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = 8658512
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = 8430077
	m.StepsLeft = a - 1
	Fn1417(m, 2, b+16)
	c = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8935004
	*(*int32)(unsafe.Add(c, uint32(b))) = 8590121
	m.StepsLeft = a - 1
	Fn1417(m, 2, b)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1416(m)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 48
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn23281(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn728(m, e, 8849953, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = *(*int32)(unsafe.Add(a, uint32(j-280)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l)+84))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn23283(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn728(m, e, 8849953, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = *(*int32)(unsafe.Add(a, uint32(j-280)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l)+36))
		o = *(*int32)(unsafe.Add(a, uint32(n)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = o
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn23284(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	m.StepsLeft = c - 1
	g = Fn728(m, e, 8849953, b)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = *(*int32)(unsafe.Add(a, uint32(j-280)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l)+36))
		o = *(*int32)(unsafe.Add(a, uint32(n)+32))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = o
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn23302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, k, l, e int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	d = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	i = Fn4590(m, 46131552, d, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	e = l - 1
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
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn23495(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e, h int32
	m.StepsLeft = a - 1
	c = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, _consts[178]))
	f = *(*int32)(unsafe.Add(b, _consts[179]))
	if uint32(8388608-(d+f)) <= uint32(c) {
		g = 1
		*(*uint8)(unsafe.Add(b, _consts[180])) = uint8(g)
		m.StepsLeft = a
		return
	}
	if c != 0 {
		base.MemoryCopy(m, d+54520800, l0, c)
	} else {
	}
	e = c + d
	h = 10
	*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[181]))) = uint8(h)
	*(*int32)(unsafe.Add(b, _consts[178])) = e + 1
	m.StepsLeft = a
	return
}
func Fn23515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, e, f int32
	var g, h, i, l int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn23525(m, k, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[35])) = d
		f = -1
	} else {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
		g = *(*int64)(unsafe.Add(a, uint32(c)+8))
		h = 1000000000
		i = base.I64_div_u_s(g, h)
		*(*int64)(unsafe.Add(a, uint32(l1))) = i
		l = g - i*h
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(l)
		f = e
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn23559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, g, e, h, d int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if l3 != 0 {
		*(*int32)(unsafe.Add(c, _consts[35])) = 58
		d = -1
	} else {
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
		m.StepsLeft = b - 1
		g = m.Wasi_snapshot_preview1.Sock_send(m, l0, a+8, int32(1), int32(0), a+4)
		c = m.M
		b = m.StepsLeft
		e = g & 65535
		if e != 0 {
			*(*int32)(unsafe.Add(c, _consts[35])) = e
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
func Fn23659(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, c, d, k, l int32
	m.StepsLeft = a - 1
	e = Fn23662(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j&1 == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return e | h
a:
	m.StepsLeft = a
	return 0
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != 0 {
		goto d
	}
e:
	if c != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(b, _consts[182]))
	if l0 == k {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn23726(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn23726(m, l0)
	b = m.M
	a = m.StepsLeft
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(d)+52)) = c
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	goto g
h:
	*(*int32)(unsafe.Add(b, _consts[182])) = c
	goto i
}
func Fn23722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, O, f, j, P, k, l, B, Q, C, D, E, n, o, R int32
	var p, F, q, r, G, S, s, c, T, H, U, d, t, V, W, u int32
	var v, I, X, J, K, L, w, x, Y, y, N, g, z, Z, aa int32
	var h, i int64
	if l0 != 0 {
		e = l0
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		e = A
		goto b
	}
	m.StepsLeft = b
	return 0
b:
	O = m.G0
	f = O - 32
	h = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j == 0 {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if P != 0 {
		goto f
	}
	r = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = r + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
	if S == j {
		r = G
		goto g
	}
	s = G - 1
c:
	c = s + e
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T == 0 {
		goto h
	}
	U = m.G0
	d = U - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	W = Fn23705(m, c, base.I32_extend8_s(t))
	a = m.M
	b = m.StepsLeft
	g = W
a:
	m.G0 = d + 32
	z = g - c + c
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Z != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return c
e:
	s = 0
	goto c
f:
	k = l1 + 1
	l = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = f + int32(uint32(l)>>3)&28
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(Q) | int64(C<<(uint(l)%32)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		k = k + C
		l = D
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E == 0 {
		q = e
		goto d
	}
	n = e
	o = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(o)>>3)&28)))
	if int32(uint32(R)>>(uint(o)%32))&1 == 0 {
		q = n
		goto d
	}
	p = n + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if F != 0 {
		n = p
		o = F
		goto m
	}
	q = p
d:
	s = q - e
	goto c
h:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	m.StepsLeft = b
	return H
n:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	u = l1 + 1
	v = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = d + int32(uint32(v)>>3)&28
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = int32(int64(X) | int64(J<<(uint(v)%32)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K != 0 {
		u = u + J
		v = K
		goto o
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == 0 {
		g = c
		goto a
	}
	w = c
	x = L
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(x)>>3)&28)))
	if int32(uint32(Y)>>(uint(x)%32))&1 != 0 {
		g = w
		goto a
	}
	y = w + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if N != 0 {
		w = y
		x = N
		goto p
	}
	g = y
	goto a
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if V != 0 {
		goto n
	}
	goto j
k:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l2))) = z + 1
	m.StepsLeft = b
	return c
}
func Fn23734(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var a, b, c, d int64
	var e, f int32
	a = l1 & 9223372036854775807
	b = 9223090561878065152
	if a == b {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(b) < uint64(a))
	}
	c = l3 & 9223372036854775807
	d = 9223090561878065152
	if c == d {
		f = base.B2i32(l2 != 0)
	} else {
		f = base.B2i32(uint64(d) < uint64(c))
	}
	return e | f
}
func Fn23738(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, g, c int32
	var d, h, i, e, f, n, o, j, k int64
	l = m.G0
	a = l - 16
	m.G0 = a
	if l1 != 0 {
		d = base.I64_extend_i32_u(l1)
		h = 0
		g = base.I32_clz(l1)
		c = 112 - (g ^ 31)
		if c&64 != 0 {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c+-64)) % 64)
		} else {
			if c == 0 {
				e = d
				f = h
			} else {
				i = base.I64_extend_i32_u(c)
				e = d << (uint(i) % 64)
				f = h<<(uint(i)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		n = *(*int64)(unsafe.Add(b, uint32(a)+8))
		o = *(*int64)(unsafe.Add(b, uint32(a)))
		j = n ^ 281474976710656 + base.I64_extend_i32_u(16414-g)<<48
		k = o
	} else {
		j = 0
		k = 0
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	m.G0 = a + 16
	return
}
func Fn23747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, o, e, f, k, p, g, q, l, r, n, s, t, h, u int32
	var d, v, w, c int32
	_ = v
	i = l1 + l3
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(j) <= 255 {
		goto c
	}
	e = 0
d:
	if e != 0 {
		c = e
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	k = Fn8531(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if k == 0 {
		c = f
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn11558(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1+l2)))
	if uint32(l) <= 255 {
		goto e
	}
	n = 0
f:
	if n == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	h = Fn8537(m, g, k, 65536, 420)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(i)))
	v = base.B2i32(uint32(d) <= 255)
	if uint32(d) <= 255 {
		goto i
	}
j:
	if uint32(d) <= 255 {
		c = h
		goto a
	}
	m.StepsLeft = a - 1
	Fn6771(m, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = 0
a:
	m.StepsLeft = a
	return c
c:
	o = *(*int32)(unsafe.Add(b, uint32(j<<3)+uint32(_consts[79])))
	e = o
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	r = *(*int32)(unsafe.Add(b, uint32(l<<3)+uint32(_consts[79])))
	n = r
	goto f
g:
	m.StepsLeft = a - 1
	s = Fn11576(m, 0, g, 4009)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		c = f
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[79]))) = h
	goto j
}
func Fn23753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, l, h, i, d, j, n, o, e, p, q, r, s, k int32
	var t, u, v int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		goto b
	}
	c = l1
	g = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn23706(m, 8711858, g)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto e
	}
	h = c + 20
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		c = h
		g = i
		goto d
	}
b:
	d = 0
f:
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if uint32(j) <= 2 {
		goto g
	}
	e = 0
h:
	if e != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 104, k, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	u = Fn8926(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
e:
	d = c
	goto f
g:
	n = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[183])))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	e = o
	goto h
i:
	m.StepsLeft = a - 1
	p = Fn6738(m, d, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	goto j
a:
	m.StepsLeft = a
	return 0
}
func Fn23774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, e, c, k, f, l, g, h, i, n int32
	if l0 != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a - 1
	c = Fn11754(m, 28, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11758(m, i, 9059171, i)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	if l0 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = j
f:
	e = d
	goto c
e:
	d = 0
	goto f
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	f = l2 - 1454
	if uint32(f) <= 2 {
		goto g
	}
	g = 0
h:
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	m.StepsLeft = a
	return c
g:
	l = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[184])))
	g = l
	goto h
}
func Fn23799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, e, b, f, g, h, i, j, c, k int32
	if l3 != 0 {
		goto b
	}
	if l4&l14 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, l7)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524550, c, c)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, l7)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524550, b, b)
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
	m.StepsLeft = a - 1
	g = Fn10835(m, l0, l1, l2, l13, l12, l11, l10, l5, l6, l9, l8)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
}
func Fn23813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, c, i, d, j, k, l, g, n, o, p, e int32
	f = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	d = Fn7425(m, c+12, l1, 1)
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
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k != l2 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn8250(m, d, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8243(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		e = f
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	e = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn8243(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn23841(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.StepsLeft = a - 1
	Fn1518(m, n, l2, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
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
func Fn23851(m *base.Module, l0 int32, l1 float32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[185]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	g = Fn728(m, 1, 8849953, c)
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
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	k = *(*int32)(unsafe.Add(b, uint32(j-40)))
	m.StepsLeft = a - 1
	l = Fn14821(m, k, l2, l1, float32(0))
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 1 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	goto c
d:
	d = 3
	goto e
}
func Fn23870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, e, f, g, h, i, j, k, l, d, n, a int32
	c = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if uint32(e) < 20 {
		a = c
	} else {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
		if f != 0 {
			a = c
		} else {
			g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
			if g != 0 {
				a = c
			} else {
				h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
				if h != l6 {
					a = c
				} else {
					i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
					if i != l5 {
						a = c
					} else {
						j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+10)))
						if j != l4 {
							a = c
						} else {
							k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+11)))
							if k != l3 {
								a = c
							} else {
								l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+12)))
								if l != l2 {
									a = c
								} else {
									d = 1
									if l0 == 0 {
										a = d
									} else {
										n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
										*(*int32)(unsafe.Add(b, uint32(l0))) = n
										a = d
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn23894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, e, i, j, k, l, n int32
	_ = l
	f = l2
	g = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+8)) = uint16(g)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 43742792
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 11519572
	m.StepsLeft = a - 1
	c = Fn16838(m, l5)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = c
	d = l0 + 4
	e = l1 + l4
	m.StepsLeft = a - 1
	i = Fn16094(m, c, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn15613(m, d, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*uint8)(unsafe.Add(b, uint32(l0)+72)) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(l0))) = l3
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn15590(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, d, i, j, k, e, l, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return 1
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
		goto c
	}
a:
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
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto g
}
func Fn23932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var d, e, f, g, o, b, p, h, i, q, r, a, j, k, l, n int32
	if uint32(l0) <= uint32(l6) {
		goto a
	}
	g = int32(uint32(l0)>>16) ^ l0
	o = base.I32_rem_u_s(g*73244475, l4)
	b = int32(*(*int16)(unsafe.Add(c, uint32(l5+o<<1))))
	if b <= 0 {
		goto b
	}
	p = base.I32_rem_u_s((b^g)*73244475, l2)
	h = p
c:
	i = l3 + h<<3
	q = *(*int32)(unsafe.Add(c, uint32(i)))
	if l0 == q {
		goto d
	}
	a = -1
e:
	if l1 == 44505620 {
		goto f
	}
	j = a
g:
	if l0 == 304 {
		goto h
	}
	k = a
i:
	if a == -1 {
		goto j
	}
	l = k
k:
	n = l
l:
	return n
a:
	if 25 < uint32(l0-65) {
		n = l0
		goto l
	}
	d = l0 | 32
	if l1 == 44505620 {
		goto m
	}
	e = d
n:
	if l0 == 73 {
		goto o
	}
	f = d
p:
	return f
m:
	e = 305
	goto n
o:
	f = e
	goto p
b:
	h = 0 - b
	goto c
d:
	r = *(*int32)(unsafe.Add(c, uint32(i)+4))
	a = r
	goto e
f:
	j = 105
	goto g
h:
	k = j
	goto i
j:
	l = l0
	goto k
}
func Fn23942(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, e, k, l int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn728(m, g, 8621711, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if j == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d-l1))) = l
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn4521(m, e, 8767551, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if h == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d-l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8745845, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn23960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if o&l3 == l2 {
		goto c
	}
	f = l4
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
	d = *(*int32)(unsafe.Add(b, _consts[6]))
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
		goto f
	}
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, _consts[170]))
	if j == k {
		goto e
	}
	goto h
c:
	f = l5
	goto d
}
